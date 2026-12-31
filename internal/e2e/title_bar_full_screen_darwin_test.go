//go:build darwin && !ios

package e2e

import (
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/wait"
	"src.solsynth.dev/islandui/iuf/ui"
)

// TestTitleBarOnTheWayToFullScreen takes windows with a hidden title bar into
// full screen and back, and checks that their content knew of the traffic
// lights' room, or of its absence, by the time the window was there. It heard
// of it only then: AppKit animated a picture of the window laid out as before,
// what is beside the traffic lights under them on the way back, and the
// content jumped at the end.
func TestTitleBarOnTheWayToFullScreen(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style iuf.TitleBarStyle
		at    *iuf.Point
	}{
		{"hidden", iuf.TitleBarHidden, nil},
		{"hidden inset", iuf.TitleBarHiddenInset, nil},
		{"positioned", iuf.TitleBarHidden, &iuf.Point{X: 21, Y: 21}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var bar ui.Reader[ui.TitleBar]
			w := newWindow(t, iuf.WindowOptions{
				Title: "Title bar, " + tc.name, Width: 500, Height: 300,
				TitleBarStyle: tc.style, TrafficLightPosition: tc.at,
				Content: ui.View(func() { bar = ui.Current().TitleBar() }),
			})
			watchFullScreen(t, w)
			// The cleanup may leave full screen too.
			entered, left := make(chan ui.TitleBar, 1), make(chan ui.TitleBar, 2)
			w.OnEnterFullScreen(func() { entered <- bar.Peek() })
			w.OnLeaveFullScreen(func() { left <- bar.Peek() })
			waitOnScreen(w)
			var before ui.TitleBar
			iuf.RunOnMain(func() { before = bar.Peek() })
			if before.Left == 0 {
				t.Fatalf("the title bar is %+v, without the traffic lights' room", before)
			}

			w.SetFullScreen(true)
			if got := wait.For(t, "the window in full screen", entered); got != (ui.TitleBar{}) {
				t.Errorf("as the window entered full screen, the title bar was %+v, want none", got)
			}
			w.SetFullScreen(false)
			if got := wait.For(t, "the window out of full screen", left); got != before {
				t.Errorf("as the window left full screen, the title bar was %+v, want %+v", got, before)
			}
		})
	}
}
