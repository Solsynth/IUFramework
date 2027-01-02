package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// HScroll can align items to the top of the row; cards of different heights
// must share their top edge instead of floating at the vertical center.
func TestHScrollAlignStart(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12))).Children(func() {
			iui.HScroll(iui.HScrollOptions{
				Align: s.Start,
				Content: func() {
					ui.Box().Label("tall").Style(s.Of(s.Width(80), s.Height(90), s.Background(iui.CardBg)))
					ui.Box().Label("short").Style(s.Of(s.Width(80), s.Height(30), s.Background(iui.CardBg)))
				},
			}).Label("Featured")
		})
	}, 240, 140)
	defer tt.Close()
	tt.Frame()

	tall, ok := tt.Find("tall")
	if !ok {
		t.Fatal("tall card not found")
	}
	short, ok := tt.Find("short")
	if !ok {
		t.Fatal("short card not found")
	}
	if d := short.Y - tall.Y; d < -1 || d > 1 {
		t.Errorf("short card Y = %.1f, tall card Y = %.1f, want both at the start edge", short.Y, tall.Y)
	}
}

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
