package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestTypingDotsPaintThreeDotsAndAnimate(t *testing.T) {
	ink := s.RGB(255, 80, 0)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(
			s.Width(120), s.Height(40),
			s.Background(s.RGB(0, 0, 0)),
		)).Children(func() {
			ui.Row().Style(s.Of(
				s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill),
				s.Align(s.Center), s.Justify(s.Center),
			)).Children(func() {
				iui.TypingDots(iui.TypingDotsOptions{Color: ink, Label: "Typing"})
			})
		})
	}, 120, 40)
	defer tt.Close()
	if _, ok := tt.Find("Typing"); !ok {
		t.Fatalf("typing dots label missing: texts = %q", tt.Texts())
	}

	inkMask := func() []bool {
		img := tt.Image()
		cols := make([]bool, 120)
		for y := range 40 {
			for x := range 120 {
				r, g, b, _ := img.At(x, y).RGBA()
				if r>>8 > 60 && g>>8 < 80 && b>>8 < 80 {
					cols[x] = true
				}
			}
		}
		return cols
	}
	clusters := func(cols []bool) int {
		n := 0
		inside := false
		for _, on := range cols {
			if on && !inside {
				n++
			}
			inside = on
		}
		return n
	}
	countInk := func() int {
		img := tt.Image()
		n := 0
		for y := range 40 {
			for x := range 120 {
				r, g, b, _ := img.At(x, y).RGBA()
				if r>>8 > 60 && g>>8 < 80 && b>>8 < 80 {
					n++
				}
			}
		}
		return n
	}

	firstCols := inkMask()
	if got := clusters(firstCols); got != 3 {
		t.Fatalf("ink columns form %d dots, want 3", got)
	}
	firstCount := countInk()
	tt.Advance(200 * time.Millisecond)
	if got := countInk(); got == firstCount {
		t.Fatal("dots did not animate as time advanced")
	}
	if got := clusters(inkMask()); got != 3 {
		t.Fatalf("after advancing, ink columns form %d dots, want 3", got)
	}
}
