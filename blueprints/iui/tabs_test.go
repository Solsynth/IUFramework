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

func TestSegmentedTabsKeepReadableSegmentsWhenNarrow(t *testing.T) {
	selected := ui.NewSignal("general")
	tt := ui.NewTester(func() {
		SegmentedTabs(selected, []Tab{
			{Key: "general", Label: "General"},
			{Key: "catalog", Label: "Catalog"},
			{Key: "knowledge", Label: "Knowledge"},
			{Key: "billing", Label: "Billing"},
			{Key: "credentials", Label: "Credentials"},
			{Key: "providers", Label: "Providers"},
		}, TabBoxOptions{Label: "Settings"})
	}, 280, 100)
	defer tt.Close()
	for _, label := range []string{"General", "Knowledge", "Credentials"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s segment missing", label)
		}
		if r.W < 88 {
			t.Errorf("%s segment squeezed to %.1f, want the 88 DIP readable minimum", label, r.W)
		}
	}
}
