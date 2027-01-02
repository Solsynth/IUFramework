package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// FadeEdges extends its fades under the window's top and bottom safe-area
// insets with the scrollable, so they cover the full edge instead of
// stopping at the safe area.
func TestFadeEdgesExtendUnderSafeArea(t *testing.T) {
	red := s.RGB(220, 30, 30)
	page := s.RGB(245, 245, 245)
	rows := make([]int, 20)
	tt := ui.NewTester(func() {
		iui.Frame(iui.FrameOptions{
			Title: "Solar Network",
			Wide:  func() bool { return false },
			Content: func() {
				feed := ui.List(rows, func(i int) int { return i }, func(_ int, _ ui.ListRow) {
					ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(100), s.NoShrink(true), s.Background(red)))
				}).Label("feed").Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(0), s.Padding(0)))
				iui.FadeEdges(feed.Element, iui.FadeEdgesOptions{Extent: 36, Color: page})
			},
		})
	}, 300, 600)
	defer tt.Close()
	tt.SetInsets(47, 0, 34, 0)
	tt.Frame()
	tt.Scroll(ui.Point{X: 150, Y: 300}, 0, 200)
	tt.Advance(300 * time.Millisecond)
	img := tt.Image()
	for _, y := range []int{10, 590} {
		if r, g, b, _ := img.At(150, y).RGBA(); g>>8 < 150 || b>>8 < 150 {
			t.Errorf("pixel at y=%d inside the safe area = %d,%d,%d, want the fade over the content", y, r>>8, g>>8, b>>8)
		}
	}
}
