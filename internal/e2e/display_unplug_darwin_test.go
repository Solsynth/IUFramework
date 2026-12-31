//go:build darwin && !ios

package e2e

import (
	"strconv"
	"sync/atomic"
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/darwin"
	"src.solsynth.dev/islandui/iuf/internal/wait"
	"src.solsynth.dev/islandui/iuf/screen"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// plugDisplay plugs in a virtual display (darwin.TestAddVirtualDisplay),
// unplugged as the test ends unless the test does it (the returned
// function), and returns it as package iuf has it.
func plugDisplay(t *testing.T) (screen.Display, func()) {
	t.Helper()
	var (
		id     uint32
		unplug func()
		err    error
	)
	iuf.RunOnMain(func() { id, unplug, err = darwin.TestAddVirtualDisplay(1280, 800) })
	if err != nil {
		t.Skipf("no virtual display: %v", err)
	}
	var once atomic.Bool
	done := func() {
		if once.CompareAndSwap(false, true) {
			iuf.RunOnMain(unplug)
		}
	}
	t.Cleanup(done)
	var display screen.Display
	eventually(t, "the virtual display plugged in", func() bool {
		for _, d := range screen.Screen.Displays() {
			if d.ID == int64(id) {
				display = d
				return true
			}
		}
		return false
	})
	return display, done
}

// framesGoOn fails the test unless a window that draws a frame at each
// refresh draws 30 more.
func framesGoOn(t *testing.T, w *iuf.Window, frames *atomic.Int64, what string) {
	t.Helper()
	n := frames.Load()
	if !wait.Poll(func() bool { return frames.Load() > n+30 }) {
		var running, ok bool
		iuf.RunOnMain(func() { running, ok = darwin.TestSurfaceLinkRunning(w.NativeHandle()) })
		t.Fatalf("frames stopped %s: %d drawn since (display link running %v, has one %v)", what, frames.Load()-n, running, ok)
	}
}

// TestFramesGoOnAfterDisplayUnplugged moves a window of native UI that
// draws a frame at each refresh, its display link running, to a display
// that is then unplugged, as an external display's cable is, and plugged
// in again, the window moved back onto it: the window still draws (#3393).
func TestFramesGoOnAfterDisplayUnplugged(t *testing.T) {
	var frames atomic.Int64
	w := newWindow(t, iuf.WindowOptions{Title: "Display unplugged", Width: 320, Height: 240, Content: ui.View(func() {
		ui.Box().Style(whiteFill).Draw(func(p *ui.Painter, _ ui.Rect) {
			frames.Add(1)
			p.AnimationFrame()
		})
	})})
	waitOnScreen(w)

	framesGoOn := func(what string) {
		t.Helper()
		framesGoOn(t, w, &frames, what)
	}
	moveTo := func(d screen.Display) {
		t.Helper()
		w.SetPosition(d.Bounds.X+100, d.Bounds.Y+100)
		eventually(t, "the window on "+d.Label, func() bool { return screen.Screen.DisplayMatching(w.Bounds()).ID == d.ID })
	}

	for i := range 2 {
		display, unplug := plugDisplay(t)
		moveTo(display)
		framesGoOn("on the virtual display")
		unplug()
		eventually(t, "the window off the unplugged display", func() bool {
			return screen.Screen.DisplayMatching(w.Bounds()).ID != display.ID
		})
		framesGoOn("after the display was unplugged, time " + string(rune('1'+i)))
	}
}

// TestDisplayLinkRemadeWhenShown hides a window of native UI that draws a
// frame at each refresh and shows it again: its surface makes its display
// link anew as it shows, as GPUI does, since AppKit can leave a view's
// link bound to a display it discarded (a display woken from sleep or
// reconnected), silent for good, and frames go on (#3393).
func TestDisplayLinkRemadeWhenShown(t *testing.T) {
	var frames atomic.Int64
	w := newWindow(t, iuf.WindowOptions{Title: "Display link shown", Width: 320, Height: 240, Content: ui.View(func() {
		ui.Box().Style(whiteFill).Draw(func(p *ui.Painter, _ ui.Rect) {
			frames.Add(1)
			p.AnimationFrame()
		})
	})})
	waitOnScreen(w)
	framesGoOn(t, w, &frames, "once shown")
	links := func() (n int, ok bool) {
		iuf.RunOnMain(func() { n, ok = darwin.TestSurfaceLinks(w.NativeHandle()) })
		return n, ok
	}
	before, ok := links()
	if !ok {
		t.Skip("no display link (macOS 14 and later)")
	}
	w.Hide()
	eventually(t, "the window hidden", func() bool { return !w.IsVisible() })
	w.Show()
	waitOnScreen(w)
	eventually(t, "a display link made anew", func() bool { n, ok := links(); return ok && n > before })
	framesGoOn(t, w, &frames, "shown again")
}

// TestFramesGoOnInWindowReopened closes an app's only window, the app
// staying open, and makes it anew with the same StateKey, as a click on
// the Dock's icon does (OnActivate): the new window draws its frames and
// takes clicks (#3393).
func TestFramesGoOnInWindowReopened(t *testing.T) {
	run := strconv.Itoa(int(windowStateRuns.Add(1)))
	iuf.App.SetPath(iuf.PathUserData, t.TempDir())
	defer iuf.App.SetPath(iuf.PathUserData, "")
	open := func(clicked *atomic.Bool, frames *atomic.Int64) *iuf.Window {
		return iuf.NewWindow(iuf.WindowOptions{StateKey: "e2e-reopen-" + run, Width: 320, Height: 240, Content: ui.View(func() {
			ui.Box().Style(whiteFill).Draw(func(p *ui.Painter, _ ui.Rect) {
				frames.Add(1)
				p.AnimationFrame()
			}).Children(func() {
				ui.Button("Click").Style(s.Width(120), s.Height(30)).OnClick(func() { clicked.Store(true) })
			})
		})})
	}
	var clicked atomic.Bool
	var frames atomic.Int64
	w := open(&clicked, &frames)
	waitOnScreen(w)
	framesGoOn(t, w, &frames, "in the first window")
	closed := make(chan struct{})
	w.OnClosed(func() { close(closed) })
	w.Close()
	<-closed

	clicked.Store(false)
	frames.Store(0)
	w = open(&clicked, &frames)
	t.Cleanup(w.Destroy)
	waitOnScreen(w)
	framesGoOn(t, w, &frames, "in the window made anew")
	if !click(w, 60, 15) {
		t.Fatal("the click was not sent")
	}
	eventually(t, "the click in the window made anew", clicked.Load)
	framesGoOn(t, w, &frames, "after the click")
}
