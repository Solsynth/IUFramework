// Package rtccore is the native WebRTC engine behind plugins/webrtc.
// It is an IUF native module (//iuf:native) with implementations in Swift
// (macOS/iOS), Kotlin (Android), and Rust (Windows/Linux).
//
// Run `go run ./cmd/iuf native check ./plugins/webrtc/internal/rtccore`
// after editing this interface to regenerate the language bindings.
package rtccore

import (
	"context"
	"io"
	"iter"

	"src.solsynth.dev/islandui/iuf/native"
)

// Errors returned by native WebRTC implementations.
var (
	ErrClosed            = native.NewError("closed")
	ErrInvalidState      = native.NewError("invalid_state")
	ErrTrackNotFound     = native.NewError("track_not_found")
	ErrDataChannelClosed = native.NewError("data_channel_closed")
)

// PixelFormat identifies the layout of RawVideoFrame.Data.
type PixelFormat string

const (
	FormatI420 PixelFormat = "i420"
	FormatNV12 PixelFormat = "nv12"
)

// EventKind identifies the kind of peer event.
type EventKind string

const (
	EventConnectionState EventKind = "connection_state"
	EventICECandidate    EventKind = "ice_candidate"
	EventTrackAdded      EventKind = "track_added"
	EventTrackRemoved    EventKind = "track_removed"
	EventDataChannelOpen EventKind = "data_channel_open"
	EventDataMessage     EventKind = "data_message"
)

// ICEServer describes a STUN or TURN server.
type ICEServer struct {
	URLs       []string
	Username   string
	Credential string
}

// PeerConfig configures a new Peer.
type PeerConfig struct {
	ICEServers []ICEServer
}

// SessionDescription is an SDP offer or answer.
type SessionDescription struct {
	Type string
	SDP  string
}

// ICECandidate is a trickle-ICE candidate.
type ICECandidate struct {
	Candidate     string
	SDPMid        string
	SDPMLineIndex int
}

// DataChannelOptions configures a new data channel.
type DataChannelOptions struct {
	Ordered        bool
	MaxRetransmits int
	Protocol       string
}

// Event is emitted by Peer.Events.
type Event struct {
	Kind          EventKind
	State         string
	Candidate     string
	SDPMid        string
	SDPMLineIndex int
	TrackID       string
	StreamID      string
	TrackKind     string
	DataChannel   string
	Data          []byte
	DataText      bool
}

// RawVideoFrame is a tightly-packed I420 or NV12 video frame.
type RawVideoFrame struct {
	Format      PixelFormat
	Width       int
	Height      int
	Rotation    int
	TimestampUS int64
	Data        []byte
}

// RawAudioFrame is a chunk of interleaved little-endian PCM16 samples.
type RawAudioFrame struct {
	SampleRate  int
	Channels    int
	TimestampUS int64
	PCM16       []byte
}

// AudioProcessingOptions configures acoustic echo cancellation, noise
// suppression, automatic gain control, and filtering on a local audio track.
type AudioProcessingOptions struct {
	EchoCancellation     bool
	NoiseSuppression     bool
	AutoGainControl      bool
	HighPassFilter       bool
	TypingNoiseDetection bool
	// Mode selects "auto" (default when empty), "platform", or "software".
	Mode string
}

// Engine creates general-purpose WebRTC peers.
//
//iuf:native
type Engine interface {
	CreatePeer(ctx context.Context, cfg PeerConfig) (Peer, error)
}

// Peer is a native WebRTC peer connection.
type Peer interface {
	io.Closer
	CreateOffer(ctx context.Context) (SessionDescription, error)
	CreateAnswer(ctx context.Context) (SessionDescription, error)
	SetLocalDescription(ctx context.Context, desc SessionDescription) error
	SetRemoteDescription(ctx context.Context, desc SessionDescription) error
	AddICECandidate(ctx context.Context, cand ICECandidate) error
	CreateDataChannel(label string, opts DataChannelOptions) error
	SendData(label string, data []byte, text bool) error
	AddAudioTrack(trackID string, sampleRate, channels int, opts AudioProcessingOptions) error
	AddVideoTrack(trackID string, width, height, fps int) error
	PushAudio(trackID string, sampleRate, channels int, pcm16 *native.Buffer) error
	PushVideo(trackID string, width, height, rotation int, i420 *native.Buffer) error
	Events(ctx context.Context) iter.Seq2[Event, error]
	VideoFrames(ctx context.Context, trackID string) iter.Seq2[RawVideoFrame, error]
	AudioFrames(ctx context.Context, trackID string) iter.Seq2[RawAudioFrame, error]
}
