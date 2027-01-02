// Package webrtc provides general-purpose WebRTC primitives, media types,
// IUF UI video sinks, and audio/screen capture bridges for native UI and
// browser apps.
//
// Higher-level signaling/SFU plugins (such as plugins/livekit) build on the
// shared media types, [VideoSink], [AudioOutput], [MicCapturer], and
// [ScreenCapturer] defined here, while apps using custom signaling (SDP/ICE)
// can create a [PeerConnection] directly.
//
// No cgo is used on desktops or browsers. Native WebRTC engines live in
// internal/rtccore (Swift on macOS/iOS, Kotlin on Android, Rust on
// Windows/Linux) and browsers use the built-in RTCPeerConnection via
// syscall/js.
package webrtc

import (
	"errors"
	"fmt"
	"image"
	"time"
)

// Sentinel errors returned by WebRTC operations.
var (
	ErrClosed            = errors.New("webrtc: connection is closed")
	ErrUnsupported       = errors.ErrUnsupported
	ErrPermissionDenied  = errors.New("webrtc: media permission denied")
	ErrInvalidFrame      = errors.New("webrtc: invalid video or audio frame")
	ErrTrackNotFound     = errors.New("webrtc: track not found")
	ErrInvalidState      = errors.New("webrtc: invalid signaling or connection state")
	ErrDataChannelClosed = errors.New("webrtc: data channel is closed")
)

// PixelFormat identifies the layout of a [VideoFrame].
type PixelFormat uint8

const (
	// PixelFormatI420 is planar 4:2:0 YCbCr (Y, U, V planes).
	PixelFormatI420 PixelFormat = iota
	// PixelFormatNV12 is bi-planar 4:2:0 YCbCr (Y plane + interleaved UV plane).
	PixelFormatNV12
	// PixelFormatRGBA is packed 8-bit-per-channel RGBA (4 bytes per pixel).
	PixelFormatRGBA
)

func (f PixelFormat) String() string {
	switch f {
	case PixelFormatI420:
		return "I420"
	case PixelFormatNV12:
		return "NV12"
	case PixelFormatRGBA:
		return "RGBA"
	default:
		return fmt.Sprintf("PixelFormat(%d)", f)
	}
}

// ColorMatrix selects the YCbCr-to-RGB color matrix of a YUV [VideoFrame].
type ColorMatrix uint8

const (
	ColorMatrixBT709 ColorMatrix = iota
	ColorMatrixBT601
	ColorMatrixBT2020
)

// VideoFrame is a decoded video frame produced by a remote track, camera, or
// screen capture.
type VideoFrame struct {
	Format    PixelFormat
	Width     int
	Height    int
	Matrix    ColorMatrix
	FullRange bool
	Rotation  int // clockwise degrees: 0, 90, 180, 270
	Timestamp time.Duration

	// Planes holds the pixel planes:
	//   - I420: Planes[0]=Y, Planes[1]=U, Planes[2]=V
	//   - NV12: Planes[0]=Y, Planes[1]=UV
	//   - RGBA: Planes[0]=RGBA
	Planes  [3][]byte
	Strides [3]int
}

// Validate checks that the frame dimensions and plane buffers are consistent.
func (f *VideoFrame) Validate() error {
	if f == nil || f.Width <= 0 || f.Height <= 0 {
		return fmt.Errorf("%w: non-positive size", ErrInvalidFrame)
	}
	w, h := f.Width, f.Height
	switch f.Format {
	case PixelFormatI420:
		cw, ch := (w+1)/2, (h+1)/2
		if err := checkPlane(f.Planes[0], f.Strides[0], w, h); err != nil {
			return err
		}
		if err := checkPlane(f.Planes[1], f.Strides[1], cw, ch); err != nil {
			return err
		}
		return checkPlane(f.Planes[2], f.Strides[2], cw, ch)
	case PixelFormatNV12:
		cw, ch := (w+1)/2, (h+1)/2
		if err := checkPlane(f.Planes[0], f.Strides[0], w, h); err != nil {
			return err
		}
		if f.Strides[1]%2 != 0 {
			return fmt.Errorf("%w: NV12 chroma stride %d must be even", ErrInvalidFrame, f.Strides[1])
		}
		return checkPlane(f.Planes[1], f.Strides[1], 2*cw, ch)
	case PixelFormatRGBA:
		return checkPlane(f.Planes[0], f.Strides[0], w*4, h)
	default:
		return fmt.Errorf("%w: unknown format %d", ErrInvalidFrame, f.Format)
	}
}

