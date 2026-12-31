package webrtc

import (
	"image"
	"sync"
	"sync/atomic"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/ui"
)

// VideoSink receives decoded [VideoFrame]s from any goroutine and renders them
// into an IUF [ui.Bitmap] using GPU-accelerated YUV upload ([ui.Bitmap.UpdateYUV])
// for I420/NV12 frames or [ui.Bitmap.Update] for RGBA frames.
//
// Pass sink.ImageSource() directly to ui.Image:
//
//	sink := webrtc.NewVideoSink(win)
//	ui.Image(sink.ImageSource()).Fit(ui.Cover).Style(s.Radius(12))
//
// When frames arrive faster than the UI thread can paint them, intermediate
// frames are dropped cleanly so latency never builds up.
type VideoSink struct {
	bitmap   *ui.Bitmap
	dispatch func(func())

	mu       sync.Mutex
	pending  *VideoFrame
	hasFrame bool
	closed   bool
	width    int
	height   int

	scheduled atomic.Bool
	frames    atomic.Uint64
	dropped   atomic.Uint64
}

// NewVideoSink creates a VideoSink bound to win. Frames pushed from background
// WebRTC threads are marshaled onto the UI thread via win.Update. If win is
// nil (for headless unit tests), updates run synchronously on the caller's
// goroutine.
func NewVideoSink(win *iuf.Window) *VideoSink {
	var dispatch func(func())
	if win != nil {
		dispatch = win.Update
	}
	return NewVideoSinkWithDispatch(dispatch)
}

// NewVideoSinkWithDispatch creates a VideoSink using a custom main-thread
// dispatcher. A nil dispatch runs updates inline.
func NewVideoSinkWithDispatch(dispatch func(func())) *VideoSink {
	// Start with a 1×1 transparent pixel so ui.Image always has a valid Bitmap.
	placeholder := image.NewRGBA(image.Rect(0, 0, 1, 1))
	return &VideoSink{
		bitmap:   ui.NewBitmap(placeholder),
		dispatch: dispatch,
	}
}

// Bitmap returns the underlying *ui.Bitmap updated by this sink.
func (s *VideoSink) Bitmap() *ui.Bitmap { return s.bitmap }

// ImageSource returns the ui.ImageSource to pass to ui.Image.
func (s *VideoSink) ImageSource() ui.ImageSource { return s.bitmap }

// Size returns the dimensions of the most recently presented frame.
func (s *VideoSink) Size() (width, height int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.width, s.height
}

// Stats returns the total frames presented and frames dropped due to UI
// backpressure.
func (s *VideoSink) Stats() (presented, dropped uint64) {
	return s.frames.Load(), s.dropped.Load()
}

// Push submits a decoded VideoFrame from any goroutine. The frame's plane
// buffers are cloned so the producer may immediately reuse its own memory.
func (s *VideoSink) Push(frame VideoFrame) error {
	if err := frame.Validate(); err != nil {
		return err
	}
	cloned := frame.Clone()

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	if s.pending != nil {
		s.dropped.Add(1)
	}
	s.pending = &cloned
	s.mu.Unlock()

	if s.dispatch == nil {
		s.flush()
		return nil
	}
	if s.scheduled.CompareAndSwap(false, true) {
		s.dispatch(s.flush)
	}
	return nil
}

// Close stops accepting new frames and releases any buffered pending frame.
func (s *VideoSink) Close() error {
	s.mu.Lock()
	s.closed = true
	s.pending = nil
	s.mu.Unlock()
	return nil
}

// flush applies the latest pending frame to the ui.Bitmap on the main thread.
func (s *VideoSink) flush() {
	for {
		s.mu.Lock()
		if s.closed || s.pending == nil {
			s.scheduled.Store(false)
			// Re-check in case Push arrived between nil check and Store(false).
			if !s.closed && s.pending != nil && s.scheduled.CompareAndSwap(false, true) {
				s.mu.Unlock()
				continue
			}
			s.mu.Unlock()
			return
		}
		frame := s.pending
		s.pending = nil
		s.width = frame.Width
		s.height = frame.Height
		s.hasFrame = true
		s.mu.Unlock()

		s.apply(frame)
		s.frames.Add(1)
	}
}

func (s *VideoSink) apply(f *VideoFrame) {
	switch f.Format {
	case PixelFormatI420:
		s.bitmap.UpdateYUV(&ui.YUVImage{
			Format:    ui.I420,
			Width:     f.Width,
			Height:    f.Height,
			Planes:    f.Planes,
			Strides:   f.Strides,
			Matrix:    toUIMatrix(f.Matrix),
			FullRange: f.FullRange,
		})
	case PixelFormatNV12:
		s.bitmap.UpdateYUV(&ui.YUVImage{
			Format:    ui.NV12,
			Width:     f.Width,
			Height:    f.Height,
			Planes:    f.Planes,
			Strides:   f.Strides,
			Matrix:    toUIMatrix(f.Matrix),
			FullRange: f.FullRange,
		})
	case PixelFormatRGBA:
		img := &image.RGBA{
			Pix:    f.Planes[0],
			Stride: f.Strides[0],
			Rect:   image.Rect(0, 0, f.Width, f.Height),
		}
		s.bitmap.Update(img)
	}
}

func toUIMatrix(m ColorMatrix) ui.YUVMatrix {
	switch m {
	case ColorMatrixBT601:
		return ui.BT601
	case ColorMatrixBT2020:
		return ui.BT2020
	default:
		return ui.BT709
	}
}
