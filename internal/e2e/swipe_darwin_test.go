//go:build darwin && !ios

package e2e

import (
	"sync/atomic"
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/darwin"
	"src.solsynth.dev/islandui/iuf/ui"
)

// TestRouterIgnoresSwipe checks that a swipe between pages, as a touchpad
// or a mouse maker's software (Logi Options+) sends it, leaves a Router
// where it is: they come as KeyBack and KeyForward marked Swipe, which a
// Router leaves to the app. A mouse's side button still goes back, which
// TestRouterSideButtons checks.
func TestRouterIgnoresSwipe(t *testing.T) {
	var frames atomic.Int32
	r := onMain(func() *ui.Router { return ui.NewRouter("/a") })
	iuf.RunOnMain(func() { r.Push("/b") })
	view := func() {
		r.View(func(rt *ui.Route) {
			ui.Text(rt.Path())
		}).Draw(countFrames(&frames))
	}
	path := func() string { return onMain(r.Path) }
	w := newWindow(t, iuf.WindowOptions{Title: "Swipe", Width: 300, Height: 200, Content: ui.View(view)})
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	swipe := func(back bool) {
		t.Helper()
		var ok bool
		iuf.RunOnMain(func() { ok = darwin.TestSwipe(w.NativeHandle(), back) })
		if !ok {
			t.Fatal("couldn't make a swipe event of the right direction")
		}
	}
	swipe(true)
	if got := path(); got != "/b" {
		t.Fatalf("a swipe back left the router at %q, want /b", got)
	}
	swipe(false)
	if got := path(); got != "/b" {
		t.Fatalf("a swipe forward left the router at %q, want /b", got)
	}
}
