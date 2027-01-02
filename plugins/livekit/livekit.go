// Package livekit is IUF's LiveKit WebRTC room client plugin, built on top of
// [plugins/webrtc]'s shared media types, GPU-accelerated [webrtc.VideoSink],
// and audio/screen capture bridges.
//
// It supports voice, video, screen sharing, and data channels across:
//   - macOS & iOS: official livekit/client-sdk-swift (internal/lkcore/swift)
//   - Android: official io.livekit:livekit-android (internal/lkcore/kotlin)
//   - Windows & Linux: official livekit Rust SDK (internal/lkcore/rust) paired
//     with IUF's plugins/audiocapture, audio, and plugins/screencapture
//   - Web (js/wasm): livekit-client JS SDK via syscall/js
//
// All Room methods are safe to call from any goroutine.
package livekit

import (
	"context"
	"errors"
	"io"
	"sync"

	"src.solsynth.dev/islandui/iuf/plugins/webrtc"
)

// Sentinel errors returned by LiveKit operations.
var (
	ErrDisconnected  = errors.New("livekit: room is disconnected")
	ErrTrackNotFound = errors.New("livekit: track not found")
	ErrUnauthorized  = errors.New("livekit: unauthorized or invalid token")
	ErrUnsupported   = errors.ErrUnsupported
)

// ConnectionState describes the room's connection lifecycle.
type ConnectionState string

const (
	StateDisconnected ConnectionState = "disconnected"
	StateConnecting   ConnectionState = "connecting"
	StateConnected    ConnectionState = "connected"
	StateReconnecting ConnectionState = "reconnecting"
)

// RoomOptions configures [Connect].
type RoomOptions struct {
	// AutoSubscribe automatically subscribes to remote participants' tracks.
	// Defaults to true when AutoSubscribeDisabled is false.
	AutoSubscribeDisabled bool
	// AdaptiveStream enables LiveKit adaptive stream quality management.
	AdaptiveStream bool
	// Dynacast pauses unused simulcast layers when no subscriber needs them.
	Dynacast bool
	// Backend overrides the default platform LiveKit engine (for tests).
	Backend Backend
}

// Participant describes the local or a remote participant in a room.
type Participant struct {
	SID      string `json:"sid"`
	Identity string `json:"identity"`
	Name     string `json:"name"`
	Metadata string `json:"metadata,omitempty"`
	IsLocal  bool   `json:"isLocal"`
	Speaking bool   `json:"speaking"`
}

// TrackPublication describes a published audio or video track in a room.
type TrackPublication struct {
	SID                 string             `json:"sid"`
	Name                string             `json:"name"`
	ParticipantIdentity string             `json:"participantIdentity"`
	Kind                webrtc.TrackKind   `json:"kind"`
	Source              webrtc.TrackSource `json:"source"`
	Muted               bool               `json:"muted"`
	Subscribed          bool               `json:"subscribed"`
}

// DataPublishOptions configures [Room.PublishData].
type DataPublishOptions struct {
	Reliable              bool
	Topic                 string
	DestinationIdentities []string
}

// DataPacket is a data message received from a remote participant.
type DataPacket struct {
	ParticipantIdentity string `json:"participantIdentity"`
	Topic               string `json:"topic,omitempty"`
	Payload             []byte `json:"payload"`
	Reliable            bool   `json:"reliable"`
}

// EventKind identifies the type of room event.
type EventKind string

const (
	EventConnected               EventKind = "connected"
	EventDisconnected            EventKind = "disconnected"
	EventReconnecting            EventKind = "reconnecting"
	EventReconnected             EventKind = "reconnected"
	EventParticipantConnected    EventKind = "participant_connected"
	EventParticipantDisconnected EventKind = "participant_disconnected"
	EventTrackSubscribed         EventKind = "track_subscribed"
	EventTrackUnsubscribed       EventKind = "track_unsubscribed"
	EventTrackMuted              EventKind = "track_muted"
	EventTrackUnmuted            EventKind = "track_unmuted"
	EventActiveSpeakersChanged   EventKind = "active_speakers_changed"
	EventDataReceived            EventKind = "data_received"
)

// Event is emitted by a [Room] to registered listeners.
type Event struct {
	Kind           EventKind
	State          ConnectionState
	Reason         string
	Participant    *Participant
	Track          *TrackPublication
	ActiveSpeakers []string
	Data           *DataPacket
}

