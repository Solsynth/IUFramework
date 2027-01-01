package iui_test

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestDraggableOverlaySheetDragsSnapsAndToggles(t *testing.T) {
	var heights []float32
	tt := ui.NewTester(func() {
		iui.DraggableOverlaySheet(iui.OverlaySheetOptions{
			MinHeight:     40,
			InitialHeight: 200,
			MaxHeight:     400,
			SnapHeights:   []float32{40, 200, 400},
			HandleLabel:   "Sheet handle",
			Background:    s.RGB(30, 30, 34),
			Body: func() {
				ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(10, 10, 12))))
			},
			Child: func() {
				ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(80))).Children(func() {
					ui.Text("Sheet body").Style(s.TextColor(s.RGB(240, 240, 240)))
				})
			},
			OnHeightChanged: func(h float32) { heights = append(heights, h) },
		})
	}, 400, 600)
	defer tt.Close()

	if !tt.HasText("Sheet body") {
		t.Fatalf("expanded sheet content missing; texts=%q", tt.Texts())
	}
	handle, ok := tt.Find("Sheet handle")
	if !ok {
		t.Fatal("sheet handle not found")
	}
	// Drag the handle down by 140 DIPs: 200 -> 60, snapping to 40.
	tt.Drag(ui.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2}, ui.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2 + 140})
	for tt.Animating() {
		tt.Frame()
	}
	if len(heights) == 0 || heights[len(heights)-1] != 40 {
		t.Fatalf("heights after collapse drag = %v, want final 40", heights)
	}
	if tt.HasText("Sheet body") {
		t.Fatal("collapsed sheet kept showing content")
	}

	// Tapping the handle expands it to the first expanded resting height.
	handle, _ = tt.Find("Sheet handle")
	tt.ClickAt(ui.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2})
	for tt.Animating() {
		tt.Frame()
	}
	if !tt.HasText("Sheet body") || len(heights) == 0 || heights[len(heights)-1] != 200 {
		t.Fatalf("expand tap: heights=%v texts=%q", heights, tt.Texts())
	}

	// Dragging the handle up past the top snaps to the maximum.
	handle, _ = tt.Find("Sheet handle")
	tt.Drag(ui.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2}, ui.Point{X: handle.X + handle.W/2, Y: handle.Y - 300})
	for tt.Animating() {
		tt.Frame()
	}
	if len(heights) == 0 || heights[len(heights)-1] != 400 {
		t.Fatalf("heights after expand drag = %v, want final 400", heights)
	}
}
