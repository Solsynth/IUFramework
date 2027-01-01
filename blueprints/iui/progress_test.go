package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestProgressRingDeterminateAndIndeterminate(t *testing.T) {
	value := ui.NewSignal[float32](0.5)
	indeterminate := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		bg := s.RGB(0, 220, 0)
		ui.Row().Style(s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.Background(bg))).Children(func() {
			iui.ProgressRing(iui.ProgressRingOptions{
				Size:   40,
				Stroke: 4,
				Value: func() float32 {
					if indeterminate.Get() {
						return -1
					}
					return value.Get()
				},
				Label: "Progress",
			})
		})
	}, 80, 80)
	// The determinate ring paints some of the primary arc and some track.
	img := tt.Image()
	primary, painted, bgPixels := 0, 0, 0
	for y := 0; y < 80; y++ {
		for x := 0; x < 80; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			switch {
			case r < 0x0800 && g > 0xd000 && b < 0x0800:
				bgPixels++
			case b > 0x8000 && r > 0x3000 && g < r:
				primary++
				painted++
			default:
				painted++
			}
		}
	}
	if primary == 0 || painted == 0 || bgPixels == 0 {
		t.Fatalf("determinate ring: primary=%d painted=%d background=%d", primary, painted, bgPixels)
	}
	// Indeterminate rings keep painting frames as time advances.
	indeterminate.Set(true)
	tt.Frame()
	before := tt.Image()
	tt.Advance(250 * time.Millisecond)
	after := tt.Image()
	same := true
	for y := 0; y < 80 && same; y++ {
		for x := 0; x < 80; x++ {
			r1, g1, b1, _ := before.At(x, y).RGBA()
			r2, g2, b2, _ := after.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				same = false
				break
			}
		}
	}
	if same {
		t.Error("indeterminate ring did not turn between frames")
	}
}
