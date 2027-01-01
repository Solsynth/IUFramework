package ui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/style"
)

// TestOverlayTopOverDialog: an OverlayTop's elements paint over a dialog
// opened after it, and take the pointer there.
func TestOverlayTopOverDialog(t *testing.T) {
	dlg, hasTasks := NewSignal(false), NewSignal(false)
	var pill Element
	clicked := 0
	tt := NewTester(func() {
		Column().Style(style.Width(100), style.Height(100)).Children(func() {
			Button("Open").OnClick(func() { dlg.Set(true) })
		})
		Show(hasTasks, func() {
			OverlayTop(func() {
				pill = Button("Tasks").OnClick(func() { clicked++ }).
					Style(style.Position(style.Absolute), style.Left(180), style.Top(180))
			})
		})
		Dialog(dlg, func(panel Element) { Text("In the dialog") })
	}, 400, 400)
	tt.Frame()
	_ = pill

	// Nothing shows before a task comes.
	if len(tt.e.layers) != 0 {
		t.Fatalf("%d layers with no tasks", len(tt.e.layers))
	}
	handle(func() { hasTasks.Set(true) })
	tt.Frame()
	if len(tt.e.layers) != 1 {
		t.Fatalf("%d layers with the pill, want 1", len(tt.e.layers))
	}

	// A dialog opened after it goes under the pill.
	handle(func() { dlg.Set(true) })
	tt.Frame()
	if len(tt.e.layers) != 2 {
		t.Fatalf("%d layers with the dialog, want 2", len(tt.e.layers))
	}
	top, under := tt.e.layers[len(tt.e.layers)-1], tt.e.layers[0]
	if top.flags&layerTop == 0 {
		t.Error("the pill's layer is not layerTop")
	}
	if !tt.HasText("Tasks") || !tt.HasText("In the dialog") {
		t.Fatalf("texts %q", tt.Texts())
	}
	// A click where the pill is reaches the pill, not the dialog.
	tt.Click("Tasks")
	if clicked != 1 {
		t.Errorf("clicked %d times", clicked)
	}
	_ = under
}
