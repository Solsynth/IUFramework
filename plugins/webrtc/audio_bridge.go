package webrtc

import (
	"errors"
	"io"
	"sync"
	"time"

	"src.solsynth.dev/islandui/iuf/audio"
	"src.solsynth.dev/islandui/iuf/plugins/audiocapture"
)

// AudioOutput plays live WebRTC PCM audio streams through IUF's cross-platform
// [audio] mixer. It buffers incoming PCM16 frames in a bounded ring buffer and
// outputs silence on brief underruns so playback stays glitch-free without
// blocking WebRTC receive threads.
type AudioOutput struct {
	sampleRate int
	channels   int
	ring       *pcmRing
	player     *audio.Player

	mu     sync.Mutex
	closed bool
}

// NewAudioOutput creates and starts a live audio output player at sampleRate
// (default 48000) and channels (1 or 2, default 1).
func NewAudioOutput(sampleRate, channels int) *AudioOutput {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	if channels != 1 && channels != 2 {
		channels = 1
	}
	// Hold up to 200 ms of live audio; older samples are dropped if the
	// producer outpaces the speaker so latency remains bounded.
	capSamples := sampleRate * channels / 5
	ring := newPCMRing(capSamples)
	dec := &liveDecoder{
		sampleRate: sampleRate,
		channels:   channels,
		ring:       ring,
	}
	p := audio.NewPlayer(dec)
	p.Play()
	return &AudioOutput{
		sampleRate: sampleRate,
		channels:   channels,
		ring:       ring,
		player:     p,
	}
}

// WritePCM16 pushes interleaved signed 16-bit PCM samples into the playback
// ring buffer. Safe to call from any goroutine; never blocks.
func (o *AudioOutput) WritePCM16(samples []int16) error {
	o.mu.Lock()
	closed := o.closed
	o.mu.Unlock()
	if closed {
		return ErrClosed
	}
	o.ring.writePCM16(samples)
	return nil
}

// WriteFrame pushes an [AudioFrame] into the playback ring buffer.
func (o *AudioOutput) WriteFrame(frame AudioFrame) error {
	return o.WritePCM16(frame.Samples)
}

// SetVolume sets the playback gain (1.0 = unity, 0.0 = muted).
func (o *AudioOutput) SetVolume(v float64) {
	o.player.SetVolume(v)
}

// Close stops audio playback and releases the underlying audio.Player.
func (o *AudioOutput) Close() error {
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return nil
	}
	o.closed = true
	o.mu.Unlock()
	o.ring.close()
	o.player.Close()
	return nil
}

type liveDecoder struct {
	sampleRate int
	channels   int
	ring       *pcmRing
}

func (d *liveDecoder) SampleRate() int         { return d.sampleRate }
func (d *liveDecoder) Channels() int           { return d.channels }
func (d *liveDecoder) SetPosition(int64) error { return nil }
func (d *liveDecoder) Len() int64              { return -1 }

func (d *liveDecoder) Read(buf []float32) (int, error) {
	n, closed := d.ring.readFloat32(buf)
	if closed && n == 0 {
		return 0, io.EOF
	}
	if n == 0 {
		// Fill one 10 ms frame of silence on underrun so the mixer keeps running.
		fill := min(len(buf), d.sampleRate*d.channels/100)
		fill -= fill % d.channels
		if fill == 0 {
			fill = min(len(buf), d.channels)
		}
		clear(buf[:fill])
		return fill, nil
	}
	// Ensure a whole number of multi-channel frames.
	n -= n % d.channels
	return n, nil
}

type pcmRing struct {
	mu     sync.Mutex
	buf    []float32
	r, w   int
	count  int
	closed bool
}

func newPCMRing(capacity int) *pcmRing {
	if capacity < 1024 {
		capacity = 1024
	}
	return &pcmRing{buf: make([]float32, capacity)}
}

func (r *pcmRing) writePCM16(samples []int16) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || len(samples) == 0 {
		return
	}
	capLen := len(r.buf)
	for _, s := range samples {
		r.buf[r.w] = float32(s) / 32768.0
		r.w++
		if r.w == capLen {
			r.w = 0
		}
		if r.count == capLen {
			// Overwrite oldest sample to keep live latency low.
			r.r++
			if r.r == capLen {
				r.r = 0
			}
		} else {
			r.count++
		}
	}
}

func (r *pcmRing) readFloat32(dst []float32) (int, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.count == 0 {
		return 0, r.closed
	}
	n := min(len(dst), r.count)
	capLen := len(r.buf)
	first := min(n, capLen-r.r)
	copy(dst[:first], r.buf[r.r:r.r+first])
	if second := n - first; second > 0 {
		copy(dst[first:n], r.buf[:second])
	}
	r.r = (r.r + n) % capLen
	r.count -= n
	return n, false
}

func (r *pcmRing) close() {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
}

// MicCapturer bridges IUF's [audiocapture] plugin to a WebRTC audio source
// callback, delivering 20 ms PCM16 [AudioFrame] chunks at the configured
// sample rate and channel count (default 48 kHz mono).
type MicCapturer struct {
	rec *audiocapture.Recorder
	mu  sync.Mutex
}

// StartMicCapture opens and starts microphone capture using plugins/audiocapture,
// invoking onFrame for every 20 ms PCM16 chunk.
func StartMicCapture(cfg AudioConfig, onFrame func(AudioFrame)) (*MicCapturer, error) {
	if onFrame == nil {
		return nil, errors.New("webrtc: onFrame callback is required")
	}
	rate := cfg.SampleRate
	if rate <= 0 {
		rate = 48000
	}
	ch := cfg.Channels
	if ch != 1 && ch != 2 {
		ch = 1
	}

	var pcm []int16
	rec, err := audiocapture.Open(audiocapture.Options{
		DeviceID:      cfg.DeviceID,
		Format:        audiocapture.Format{SampleRate: rate, Channels: ch},
		FrameDuration: 20 * time.Millisecond,
		HighPass:      true,
		OnSamples: func(samples []float32, info audiocapture.FrameInfo) {
			if cap(pcm) < len(samples) {
				pcm = make([]int16, len(samples))
			} else {
				pcm = pcm[:len(samples)]
			}
			for i, s := range samples {
				if s > 1 {
					s = 1
				} else if s < -1 {
					s = -1
				}
				pcm[i] = int16(s * 32767)
			}
			onFrame(AudioFrame{
				SampleRate: info.Format.SampleRate,
				Channels:   info.Format.Channels,
				Samples:    pcm,
				Timestamp:  info.Position,
			})
		},
	})
	if err != nil {
		return nil, err
	}
	if err := rec.Start(); err != nil {
		_ = rec.Close()
		return nil, err
	}
	return &MicCapturer{rec: rec}, nil
}

// SetMuted mutes or unmutes the microphone capture stream.
func (m *MicCapturer) SetMuted(muted bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rec != nil {
		m.rec.SetMuted(muted)
	}
}

// Close stops microphone capture and releases the audio input device.
func (m *MicCapturer) Close() error {
	m.mu.Lock()
	rec := m.rec
	m.rec = nil
	m.mu.Unlock()
	if rec == nil {
		return nil
	}
	return rec.Close()
}
