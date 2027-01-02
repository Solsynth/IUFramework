package webrtc

import (
	"context"
	"io"
	"sync"
)

// FakeBackend is a deterministic in-memory WebRTC [Backend] for unit tests.
// It links two peers in the same process without network I/O or wall-clock
// sleeps.
type FakeBackend struct {
	mu    sync.Mutex
	peers []*FakePeer
}

// NewFakeBackend creates a new FakeBackend.
func NewFakeBackend() *FakeBackend { return &FakeBackend{} }

// NewPeer creates a FakePeer registered with b.
func (b *FakeBackend) NewPeer(_ context.Context, _ PeerConfig, onEvent func(PeerEvent)) (PeerHandle, error) {
	p := &FakePeer{
		onEvent:   onEvent,
		channels:  map[string]bool{},
		videoSubs: map[string][]func(VideoFrame){},
		audioSubs: map[string][]func(AudioFrame){},
	}
	b.mu.Lock()
	b.peers = append(b.peers, p)
	b.mu.Unlock()
	return p, nil
}

// Peers returns all FakePeers created by b.
func (b *FakeBackend) Peers() []*FakePeer {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]*FakePeer, len(b.peers))
	copy(out, b.peers)
	return out
}

// FakePeer is an in-memory [PeerHandle] backed by direct callbacks.
type FakePeer struct {
	mu          sync.Mutex
	onEvent     func(PeerEvent)
	remote      *FakePeer
	localDesc   SessionDescription
	remoteDesc  SessionDescription
	candidates  []ICECandidate
	channels    map[string]bool
	audioTracks map[string]AudioConfig
	videoSubs   map[string][]func(VideoFrame)
	audioSubs   map[string][]func(AudioFrame)
	closed      bool
}

// AudioTrackConfig returns the AudioConfig passed to AddAudioTrack for trackID.
func (p *FakePeer) AudioTrackConfig(trackID string) (AudioConfig, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	cfg, ok := p.audioTracks[trackID]
	return cfg, ok
}

// Link connects two FakePeers so data channels and pushed frames flow directly
// between them.
func (p *FakePeer) Link(other *FakePeer) {
	p.mu.Lock()
	p.remote = other
	p.mu.Unlock()
	other.mu.Lock()
	other.remote = p
	other.mu.Unlock()
}

// EmitVideoFrame delivers a remote video frame to subscribers of trackID.
func (p *FakePeer) EmitVideoFrame(trackID string, frame VideoFrame) {
	p.mu.Lock()
	subs := append([]func(VideoFrame){}, p.videoSubs[trackID]...)
	p.mu.Unlock()
	for _, fn := range subs {
		fn(frame)
	}
}

// EmitAudioFrame delivers a remote audio frame to subscribers of trackID.
func (p *FakePeer) EmitAudioFrame(trackID string, frame AudioFrame) {
	p.mu.Lock()
	subs := append([]func(AudioFrame){}, p.audioSubs[trackID]...)
	p.mu.Unlock()
	for _, fn := range subs {
		fn(frame)
	}
}

func (p *FakePeer) Close() error {
	p.mu.Lock()
	p.closed = true
	p.mu.Unlock()
	return nil
}

func (p *FakePeer) CreateOffer(context.Context) (SessionDescription, error) {
	return SessionDescription{Type: SDPTypeOffer, SDP: "v=0\r\no=- 1 1 IN IP4 127.0.0.1\r\ns=iuf-fake-offer\r\n"}, nil
}

func (p *FakePeer) CreateAnswer(context.Context) (SessionDescription, error) {
	return SessionDescription{Type: SDPTypeAnswer, SDP: "v=0\r\no=- 2 1 IN IP4 127.0.0.1\r\ns=iuf-fake-answer\r\n"}, nil
}

func (p *FakePeer) SetLocalDescription(_ context.Context, desc SessionDescription) error {
	p.mu.Lock()
	p.localDesc = desc
	p.mu.Unlock()
	if p.onEvent != nil {
		p.onEvent(PeerEvent{
			Kind: PeerEventICECandidate,
			Candidate: &ICECandidate{
				Candidate: "candidate:1 1 udp 2122260223 127.0.0.1 50000 typ host",
				SDPMid:    "0",
			},
		})
	}
	return nil
}

