package main

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/ui"
)

func noUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding, at %v", u)
	}
}

func TestPagesRender(t *testing.T) {
	want := map[string]string{
		"overview":   "IslandUI blueprint",
		"motion":     "Motion",
		"actions":    "Actions",
		"fields":     "Fields",
		"navigation": "Navigation",
		"panels":     "Panels",
		"feedback":   "Feedback",
		"reading":    "Reading",
	}
	for _, p := range pages {
		t.Run(p.Key, func(t *testing.T) {
			g := newGallery(p.Key)
			tt := ui.NewTester(g.view, 1120, 760)
			if !tt.HasText(want[p.Key]) {
				t.Errorf("texts = %q", tt.Texts())
			}
			noUntracked(t, tt)
		})
	}
}

func TestHeaderIsFluid(t *testing.T) {
	g := newGallery("overview")
	tt := ui.NewTester(g.view, 1560, 1040)
	r, ok := tt.Find("Toggle sidebar")
	if !ok {
		t.Fatal("sidebar toggle not found")
	}
	if r.X > 30 {
		t.Errorf("header is inset from the window edge: toggle x=%.1f", r.X)
	}
	noUntracked(t, tt)
}

func TestNavigationAndSidebar(t *testing.T) {
	g := newGallery("overview")
	tt := ui.NewTester(g.view, 1120, 760)
	if err := tt.Click("Fields"); err != nil {
		t.Fatal(err)
	}
	if g.page.Peek() != "fields" {
		t.Fatalf("page = %q, want fields", g.page.Peek())
	}
	if !tt.HasText("Profile fields") {
		t.Fatalf("texts = %q", tt.Texts())
	}
	if err := tt.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	if !g.collapsed.Peek() {
		t.Error("sidebar did not collapse")
	}
	if err := tt.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	if g.collapsed.Peek() {
		t.Error("sidebar did not expand")
	}
	noUntracked(t, tt)
}

func TestMotionPage(t *testing.T) {
	g := newGallery("motion")
	tt := ui.NewTester(g.view, 1120, 760)
	if err := tt.Click("Play motion"); err != nil {
		t.Fatal(err)
	}
	if !g.travel.Peek() {
		t.Error("Play motion did not set travel")
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if g.travel.Peek() {
		t.Error("Reset did not clear travel")
	}
	if err := tt.Click("Reveal details"); err != nil {
		t.Fatal(err)
	}
	if !g.expanded.Peek() {
		t.Fatal("details did not expand")
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Revealed content") {
		t.Fatalf("revealed content missing: %q", tt.Texts())
	}
	if err := tt.Click("Reveal details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("Revealed content") {
		t.Errorf("revealed content did not leave: %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestFieldsAndSearch(t *testing.T) {
	g := newGallery("fields")
	tt := ui.NewTester(g.view, 1120, 760)
	if err := tt.Focus("Display name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ada")
	if got := g.name.Peek(); got != "Ada" {
		t.Errorf("name = %q, want Ada", got)
	}
	if err := tt.Focus("Filter components"); err != nil {
		t.Fatal(err)
	}
	tt.Type("tab")
	if got := g.query.Peek(); got != "tab" {
		t.Errorf("query = %q, want tab", got)
	}
	if !tt.HasText("TabBox") {
		t.Errorf("search results missing TabBox: %q", tt.Texts())
	}
	if tt.HasExactText("TextField") {
		t.Errorf("unfiltered TextField still shows: %q", tt.Texts())
	}
	if err := tt.Click("Clear search"); err != nil {
		t.Fatal(err)
	}
	if g.query.Peek() != "" {
		t.Errorf("query = %q after clear, want empty", g.query.Peek())
	}
	noUntracked(t, tt)
}

func TestNoticesAndConfirmation(t *testing.T) {
	g := newGallery("feedback")
	tt := ui.NewTester(g.view, 1120, 760)
	if err := tt.Click("Show success notice"); err != nil {
		t.Fatal(err)
	}
	if len(g.notices.Peek()) != 1 {
		t.Fatalf("notices = %v", g.notices.Peek())
	}
	if !tt.HasText("Settings saved") {
		t.Errorf("notice text missing: %q", tt.Texts())
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	if len(g.notices.Peek()) != 0 {
		t.Fatalf("notices after dismiss = %v", g.notices.Peek())
	}
	if err := tt.Click("Delete pool"); err != nil {
		t.Fatal(err)
	}
	if !g.confirmOpen.Peek() {
		t.Fatal("confirm dialog did not open")
	}
	if !tt.HasText("Delete storage pool?") {
		t.Fatalf("dialog text missing: %q", tt.Texts())
	}
	if err := tt.Click("Delete pool"); err != nil {
		t.Fatal(err)
	}
	if g.confirmOpen.Peek() {
		t.Error("confirm dialog did not close")
	}
	if got := g.confirmResult.Peek(); got != "Pool deleted" {
		t.Errorf("confirm result = %q, want Pool deleted", got)
	}
	if !tt.HasText("Result: Pool deleted") {
		t.Errorf("result text missing: %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAccountAndTheme(t *testing.T) {
	g := newGallery("overview")
	tt := ui.NewTester(g.view, 1120, 760)
	if err := tt.Click("Switch to dark theme"); err != nil {
		t.Fatal(err)
	}
	if !g.dark.Peek() {
		t.Error("dark signal not set")
	}
	if err := tt.Click("Ada Lovelace"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Sign out"); err != nil {
		t.Fatal(err)
	}
	if g.account.Peek() != nil {
		t.Error("account not cleared on sign out")
	}
	if err := tt.Click("Sign in"); err != nil {
		t.Fatal(err)
	}
	if g.account.Peek() == nil {
		t.Error("account not restored on sign in")
	}
	noUntracked(t, tt)
}