// Backend creates a platform-specific [RoomHandle] for [Connect].
type Backend interface {
	Connect(ctx context.Context, url, token string, opts RoomOptions, onEvent func(Event)) (RoomHandle, error)
}

// RoomHandle is the low-level platform implementation behind [Room].
type RoomHandle interface {
	io.Closer
	Name() string
	LocalParticipant() Participant
	RemoteParticipants() []Participant
	SetMicrophoneEnabled(ctx context.Context, enabled bool, cfg webrtc.AudioConfig) error
	SetCameraEnabled(ctx context.Context, enabled bool, cfg webrtc.VideoConfig) error
	SetScreenShareEnabled(ctx context.Context, enabled bool, cfg webrtc.ScreenShareConfig) error
	PublishData(ctx context.Context, payload []byte, opts DataPublishOptions) error
	SubscribeVideo(ctx context.Context, trackSID string, onFrame func(webrtc.VideoFrame)) (io.Closer, error)
}

// Room represents an active LiveKit room connection.
type Room struct {
	handle RoomHandle

	mu           sync.Mutex
	state        ConnectionState
	closed       bool
	participants map[string]Participant
	tracks       map[string]TrackPublication
	listeners    map[uint64]func(Event)
	nextID       uint64
	subs         []io.Closer
}

// Connect joins a LiveKit room at url (e.g. "wss://livekit.example.com") using
// a signed JWT access token.
func Connect(ctx context.Context, url, token string, opts RoomOptions) (*Room, error) {
	if url == "" || token == "" {
		return nil, ErrUnauthorized
	}
	backend := opts.Backend
	if backend == nil {
		backend = defaultBackend()
	}
	r := &Room{
		state:        StateConnecting,
		participants: map[string]Participant{},
		tracks:       map[string]TrackPublication{},
		listeners:    map[uint64]func(Event){},
	}
	h, err := backend.Connect(ctx, url, token, opts, r.dispatchEvent)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.handle = h
	r.state = StateConnected
	for _, p := range h.RemoteParticipants() {
		r.participants[p.Identity] = p
	}
	r.mu.Unlock()
	return r, nil
}

func (r *Room) dispatchEvent(ev Event) {
	r.mu.Lock()
	switch ev.Kind {
	case EventConnected, EventReconnected:
		r.state = StateConnected
	case EventReconnecting:
		r.state = StateReconnecting
	case EventDisconnected:
		r.state = StateDisconnected
	case EventParticipantConnected:
		if ev.Participant != nil {
			r.participants[ev.Participant.Identity] = *ev.Participant
		}
	case EventParticipantDisconnected:
		if ev.Participant != nil {
			delete(r.participants, ev.Participant.Identity)
		}
	case EventTrackSubscribed:
		if ev.Track != nil {
			r.tracks[ev.Track.SID] = *ev.Track
		}
	case EventTrackUnsubscribed:
		if ev.Track != nil {
			delete(r.tracks, ev.Track.SID)
		}
	case EventTrackMuted:
		if ev.Track != nil {
			t := *ev.Track
			t.Muted = true
			r.tracks[t.SID] = t
		}
	case EventTrackUnmuted:
		if ev.Track != nil {
			t := *ev.Track
			t.Muted = false
			r.tracks[t.SID] = t
		}
	}
	cbs := make([]func(Event), 0, len(r.listeners))
	for _, fn := range r.listeners {
		cbs = append(cbs, fn)
	}
	r.mu.Unlock()
	for _, fn := range cbs {
		fn(ev)
	}
}

// State returns the room's current connection state.
func (r *Room) State() ConnectionState {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.state
}

// Name returns the LiveKit room name.
func (r *Room) Name() string {
	r.mu.Lock()
	h := r.handle
	r.mu.Unlock()
	if h == nil {
		return ""
	}
	return h.Name()
}

// LocalParticipant returns the local participant's metadata.
func (r *Room) LocalParticipant() Participant {
	r.mu.Lock()
	h := r.handle
	r.mu.Unlock()
	if h == nil {
		return Participant{}
	}
	return h.LocalParticipant()
}

