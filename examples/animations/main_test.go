package main

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestAnimationsShowcase(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, windowW, 1400)
	if !tt.HasText("IUF Animations") || !tt.HasText("Transitions & springs") || !tt.HasText("Motion language comparison") {
		t.Fatalf("missing headings: %q", tt.Texts())
	}
	tt.Image()

	// Enter and leave animate, and settle.
	if err := tt.Click("Toggle panel"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(600 * time.Millisecond)
	if !tt.HasText("Panel shown") {
		t.Fatalf("the panel did not appear: %q", tt.Texts())
	}
	if err := tt.Click("Toggle panel"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(600 * time.Millisecond)
	if tt.HasText("Panel shown") {
		t.Fatalf("the panel did not leave: %q", tt.Texts())
	}

	// Reordering rows keeps their order and settles.
	if err := tt.Click("Reverse"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(700 * time.Millisecond)
	texts := tt.Texts()
	first, last := -1, -1
	for i, x := range texts {
		if x == "Row 1" {
			first = i
		}
		if x == "Row 3" {
			last = i
		}
	}
	if first < 0 || last < 0 || first < last {
		t.Errorf("rows did not reverse: %q", texts)
	}

	// Shared element: opens and closes, gliding the surrounding layout height in sync.
	yBefore, ok := tt.Find("Motion language comparison")
	if !ok {
		t.Fatal("missing Motion language comparison heading")
	}
	if err := tt.Click("Open photo"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(80 * time.Millisecond)
	yMid, ok := tt.Find("Motion language comparison")
	if !ok {
		t.Fatal("missing Motion language comparison heading during expand")
	}
	if !tt.HasText("Photo") {
		t.Fatalf("the photo did not show: %q", tt.Texts())
	}
	tt.Advance(800 * time.Millisecond)
	yExpanded, ok := tt.Find("Motion language comparison")
	if !ok {
		t.Fatal("missing Motion language comparison heading after expand")
	}
	if yExpanded.Y <= yBefore.Y+90 {
		t.Errorf("expanded layout did not grow: before Y=%v, expanded Y=%v", yBefore.Y, yExpanded.Y)
	}
	if yMid.Y <= yBefore.Y || yMid.Y >= yExpanded.Y {
		t.Errorf("surrounding section jumped instead of animating: before=%v mid=%v expanded=%v", yBefore.Y, yMid.Y, yExpanded.Y)
	}
	if err := tt.Click("Open photo"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	yCollapsed, _ := tt.Find("Motion language comparison")
	if diff := yCollapsed.Y - yBefore.Y; diff < -0.5 || diff > 0.5 {
		t.Errorf("collapsed layout did not return to Y=%v, got %v", yBefore.Y, yCollapsed.Y)
	}

	// Motion language comparison settles every track at trackTravel.
	if err := tt.Click("Play comparison"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	for i, x := range a.prog {
		if x.Peek() != trackTravel || !x.Settled() {
			t.Errorf("track %d (%s) settled at %v (settled %v), want %v", i, comparisonSpecs[i].name, x.Peek(), x.Settled(), trackTravel)
		}
	}

	// The timeline plays out and rests.
	if err := tt.Click("Replay intro"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() {
		t.Error("the showcase keeps animating after everything settled")
	}
	if tt.Image() == nil {
		t.Error("no frame rendered")
	}
}
