//go:build !iuf_noinspector

package ui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/style"
)

// recordKit delegates to the default kit, recording the parts of it the
// panel asks for.
type recordKit struct {
	looks   int
	buttons []string
	tabs    [][]string
	inputs  int
}

func (k *recordKit) Look() InspectorLook {
	k.looks++
	return basicInspectorKit{}.Look()
}

func (k *recordKit) Button(o InspectorButton) Element {
	k.buttons = append(k.buttons, o.Label)
	return basicInspectorKit{}.Button(o)
}

func (k *recordKit) Tabs(selected *Signal[int], labels []string) Element {
	k.tabs = append(k.tabs, labels)
	return basicInspectorKit{}.Tabs(selected, labels)
}

func (k *recordKit) Input(o InspectorInput) Element {
	k.inputs++
	return basicInspectorKit{}.Input(o)
}

// The panel's styles and controls are those of the kit registered.
func TestInspectorUsesKit(t *testing.T) {
	k := &recordKit{}
	SetInspectorKit(k)
	defer SetInspectorKit(nil)
	var box Element
	tt, in := inspected(func() {
		Column().Children(func() {
			Box().Ref(&box).Style(style.Width(100), style.Height(30))
		})
	})
	openInspector(tt, in)
	if k.looks == 0 || len(k.buttons) == 0 {
		t.Fatalf("the panel asked the kit for no look (%d) or button (%q)", k.looks, k.buttons)
	}
	for _, label := range []string{"Pick", "RTL", "Close"} {
		if !containsString(k.buttons, label) {
			t.Errorf("the kit's buttons are %q, without %q", k.buttons, label)
		}
	}
	if len(k.tabs) != 1 || len(k.tabs[0]) != 4 || k.tabs[0][0] != "Elements" || k.tabs[0][1] != "Network" {
		t.Errorf("the kit's tabs are %q", k.tabs)
	}
	// The controls still work: the picker toggles and the tabs switch.
	if err := tt.Click(pickLabel); err != nil || !in.picking.Peek() {
		t.Errorf("the kit's picker did not pick: %v", err)
	}
	if err := tt.Click("Close"); err != nil || in.open {
		t.Errorf("the kit's Close did not close the panel: %v", err)
	}
	openInspector(tt, in)
	if err := tt.Click("Performance"); err != nil || in.tab.Peek() != inspPerformance {
		t.Errorf("the kit's tabs did not switch: %v", err)
	}
	if err := tt.Click("Elements"); err != nil {
		t.Fatal(err)
	}
	// Editing a value builds the kit's input.
	handle(func() { in.choose(box.id) })
	tt.Frame()
	if err := tt.Click("Width value"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if k.inputs == 0 {
		t.Error("editing a value did not ask the kit for an input")
	}
}

func containsString(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

// A kit's panel style is what the panel is drawn in.
func TestInspectorPanelStyle(t *testing.T) {
	SetInspectorKit(colorKit{})
	defer SetInspectorKit(nil)
	tt, in := inspected(func() { Text("Hi") })
	openInspector(tt, in)
	c := tt.Image().RGBAAt(990, 300)
	if c.R != 0x12 || c.G != 0x34 || c.B != 0x56 || c.A != 0xff {
		t.Errorf("the panel is %v, not the kit's #123456", c)
	}
}

type colorKit struct{ basicInspectorKit }

func (colorKit) Look() InspectorLook {
	l := basicInspectorKit{}.Look()
	l.Panel = style.Background(style.RGBA(0x12, 0x34, 0x56, 1))
	return l
}