func checkPlane(plane []byte, stride, minRowBytes, rows int) error {
	if stride < minRowBytes || len(plane) < stride*(rows-1)+minRowBytes {
		return fmt.Errorf("%w: plane too small (len=%d, stride=%d, need=%dx%d)",
			ErrInvalidFrame, len(plane), stride, minRowBytes, rows)
	}
	return nil
}

// Clone returns a deep copy of f so callers can retain it across callbacks.
func (f VideoFrame) Clone() VideoFrame {
	out := f
	for i := range out.Planes {
		if len(f.Planes[i]) > 0 {
			cp := make([]byte, len(f.Planes[i]))
			copy(cp, f.Planes[i])
			out.Planes[i] = cp
		}
	}
	return out
}

// NewI420Frame constructs an tightly-packed I420 VideoFrame from a single
// contiguous Y+U+V buffer.
func NewI420Frame(width, height int, data []byte, ts time.Duration) (VideoFrame, error) {
	cw, ch := (width+1)/2, (height+1)/2
	yLen := width * height
	uvLen := cw * ch
	if width <= 0 || height <= 0 || len(data) < yLen+2*uvLen {
		return VideoFrame{}, fmt.Errorf("%w: I420 buffer too short (%d < %d)", ErrInvalidFrame, len(data), yLen+2*uvLen)
	}
	return VideoFrame{
		Format:    PixelFormatI420,
		Width:     width,
		Height:    height,
		Matrix:    ColorMatrixBT709,
		Timestamp: ts,
		Planes: [3][]byte{
			data[:yLen],
			data[yLen : yLen+uvLen],
			data[yLen+uvLen : yLen+2*uvLen],
		},
		Strides: [3]int{width, cw, cw},
	}, nil
}

// NewNV12Frame constructs a tightly-packed NV12 VideoFrame from a contiguous
// Y+UV buffer.
func NewNV12Frame(width, height int, data []byte, ts time.Duration) (VideoFrame, error) {
	cw, ch := (width+1)/2, (height+1)/2
	yLen := width * height
	uvLen := 2 * cw * ch
	if width <= 0 || height <= 0 || len(data) < yLen+uvLen {
		return VideoFrame{}, fmt.Errorf("%w: NV12 buffer too short (%d < %d)", ErrInvalidFrame, len(data), yLen+uvLen)
	}
	return VideoFrame{
		Format:    PixelFormatNV12,
		Width:     width,
		Height:    height,
		Matrix:    ColorMatrixBT709,
		Timestamp: ts,
		Planes: [3][]byte{
			data[:yLen],
			data[yLen : yLen+uvLen],
		},
		Strides: [3]int{width, 2 * cw, 0},
	}, nil
}