func (p *FakePeer) SetRemoteDescription(_ context.Context, desc SessionDescription) error {
	p.mu.Lock()
	p.remoteDesc = desc
	p.mu.Unlock()
	if p.onEvent != nil {
		p.onEvent(PeerEvent{
			Kind:  PeerEventConnectionState,
			State: ConnectionStateConnected,
		})
	}
	return nil
}

func (p *FakePeer) AddICECandidate(_ context.Context, cand ICECandidate) error {
	p.mu.Lock()
	p.candidates = append(p.candidates, cand)
	p.mu.Unlock()
	return nil
}

func (p *FakePeer) CreateDataChannel(label string, _ DataChannelOptions) error {
	p.mu.Lock()
	p.channels[label] = true
	remote := p.remote
	p.mu.Unlock()
	if p.onEvent != nil {
		p.onEvent(PeerEvent{Kind: PeerEventDataChannelOpen, DataChannel: label})
	}
	if remote != nil {
		remote.mu.Lock()
		remote.channels[label] = true
		remote.mu.Unlock()
		if remote.onEvent != nil {
			remote.onEvent(PeerEvent{Kind: PeerEventDataChannelOpen, DataChannel: label})
		}
	}
	return nil
}

func (p *FakePeer) SendData(label string, data []byte, text bool) error {
	p.mu.Lock()
	ok := p.channels[label]
	remote := p.remote
	p.mu.Unlock()
	if !ok {
		return ErrDataChannelClosed
	}
	if remote != nil && remote.onEvent != nil {
		cp := make([]byte, len(data))
		copy(cp, data)
		remote.onEvent(PeerEvent{
			Kind:        PeerEventDataMessage,
			DataChannel: label,
			Data:        &DataMessage{Channel: label, Data: cp, Text: text},
		})
	}
	return nil
}

func (p *FakePeer) AddAudioTrack(trackID string, cfg AudioConfig) error {
	p.mu.Lock()
	if p.audioTracks == nil {
		p.audioTracks = map[string]AudioConfig{}
	}
	p.audioTracks[trackID] = cfg
	remote := p.remote
	p.mu.Unlock()
	if remote != nil && remote.onEvent != nil {
		remote.onEvent(PeerEvent{
			Kind:  PeerEventTrackAdded,
			Track: &TrackInfo{ID: trackID, Kind: TrackKindAudio, Source: TrackSourceMicrophone},
		})
	}
	return nil
}

func (p *FakePeer) AddVideoTrack(trackID string, _ VideoConfig) error {
	p.mu.Lock()
	remote := p.remote
	p.mu.Unlock()
	if remote != nil && remote.onEvent != nil {
		remote.onEvent(PeerEvent{
			Kind:  PeerEventTrackAdded,
			Track: &TrackInfo{ID: trackID, Kind: TrackKindVideo, Source: TrackSourceCamera},
		})
	}
	return nil
}

func (p *FakePeer) PushAudio(trackID string, frame AudioFrame) error {
	p.mu.Lock()
	remote := p.remote
	p.mu.Unlock()
	if remote != nil {
		remote.EmitAudioFrame(trackID, frame)
	}
	return nil
}

func (p *FakePeer) PushVideo(trackID string, frame VideoFrame) error {
	p.mu.Lock()
	remote := p.remote
	p.mu.Unlock()
	if remote != nil {
		remote.EmitVideoFrame(trackID, frame.Clone())
	}
	return nil
}

func (p *FakePeer) SubscribeVideo(_ context.Context, trackID string, onFrame func(VideoFrame)) (io.Closer, error) {
	p.mu.Lock()
	p.videoSubs[trackID] = append(p.videoSubs[trackID], onFrame)
	p.mu.Unlock()
	return noopCloser{}, nil
}

func (p *FakePeer) SubscribeAudio(_ context.Context, trackID string, onFrame func(AudioFrame)) (io.Closer, error) {
	p.mu.Lock()
	p.audioSubs[trackID] = append(p.audioSubs[trackID], onFrame)
	p.mu.Unlock()
	return noopCloser{}, nil
}

type noopCloser struct{}

func (noopCloser) Close() error { return nil }
