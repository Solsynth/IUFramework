package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestOutlineSpinnerLapsBoxOutline(t *testing.T) {
	ink := s.RGB(255, 80, 0)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(s.RGB(0, 0, 0)), s.Padding(10),
		)).Children(func() {
			ui.Box().Style(s.Of(s.Width(120), s.Height(48))).Children(func() {
				iui.OutlineSpinner(iui.OutlineSpinnerOptions{Color: ink, Label: "Syncing"})
			})
		})
	}, 160, 80)
	defer tt.Close()
	if _, ok := tt.Find("Syncing"); !ok {
		t.Fatalf("spinner label missing: texts = %q", tt.Texts())
	}

	countInk := func() int {
		img := tt.Image()
		n := 0
		for y := range 80 {
			for x := range 160 {
				r, g, b, _ := img.At(x, y).RGBA()
				if r>>8 > 200 && g>>8 < 150 && b>>8 < 80 {
					n++
				}
			}
		}
		return n
	}
	first := countInk()
	if first == 0 {
		t.Fatal("no arc painted")
	}
	// The arc laps the pill's edge, not the middle of the box.
	img := tt.Image()
	r, g, b, _ := img.At(10+60, 10+24).RGBA()
	if r>>8 != 0 || g>>8 != 0 || b>>8 != 0 {
		t.Errorf("centre of box painted (%d,%d,%d); arc should stay on the outline", r>>8, g>>8, b>>8)
	}
	// Nothing spills into the outer padding.
	for y := range 10 {
		for x := range 160 {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 > 200 && g>>8 < 150 && b>>8 < 80 {
				t.Fatalf("arc painted outside the box at (%d,%d)", x, y)
			}
		}
	}
	tt.Advance(250 * time.Millisecond)
	if second := countInk(); second == first {
		t.Error("arc did not move as time advanced")
	}
	tt.Advance(900 * time.Millisecond) // a full lap passes
	if third := countInk(); third == 0 {
		t.Error("arc vanished after a full lap")
	}
}
