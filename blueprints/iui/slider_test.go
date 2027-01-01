package iui_test

import (
	"math"
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestSliderSetsValue(t *testing.T) {
	value := ui.NewSignal(25.0)
	tt := ui.NewTester(func() {
		iui.Slider(value, 0, 100, iui.SliderOptions{Label: "Volume"}).Style(s.Width(200))
	}, 240, 64)
	defer tt.Close()
	rect, ok := tt.Find("Volume")
	if !ok {
		t.Fatal("slider is not found by its label")
	}
	if rect.H != 32 {
		t.Fatalf("slider height = %v, want 32", rect.H)
	}
	// The handle travels the content box, 14 DIPs in from either edge.
	x := rect.X + 14 + 0.75*(rect.W-28)
	tt.ClickAt(ui.Point{X: x, Y: rect.Y + rect.H/2})
	if got := value.Peek(); math.Abs(got-75) > 2 {
		t.Fatalf("click at 75%% set %v, want about 75", got)
	}
	if err := tt.Focus("Volume"); err != nil {
		t.Fatalf("focus slider: %v", err)
	}
	tt.Key(0, ui.KeyEnd)
	if value.Peek() != 100 {
		t.Fatalf("End set %v, want 100", value.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if value.Peek() != 0 {
		t.Fatalf("Home set %v, want 0", value.Peek())
	}
}

func TestSliderVertical(t *testing.T) {
	value := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		iui.Slider(value, 0, 10, iui.SliderOptions{Label: "Gain", Orientation: ui.Vertical}).Style(s.Height(200))
	}, 64, 240)
	defer tt.Close()
	rect, ok := tt.Find("Gain")
	if !ok {
		t.Fatal("vertical slider is not found by its label")
	}
	// A press a quarter of the way down the content box is about 75% up.
	y := rect.Y + 14 + 0.25*(rect.H-28)
	tt.ClickAt(ui.Point{X: rect.X + rect.W/2, Y: y})
	if got := value.Peek(); math.Abs(got-7.5) > 0.3 {
		t.Fatalf("vertical click set %v, want about 7.5", got)
	}
}
