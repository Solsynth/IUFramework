//go:build !js

package main

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestBlueprintApp(t *testing.T) {
	tt := ui.NewTester(content(), 1120, 760)
	t.Cleanup(tt.Close)
	for _, want := range []string{
		"Solar Network",
		"console",
		"TSX",
		"IslandUI",
		"A console written in JSX, drawn by IUF's native UI",
		"Pressed 0",
		"Pill action",
		"Native by IUF",
		"Design tokens",
	} {
		if !tt.HasText(want) {
			t.Errorf("missing %q; texts = %q", want, tt.Texts())
		}
	}

	if err := tt.Click("Pressed 0"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("Pressed 1") {
		t.Fatalf("after press = %q", tt.Texts())
	}
	if err := tt.Click("Pill action"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("Pressed 11") {
		t.Fatalf("after pill = %q", tt.Texts())
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("Pressed 0") {
		t.Fatalf("after reset = %q", tt.Texts())
	}

	if err := tt.Click("Star"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Starred with a blueprint IconButton") {
		t.Fatalf("after star texts = %q", tt.Texts())
	}

	if err := tt.Click("Blueprint"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Blueprint components from JSX") || !tt.HasText("Clicks: 0") || !tt.HasText("Starred") {
		t.Fatalf("blueprint page texts = %q", tt.Texts())
	}
	if !tt.HasText("Nothing else yet") {
		t.Fatalf("empty state missing; texts = %q", tt.Texts())
	}
	if err := tt.Click("Back to overview"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Native by IUF") {
		t.Fatalf("back to overview texts = %q", tt.Texts())
	}

	if err := tt.Click("About"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("About this example") || !tt.HasText("Count is 0") {
		t.Fatalf("about page texts = %q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding, at %v", u)
	}
}
