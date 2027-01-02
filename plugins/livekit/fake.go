package livekit

import (
	"context"
	"io"
	"sync"

	"src.solsynth.dev/islandui/iuf/plugins/webrtc"
)

// FakeBackend is an in-memory LiveKit [Backend] for deterministic unit tests.
type FakeBackend struct {
	mu    sync.Mutex
	rooms []*FakeRoom
}

// NewFakeBackend creates a new FakeBackend.
func NewFakeBackend() *FakeBackend { return &FakeBackend{} }

// Connect creates a FakeRoom and records it on b.
func (b *FakeBackend) Connect(_ context.Context, url, token string, _ RoomOptions, onEvent func(Event)) (RoomHandle, error) {
	r := &FakeRoom{
		url:       url,
		token:     token,
		name:      "fake-room",
		local:     Participant{SID: "PA_local", Identity: "local", Name: "Local User", IsLocal: true},
		onEvent:   onEvent,
		videoSubs: map[string][]func(webrtc.VideoFrame){},
	}
	b.mu.Lock()
	b.rooms = append(b.rooms, r)
	b.mu.Unlock()
	return r, nil
}

// Rooms returns all FakeRooms created by b.
func (b *FakeBackend) Rooms() []*FakeRoom {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]*FakeRoom, len(b.rooms))
	copy(out, b.rooms)
	return out
}

// FakeRoom is an in-memory [RoomHandle] for unit testing room events, track
// subscriptions, media toggles, and video sinks.
type FakeRoom struct {
	mu        sync.Mutex
	url       string
	token     string
	name      string
	local     Participant
	remotes   []Participant
	onEvent   func(Event)
	micOn     bool
	micCfg    webrtc.AudioConfig
	camOn     bool
	screenOn  bool
	published []DataPacket
	videoSubs map[string][]func(webrtc.VideoFrame)
	closed    bool
}

// MicEnabled reports whether the fake local microphone is enabled.
func (r *FakeRoom) MicEnabled() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.micOn
}

// MicConfig returns the last AudioConfig passed to SetMicrophoneEnabled.
func (r *FakeRoom) MicConfig() webrtc.AudioConfig {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.micCfg
}

// CamEnabled reports whether the fake local camera is enabled.
func (r *FakeRoom) CamEnabled() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.camOn
}

// ScreenEnabled reports whether the fake local screen share is enabled.
func (r *FakeRoom) ScreenEnabled() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.screenOn
}

// PublishedData returns all data packets published by the local participant.
func (r *FakeRoom) PublishedData() []DataPacket {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]DataPacket, len(r.published))
	copy(out, r.published)
	return out
}

// Emit injects a simulated room event.
func (r *FakeRoom) Emit(ev Event) {
	if r.onEvent != nil {
		r.onEvent(ev)
	}
}

// EmitVideoFrame delivers a simulated remote video frame to subscribers of trackSID.
func (r *FakeRoom) EmitVideoFrame(trackSID string, frame webrtc.VideoFrame) {
	r.mu.Lock()
	subs := append([]func(webrtc.VideoFrame){}, r.videoSubs[trackSID]...)
	r.mu.Unlock()
	for _, fn := range subs {
		fn(frame)
	}
}

func (r *FakeRoom) Close() error {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
	return nil
}

func (r *FakeRoom) Name() string                  { return r.name }
func (r *FakeRoom) LocalParticipant() Participant { return r.local }
func (r *FakeRoom) RemoteParticipants() []Participant {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Participant, len(r.remotes))
	copy(out, r.remotes)
	return out
}

func (r *FakeRoom) SetMicrophoneEnabled(_ context.Context, enabled bool, cfg webrtc.AudioConfig) error {
	r.mu.Lock()
	r.micOn = enabled
	r.micCfg = cfg
	r.mu.Unlock()
	return nil
}

func (r *FakeRoom) SetCameraEnabled(_ context.Context, enabled bool, _ webrtc.VideoConfig) error {
	r.mu.Lock()
	r.camOn = enabled
	r.mu.Unlock()
	return nil
}

func (r *FakeRoom) SetScreenShareEnabled(_ context.Context, enabled bool, _ webrtc.ScreenShareConfig) error {
	r.mu.Lock()
	r.screenOn = enabled
	r.mu.Unlock()
	return nil
}

func (r *FakeRoom) PublishData(_ context.Context, payload []byte, opts DataPublishOptions) error {
	cp := make([]byte, len(payload))
	copy(cp, payload)
	r.mu.Lock()
	r.published = append(r.published, DataPacket{
		ParticipantIdentity: r.local.Identity,
		Topic:               opts.Topic,
		Payload:             cp,
		Reliable:            opts.Reliable,
	})
	r.mu.Unlock()
	return nil
}

func (r *FakeRoom) SubscribeVideo(_ context.Context, trackSID string, onFrame func(webrtc.VideoFrame)) (io.Closer, error) {
	r.mu.Lock()
	r.videoSubs[trackSID] = append(r.videoSubs[trackSID], onFrame)
	r.mu.Unlock()
	return noopCloser{}, nil
}

type noopCloser struct{}

func (noopCloser) Close() error { return nil }