// RGBAToI420 converts an *image.RGBA frame into a contiguous I420 buffer using
// BT.709 limited-range integer math. If dst has enough capacity it is reused.
func RGBAToI420(img *image.RGBA, dst []byte, ts time.Duration) (VideoFrame, []byte) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	cw, ch := (w+1)/2, (h+1)/2
	yLen := w * h
	uvLen := cw * ch
	total := yLen + 2*uvLen
	if cap(dst) < total {
		dst = make([]byte, total)
	} else {
		dst = dst[:total]
	}

	yPlane := dst[:yLen]
	uPlane := dst[yLen : yLen+uvLen]
	vPlane := dst[yLen+uvLen : total]

	pix := img.Pix
	stride := img.Stride

	for y := range h {
		row := pix[y*stride:]
		yRow := yPlane[y*w:]
		for x := range w {
			r := int(row[x*4])
			g := int(row[x*4+1])
			bl := int(row[x*4+2])
			// BT.709 video range: Y = ((47*R + 157*G + 16*B + 128) >> 8) + 16
			yVal := ((47*r + 157*g + 16*bl + 128) >> 8) + 16
			yRow[x] = clampByte(yVal)
		}
	}

	for cy := range ch {
		y0 := cy * 2
		y1 := min(y0+1, h-1)
		row0 := pix[y0*stride:]
		row1 := pix[y1*stride:]
		uRow := uPlane[cy*cw:]
		vRow := vPlane[cy*cw:]
		for cx := range cw {
			x0 := cx * 2
			x1 := min(x0+1, w-1)
			r := (int(row0[x0*4]) + int(row0[x1*4]) + int(row1[x0*4]) + int(row1[x1*4]) + 2) >> 2
			g := (int(row0[x0*4+1]) + int(row0[x1*4+1]) + int(row1[x0*4+1]) + int(row1[x1*4+1]) + 2) >> 2
			bl := (int(row0[x0*4+2]) + int(row0[x1*4+2]) + int(row1[x0*4+2]) + int(row1[x1*4+2]) + 2) >> 2
			// BT.709 video range chroma:
			// U = ((-26*R - 87*G + 112*B + 128) >> 8) + 128
			// V = ((112*R - 102*G - 10*B + 128) >> 8) + 128
			uRow[cx] = clampByte(((-26*r - 87*g + 112*bl + 128) >> 8) + 128)
			vRow[cx] = clampByte(((112*r - 102*g - 10*bl + 128) >> 8) + 128)
		}
	}

	return VideoFrame{
		Format:    PixelFormatI420,
		Width:     w,
		Height:    h,
		Matrix:    ColorMatrixBT709,
		Timestamp: ts,
		Planes:    [3][]byte{yPlane, uPlane, vPlane},
		Strides:   [3]int{w, cw, cw},
	}, dst
}

func clampByte(v int) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v)
}

// AudioFrame is a chunk of interleaved signed 16-bit PCM audio samples.
type AudioFrame struct {
	SampleRate int
	Channels   int
	Samples    []int16 // interleaved, len = Frames * Channels
	Timestamp  time.Duration
}

// Frames returns the number of multi-channel sample frames in f.
func (f AudioFrame) Frames() int {
	if f.Channels <= 0 {
		return 0
	}
	return len(f.Samples) / f.Channels
}

// TrackKind identifies whether a media track carries audio or video.
type TrackKind string

const (
	TrackKindAudio TrackKind = "audio"
	TrackKindVideo TrackKind = "video"
)

// TrackSource identifies the logical source of a media track.
type TrackSource string

const (
	TrackSourceUnknown          TrackSource = "unknown"
	TrackSourceMicrophone       TrackSource = "microphone"
	TrackSourceCamera           TrackSource = "camera"
	TrackSourceScreenShare      TrackSource = "screen_share"
	TrackSourceScreenShareAudio TrackSource = "screen_share_audio"
)

// AudioProcessingMode selects whether echo cancellation, noise suppression, and
// automatic gain control prefer the platform's voice processing pipeline (e.g.
// Apple Voice-Processing I/O on macOS/iOS) or WebRTC's software audio
// processing module (AEC3/NS/AGC).
type AudioProcessingMode string

const (
	// AudioProcessingAuto prefers platform voice processing when available and
	// falls back to WebRTC software processing otherwise.
	AudioProcessingAuto AudioProcessingMode = "auto"
	// AudioProcessingPlatform uses platform voice processing (Apple VPIO on
	// macOS/iOS). On macOS, VPIO can cancel both WebRTC playout and other apps
	// playing through built-in speakers.
	AudioProcessingPlatform AudioProcessingMode = "platform"
	// AudioProcessingSoftware bypasses platform voice processing and uses
	// WebRTC's software AEC3/NS/AGC pipeline. Useful on macOS when separate
	// input/output devices (e.g. USB mic + Mac speakers) break VPIO echo
	// cancellation.
	AudioProcessingSoftware AudioProcessingMode = "software"
)

