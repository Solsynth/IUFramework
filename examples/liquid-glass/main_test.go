package main

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

// TestPages shows each page of the gallery, its glass painted.
func TestPages(t *testing.T) {
	g := &gallery{page: ui.NewSignal(pageOverview), edge: ui.NewSignal(0)}
	tt := ui.NewTester(g.view, 1000, 700)
	for _, s := range sidebarSections {
		for _, p := range s.pages {
			if err := tt.Click(p.label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if g.page.Peek() != p.id {
				t.Errorf("clicking %q shows %q", p.label, g.page.Peek())
			}
			tt.Image()
		}
	}
	// The edges' three looks.
	if err := tt.Click("Scroll edges"); err != nil {
		t.Fatal(err)
	}
	for _, edge := range []string{"Hard", "Progressive blur", "Soft"} {
		if err := tt.Click(edge); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Image()
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once: %v", u)
	}
}
