package iui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestSegmentedTabsSwitchesAndAnimates(t *testing.T) {
	selected := ui.NewSignal("posts")
	tt := ui.NewTester(func() {
		SegmentedTabs(selected, []Tab{
			{Key: "posts", Label: "Posts"},
			{Key: "realms", Label: "Realms"},
		}, TabBoxOptions{Label: "Search tabs"})
	}, 400, 120)
	defer tt.Close()

	if err := tt.Click("Realms"); err != nil {
		t.Fatalf("click Realms: %v", err)
	}
	tt.Frame()
	if got := selected.Peek(); got != "realms" {
		t.Fatalf("selected = %q, want realms", got)
	}
	if !tt.Animating() {
		t.Error("expected selection pill to animate between tabs")
	}
}
