//go:build !iuf_noinspector

package ui

import (
	"slices"
	"strings"
	"testing"

	"src.solsynth.dev/islandui/iuf/internal/inspectorprobe"
)

// tags returns the tags of rows, to say what the tree shows in a failure.
func rowTags(rows []inspRow) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.tag
	}
	return out
}

// findRow returns the row of the tree whose tag is tag.
func findRow(t *testing.T, in *inspector, tag string) inspRow {
	t.Helper()
	for _, r := range in.rows.Peek() {
		if r.tag == tag {
			return r
		}
	}
	t.Fatalf("the tree has no row %q: %q", tag, rowTags(in.rows.Peek()))
	return inspRow{}
}

// hasRow reports whether the tree shows a row whose tag is tag.
func hasRow(in *inspector, tag string) bool {
	return slices.ContainsFunc(in.rows.Peek(), func(r inspRow) bool { return r.tag == tag })
}

// TestInspectorShowsComponents checks that elements made by functions
// outside package ui show under nodes of those functions, as Flutter's
// widget inspector shows widgets, and that those nodes open, close,
// choose their element and are found.
func TestInspectorShowsComponents(t *testing.T) {
	show := NewSignal(false)
	var column, row Element
	tt, in := inspected(func() {
		Show(show, func() {
			inspectorprobe.Outer(func() {
				Column().Ref(&column).Children(func() {
					inspectorprobe.Inner(func() {
						Row().Ref(&row).Children(func() { Text("Hi"); Box() })
					})
				})
			})
		})
	})
	show.Set(true)
	tt.Frame()
	openInspector(tt, in)

	outer := findRow(t, in, "<inspectorprobe.Outer>")
	col := findRow(t, in, "<Column>")
	inner := findRow(t, in, "<inspectorprobe.Inner>")
	// Row is the third element deep, closed until opened as elements are.
	if !hasRow(in, "<Row>…</Row>") {
		t.Fatalf("the tree shows %q", rowTags(in.rows.Peek()))
	}
	if outer.depth+1 != col.depth || col.depth+1 != inner.depth {
		t.Errorf("components indent their elements: outer %d, column %d, inner %d", outer.depth, col.depth, inner.depth)
	}
	handle(func() { in.setOpen(row.id, true, false) })
	tt.Frame()
	if !hasRow(in, "</inspectorprobe.Inner>") || !hasRow(in, "<Text>Hi</Text>") {
		t.Errorf("an open component shows what it holds: %q", rowTags(in.rows.Peek()))
	}

	// Closing the component's node closes what is inside it.
	handle(func() { in.setCompOpen(inner.key, false) })
	tt.Frame()
	if !hasRow(in, "<inspectorprobe.Inner>…</inspectorprobe.Inner>") || hasRow(in, "<Row>") {
		t.Errorf("a closed component still shows its element: %q", rowTags(in.rows.Peek()))
	}
	// Left closes the node chosen, Right opens it, then chooses the
	// element inside.
	handle(func() { in.sel.Set(inner.key) })
	tt.Frame()
	tt.e.setFocus(in.tree.id, true)
	tt.Key(0, KeyRight)
	tt.Frame()
	if !hasRow(in, "</inspectorprobe.Inner>") {
		t.Errorf("Right did not open the component: %q", rowTags(in.rows.Peek()))
	}
	tt.Key(0, KeyRight)
	if k := in.sel.Peek(); k.comp != "" || in.selected() != row.id {
		t.Errorf("Right on an open component chose %+v", k)
	}
	handle(func() { in.sel.Set(inner.key) })
	tt.Frame()
	tt.Key(0, KeyLeft)
	tt.Frame()
	if !hasRow(in, "<inspectorprobe.Inner>…</inspectorprobe.Inner>") {
		t.Errorf("Left did not close the component: %q", rowTags(in.rows.Peek()))
	}
	handle(func() { in.setCompOpen(inner.key, true) })
	tt.Frame()

	// Clicking a component's row chooses the element it wraps, whose tag
	// the Styles tab shows.
	if err := tt.Click("<inspectorprobe.Inner>"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if in.selected() != row.id || in.details.tag != "Row" {
		t.Errorf("clicking a component chose %d, %q", in.selected(), in.details.tag)
	}
	if k := in.sel.Peek(); k.comp == "" {
		t.Errorf("clicking a component row chose %+v", k)
	}

	// The find bar matches components by name.
	handle(func() { in.find.query.Set("Inner") })
	tt.Frame()
	if !slices.Contains(in.find.matches, row.id) {
		t.Errorf("finding Inner found %v, not the row %d", in.find.matches, row.id)
	}
	// Picking the element in the window opens the components around it.
	handle(func() { in.choose(column.id) })
	if !slices.ContainsFunc(in.rows.Peek(), func(r inspRow) bool { return r.tag == "<inspectorprobe.Outer>" }) {
		t.Errorf("choosing the column hid its component: %q", rowTags(in.rows.Peek()))
	}
	_ = outer
}

// TestInspectorComponentsInDynamicContent checks that elements made
// later, by a For row's callback, belong to the component that wrote the
// callback, and that an unexported helper of a package under an exported
// component of it is part of that component.
func TestInspectorComponentsInDynamicContent(t *testing.T) {
	items := NewSignalFunc([]int(nil), slices.Equal)
	var row Element
	tt, in := inspected(func() {
		Column().Children(func() {
			For(items, func(v int) int { return v }, func(v int) {
				inspectorprobe.Widget(func() {
					Row().Ref(&row).Children(func() { Text("Row"); Box() })
				})
			})
		})
	})
	items.Set([]int{7})
	tt.Frame()
	openInspector(tt, in)
	handle(func() { in.choose(row.id) })
	tt.Frame()
	findRow(t, in, "<inspectorprobe.Widget>")
	if hasRow(in, "<inspectorprobe.widget>") {
		t.Errorf("an unexported helper of a package is a component of its own: %q", rowTags(in.rows.Peek()))
	}
	handle(func() { in.setOpen(row.id, true, false) })
	tt.Frame()
	if !hasRow(in, "<Text>Row</Text>") {
		t.Errorf("the row under its component is closed: %q", rowTags(in.rows.Peek()))
	}
}

// A component's frames are the functions outside package ui and the
// runtime, closures under the function that wrote them, and an unexported
// helper of a package under an exported function of the same package is
// no component.
func TestCompFunc(t *testing.T) {
	ok := func(fn, want string) {
		t.Helper()
		cf, is := compFunc(fn)
		if !is {
			if want != "" {
				t.Errorf("compFunc(%q) is not a component, want %q", fn, want)
			}
			return
		}
		if got := cf.show(); got != want {
			t.Errorf("compFunc(%q) = %q, want %q", fn, got, want)
		}
	}
	uiPkg := "src.solsynth.dev/islandui/iuf/ui"
	module := "src.solsynth.dev/islandui/iuf"
	ok(uiPkg+".Box", "")
	ok(uiPkg+".(*Context).add", "")
	ok(module+"/internal/reactive.(*Graph).run", "")
	ok("runtime.main", "")
	ok("main.appView", "main.appView")
	ok("main.appView.func1.2", "main.appView")
	ok("main.(*App).view", "main.App.view")
	ok(module+"/blueprints/iui.Frame", "iui.Frame")
	ok(module+"/blueprints/iui.Frame[go.shape.struct { string }]", "iui.Frame")
	ok("example.com/app/pkg.Button.func1", "pkg.Button")
	ok("example.com/app/pkg.Button-fm", "pkg.Button")
}

// A component path extends the context it is under as far as they agree:
// a callback made later starts with the function that wrote it.
func TestSplitComps(t *testing.T) {
	for _, tc := range []struct {
		ctx, path string
		added     string
		next      string
	}{
		{"", "", "", ""},
		{"", "a", "a", "a"},
		{"a", "a", "", "a"},
		{"a", "a b", "b", "a b"},
		{"a b", "b c", "c", "a b c"},
		{"a b", "c", "c", "a b c"},
		{"a", "b c", "b c", "a b c"},
	} {
		ctx := strings.Fields(tc.ctx)
		path := strings.Fields(tc.path)
		added, next := splitComps(ctx, path)
		if got := strings.Join(added, " "); got != tc.added || strings.Join(next, " ") != tc.next {
			t.Errorf("splitComps(%q, %q) = %q, %q; want %q, %q", tc.ctx, tc.path, got, strings.Join(next, " "), tc.added, tc.next)
		}
	}
}
