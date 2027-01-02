package ui

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/style"
)

// Moving the pointer between the controls of a scroll container whose
// content overflows changes nothing the container shows: its bars stay as
// they are while the pointer stays over it. No frame should be drawn for
// it, as none is without the overflow.
func TestScrollbarsPointerCrossingControlsDrawsNoFrame(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows int
		bars func(Element) Element
	}{
		{"no overflow", 4, func(e Element) Element { return e }},
		{"overflow", 20, func(e Element) Element { return e }},
		{"overflow, visible bars", 20, func(e Element) Element { return e.Scrollbars(ScrollbarVisible) }},
		{"overflow, hidden bars", 20, func(e Element) Element { return e.Scrollbars(ScrollbarHidden) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := NewTester(func() {
				tc.bars(ScrollView()).Style(style.Width(300), style.Height(380)).Children(func() {
					for i := 0; i < tc.rows; i++ {
						ButtonBase().Label("Run").OnClick(func() {}).
							Style(style.Width(style.Fill), style.Height(28), style.MarginTop(20))
					}
				})
			}, 400, 400)
			tt.MoveTo(Point{100, 10})
			tt.Advance(time.Second)
			before := tt.Stats()
			// Down the column: in and out of a button every few steps.
			for k := 0; k <= 40; k++ {
				tt.MoveTo(Point{100, 10 + float32(k)*9})
				tt.Advance(16 * time.Millisecond)
			}
			tt.Advance(time.Second)
			if n := tt.Stats().Frames - before.Frames; n != 0 {
				t.Errorf("%d frames drawn as the pointer crossed the buttons, want 0", n)
			}
		})
	}
}

// In auto mode the bars show only while the pointer is over their area
// (not the scrollable area) or the container scrolls, and fade in and out.
func TestScrollbarsStillFollowPointerInAndOut(t *testing.T) {
	var sv Element
	tt := NewTester(func() {
		Row().Children(func() {
			sv = ScrollView().Style(style.Width(300), style.Height(380)).Children(func() {
				for range 20 {
					ButtonBase().Label("Run").OnClick(func() {}).Style(style.Width(style.Fill), style.Height(28), style.MarginTop(20))
				}
			})
			Box().Style(style.Width(100), style.Height(380))
		})
	}, 400, 400)
	bar := func() int {
		img := tt.Image()
		n := 0
		for y := range 380 {
			for x := 288; x < 300; x++ {
				if img.Pix[img.PixOffset(x, y)] < 200 {
					n++
				}
			}
		}
		return n
	}
	tt.MoveTo(Point{350, 100}) // outside
	tt.Advance(time.Second)
	if n := bar(); n != 0 {
		t.Fatalf("bar shown with the pointer outside (%d pixels)", n)
	}
	// Over the content, not the bar area: hidden.
	tt.MoveTo(Point{100, 30})
	tt.Advance(time.Second)
	if n := bar(); n != 0 {
		t.Fatalf("bar shown with the pointer over content (%d pixels)", n)
	}
	// Over the bar's area: fades in.
	tt.MoveTo(Point{294, 200})
	tt.Frame()
	if a := tt.e.barFlashAlpha(sv.node()); a <= 0 || a >= 1 {
		t.Fatalf("bar opacity right after entering its area = %v, want fading in", a)
	}
	tt.Advance(barFlashFadeIn)
	if bar() == 0 {
		t.Fatal("no bar with the pointer over its area")
	}
	// Away again: fades out to hidden.
	tt.MoveTo(Point{350, 100})
	tt.Frame()
	if a := tt.e.barFlashAlpha(sv.node()); a <= 0 || a >= 1 {
		t.Fatalf("bar opacity right after leaving its area = %v, want fading out", a)
	}
	tt.Advance(barFlashFade)
	if n := bar(); n != 0 {
		t.Errorf("bar still shown after the pointer left (%d pixels)", n)
	}
	// Scrolling with the pointer outside the bar area shows it, then it
	// fades out again.
	tt.Scroll(Point{100, 30}, 0, 80)
	tt.Advance(barFlashFadeIn)
	if bar() == 0 {
		t.Fatal("no bar after scrolling")
	}
	tt.Advance(barFlashHold)
	tt.Advance(barFlashFade)
	if n := bar(); n != 0 {
		t.Errorf("bar still shown after the scroll flash (%d pixels)", n)
	}
}
