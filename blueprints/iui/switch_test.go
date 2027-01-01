package iui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestSwitchTogglesSignal(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTesterWith(func() {
		Switch(on, SwitchOptions{Label: "Camera"})
	}, 160, 80, ui.TesterOptions{})
	defer tt.Close()
	if err := tt.Click("Camera"); err != nil {
		t.Fatalf("click switch: %v", err)
	}
	if !on.Peek() {
		t.Fatal("switch did not turn on")
	}
	if err := tt.Click("Camera"); err != nil {
		t.Fatalf("click switch again: %v", err)
	}
	if on.Peek() {
		t.Fatal("switch did not turn off")
	}
}
