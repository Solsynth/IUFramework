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

func iconImage(ic iui.Icon) image.Image {
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
			s.Align(s.Center), s.Justify(s.Center),
		)).Children(func() {
			ic.Element(64)
		})
	}, 96, 96)
	defer tt.Close()
	return tt.Image()
}

func samePixels(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return false
			}
		}
	}
	return true
}

func TestDefaultIconShapeIsRounded(t *testing.T) {
	unfilled := iui.GlyphIcon(icons.MaterialSettings)
	if !samePixels(iconImage(unfilled), iconImage(unfilled.Shape(icons.Rounded))) {
		t.Error("unfilled icon does not draw in the Rounded shape by default")
	}
	if samePixels(iconImage(unfilled), iconImage(unfilled.Shape(icons.Outlined))) {
		t.Error("unfilled icon draws in the Outlined shape, want Rounded by default")
	}
	filled := iui.FilledGlyphIcon(icons.MaterialStar)
	if !samePixels(iconImage(filled), iconImage(filled.Shape(icons.Rounded))) {
		t.Error("filled icon does not draw in the Rounded shape by default")
	}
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

// An icon's glyph is decorative: a Selectable container copies its labels
// without the private-use icon codepoint.
func TestIconGlyphIsNotSelectableText(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Selectable().Children(func() {
			iui.GlyphIcon(icons.MaterialSettings).Element(16)
			ui.Text("Settings")
		})
	}, 240, 80)
	defer tt.Close()
	tt.Frame()
	r, ok := tt.Find("Settings")
	if !ok {
		t.Fatalf("no label text in %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
	tt.Frame()
	if !tt.Command("selectAll") || !tt.Command("copy") {
		t.Fatal("could not select and copy the label")
	}
	if got := tt.Clipboard(); got != "Settings" {
		t.Fatalf("clipboard %q, want %q", got, "Settings")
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
