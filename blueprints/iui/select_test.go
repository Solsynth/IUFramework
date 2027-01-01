package iui_test

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestSelectPicksOptionAndForwardsOnChange(t *testing.T) {
	var value *ui.Signal[string]
	var changes int
	tt := ui.NewTester(func() {
		value = ui.NewSignal("ssh")
		ui.Column().Style(s.Width(360), s.Padding(20)).Children(func() {
			iui.SelectNamed(value, []string{"ssh", "serial", "maidcafe"}, nil,
				iui.SelectOptions{Label: "Connection type"}).
				OnChange(func() { changes++ })
		})
	}, 420, 260)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("Connection type") || !tt.HasText("ssh") {
		t.Fatalf("select did not render its label and value: %q", tt.Texts())
	}
	if err := tt.Click("Connection type"); err != nil {
		t.Fatalf("open select: %v", err)
	}
	tt.Frame()
	if err := tt.Click("serial"); err != nil {
		t.Fatalf("pick option: %v", err)
	}
	tt.Frame()
	if value.Peek() != "serial" {
		t.Fatalf("value = %q, want serial", value.Peek())
	}
	if changes != 1 {
		t.Fatalf("OnChange ran %d times, want 1", changes)
	}
}
