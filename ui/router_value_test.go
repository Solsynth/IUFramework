package ui

import (
	"encoding/json"
	"fmt"
	"testing"
)

// A value given to a navigation stays with its entry of the history: the
// page reads it with Route.Value, and Back and Forward show the value of
// the entry they return to.
func TestRouterValueFollowsHistory(t *testing.T) {
	type note struct{ title string }
	r := NewRouter("/")
	r.Transition = PageNone
	made := 0
	tt := NewTester(func() {
		r.View(func(rt *Route) {
			made++
			switch {
			case rt.Match("/"):
				rt.Title("Home")
				Text("Home")
				Text(fmt.Sprintf("%v", rt.Value()))
				Link("First", "/notes/1")
				Link("Third", "/notes/3")
			case rt.Match("/notes/{id}"):
				rt.Title("Note " + rt.Param("id"))
				Text("Note " + rt.Param("id"))
				Text(func() string {
					if n, ok := rt.Value().(*note); ok {
						return "value " + n.title
					}
					return "no value"
				})
			}
		})
	}, 300, 200)
	defer tt.Close()
	if !tt.HasText("Home") || !tt.HasText("<nil>") {
		t.Fatalf("home shows %q", tt.Texts())
	}
	r.Push("/notes/1", &note{"First"})
	tt.Frame()
	if !tt.HasText("value First") {
		t.Fatalf("pushed value shows %q", tt.Texts())
	}
	r.Push("/notes/2", &note{"Second"})
	tt.Frame()
	if !tt.HasText("value Second") {
		t.Fatalf("second value shows %q", tt.Texts())
	}
	// Back returns to the entry with the value it was pushed with.
	before := made
	tt.Key(backKey())
	if !tt.HasText("value First") || r.Path() != "/notes/1" {
		t.Fatalf("back: %q at %s", tt.Texts(), r.Path())
	}
	tt.Key(forwardKey())
	if !tt.HasText("value Second") {
		t.Fatalf("forward: %q", tt.Texts())
	}
	tt.Key(backKey())
	if made != before {
		t.Errorf("going through the history made %d pages, want those kept", made-before)
	}
	// A link carries no value.
	tt.Key(backKey())
	if !tt.HasText("Home") {
		t.Fatalf("home again: %q", tt.Texts())
	}
	tt.Click("Third")
	if !tt.HasText("Note 3") || !tt.HasText("no value") || r.Path() != "/notes/3" {
		t.Fatalf("a link: %q at %s", tt.Texts(), r.Path())
	}
}

// A page kept for the same path with another query follows the value of
// the entry showing it, and a query change without a value keeps it.
func TestRouterValueQueryChange(t *testing.T) {
	r := NewRouter("/")
	r.Transition = PageNone
	made := 0
	tt := NewTester(func() {
		r.View(func(rt *Route) {
			made++
			if rt.Match("/notes/{id}") {
				Text("Note " + rt.Param("id"))
				Text(func() string {
					if v, ok := rt.Value().(string); ok {
						return "value " + v
					}
					return "no value"
				})
				Text(func() string { return "tab " + rt.Query("tab") })
			} else {
				Text("Home")
			}
		})
	}, 300, 200)
	defer tt.Close()
	r.Push("/notes/1", "first")
	tt.Frame()
	if !tt.HasText("value first") || !tt.HasText("tab ") {
		t.Fatalf("pushed: %q", tt.Texts())
	}
	before := made
	r.Replace("/notes/1?tab=info", "second")
	tt.Frame()
	if made != before {
		t.Fatalf("a query change made the page anew: %d, want %d", made, before)
	}
	if !tt.HasText("value second") || !tt.HasText("tab info") {
		t.Fatalf("replaced: %q", tt.Texts())
	}
	// Changing only the query, without a value, keeps the value.
	r.Replace("/notes/1?tab=more")
	tt.Frame()
	if !tt.HasText("value second") || !tt.HasText("tab more") {
		t.Fatalf("query change: %q", tt.Texts())
	}
	// A new entry of the same page carries its own value.
	r.Push("/notes/1?tab=back", "third")
	tt.Frame()
	if made != before || !tt.HasText("value third") {
		t.Fatalf("push with query: %d made, want %d, %q", made, before, tt.Texts())
	}
	r.Back()
	tt.Frame()
	if !tt.HasText("value second") || !tt.HasText("tab more") {
		t.Fatalf("back: %q", tt.Texts())
	}
}

