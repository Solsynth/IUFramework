package main

import (
	"testing"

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
		"overview":    "Material 3 blueprint",
		"buttons":     "Buttons",
		"cards":       "Cards",
		"text-fields": "Text fields",
		"tokens":      "Tokens",
	}
	for _, p := range pages {
		t.Run(p.Key, func(t *testing.T) {
			g := newGallery(p.Key)
			tt := ui.NewTester(g.view, 1160, 800)
			if !tt.HasText(want[p.Key]) {
				t.Errorf("texts = %q", tt.Texts())
			}
			noUntracked(t, tt)
		})
	}
}

func TestNavigation(t *testing.T) {
	g := newGallery("overview")
	tt := ui.NewTester(g.view, 1160, 800)
	if err := tt.Click("Buttons"); err != nil {
		t.Fatal(err)
	}
	if g.page.Peek() != "buttons" {
		t.Fatalf("page = %q, want buttons", g.page.Peek())
	}
	if !tt.HasText("Variants without icons") {
		t.Fatalf("texts = %q", tt.Texts())
	}
	if err := tt.Click("Text fields"); err != nil {
		t.Fatal(err)
	}
	if g.page.Peek() != "text-fields" {
		t.Fatalf("page = %q, want text-fields", g.page.Peek())
	}
	noUntracked(t, tt)
}

func TestButtonsAndCards(t *testing.T) {
	g := newGallery("buttons")
	tt := ui.NewTester(g.view, 1160, 800)
	if err := tt.Click("Filled"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Add standard"); err != nil {
		t.Fatal(err)
	}
	if got := g.clicks.Peek(); got != 2 {
		t.Fatalf("clicks = %d, want 2", got)
	}
	if !tt.HasText("Clicks: 2") {
		t.Errorf("click count text missing: %q", tt.Texts())
	}
	r, ok := tt.Find("Disabled filled")
	if !ok {
		t.Fatal("disabled filled button not found")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if g.clicks.Peek() != 2 {
		t.Error("disabled filled button ran OnClick")
	}
	if err := tt.Click("Cards"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Interactive card"); err != nil {
		t.Fatal(err)
	}
	if got := g.clicks.Peek(); got != 3 {
		t.Fatalf("clicks after interactive card = %d, want 3", got)
	}
	r, ok = tt.Find("Disabled card")
	if !ok {
		t.Fatal("disabled card not found")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if g.clicks.Peek() != 3 {
		t.Error("disabled card ran OnClick")
	}
	noUntracked(t, tt)
}

func TestTextFields(t *testing.T) {
	g := newGallery("text-fields")
	tt := ui.NewTester(g.view, 1160, 800)
	if err := tt.Focus("Full name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ada")
	if got := g.name.Peek(); got != "Ada" {
		t.Errorf("name = %q, want Ada", got)
	}
	if err := tt.Focus("Email"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ada@example.com")
	if got := g.email.Peek(); got != "ada@example.com" {
		t.Errorf("email = %q", got)
	}
	if err := tt.Focus("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Type("short note")
	if got := g.notes.Peek(); got != "short note" {
		t.Errorf("notes = %q", got)
	}
	if err := tt.Focus("Search components"); err != nil {
		t.Fatal(err)
	}
	tt.Type("card")
	if got := g.search.Peek(); got != "card" {
		t.Errorf("search = %q", got)
	}
	if !tt.HasText(`Name: "Ada" · Email: "ada@example.com" · Notes: 10 chars · Search: "card"`) {
		t.Errorf("live summary missing: %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestThemePresetsAndDark(t *testing.T) {
	g := newGallery("tokens")
	tt := ui.NewTester(g.view, 1160, 800)
	if err := tt.Click("Teal"); err != nil {
		t.Fatal(err)
	}
	if g.theme.Peek() != themePresets[1].Theme {
		t.Error("theme did not switch to Teal")
	}
	if g.themeName.Peek() != "Teal" {
		t.Errorf("theme name = %q, want Teal", g.themeName.Peek())
	}
	if !tt.HasText("Seed #006A6A") {
		t.Errorf("seed text missing: %q", tt.Texts())
	}
	if err := tt.Click("Switch to dark preview"); err != nil {
		t.Fatal(err)
	}
	if !g.dark.Peek() {
		t.Error("dark preview not enabled")
	}
	if !tt.HasText("Switch to light preview") && !tt.HasText("Contrast:") {
		t.Errorf("dark preview did not render: %q", tt.Texts())
	}
	noUntracked(t, tt)
}
