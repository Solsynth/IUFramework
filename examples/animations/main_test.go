package main

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestAnimationsShowcase(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, windowW, 1400)
	if !tt.HasText("IUF Animations") || !tt.HasText("Transitions & springs") {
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

	// Shared element: opens and closes.
	if err := tt.Click("Open photo"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("Photo") {
		t.Fatalf("the photo did not show: %q", tt.Texts())
	}
	if err := tt.Click("Open photo"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)

	// Easing presets settle at their target.
	if err := tt.Click("Play easings"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(600 * time.Millisecond)
	for i, x := range a.prog {
		if x.Peek() != 200 || !x.Settled() {
			t.Errorf("easing %d settled at %v (settled %v), want 200", i, x.Peek(), x.Settled())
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
