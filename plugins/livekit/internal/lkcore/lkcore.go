// Package lkcore is the native LiveKit client module behind plugins/livekit.
// It is an IUF native module (//iuf:native) implemented in:
//   - Swift (macOS & iOS): livekit/client-sdk-swift
//   - Kotlin (Android): io.livekit:livekit-android
//   - Rust (Windows & Linux): livekit (rust-sdks)
//
// Run `go run ./cmd/iuf native check ./plugins/livekit/internal/lkcore`
// after editing this interface to regenerate the language bindings.
package lkcore

import (
	"context"
	"io"
	"iter"

	"src.solsynth.dev/islandui/iuf/native"
)

// Errors returned by native LiveKit implementations.
var (
	ErrDisconnected  = native.NewError("disconnected")
	ErrTrackNotFound = native.NewError("track_not_found")
	ErrUnauthorized  = native.NewError("unauthorized")
)

// PixelFormat identifies the layout of RawVideoFrame.Data.
type PixelFormat string

const (
	FormatI420 PixelFormat = "i420"
	FormatNV12 PixelFormat = "nv12"
)

// EventKind identifies the type of LiveKit room event.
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

// ConnectOptions configures Engine.Connect.
type ConnectOptions struct {
	AutoSubscribe  bool
	AdaptiveStream bool
	Dynacast       bool
}

// Participant describes a local or remote room participant.
type Participant struct {
	SID      string
	Identity string
	Name     string
	Metadata string
	IsLocal  bool
	Speaking bool
}

// Event is emitted by Room.Events.
type Event struct {
	Kind                EventKind
	State               string
	Reason              string
	ParticipantSID      string
	ParticipantIdentity string
	ParticipantName     string
	ParticipantMetadata string
	TrackSID            string
	TrackName           string
	TrackKind           string
	TrackSource         string
	TrackMuted          bool
	ActiveSpeakers      []string
	DataTopic           string
	DataPayload         []byte
	DataReliable        bool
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
// suppression, automatic gain control, and filtering on the local microphone.
type AudioProcessingOptions struct {
	EchoCancellation     bool
	NoiseSuppression     bool
	AutoGainControl      bool
	HighPassFilter       bool
	TypingNoiseDetection bool
	// Mode selects "auto" (default when empty), "platform", or "software".
	Mode string
}

// Engine connects to LiveKit rooms.
//
//iuf:native
type Engine interface {
	Connect(ctx context.Context, url, token string, opts ConnectOptions) (Room, error)
}

// Room is an active native LiveKit room connection.
type Room interface {
	io.Closer
	// NeedsHostMedia reports whether the Go host should bridge local mic,
	// remote audio playback, and screen capture (true on headless Rust
	// backends for Windows/Linux; false on Swift/Kotlin where the LiveKit SDK
	// manages OS audio/video devices directly).
	NeedsHostMedia() bool
	Name() string
	LocalParticipant() Participant
	RemoteParticipants() []Participant
	SetMicrophoneEnabled(ctx context.Context, enabled bool, opts AudioProcessingOptions) error
	SetCameraEnabled(ctx context.Context, enabled bool, width, height, fps int, front bool) error
	SetScreenShareEnabled(ctx context.Context, enabled bool, includeAudio bool) error
	PublishData(ctx context.Context, payload []byte, reliable bool, topic string, destinations []string) error
	// PushAudio feeds local microphone PCM16 frames on headless backends (Rust).
	PushAudio(sampleRate, channels int, pcm16 *native.Buffer) error
	// PushScreenVideo feeds local screen-share I420 frames on headless backends (Rust).
	PushScreenVideo(width, height int, i420 *native.Buffer) error
	Events(ctx context.Context) iter.Seq2[Event, error]
	VideoFrames(ctx context.Context, trackSID string) iter.Seq2[RawVideoFrame, error]
	AudioFrames(ctx context.Context, trackSID string) iter.Seq2[RawAudioFrame, error]
}
