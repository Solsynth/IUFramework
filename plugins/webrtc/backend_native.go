//go:build !js

package webrtc

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"sync"
	"time"

	"src.solsynth.dev/islandui/iuf/native"
	"src.solsynth.dev/islandui/iuf/plugins/webrtc/internal/rtccore"
)

var (
	nativeOnce   sync.Once
	nativeEngine rtccore.Engine
	nativeErr    error
)

func defaultBackend() Backend { return nativeBackend{} }

type nativeBackend struct{}

func (nativeBackend) NewPeer(ctx context.Context, cfg PeerConfig, onEvent func(PeerEvent)) (PeerHandle, error) {
	nativeOnce.Do(func() {
		nativeEngine, nativeErr = rtccore.NewEngine()
	})
	if nativeErr != nil {
		return nil, nativeErr
	}
	servers := make([]rtccore.ICEServer, len(cfg.ICEServers))
	for i, s := range cfg.ICEServers {
		servers[i] = rtccore.ICEServer{
			URLs:       s.URLs,
			Username:   s.Username,
			Credential: s.Credential,
		}
	}
	peer, err := nativeEngine.CreatePeer(ctx, rtccore.PeerConfig{ICEServers: servers})
	if err != nil {
		return nil, err
	}

	evCtx, cancel := context.WithCancel(context.Background())
	h := &nativePeerHandle{
		peer:   peer,
		cancel: cancel,
		done:   make(chan struct{}),
	}
	go func() {
		defer close(h.done)
		for ev, err := range peer.Events(evCtx) {
			if err != nil {
				return
			}
			onEvent(fromCoreEvent(ev))
		}
	}()
	return h, nil
}

type nativePeerHandle struct {
	peer   rtccore.Peer
	cancel context.CancelFunc
	done   chan struct{}
	once   sync.Once
}

func (h *nativePeerHandle) Close() error {
	var err error
	h.once.Do(func() {
		h.cancel()
		err = h.peer.Close()
		<-h.done
	})
	return err
}

func (h *nativePeerHandle) CreateOffer(ctx context.Context) (SessionDescription, error) {
	d, err := h.peer.CreateOffer(ctx)
	return SessionDescription{Type: SDPType(d.Type), SDP: d.SDP}, err
}

func (h *nativePeerHandle) CreateAnswer(ctx context.Context) (SessionDescription, error) {
	d, err := h.peer.CreateAnswer(ctx)
	return SessionDescription{Type: SDPType(d.Type), SDP: d.SDP}, err
}

func (h *nativePeerHandle) SetLocalDescription(ctx context.Context, desc SessionDescription) error {
	return h.peer.SetLocalDescription(ctx, rtccore.SessionDescription{
		Type: string(desc.Type),
		SDP:  desc.SDP,
	})
}

func (h *nativePeerHandle) SetRemoteDescription(ctx context.Context, desc SessionDescription) error {
	return h.peer.SetRemoteDescription(ctx, rtccore.SessionDescription{
		Type: string(desc.Type),
		SDP:  desc.SDP,
	})
}

func (h *nativePeerHandle) AddICECandidate(ctx context.Context, cand ICECandidate) error {
	return h.peer.AddICECandidate(ctx, rtccore.ICECandidate{
		Candidate:     cand.Candidate,
		SDPMid:        cand.SDPMid,
		SDPMLineIndex: cand.SDPMLineIndex,
	})
}

func (h *nativePeerHandle) CreateDataChannel(label string, opts DataChannelOptions) error {
	return h.peer.CreateDataChannel(label, rtccore.DataChannelOptions{
		Ordered:        opts.Ordered,
		MaxRetransmits: opts.MaxRetransmits,
		Protocol:       opts.Protocol,
	})
}

func (h *nativePeerHandle) SendData(label string, data []byte, text bool) error {
	return h.peer.SendData(label, data, text)
}

func (h *nativePeerHandle) AddAudioTrack(trackID string, cfg AudioConfig) error {
	rate := cfg.SampleRate
	if rate <= 0 {
		rate = 48000
	}
	ch := cfg.Channels
	if ch <= 0 {
		ch = 1
	}
	return h.peer.AddAudioTrack(trackID, rate, ch, rtccore.AudioProcessingOptions{
		EchoCancellation:     cfg.EchoCancellation,
		NoiseSuppression:     cfg.NoiseSuppression,
		AutoGainControl:      cfg.AutoGainControl,
		HighPassFilter:       cfg.HighPassFilter,
		TypingNoiseDetection: cfg.TypingNoiseDetection,
		Mode:                 string(cfg.ProcessingMode),
	})
}

