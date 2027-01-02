//go:build !js

package livekit

import (
	"context"
	"encoding/binary"
	"io"
	"sync"
	"time"

	"src.solsynth.dev/islandui/iuf/native"
	"src.solsynth.dev/islandui/iuf/plugins/livekit/internal/lkcore"
	"src.solsynth.dev/islandui/iuf/plugins/webrtc"
)

var (
	nativeOnce   sync.Once
	nativeEngine lkcore.Engine
	nativeErr    error
)

func defaultBackend() Backend { return nativeBackend{} }

type nativeBackend struct{}

func (nativeBackend) Connect(ctx context.Context, url, token string, opts RoomOptions, onEvent func(Event)) (RoomHandle, error) {
	nativeOnce.Do(func() {
		nativeEngine, nativeErr = lkcore.NewEngine()
	})
	if nativeErr != nil {
		return nil, nativeErr
	}
	room, err := nativeEngine.Connect(ctx, url, token, lkcore.ConnectOptions{
		AutoSubscribe:  !opts.AutoSubscribeDisabled,
		AdaptiveStream: opts.AdaptiveStream,
		Dynacast:       opts.Dynacast,
	})
	if err != nil {
		return nil, err
	}

	evCtx, cancel := context.WithCancel(context.Background())
	h := &nativeRoomHandle{
		room:       room,
		hostMedia:  room.NeedsHostMedia(),
		cancel:     cancel,
		done:       make(chan struct{}),
		audioStops: map[string]context.CancelFunc{},
	}

	go func() {
		defer close(h.done)
		for ev, err := range room.Events(evCtx) {
			if err != nil {
				return
			}
			converted := fromCoreEvent(ev)
			// On headless backends (Windows/Linux Rust SDK), automatically route
			// subscribed remote audio tracks into IUF's cross-platform audio mixer.
			if h.hostMedia && converted.Kind == EventTrackSubscribed && converted.Track != nil && converted.Track.Kind == webrtc.TrackKindAudio {
				h.startRemoteAudio(evCtx, converted.Track.SID)
			}
			if h.hostMedia && converted.Kind == EventTrackUnsubscribed && converted.Track != nil {
				h.stopRemoteAudio(converted.Track.SID)
			}
			onEvent(converted)
		}
	}()
	return h, nil
}

type nativeRoomHandle struct {
	room      lkcore.Room
	hostMedia bool
	cancel    context.CancelFunc
	done      chan struct{}
	once      sync.Once

	mu         sync.Mutex
	micCap     *webrtc.MicCapturer
	screenCap  *webrtc.ScreenCapturer
	audioStops map[string]context.CancelFunc
}

func (h *nativeRoomHandle) startRemoteAudio(parent context.Context, trackSID string) {
	ctx, cancel := context.WithCancel(parent)
	h.mu.Lock()
	if prev, ok := h.audioStops[trackSID]; ok {
		prev()
	}
	h.audioStops[trackSID] = cancel
	h.mu.Unlock()

	go func() {
		var out *webrtc.AudioOutput
		defer func() {
			if out != nil {
				_ = out.Close()
			}
		}()
		for af, err := range h.room.AudioFrames(ctx, trackSID) {
			if err != nil {
				return
			}
			if out == nil {
				out = webrtc.NewAudioOutput(af.SampleRate, af.Channels)
			}
			samples := make([]int16, len(af.PCM16)/2)
			for i := range samples {
				samples[i] = int16(binary.LittleEndian.Uint16(af.PCM16[i*2:]))
			}
			_ = out.WritePCM16(samples)
		}
	}()
}

func (h *nativeRoomHandle) stopRemoteAudio(trackSID string) {
	h.mu.Lock()
	if stop, ok := h.audioStops[trackSID]; ok {
		stop()
		delete(h.audioStops, trackSID)
	}
	h.mu.Unlock()
}

func (h *nativeRoomHandle) Close() error {
	var err error
	h.once.Do(func() {
		h.cancel()
		h.mu.Lock()
		mic := h.micCap
		h.micCap = nil
		scr := h.screenCap
		h.screenCap = nil
		for id, stop := range h.audioStops {
			stop()
			delete(h.audioStops, id)
		}
		h.mu.Unlock()
		if mic != nil {
			_ = mic.Close()
		}
		if scr != nil {
			_ = scr.Close()
		}
		err = h.room.Close()
		<-h.done
	})
	return err
}

func (h *nativeRoomHandle) Name() string { return h.room.Name() }

func (h *nativeRoomHandle) LocalParticipant() Participant {
	return fromCoreParticipant(h.room.LocalParticipant())
}

func (h *nativeRoomHandle) RemoteParticipants() []Participant {
	raw := h.room.RemoteParticipants()
	out := make([]Participant, len(raw))
	for i, p := range raw {
		out[i] = fromCoreParticipant(p)
	}
	return out
}

func (h *nativeRoomHandle) SetMicrophoneEnabled(ctx context.Context, enabled bool, cfg webrtc.AudioConfig) error {
	opts := lkcore.AudioProcessingOptions{
		EchoCancellation:     cfg.EchoCancellation,
		NoiseSuppression:     cfg.NoiseSuppression,
		AutoGainControl:      cfg.AutoGainControl,
		HighPassFilter:       cfg.HighPassFilter,
		TypingNoiseDetection: cfg.TypingNoiseDetection,
		Mode:                 string(cfg.ProcessingMode),
	}
	if !h.hostMedia {
		return h.room.SetMicrophoneEnabled(ctx, enabled, opts)
	}
	if err := h.room.SetMicrophoneEnabled(ctx, enabled, opts); err != nil {
		return err
	}
	h.mu.Lock()
	if !enabled {
		mic := h.micCap
		h.micCap = nil
		h.mu.Unlock()
		if mic != nil {
			return mic.Close()
		}
		return nil
	}
	if h.micCap != nil {
		h.mu.Unlock()
		return nil
	}
	h.mu.Unlock()

	mic, err := webrtc.StartMicCapture(cfg, func(frame webrtc.AudioFrame) {
		if len(frame.Samples) == 0 {
			return
		}
		buf := native.NewBuffer(len(frame.Samples) * 2)
		b := buf.Bytes()
		for i, s := range frame.Samples {
			binary.LittleEndian.PutUint16(b[i*2:], uint16(s))
		}
		_ = h.room.PushAudio(frame.SampleRate, frame.Channels, buf)
	})
	if err != nil {
		return err
	}
	h.mu.Lock()
	h.micCap = mic
	h.mu.Unlock()
	return nil
}