// AudioConfig configures local microphone capture / publishing.
// Use [DefaultAudioConfig] for voice calls with echo cancellation, noise
// suppression, automatic gain control, and a high-pass filter enabled.
type AudioConfig struct {
	DeviceID             string
	SampleRate           int  // default 48000
	Channels             int  // default 1
	EchoCancellation     bool // acoustic echo cancellation
	NoiseSuppression     bool // background noise suppression
	AutoGainControl      bool // automatic gain control
	HighPassFilter       bool // software high-pass filter for low-frequency rumble
	TypingNoiseDetection bool // typing noise detection when supported
	// ProcessingMode selects auto (default when empty), platform, or software
	// processing on backends that support choosing between them.
	ProcessingMode AudioProcessingMode
}

// DefaultAudioConfig returns a voice-call [AudioConfig] (48 kHz mono) with
// echo cancellation, noise suppression, automatic gain control, and a
// high-pass filter enabled in [AudioProcessingAuto] mode.
func DefaultAudioConfig() AudioConfig {
	return AudioConfig{
		SampleRate:       48000,
		Channels:         1,
		EchoCancellation: true,
		NoiseSuppression: true,
		AutoGainControl:  true,
		HighPassFilter:   true,
		ProcessingMode:   AudioProcessingAuto,
	}
}

// VideoConfig configures local camera capture / publishing.
type VideoConfig struct {
	DeviceID  string
	Width     int  // default 1280
	Height    int  // default 720
	FrameRate int  // default 30
	Front     bool // prefer front-facing camera on mobile
}

// ScreenShareConfig configures local screen or window capture.
type ScreenShareConfig struct {
	// DisplayID selects a display (0 = main display). Ignored when WindowID != 0.
	DisplayID int64
	// WindowID selects a specific window when non-zero.
	WindowID uint64
	// FrameRate caps capture fps (default 30).
	FrameRate int
	// IncludeAudio captures system audio alongside the screen when supported.
	IncludeAudio bool
	// HideCursor hides the OS mouse cursor when supported.
	HideCursor bool
}

// ICEServer describes a STUN or TURN server for peer connectivity.
type ICEServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// PeerConfig configures a [PeerConnection].
type PeerConfig struct {
	ICEServers []ICEServer `json:"iceServers,omitempty"`
	// Backend overrides the default platform WebRTC engine (useful for tests).
	Backend Backend `json:"-"`
}

// SDPType identifies the role of a [SessionDescription].
type SDPType string

const (
	SDPTypeOffer    SDPType = "offer"
	SDPTypeAnswer   SDPType = "answer"
	SDPTypePranswer SDPType = "pranswer"
	SDPTypeRollback SDPType = "rollback"
)

// SessionDescription is a WebRTC SDP offer or answer.
type SessionDescription struct {
	Type SDPType `json:"type"`
	SDP  string  `json:"sdp"`
}

// ICECandidate is a trickle-ICE candidate exchanged over signaling.
type ICECandidate struct {
	Candidate     string `json:"candidate"`
	SDPMid        string `json:"sdpMid,omitempty"`
	SDPMLineIndex int    `json:"sdpMLineIndex"`
}

// ConnectionState is the aggregate ICE/DTLS state of a [PeerConnection].
type ConnectionState string

const (
	ConnectionStateNew          ConnectionState = "new"
	ConnectionStateConnecting   ConnectionState = "connecting"
	ConnectionStateConnected    ConnectionState = "connected"
	ConnectionStateDisconnected ConnectionState = "disconnected"
	ConnectionStateFailed       ConnectionState = "failed"
	ConnectionStateClosed       ConnectionState = "closed"
)

// DataChannelOptions configures a WebRTC data channel.
type DataChannelOptions struct {
	Ordered        bool
	MaxRetransmits int // -1 for reliable
	Protocol       string
}

// DataMessage is a message received on a data channel.
type DataMessage struct {
	Channel string
	Data    []byte
	Text    bool
}
