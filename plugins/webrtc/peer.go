package webrtc

import (
	"context"
	"io"
	"sync"
)

// PeerEventKind distinguishes events emitted by a [PeerConnection].
type PeerEventKind string

const (
	PeerEventConnectionState PeerEventKind = "connection_state"
	PeerEventICECandidate    PeerEventKind = "ice_candidate"
	PeerEventTrackAdded      PeerEventKind = "track_added"
	PeerEventTrackRemoved    PeerEventKind = "track_removed"
	PeerEventDataChannelOpen PeerEventKind = "data_channel_open"
	PeerEventDataMessage     PeerEventKind = "data_message"
)

// TrackInfo describes a remote or local media track on a [PeerConnection].
type TrackInfo struct {
	ID       string
	StreamID string
	Kind     TrackKind
	Source   TrackSource
}

// PeerEvent is delivered to callbacks registered on a [PeerConnection].
type PeerEvent struct {
	Kind        PeerEventKind
	State       ConnectionState
	Candidate   *ICECandidate
	Track       *TrackInfo
	DataChannel string
	Data        *DataMessage
}

// Backend creates low-level [PeerHandle] instances for the current platform.
// Supply a custom Backend in [PeerConfig.Backend] for testing or custom
// transports; nil uses the platform's native WebRTC engine (or the browser's
// RTCPeerConnection under js/wasm).
type Backend interface {
	NewPeer(ctx context.Context, cfg PeerConfig, onEvent func(PeerEvent)) (PeerHandle, error)
}

// PeerHandle is the platform-specific implementation behind [PeerConnection].
type PeerHandle interface {
	io.Closer
	CreateOffer(ctx context.Context) (SessionDescription, error)
	CreateAnswer(ctx context.Context) (SessionDescription, error)
	SetLocalDescription(ctx context.Context, desc SessionDescription) error
	SetRemoteDescription(ctx context.Context, desc SessionDescription) error
	AddICECandidate(ctx context.Context, cand ICECandidate) error
	CreateDataChannel(label string, opts DataChannelOptions) error
	SendData(label string, data []byte, text bool) error
	AddAudioTrack(trackID string, cfg AudioConfig) error
	AddVideoTrack(trackID string, cfg VideoConfig) error
	PushAudio(trackID string, frame AudioFrame) error
	PushVideo(trackID string, frame VideoFrame) error
	SubscribeVideo(ctx context.Context, trackID string, onFrame func(VideoFrame)) (io.Closer, error)
	SubscribeAudio(ctx context.Context, trackID string, onFrame func(AudioFrame)) (io.Closer, error)
}

// PeerConnection is a general-purpose WebRTC peer connection supporting
// arbitrary SDP/ICE signaling, audio/video tracks, and data channels.
//
// All methods are safe to call from any goroutine.
type PeerConnection struct {
	handle PeerHandle

	mu        sync.Mutex
	state     ConnectionState
	closed    bool
	listeners map[uint64]func(PeerEvent)
	nextID    uint64
	subs      []io.Closer
}

// NewPeerConnection creates a new general-purpose WebRTC peer connection.
func NewPeerConnection(ctx context.Context, cfg PeerConfig) (*PeerConnection, error) {
	backend := cfg.Backend
	if backend == nil {
		backend = defaultBackend()
	}
	pc := &PeerConnection{
		state:     ConnectionStateNew,
		listeners: map[uint64]func(PeerEvent){},
	}
	h, err := backend.NewPeer(ctx, cfg, pc.dispatchEvent)
	if err != nil {
		return nil, err
	}
	pc.handle = h
	return pc, nil
}

func (p *PeerConnection) dispatchEvent(ev PeerEvent) {
	p.mu.Lock()
	if ev.Kind == PeerEventConnectionState && ev.State != "" {
		p.state = ev.State
	}
	cbs := make([]func(PeerEvent), 0, len(p.listeners))
	for _, fn := range p.listeners {
		cbs = append(cbs, fn)
	}
	p.mu.Unlock()
	for _, fn := range cbs {
		fn(ev)
	}
}

// State returns the latest connection state.
func (p *PeerConnection) State() ConnectionState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

// OnEvent registers a listener for peer events and returns an unsubscribe
// function.
func (p *PeerConnection) OnEvent(fn func(PeerEvent)) (off func()) {
	p.mu.Lock()
	p.nextID++
	id := p.nextID
	p.listeners[id] = fn
	p.mu.Unlock()
	return func() {
		p.mu.Lock()
		delete(p.listeners, id)
		p.mu.Unlock()
	}
}

func (p *PeerConnection) checkOpen() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	return nil
}

