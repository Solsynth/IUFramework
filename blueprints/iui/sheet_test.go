package iui_test

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestSheetActionsDismissAndMotion(t *testing.T) {
	var open *ui.Signal[bool]
	var anchor ui.Element
	chosen := ""

	tt := ui.NewTester(func() {
		open = ui.NewSignal(false)
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.End), s.Justify(s.End), s.Padding(16),
		)).Children(func() {
			anchor = ui.ButtonBase().Label("More").Style(s.Of(s.Width(40), s.Height(40)))
			anchor.OnClick(func() { open.Set(!open.Peek()) })
			iui.Sheet(anchor, open, []iui.SheetItem{
				{Label: "Rename", Icon: iui.CopyIcon, OnClick: func() { chosen = "rename" }},
				{Label: "Share", OnClick: func() { chosen = "share" }},
			}, iui.SheetOptions{
				Label: "Actions",
				Place: ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 8},
			})
		})
	}, 400, 300)
	defer tt.Close()

	if tt.HasText("Rename") {
		t.Fatal("sheet shows while closed")
	}
	if err := tt.Click("More"); err != nil {
		t.Fatalf("open sheet: %v", err)
	}
	tt.Frame()
	if !open.Peek() || !tt.HasText("Rename") || !tt.HasText("Share") {
		t.Fatalf("sheet did not open: open=%v texts=%q", open.Peek(), tt.Texts())
	}
	if !tt.Animating() {
		t.Error("sheet should enter with motion")
	}
	for tt.Animating() {
		tt.Frame()
	}

	// Opens above the anchor, end edges aligned.
	anchorRect, _ := tt.Find("More")
	panel, ok := tt.Find("Actions")
	if !ok {
		t.Fatalf("sheet panel not found: %q", tt.Texts())
	}
	if panel.W != 216 {
		t.Errorf("sheet width = %v, want 216", panel.W)
	}
	if panel.Y+panel.H > anchorRect.Y {
		t.Errorf("sheet bottom = %v, want above anchor top %v", panel.Y+panel.H, anchorRect.Y)
	}
	if panel.X+panel.W != anchorRect.X+anchorRect.W {
		t.Errorf("sheet right = %v, want anchor right %v", panel.X+panel.W, anchorRect.X+anchorRect.W)
	}

	// Choosing a row runs its action and closes the sheet.
	if err := tt.Click("Share"); err != nil {
		t.Fatalf("choose row: %v", err)
	}
	if chosen != "share" {
		t.Fatalf("chosen = %q, want share", chosen)
	}
	if open.Peek() {
		t.Fatal("choosing a row left the sheet open")
	}
	for tt.Animating() {
		tt.Frame()
	}
	if tt.HasText("Share") {
		t.Fatal("sheet stayed visible after closing")
	}

	// The anchor toggles it open again; Escape closes it.
	if err := tt.Click("More"); err != nil {
		t.Fatalf("reopen sheet: %v", err)
	}
	tt.Frame()
	if !open.Peek() {
		t.Fatal("anchor did not reopen the sheet")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() {
		t.Fatal("Escape did not close the sheet")
	}
	for tt.Animating() {
		tt.Frame()
	}

	// A press outside the panel closes it too.
	if err := tt.Click("More"); err != nil {
		t.Fatalf("reopen sheet: %v", err)
	}
	tt.Frame()
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	tt.Frame()
	if open.Peek() {
		t.Fatal("outside press did not close the sheet")
	}
}

func TestSheetScaffoldBodyFooterAndDismiss(t *testing.T) {
	var open *ui.Signal[bool]
	underClicks, footerClicks := 0, 0
	closed := 0

	tt := ui.NewTester(func() {
		open = ui.NewSignal(false)
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
			under := ui.ButtonBase().Label("Underneath").Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
			under.OnClick(func() { underClicks++ })
			trigger := ui.ButtonBase().Label("Open sheet").Style(s.Of(
				s.Position(s.Absolute), s.Left(10), s.Top(10), s.Width(80), s.Height(32),
			))
			trigger.OnClick(func() { open.Set(true) })
			trigger.Children(func() { ui.Text("Open sheet") })
		})
		iui.SheetScaffold(open, iui.SheetScaffoldOptions{
			Title:        "Join call",
			Label:        "Join call sheet",
			CloseLabel:   "Close sheet",
			MaxWidth:     420,
			HeightFactor: 0.5,
			Actions: func() {
				ui.Text("Action")
			},
			Footer: func() {
				btn := ui.ButtonBase().Label("Confirm").Style(s.Of(s.Width(s.Fill), s.Height(44)))
				btn.OnClick(func() { footerClicks++ })
				btn.Children(func() { ui.Text("Confirm") })
			},
			OnClose: func() { closed++ },
		}, func() {
			ui.Text("Pick your devices").Style(s.Padding(20))
		})
	}, 500, 700)
	defer tt.Close()

	if tt.HasText("Pick your devices") {
		t.Fatal("sheet shows while closed")
	}
	if err := tt.Click("Open sheet"); err != nil {
		t.Fatalf("open sheet: %v", err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Error("sheet should enter with motion")
	}
	for tt.Animating() {
		tt.Frame()
	}
	for _, want := range []string{"Join call", "Action", "Pick your devices", "Confirm"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in sheet: %q", want, tt.Texts())
		}
	}
	panel, ok := tt.Find("Join call sheet")
	if !ok {
		t.Fatal("sheet panel not found")
	}
	if panel.W != 420 {
		t.Errorf("sheet width = %v, want 420", panel.W)
	}
	if panel.H != 350 {
		t.Errorf("sheet height = %v, want 350 (0.5 * 700)", panel.H)
	}
	if panel.X != 40 || panel.Y != 334 {
		t.Errorf("sheet at (%v, %v), want bottom-centered at (40, 334)", panel.X, panel.Y)
	}

	if err := tt.Click("Confirm"); err != nil {
		t.Fatalf("click footer: %v", err)
	}
	if footerClicks != 1 {
		t.Fatalf("footer clicks = %d, want 1", footerClicks)
	}

	// The close button dismisses and reports; underlying content is not hit.
	if err := tt.Click("Close sheet"); err != nil {
		t.Fatalf("close sheet: %v", err)
	}
	for tt.Animating() {
		tt.Frame()
	}
	if open.Peek() {
		t.Fatal("close button did not dismiss the sheet")
	}
	if closed != 1 {
		t.Errorf("OnClose calls = %d, want 1", closed)
	}
	if underClicks != 0 {
		t.Errorf("underlying clicks = %d, want 0", underClicks)
	}

	// Backdrop press dismisses too, and still does not click through.
	open.Set(true)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	for tt.Animating() {
		tt.Frame()
	}
	if open.Peek() {
		t.Fatal("backdrop press did not dismiss the sheet")
	}
	if underClicks != 0 {
		t.Errorf("backdrop press clicked through: %d", underClicks)
	}

	// Escape dismisses.
	open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	for tt.Animating() {
		tt.Frame()
	}
	if open.Peek() {
		t.Fatal("Escape did not dismiss the sheet")
	}
}