// Replace, ReplaceForward and Reset carry values; a page without one reads
// nil, and values are not part of a saved snapshot or checked for equality.
func TestRouterValueReplaceReset(t *testing.T) {
	r := NewRouter("/")
	r.Transition = PageNone
	tt := NewTester(func() {
		r.View(func(rt *Route) {
			Text(rt.Path())
			Text(func() string { return fmt.Sprintf("value %v", rt.Value()) })
		})
	}, 300, 200)
	defer tt.Close()
	r.Push("/a", 1)
	tt.Frame()
	if !tt.HasText("value 1") {
		t.Fatalf("pushed: %q", tt.Texts())
	}
	r.Replace("/b")
	tt.Frame()
	if !tt.HasText("/b") || !tt.HasText("value <nil>") {
		t.Fatalf("replace without value: %q", tt.Texts())
	}
	r.ReplaceForward("/c", "next")
	tt.Frame()
	if !tt.HasText("value next") {
		t.Fatalf("replace forward: %q", tt.Texts())
	}
	r.Reset("/d", 4)
	tt.Frame()
	if !tt.HasText("value 4") || r.CanGoBack() {
		t.Fatalf("reset: %q, can go back %v", tt.Texts(), r.CanGoBack())
	}
	// Reset to the location shown with another value updates the page.
	r.Reset("/d", []string{"slices", "do not compare"})
	tt.Frame()
	if !tt.HasText("value [slices do not compare]") {
		t.Fatalf("reset in place: %q", tt.Texts())
	}
	// TransitionNav carries values too.
	r.WithTransition(PageNone).Push("/e", "via handle")
	tt.Frame()
	if !tt.HasText("value via handle") {
		t.Fatalf("TransitionNav.Push: %q", tt.Texts())
	}
	// A saved history keeps locations only: values live in memory.
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var restored Router
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if len(restored.entries) != 2 || restored.current().value != nil {
		t.Fatalf("restored entries carry values: %+v", restored.entries)
	}
}

// Values reach the pages inside layouts, and follow the layout's entry as
// the inner pages change.
func TestRouterValueInLayout(t *testing.T) {
	r := NewRouter("/")
	r.Transition = PageNone
	tt := NewTester(func() {
		r.View(func(rt *Route) {
			switch {
			case rt.Match("/"):
				Text("Home")
			case rt.Match("/settings/{section...}"):
				Text(func() string { return fmt.Sprintf("layout %v", rt.Value()) })
				rt.View(func(inner *Route) {
					Text(inner.Path())
					Text(func() string { return fmt.Sprintf("inner %v", inner.Value()) })
				})
			}
		})
	}, 300, 200)
	defer tt.Close()
	r.Push("/settings/general", "general")
	tt.Frame()
	if !tt.HasText("layout general") || !tt.HasText("inner general") {
		t.Fatalf("layout: %q", tt.Texts())
	}
	r.Push("/settings/fonts", "fonts")
	tt.Frame()
	if !tt.HasText("layout fonts") || !tt.HasText("inner fonts") || !tt.HasText("/fonts") {
		t.Fatalf("inner push: %q", tt.Texts())
	}
	r.Back()
	tt.Frame()
	if !tt.HasText("layout general") || !tt.HasText("inner general") {
		t.Fatalf("back: %q", tt.Texts())
	}
}

// A navigation takes at most one value, as WithTransition takes at most
// one Animation.
func TestRouterValueAtMostOne(t *testing.T) {
	r := NewRouter("/")
	defer func() {
		if recover() == nil {
			t.Error("Push with two values did not panic")
		}
	}()
	r.Push("/notes", 1, 2)
}
