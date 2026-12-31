package webrtc

import (
	"context"
	"errors"
	"sync"

	"src.solsynth.dev/islandui/iuf/plugins/screencapture"
)

// ScreenCapturer bridges IUF's [screencapture] plugin (ScreenCaptureKit on
// macOS, Windows.Graphics.Capture on Windows, xdg-desktop-portal + PipeWire on
// Linux) into I420 [VideoFrame]s ready for WebRTC publishing.
type ScreenCapturer struct {
	rec    *screencapture.Recording
	cancel context.CancelFunc
	done   chan struct{}
	once   sync.Once
}

// StartScreenCapture starts capturing the display or window described by cfg
// and delivers each frame as an I420 [VideoFrame] to onFrame until Close is
// called, ctx is canceled, or the OS ends the capture session.
func StartScreenCapture(ctx context.Context, cfg ScreenShareConfig, onFrame func(VideoFrame)) (*ScreenCapturer, error) {
	if onFrame == nil {
		return nil, errors.New("webrtc: onFrame callback is required")
	}
	var src screencapture.Source
	if cfg.WindowID != 0 {
		src = screencapture.WindowSource(cfg.WindowID)
	} else if cfg.DisplayID != 0 {
		src = screencapture.DisplaySource(cfg.DisplayID)
	}

	fps := cfg.FrameRate
	if fps <= 0 {
		fps = 30
	}

	runCtx, cancel := context.WithCancel(ctx)
	rec, err := screencapture.Record(runCtx, src, screencapture.Options{
		FrameRate:  fps,
		HideCursor: cfg.HideCursor,
	})
	if err != nil {
		cancel()
		return nil, err
	}

	sc := &ScreenCapturer{
		rec:    rec,
		cancel: cancel,
		done:   make(chan struct{}),
	}

	go func() {
		defer close(sc.done)
		var yuvBuf []byte
		for f := range rec.Frames() {
			if f.Image == nil {
				continue
			}
			var vf VideoFrame
			vf, yuvBuf = RGBAToI420(f.Image, yuvBuf, f.Time)
			onFrame(vf)
		}
	}()

	return sc, nil
}

// Done returns a channel that closes when screen capture ends.
func (s *ScreenCapturer) Done() <-chan struct{} { return s.done }

// Err returns the error that ended screen capture, if any.
func (s *ScreenCapturer) Err() error { return s.rec.Err() }

// Close stops screen capture and waits for the frame goroutine to exit.
func (s *ScreenCapturer) Close() error {
	var err error
	s.once.Do(func() {
		s.cancel()
		err = s.rec.Stop()
		<-s.done
	})
	return err
}