// CreateOffer generates an SDP offer for the local peer.
func (p *PeerConnection) CreateOffer(ctx context.Context) (SessionDescription, error) {
	if err := p.checkOpen(); err != nil {
		return SessionDescription{}, err
	}
	return p.handle.CreateOffer(ctx)
}

// CreateAnswer generates an SDP answer after SetRemoteDescription.
func (p *PeerConnection) CreateAnswer(ctx context.Context) (SessionDescription, error) {
	if err := p.checkOpen(); err != nil {
		return SessionDescription{}, err
	}
	return p.handle.CreateAnswer(ctx)
}

// SetLocalDescription applies a local SDP offer or answer.
func (p *PeerConnection) SetLocalDescription(ctx context.Context, desc SessionDescription) error {
	if err := p.checkOpen(); err != nil {
		return err
	}
	return p.handle.SetLocalDescription(ctx, desc)
}

// SetRemoteDescription applies a remote SDP offer or answer.
func (p *PeerConnection) SetRemoteDescription(ctx context.Context, desc SessionDescription) error {
	if err := p.checkOpen(); err != nil {
		return err
	}
	return p.handle.SetRemoteDescription(ctx, desc)
}

// AddICECandidate adds a remote trickle-ICE candidate.
func (p *PeerConnection) AddICECandidate(ctx context.Context, cand ICECandidate) error {
	if err := p.checkOpen(); err != nil {
		return err
	}
	return p.handle.AddICECandidate(ctx, cand)
}

// CreateDataChannel opens a named WebRTC data channel.
func (p *PeerConnection) CreateDataChannel(label string, opts DataChannelOptions) error {
	if err := p.checkOpen(); err != nil {
		return err
	}
	return p.handle.CreateDataChannel(label, opts)
}

// SendData sends binary or UTF-8 text data over an open data channel.
func (p *PeerConnection) SendData(label string, data []byte, text bool) error {
	if err := p.checkOpen(); err != nil {
		return err
	}
	return p.handle.SendData(label, data, text)
}

// AddAudioTrack registers a local audio track that can receive frames via PushAudio.
func (p *PeerConnection) AddAudioTrack(trackID string, cfg AudioConfig) error {
	if err := p.checkOpen(); err != nil {
		return err
	}
	return p.handle.AddAudioTrack(trackID, cfg)
}

// AddVideoTrack registers a local video track that can receive frames via PushVideo.
func (p *PeerConnection) AddVideoTrack(trackID string, cfg VideoConfig) error {
	if err := p.checkOpen(); err != nil {
		return err
	}
	return p.handle.AddVideoTrack(trackID, cfg)
}

// PushAudio submits a PCM16 audio frame to a local audio track.
func (p *PeerConnection) PushAudio(trackID string, frame AudioFrame) error {
	if err := p.checkOpen(); err != nil {
		return err
	}
	return p.handle.PushAudio(trackID, frame)
}

// PushVideo submits a decoded video frame to a local video track.
func (p *PeerConnection) PushVideo(trackID string, frame VideoFrame) error {
	if err := p.checkOpen(); err != nil {
		return err
	}
	if err := frame.Validate(); err != nil {
		return err
	}
	return p.handle.PushVideo(trackID, frame)
}

// AttachVideoSink subscribes to a remote video track and feeds its decoded
// frames into sink until the returned io.Closer or the PeerConnection is closed.
func (p *PeerConnection) AttachVideoSink(ctx context.Context, trackID string, sink *VideoSink) (io.Closer, error) {
	if err := p.checkOpen(); err != nil {
		return nil, err
	}
	sub, err := p.handle.SubscribeVideo(ctx, trackID, func(frame VideoFrame) {
		_ = sink.Push(frame)
	})
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	p.subs = append(p.subs, sub)
	p.mu.Unlock()
	return sub, nil
}

// AttachAudioOutput subscribes to a remote audio track and routes its PCM16
// frames into out until the returned io.Closer or the PeerConnection is closed.
func (p *PeerConnection) AttachAudioOutput(ctx context.Context, trackID string, out *AudioOutput) (io.Closer, error) {
	if err := p.checkOpen(); err != nil {
		return nil, err
	}
	sub, err := p.handle.SubscribeAudio(ctx, trackID, func(frame AudioFrame) {
		_ = out.WriteFrame(frame)
	})
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	p.subs = append(p.subs, sub)
	p.mu.Unlock()
	return sub, nil
}

// Close closes all active subscriptions and the underlying WebRTC connection.
func (p *PeerConnection) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	p.state = ConnectionStateClosed
	subs := p.subs
	p.subs = nil
	p.mu.Unlock()

	for _, s := range subs {
		_ = s.Close()
	}
	return p.handle.Close()
}