func (h *nativeRoomHandle) SetCameraEnabled(ctx context.Context, enabled bool, cfg webrtc.VideoConfig) error {
	return h.room.SetCameraEnabled(ctx, enabled, cfg.Width, cfg.Height, cfg.FrameRate, cfg.Front)
}

func (h *nativeRoomHandle) SetScreenShareEnabled(ctx context.Context, enabled bool, cfg webrtc.ScreenShareConfig) error {
	if !h.hostMedia {
		return h.room.SetScreenShareEnabled(ctx, enabled, cfg.IncludeAudio)
	}
	if err := h.room.SetScreenShareEnabled(ctx, enabled, cfg.IncludeAudio); err != nil {
		return err
	}
	h.mu.Lock()
	if !enabled {
		scr := h.screenCap
		h.screenCap = nil
		h.mu.Unlock()
		if scr != nil {
			return scr.Close()
		}
		return nil
	}
	if h.screenCap != nil {
		h.mu.Unlock()
		return nil
	}
	h.mu.Unlock()

	scr, err := webrtc.StartScreenCapture(context.Background(), cfg, func(frame webrtc.VideoFrame) {
		if frame.Format != webrtc.PixelFormatI420 {
			return
		}
		cw, ch := (frame.Width+1)/2, (frame.Height+1)/2
		yLen := frame.Width * frame.Height
		uvLen := cw * ch
		buf := native.NewBuffer(yLen + 2*uvLen)
		dst := buf.Bytes()
		copy(dst[:yLen], frame.Planes[0][:yLen])
		copy(dst[yLen:yLen+uvLen], frame.Planes[1][:uvLen])
		copy(dst[yLen+uvLen:], frame.Planes[2][:uvLen])
		_ = h.room.PushScreenVideo(frame.Width, frame.Height, buf)
	})
	if err != nil {
		return err
	}
	h.mu.Lock()
	h.screenCap = scr
	h.mu.Unlock()
	return nil
}

func (h *nativeRoomHandle) PublishData(ctx context.Context, payload []byte, opts DataPublishOptions) error {
	return h.room.PublishData(ctx, payload, opts.Reliable, opts.Topic, opts.DestinationIdentities)
}

func (h *nativeRoomHandle) SubscribeVideo(ctx context.Context, trackSID string, onFrame func(webrtc.VideoFrame)) (io.Closer, error) {
	subCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for rf, err := range h.room.VideoFrames(subCtx, trackSID) {
			if err != nil {
				return
			}
			var vf webrtc.VideoFrame
			var ferr error
			switch rf.Format {
			case lkcore.FormatNV12:
				vf, ferr = webrtc.NewNV12Frame(rf.Width, rf.Height, rf.Data, time.Duration(rf.TimestampUS)*time.Microsecond)
			default:
				vf, ferr = webrtc.NewI420Frame(rf.Width, rf.Height, rf.Data, time.Duration(rf.TimestampUS)*time.Microsecond)
			}
			if ferr == nil {
				vf.Rotation = rf.Rotation
				onFrame(vf)
			}
		}
	}()
	return closerFunc(func() error {
		cancel()
		<-done
		return nil
	}), nil
}

func fromCoreParticipant(p lkcore.Participant) Participant {
	return Participant{
		SID:      p.SID,
		Identity: p.Identity,
		Name:     p.Name,
		Metadata: p.Metadata,
		IsLocal:  p.IsLocal,
		Speaking: p.Speaking,
	}
}

func fromCoreEvent(ev lkcore.Event) Event {
	out := Event{
		Kind:           EventKind(ev.Kind),
		State:          ConnectionState(ev.State),
		Reason:         ev.Reason,
		ActiveSpeakers: ev.ActiveSpeakers,
	}
	if ev.ParticipantIdentity != "" || ev.ParticipantSID != "" {
		out.Participant = &Participant{
			SID:      ev.ParticipantSID,
			Identity: ev.ParticipantIdentity,
			Name:     ev.ParticipantName,
			Metadata: ev.ParticipantMetadata,
		}
	}
	if ev.TrackSID != "" {
		out.Track = &TrackPublication{
			SID:                 ev.TrackSID,
			Name:                ev.TrackName,
			ParticipantIdentity: ev.ParticipantIdentity,
			Kind:                webrtc.TrackKind(ev.TrackKind),
			Source:              webrtc.TrackSource(ev.TrackSource),
			Muted:               ev.TrackMuted,
			Subscribed:          ev.Kind == lkcore.EventTrackSubscribed,
		}
	}
	if ev.Kind == lkcore.EventDataReceived {
		out.Data = &DataPacket{
			ParticipantIdentity: ev.ParticipantIdentity,
			Topic:               ev.DataTopic,
			Payload:             ev.DataPayload,
			Reliable:            ev.DataReliable,
		}
	}
	return out
}

type closerFunc func() error

func (f closerFunc) Close() error { return f() }
