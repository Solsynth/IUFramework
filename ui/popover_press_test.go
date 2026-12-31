package ui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/style"
)

// TestPopoverLastPressDecides: of presses that come between two frames,
// the last decides whether the popover is open: one elsewhere and then on
// its anchor leaves it open, one on the anchor and then elsewhere closes
// it.
func TestPopoverLastPressDecides(t *testing.T) {
	open, behind := NewSignal(false), 0
	tt := NewTester(func() {
		Row().Style(style.Padding(10), style.Gap(100), style.Align(style.Start)).Children(func() {
			more := ButtonBase().Label("more").Style(style.Width(60), style.Height(20)).OnClick(func() { open.Set(true) })
			ButtonBase().Label("behind").Style(style.Width(60), style.Height(20)).OnClick(func() { behind++ })
			PopoverBase(more, open, func(Element) {
				ButtonBase().Label("item").Style(style.Width(80), style.Height(20))
			})
		})
	}, 400, 300)
	press := func(r Rect) {
		x, y := float64(r.X+r.W/2), float64(r.Y+r.H/2)
		tt.send(platform.SurfaceEvent{Kind: platform.PointerMove, X: x, Y: y})
		tt.send(platform.SurfaceEvent{Kind: platform.PointerDown, X: x, Y: y, Clicks: 1})
		tt.send(platform.SurfaceEvent{Kind: platform.PointerUp, X: x, Y: y})
	}
	more, _ := tt.Find("more")
	elsewhere, _ := tt.Find("behind")
	press(elsewhere)
	press(more)
	tt.Frame()
	tt.Frame()
	if !open.Peek() || behind != 1 {
		t.Fatalf("a press elsewhere then on the anchor: open %v, behind clicked %d times", open.Peek(), behind)
	}
	// Then a press elsewhere closes it.
	press(more)
	press(elsewhere)
	tt.Frame()
	tt.Frame()
	if open.Peek() {
		t.Error("a press on the anchor then elsewhere left the popover open")
	}
}