func (h *nativePeerHandle) AddVideoTrack(trackID string, cfg VideoConfig) error {
	w, height, fps := cfg.Width, cfg.Height, cfg.FrameRate
	if w <= 0 {
		w = 1280
	}
	if height <= 0 {
		height = 720
	}
	if fps <= 0 {
		fps = 30
	}
	return h.peer.AddVideoTrack(trackID, w, height, fps)
}

func (h *nativePeerHandle) PushAudio(trackID string, frame AudioFrame) error {
	if len(frame.Samples) == 0 {
		return nil
	}
	buf := native.NewBuffer(len(frame.Samples) * 2)
	b := buf.Bytes()
	for i, s := range frame.Samples {
		binary.LittleEndian.PutUint16(b[i*2:], uint16(s))
	}
	return h.peer.PushAudio(trackID, frame.SampleRate, frame.Channels, buf)
}

func (h *nativePeerHandle) PushVideo(trackID string, frame VideoFrame) error {
	if frame.Format != PixelFormatI420 {
		return errors.New("webrtc: native PushVideo expects I420 frames")
	}
	cw, ch := (frame.Width+1)/2, (frame.Height+1)/2
	yLen := frame.Width * frame.Height
	uvLen := cw * ch
	buf := native.NewBuffer(yLen + 2*uvLen)
	dst := buf.Bytes()
	copyPlane(dst[:yLen], frame.Planes[0], frame.Strides[0], frame.Width, frame.Height)
	copyPlane(dst[yLen:yLen+uvLen], frame.Planes[1], frame.Strides[1], cw, ch)
	copyPlane(dst[yLen+uvLen:], frame.Planes[2], frame.Strides[2], cw, ch)
	return h.peer.PushVideo(trackID, frame.Width, frame.Height, frame.Rotation, buf)
}

func (h *nativePeerHandle) SubscribeVideo(ctx context.Context, trackID string, onFrame func(VideoFrame)) (io.Closer, error) {
	subCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for rf, err := range h.peer.VideoFrames(subCtx, trackID) {
			if err != nil {
				return
			}
			var vf VideoFrame
			var ferr error
			switch rf.Format {
			case rtccore.FormatNV12:
				vf, ferr = NewNV12Frame(rf.Width, rf.Height, rf.Data, time.Duration(rf.TimestampUS)*time.Microsecond)
			default:
				vf, ferr = NewI420Frame(rf.Width, rf.Height, rf.Data, time.Duration(rf.TimestampUS)*time.Microsecond)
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

func (h *nativePeerHandle) SubscribeAudio(ctx context.Context, trackID string, onFrame func(AudioFrame)) (io.Closer, error) {
	subCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for af, err := range h.peer.AudioFrames(subCtx, trackID) {
			if err != nil {
				return
			}
			samples := make([]int16, len(af.PCM16)/2)
			for i := range samples {
				samples[i] = int16(binary.LittleEndian.Uint16(af.PCM16[i*2:]))
			}
			onFrame(AudioFrame{
				SampleRate: af.SampleRate,
				Channels:   af.Channels,
				Samples:    samples,
				Timestamp:  time.Duration(af.TimestampUS) * time.Microsecond,
			})
		}
	}()
	return closerFunc(func() error {
		cancel()
		<-done
		return nil
	}), nil
}

func copyPlane(dst, src []byte, stride, rowBytes, rows int) {
	if stride == rowBytes {
		copy(dst, src[:rowBytes*rows])
		return
	}
	for y := range rows {
		copy(dst[y*rowBytes:(y+1)*rowBytes], src[y*stride:y*stride+rowBytes])
	}
}

func fromCoreEvent(ev rtccore.Event) PeerEvent {
	out := PeerEvent{
		Kind:        PeerEventKind(ev.Kind),
		State:       ConnectionState(ev.State),
		DataChannel: ev.DataChannel,
	}
	if ev.Candidate != "" {
		out.Candidate = &ICECandidate{
			Candidate:     ev.Candidate,
			SDPMid:        ev.SDPMid,
			SDPMLineIndex: ev.SDPMLineIndex,
		}
	}
	if ev.TrackID != "" {
		out.Track = &TrackInfo{
			ID:       ev.TrackID,
			StreamID: ev.StreamID,
			Kind:     TrackKind(ev.TrackKind),
			Source:   TrackSourceUnknown,
		}
	}
	if ev.Kind == rtccore.EventDataMessage {
		out.Data = &DataMessage{
			Channel: ev.DataChannel,
			Data:    ev.Data,
			Text:    ev.DataText,
		}
	}
	return out
}

type closerFunc func() error

func (f closerFunc) Close() error { return f() }
