package ui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/scene"
	"src.solsynth.dev/islandui/iuf/internal/surface"
	"src.solsynth.dev/islandui/iuf/style"
)

// fill is a style filling the parent.
var fill = style.Of(style.Width(style.Fill), style.Height(style.Fill))

// fakeView is a view of the platform, closed once its handle is 0.
type fakeView struct{ h uintptr }

func (v *fakeView) NativeView() uintptr { return v.h }

// fakeNative is the native side of a view of the platform a Tester hosts
// (the host's embed).
type fakeNative struct {
	platform.WebView
	tabbed bool
	back   bool
	closed bool
}

func (n *fakeNative) Focus()                            {}
func (n *fakeNative) TabInto(back bool)                 { n.tabbed, n.back = true, back }
func (n *fakeNative) SetBackgroundColor(platform.Color) {}
func (n *fakeNative) Close()                            { n.closed = true }

// hostFakeNative embeds views of the platform in a Tester's window from
// the next frame on, and redraws so the views already made are placed.
func hostFakeNative(tt *Tester, embed func(h uintptr, gone func()) platform.WebView) {
	tt.h.plat.embed = embed
	tt.e.webs().dirty = true
	tt.e.mark(tt.e.root, dirtyPaint)
}

// fakeSurface is a surface of the platform a window hosts (a plugin view,
// a camera preview, a map): what SurfaceView shows.
type fakeSurface struct{ native platform.WebView }

func (s *fakeSurface) SurfaceWebView(*surface.Conn) platform.WebView { return s.native }

// SurfaceView shows a surface of the platform where the element is,
// painting its rounded hole, placing the view and giving it the pointer.
func TestSurfaceViewPlaced(t *testing.T) {
	native := &fakeNative{}
	tt := NewTester(func() {
		SurfaceView(&fakeSurface{native: native}).Style(style.Width(120), style.Height(80), style.Radius(10))
	}, 200, 100)
	holes := 0
	for _, op := range tt.scene().Ops {
		if op.Kind == scene.OpHole {
			holes++
		}
	}
	if holes != 1 {
		t.Fatalf("holes = %d, want 1", holes)
	}
	if len(tt.h.plat.placed) != 1 || tt.h.plat.placed[0].WebView != native {
		t.Fatalf("placed = %+v, want the surface's native view", tt.h.plat.placed)
	}
	if tt.viewAt(Point{60, 40}) == nil {
		t.Error("the surface does not take the pointer")
	}
}

// A nil native view, a module's where it has no implementation, is a
// plain box: it paints its background, and punches no hole.
func TestNativeViewNil(t *testing.T) {
	tt := NewTester(func() {
		NativeView(nil).Style(style.Grow(1), style.Background(style.RGB(0, 128, 0))).Children(func() { Text("No map") })
	}, 200, 100)
	for _, op := range tt.scene().Ops {
		if op.Kind == scene.OpHole {
			t.Fatal("a nil native view punched a hole")
		}
	}
	if !tt.HasText("No map") {
		t.Error("the box does not show its children")
	}
}

// A scroll container painted over a web view takes the pointer from it,
// so the wheel scrolls the container rather than the page under it.
func TestSurfaceViewCoveredByScrollView(t *testing.T) {
	native := &fakeNative{}
	tt := NewTester(func() {
		ZStack().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			SurfaceView(&fakeSurface{native: native}).Style(style.Width(style.Fill), style.Height(style.Fill))
			ScrollView().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0), style.Height(60)).Children(func() {
				Box().Style(style.Width(style.Fill), style.Height(200))
			})
		})
	}, 200, 100)
	if tt.viewAt(Point{100, 20}) == nil {
		t.Error("the page takes no pointer where the content shows it")
	}
	if tt.viewAt(Point{100, 80}) != nil {
		t.Error("the page takes the pointer over a scroll container painting over it")
	}
}

// A view of the platform is hosted by the window the first time a frame
// shows it, and placed where the content shows it; once gone, closed or
// released, it leaves the window, which holds no Go value of it.
func TestNativeViewGone(t *testing.T) {
	v := &fakeView{h: 0x1234}
	var gone func()
	native := &fakeNative{}
	embeds := 0
	show := NewSignal(true)
	tt := NewTester(func() {
		Show(show, func() { NativeView(v).Style(style.Grow(1), style.Radius(8)) })
	}, 200, 100)
	tt.h.plat.embed = func(h uintptr, g func()) platform.WebView {
		if h != 0x1234 {
			t.Errorf("embedded view %#x", h)
		}
		embeds++
		gone = g
		return native
	}
	tt.e.webs().dirty = true
	tt.e.mark(tt.e.root, dirtyPaint)
	tt.Frame()
	if embeds != 1 || len(tt.h.plat.placed) != 1 || tt.h.plat.placed[0].WebView != native {
		t.Fatalf("embedded %d times, placed %+v", embeds, tt.h.plat.placed)
	}
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if embeds != 1 || len(tt.h.plat.placed) != 1 {
		t.Errorf("shown again: embedded %d times, placed %d", embeds, len(tt.h.plat.placed))
	}
	gone()
	tt.Frame()
	if !native.closed || len(tt.h.plat.placed) != 0 || len(tt.e.webs().views) != 0 {
		t.Errorf("a view gone: closed %v, placed %d, kept %d", native.closed, len(tt.h.plat.placed), len(tt.e.webs().views))
	}
}

type testSizedNative struct {
	fakeNative
	w, h int32
}

func (n *testSizedNative) ContentSize() (int32, int32) { return n.w, n.h }

// When a foreign native view's backing swap chain resizes asynchronously
// after layout, a repaint frame refreshes its placement even when its box
// did not move again.
func TestNativeViewContentSizeChange(t *testing.T) {
	v := &fakeView{h: 0x5678}
	native := &testSizedNative{w: 400, h: 300}
	var el Element
	tt := NewTester(func() {
		el = Box().Style(fill).Children(func() {
			NativeView(v).Style(fill)
		})
	}, 200, 300)
	tt.h.plat.embed = func(h uintptr, _ func()) platform.WebView {
		return native
	}
	tt.e.webs().dirty = true
	tt.e.mark(tt.e.root, dirtyPaint)
	tt.Frame()
	if len(tt.h.plat.placed) != 1 {
		t.Fatalf("initial placed = %d, want 1", len(tt.h.plat.placed))
	}
	tt.h.plat.placed = nil
	// Unchanged ContentSize on repaint does not re-place.
	el.Repaint()
	tt.Frame()
	if tt.h.plat.placed != nil {
		t.Fatalf("unchanged content size re-placed: %+v", tt.h.plat.placed)
	}
	// Resized ContentSize on repaint triggers re-placement.
	native.w, native.h = 200, 300
	el.Repaint()
	tt.Frame()
	if len(tt.h.plat.placed) != 1 || tt.h.plat.placed[0].WebView != native {
		t.Fatalf("after content resize placed = %+v, want 1 placement", tt.h.plat.placed)
	}
}
