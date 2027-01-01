package iui_test

import (
	"image"
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	"src.solsynth.dev/islandui/iuf/icons"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// darkPixels counts the pixels darker than mid gray, measuring a glyph's ink.
func darkPixels(img image.Image) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r < 0x8000 {
				n++
			}
		}
	}
	return n
}

func TestGlyphIconFilledVariantDrawsMoreInk(t *testing.T) {
	render := func(ic iui.Icon) int {
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Of(
				s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
				s.Align(s.Center), s.Justify(s.Center),
			)).Children(func() {
				ic.Element(64)
			})
		}, 96, 96)
		defer tt.Close()
		return darkPixels(tt.Image())
	}
	outlined := render(iui.GlyphIcon(icons.MaterialStar))
	filled := render(iui.FilledGlyphIcon(icons.MaterialStar))
	if outlined == 0 {
		t.Fatal("outlined glyph drew no ink")
	}
	if filled <= outlined {
		t.Errorf("filled glyph ink = %d, outlined = %d; want a fuller glyph", filled, outlined)
	}
}

func TestRailDrawsActiveIconOnlyWhileActive(t *testing.T) {
	render := func(item iui.RailItem) int {
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))).Children(func() {
				iui.NavRail([]iui.RailItem{item}, nil)
			})
		}, 100, 90)
		defer tt.Close()
		return darkPixels(tt.Image())
	}
	base := iui.RailItem{Key: "explore", Label: "Explore", Icon: iui.GlyphIcon(icons.MaterialExplore)}
	outlined := render(base)
	constrained := base
	constrained.Active = true
	activeOutlined := render(constrained)
	filled := constrained
	filled.ActiveIcon = iui.FilledGlyphIcon(icons.MaterialExplore)
	if got := render(filled); got <= activeOutlined {
		t.Errorf("active rail ink = %d, outlined = %d; want the filled ActiveIcon", got, activeOutlined)
	}
	inactive := base
	inactive.ActiveIcon = iui.FilledGlyphIcon(icons.MaterialExplore)
	if got := render(inactive); got != outlined {
		t.Errorf("inactive rail ink = %d, want the plain Icon (%d)", got, outlined)
	}
}
