//go:build !iuf_noinspector

package iui

import (
	"testing"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// The IslandUI kit's parts are the blueprint's: its panel is Base100, its
// buttons click and toggle, its tabs switch the index signal and its
// input edits the value.
func TestIslandUIInspectorKit(t *testing.T) {
	kit := iuiInspectorKit{}
	if look := kit.Look(); look.Line != Line || look.Accent != Primary || look.Danger != Error {
		t.Errorf("the kit's look is %+v", look)
	}
	tab := ui.NewSignal(0)
	val := ui.NewSignal("")
	on := ui.NewSignal(false)
	submits, blurs := 0, 0
	tt := ui.NewTester(func() {
		c := ui.Current()
		_ = c
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10), s.Gap(8))).Children(func() {
			kit.Tabs(tab, []string{"One", "Two"})
			kit.Button(ui.InspectorButton{Label: "Action", Name: "Do the action", Tooltip: "Do the action", OnClick: func() { submits++ }})
			kit.Button(ui.InspectorButton{Label: "Toggle", Checked: func() bool { return on.Get() }, OnClick: func() { on.Set(!on.Peek()) }})
			kit.Input(ui.InspectorInput{
				Value:       val,
				Placeholder: "value",
				OnSubmit:    func() { submits++ },
				OnBlur:      func() { blurs++ },
				OnKey:       func(k ui.KeyEvent) bool { return false },
			})
		})
	}, 420, 260)
	if err := tt.Click("Two"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tab.Peek() != 1 {
		t.Errorf("the kit's tabs left the tab at %d", tab.Peek())
	}
	tab.Set(0)
	tt.Frame()
	if err := tt.Click("Do the action"); err != nil {
		t.Fatal(err)
	}
	if submits != 1 {
		t.Errorf("the kit's button ran %d times", submits)
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !on.Peek() {
		t.Error("the kit's toggle did not toggle")
	}
	if err := tt.Click("value"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Fill")
	if val.Peek() != "Fill" {
		t.Errorf("the kit's input holds %q", val.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if submits != 2 {
		t.Errorf("the kit's input submitted %d times", submits-1)
	}
}

// The kit's tabs and buttons fit a panel's default width, the tabs on one
// row and the controls on the next.
func TestIslandUIInspectorFitsThePanel(t *testing.T) {
	kit := iuiInspectorKit{}
	look := kit.Look()
	tab := ui.NewSignal(0)
	closed := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(460), s.Height(600), look.Panel)).Children(func() {
			ui.Row().Style(look.TabBar).Children(func() {
				kit.Tabs(tab, []string{"Elements", "Network", "Performance", "Issues"})
				ui.Spacer()
			})
			ui.Row().Style(look.Toolbar).Children(func() {
				kit.Button(ui.InspectorButton{Label: "Pick", Name: "Select an element in the window to inspect it"})
				ui.Spacer()
				kit.Button(ui.InspectorButton{Label: "RTL"})
				kit.Button(ui.InspectorButton{Label: "Close", OnClick: func() { closed++ }})
			})
			ui.Box().Style(s.Of(s.Grow(1), s.Background(Base100)))
		})
	}, 460, 600)
	for _, label := range []string{"Elements", "Network", "Performance", "Issues", "RTL", "Close"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %s in the panel", label)
		}
		if r.X < 0 || r.X+r.W > 460 || r.Y+r.H > 600 {
			t.Errorf("%s is at %+v, outside the panel", label, r)
		}
	}
	if err := tt.Click("Issues"); err != nil || tab.Peek() != 3 {
		t.Errorf("clicking Issues left the tab at %d: %v", tab.Peek(), err)
	}
	if err := tt.Click("Close"); err != nil || closed != 1 {
		t.Errorf("clicking Close ran %d times: %v", closed, err)
	}
}

// The kit's panel style is the blueprint's Base100.
func TestIslandUIInspectorPanelColor(t *testing.T) {
	kit := iuiInspectorKit{}
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)), kit.Look().Panel)
	}, 100, 100)
	c := tt.Image().RGBAAt(50, 50)
	if c.R != 0xfa || c.G != 0xf7 || c.B != 0xf9 {
		t.Errorf("the panel is %v, not Base100", c)
	}
}