// RemoteParticipants returns a snapshot of currently connected remote participants.
func (r *Room) RemoteParticipants() []Participant {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Participant, 0, len(r.participants))
	for _, p := range r.participants {
		out = append(out, p)
	}
	return out
}

// Tracks returns a snapshot of currently subscribed remote tracks.
func (r *Room) Tracks() []TrackPublication {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]TrackPublication, 0, len(r.tracks))
	for _, t := range r.tracks {
		out = append(out, t)
	}
	return out
}

// OnEvent registers a listener for room events and returns an unsubscribe function.
func (r *Room) OnEvent(fn func(Event)) (off func()) {
	r.mu.Lock()
	r.nextID++
	id := r.nextID
	r.listeners[id] = fn
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		delete(r.listeners, id)
		r.mu.Unlock()
	}
}

func (r *Room) checkOpen() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.handle == nil {
		return ErrDisconnected
	}
	return nil
}

// SetMicrophoneEnabled enables or disables the local microphone track.
// When no AudioConfig is provided, [webrtc.DefaultAudioConfig] is used (48 kHz
// mono with echo cancellation, noise suppression, automatic gain control, and
// a high-pass filter enabled).
func (r *Room) SetMicrophoneEnabled(ctx context.Context, enabled bool, cfgs ...webrtc.AudioConfig) error {
	if err := r.checkOpen(); err != nil {
		return err
	}
	var cfg webrtc.AudioConfig
	if len(cfgs) > 0 {
		cfg = cfgs[0]
	} else {
		cfg = webrtc.DefaultAudioConfig()
	}
	return r.handle.SetMicrophoneEnabled(ctx, enabled, cfg)
}

// SetCameraEnabled enables or disables the local camera track.
func (r *Room) SetCameraEnabled(ctx context.Context, enabled bool, cfgs ...webrtc.VideoConfig) error {
	if err := r.checkOpen(); err != nil {
		return err
	}
	var cfg webrtc.VideoConfig
	if len(cfgs) > 0 {
		cfg = cfgs[0]
	} else {
		cfg = webrtc.VideoConfig{Width: 1280, Height: 720, FrameRate: 30, Front: true}
	}
	return r.handle.SetCameraEnabled(ctx, enabled, cfg)
}

// SetScreenShareEnabled starts or stops sharing a display or window.
func (r *Room) SetScreenShareEnabled(ctx context.Context, enabled bool, cfgs ...webrtc.ScreenShareConfig) error {
	if err := r.checkOpen(); err != nil {
		return err
	}
	var cfg webrtc.ScreenShareConfig
	if len(cfgs) > 0 {
		cfg = cfgs[0]
	} else {
		cfg = webrtc.ScreenShareConfig{FrameRate: 30}
	}
	return r.handle.SetScreenShareEnabled(ctx, enabled, cfg)
}

// PublishData sends a data packet to the room (or specific destination identities).
func (r *Room) PublishData(ctx context.Context, payload []byte, opts DataPublishOptions) error {
	if err := r.checkOpen(); err != nil {
		return err
	}
	return r.handle.PublishData(ctx, payload, opts)
}

// AttachVideo subscribes to decoded frames from trackSID and feeds them into
// sink (which updates an IUF ui.Bitmap via UpdateYUV). Close the returned
// io.Closer to detach.
func (r *Room) AttachVideo(ctx context.Context, trackSID string, sink *webrtc.VideoSink) (io.Closer, error) {
	if err := r.checkOpen(); err != nil {
		return nil, err
	}
	if sink == nil {
		return nil, errors.New("livekit: video sink is nil")
	}
	sub, err := r.handle.SubscribeVideo(ctx, trackSID, func(frame webrtc.VideoFrame) {
		_ = sink.Push(frame)
	})
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.subs = append(r.subs, sub)
	r.mu.Unlock()
	return sub, nil
}

// Disconnect leaves the room and releases all media tracks and subscriptions.
func (r *Room) Disconnect() error { return r.Close() }

// Close leaves the room and releases all native resources.
func (r *Room) Close() error {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil
	}
	r.closed = true
	r.state = StateDisconnected
	subs := r.subs
	r.subs = nil
	h := r.handle
	r.mu.Unlock()

	for _, s := range subs {
		_ = s.Close()
	}
	if h != nil {
		return h.Close()
	}
	return nil
}
