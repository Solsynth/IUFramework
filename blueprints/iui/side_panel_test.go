package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestSidePanelWideDocksAndAnimates(t *testing.T) {
	open := ui.NewSignal(false)
	closed := 0
	tt := ui.NewTester(func() {
		iui.SidePanel(open, iui.SidePanelOptions{
			Label:   "Room Info",
			Width:   300,
			OnClose: func() { closed++ },
		}, func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
				ui.Text("Main Canvas")
			})
		}, func() {
			ui.Text("Inspector Content")
		})
	}, 1200, 800)
	defer tt.Close()

	if !tt.HasText("Main Canvas") {
		t.Fatal("main canvas should render")
	}
	if tt.HasText("Inspector Content") {
		t.Fatal("docked side panel should start closed")
	}

	open.Set(true)
	tt.Frame()
	if !tt.HasText("Inspector Content") {
		t.Fatal("docked side panel content should appear when opened")
	}
	if !tt.Animating() {
		t.Fatal("opening docked side panel should animate")
	}
	for range 30 {
		tt.Advance(20 * time.Millisecond)
	}

	// Docked panel sits on the right side of the 1200px viewport.
	var panelX, panelW float32
	for _, ai := range tt.AccessAll() {
		if ai.Name == "Room Info" {
			panelX = ai.Bounds.X
			panelW = ai.Bounds.W
			break
		}
	}
	if panelW < 290 || panelX < 850 {
		t.Fatalf("docked panel bounds = (x=%v, w=%v), want right-docked ~300px panel", panelX, panelW)
	}

	open.Set(false)
	tt.Frame()
	if closed != 1 {
		t.Fatalf("OnClose count = %d, want 1", closed)
	}
	if !tt.Animating() {
		t.Fatal("closing docked side panel should animate")
	}
	for range 30 {
		tt.Advance(20 * time.Millisecond)
	}
	if tt.HasText("Inspector Content") {
		t.Fatal("docked side panel content should leave after closing")
	}
}

func TestSidePanelNarrowOpensAsDrawer(t *testing.T) {
	open := ui.NewSignal(false)
	closed := 0
	tt := ui.NewTester(func() {
		iui.SidePanel(open, iui.SidePanelOptions{
			Label:   "Room Info",
			Width:   300,
			OnClose: func() { closed++ },
		}, func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
				ui.Text("Main Canvas")
			})
		}, func() {
			ui.Text("Drawer Body")
		})
	}, 420, 800)
	defer tt.Close()

	open.Set(true)
	tt.Frame()
	if !tt.HasText("Drawer Body") {
		t.Fatal("narrow side panel should render inside modal Drawer")
	}
	if !tt.Animating() {
		t.Fatal("opening narrow side panel drawer should animate")
	}
	for range 30 {
		tt.Advance(20 * time.Millisecond)
	}

	// Escape dismisses the modal Drawer on narrow viewports.
	tt.Key(0, ui.KeyEscape)
	for range 30 {
		tt.Advance(20 * time.Millisecond)
	}
	if open.Peek() {
		t.Fatal("Escape should dismiss the narrow SidePanel drawer")
	}
	if closed != 1 {
		t.Fatalf("OnClose count = %d, want 1", closed)
	}
}
