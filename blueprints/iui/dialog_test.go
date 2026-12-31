package iui_test

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestDialogBlocksClickThroughAndDismissesOnBackdrop(t *testing.T) {
	var open *ui.Signal[bool]
	underClicks := 0
	insideClicks := 0

	tt := ui.NewTester(func() {
		open = ui.NewSignal(true)
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Start), s.Justify(s.Start),
		)).Children(func() {
			// Full-size underlying button that must not receive clicks while dialog is open.
			under := ui.ButtonBase().Label("Underneath").Style(s.Of(
				s.Width(s.Fill), s.Height(s.Fill),
			))
			under.OnClick(func() { underClicks++ })
		})

		iui.Dialog(open, iui.DialogOptions{
			Title:    "Customize",
			MaxWidth: 400,
			Height:   300,
		}, func() {
			btn := ui.ButtonBase().Label("Inside").Style(s.Of(s.Padding(12, 20)))
			btn.OnClick(func() { insideClicks++ })
			btn.Children(func() { ui.Text("Inside") })
		})
	}, 1000, 700)
	defer tt.Close()

	// Settle enter animation.
	for range 20 {
		tt.Frame()
	}

	if !tt.HasText("Customize") {
		t.Fatal("expected dialog title to be visible")
	}

	// Clicking inside the dialog hits the dialog button, not the underlying button, and keeps it open.
	if err := tt.Click("Inside"); err != nil {
		t.Fatalf("click inside: %v", err)
	}
	tt.Frame()
	if insideClicks != 1 {
		t.Fatalf("insideClicks = %d, want 1", insideClicks)
	}
	if underClicks != 0 {
		t.Fatalf("underClicks = %d after inside click, want 0", underClicks)
	}
	if !open.Peek() {
		t.Fatal("dialog closed after clicking inside")
	}

	// Clicking on the backdrop (top-left corner outside the centered 400x300 panel)
	// dismisses the dialog AND does not click through to the underlying button.
	tt.ClickAt(ui.Point{X: 20, Y: 20})
	for range 20 {
		tt.Frame()
	}
	if open.Peek() {
		t.Fatal("expected backdrop click to dismiss dialog")
	}
	if underClicks != 0 {
		t.Fatalf("underClicks = %d after backdrop click, want 0 (must not click through)", underClicks)
	}
}
