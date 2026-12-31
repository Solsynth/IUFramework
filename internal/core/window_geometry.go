package core

import (
	"fmt"
	"math"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// SetBounds moves and resizes the window.
func (w *Window) SetBounds(r Rectangle) {
	w.do(func(n platform.Window) { n.SetBounds(platform.Rect(r)) })
}

// Bounds returns the position and size of the window.
func (w *Window) Bounds() Rectangle {
	return get(w, func(n platform.Window) Rectangle { return Rectangle(n.Bounds()) })
}

// SetContentBounds moves and resizes the window so the page area has the
// given bounds.
func (w *Window) SetContentBounds(r Rectangle) {
	w.do(func(n platform.Window) { n.SetContentBounds(platform.Rect(r)) })
}

// ContentBounds returns the bounds of the page area.
func (w *Window) ContentBounds() Rectangle {
	return get(w, func(n platform.Window) Rectangle { return Rectangle(n.ContentBounds()) })
}

// SetSize resizes the window.
func (w *Window) SetSize(width, height int) {
	w.do(func(n platform.Window) {
		if w.setFlyoutSize(width, height) {
			return
		}
		b := n.Bounds()
		b.Width, b.Height = width, height
		n.SetBounds(b)
	})
}

// Size returns the size of the window.
func (w *Window) Size() (width, height int) {
	b := w.Bounds()
	return b.Width, b.Height
}

// SetContentSize resizes the window so the page area has the given size,
// in the window's DIPs. A zoom does not change them: a page zoomed by z
// (Page.SetZoomFactor), or native UI (ui's Context.SetZoom), lays out in
// width/z × height/z of its own. Multiply a size the view needs by the
// zoom:
//
//	z := c.Zoom() // in native UI; Page.ZoomFactor for a page
//	win.SetContentSize(int(math.Ceil(float64(320*z))), int(math.Ceil(float64(400*z))))
func (w *Window) SetContentSize(width, height int) {
	w.do(func(n platform.Window) {
		if w.setFlyoutSize(width, height) {
			return
		}
		b := n.ContentBounds()
		b.Width, b.Height = width, height
		n.SetContentBounds(b)
	})
}

// ContentSize returns the size of the page area, in the window's DIPs:
// a view zoomed by z sees it divided by z, as ui's Context.Size returns it.
func (w *Window) ContentSize() (width, height int) {
	b := w.ContentBounds()
	return b.Width, b.Height
}

// SetPosition moves the window's top-left corner.
func (w *Window) SetPosition(x, y int) {
	w.do(func(n platform.Window) {
		b := n.Bounds()
		b.X, b.Y = x, y
		n.SetBounds(b)
	})
}

// Position returns the window's top-left corner.
func (w *Window) Position() (x, y int) {
	b := w.Bounds()
	return b.X, b.Y
}

// SetMinimumSize limits how small the window can be resized, or its page
// area with WindowOptions.UseContentSize; 0 means no limit. A window
// smaller than that grows to it, its top-left corner staying put, unless
// it is minimized, maximized or in full screen.
func (w *Window) SetMinimumSize(width, height int) {
	w.do(func(n platform.Window) { n.SetMinimumSize(platform.Size{Width: width, Height: height}) })
}

// SetMaximumSize limits how large the window can be resized, as
// SetMinimumSize does; 0 means no limit. A window larger than that shrinks
// to it.
func (w *Window) SetMaximumSize(width, height int) {
	w.do(func(n platform.Window) { n.SetMaximumSize(platform.Size{Width: width, Height: height}) })
}

// SetAspectRatio keeps the window's content at a width/height ratio while
// the user resizes it, as a video player keeps its picture's shape:
//
//	win.SetAspectRatio(16.0 / 9.0)
//	win.SetAspectRatio(0) // free resizing again
//
// The ratio must be positive and finite; 0 removes the constraint. It
// applies to interactive resizing only: SetBounds, maximizing and full
// screen are not constrained. On Linux the window manager honors it on
// X11; a Wayland compositor may not.
func (w *Window) SetAspectRatio(ratio float64) {
	// Validate in the caller's goroutine so mistakes point at the call.
	if ratio < 0 || math.IsNaN(ratio) || math.IsInf(ratio, 0) {
		panic(fmt.Sprintf("iuf: SetAspectRatio: ratio must be positive and finite, or 0, got %v", ratio))
	}
	w.do(func(n platform.Window) { n.SetAspectRatio(ratio) })
}

// SetResizable sets whether the user can resize the window.
func (w *Window) SetResizable(v bool) { w.do(func(n platform.Window) { n.SetResizable(v) }) }

// IsResizable reports whether the user can resize the window.
func (w *Window) IsResizable() bool { return get(w, platform.Window.IsResizable) }
