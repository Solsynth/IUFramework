package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestNavigationDrawerGeometryMotionAndDismiss(t *testing.T) {
	var open *ui.Signal[bool]
	underClicks := 0
	closedCount := 0
	selected := ""

	tt := ui.NewTester(func() {
		open = ui.NewSignal(false)
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
			under := ui.ButtonBase().Label("Underneath").Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
			under.OnClick(func() { underClicks++ })
		})

		iui.NavigationDrawer(open, func() []iui.RailItem {
			return []iui.RailItem{
				{Key: "explore", Label: "Explore", Icon: iui.CompassIcon, Active: true},
				{Key: "chat", Label: "Messages", Icon: iui.ChatListIcon, Badge: 3},
				{Key: "realms", Label: "Realms", Icon: iui.UsersIcon},
			}
		}, func(it iui.RailItem) {
			selected = it.Key
		}, iui.DrawerOptions{
			Label: "Main drawer",
			Header: func() {
				ui.Text("Account Header").Style(s.Padding(16))
			},
			Footer: func() {
				ui.Text("Footer Note")
			},
			OnClose: func() {
				closedCount++
			},
		})
	}, 430, 780)
	defer tt.Close()

	tt.Frame()
	if tt.HasText("Explore") {
		t.Fatal("drawer should be closed initially")
	}

	// Open the drawer and verify enter motion starts.
	open.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Error("expected drawer enter slide animation to be running")
	}
	tt.Advance(300 * time.Millisecond)

	panel, ok := tt.Find("Main drawer")
	if !ok {
		t.Fatalf("drawer panel not found: %q", tt.Texts())
	}
	if panel.X != 0 || panel.Y != 0 {
		t.Errorf("drawer origin = (%v, %v), want (0, 0)", panel.X, panel.Y)
	}
	if panel.W != iui.DrawerWidth {
		t.Errorf("drawer width = %v, want %v", panel.W, iui.DrawerWidth)
	}
	if panel.H != 780 {
		t.Errorf("drawer height = %v, want 780", panel.H)
	}
	if !tt.HasText("Account Header") || !tt.HasText("Footer Note") || !tt.HasText("3") {
		t.Errorf("missing drawer header/footer/badge: %q", tt.Texts())
	}

	// Destination row matches MD3 56 DIP height and 12 DIP horizontal inset.
	dest, ok := tt.Find("Explore")
	if !ok {
		t.Fatal("Explore destination not found")
	}
	if dest.H != 56 {
		t.Errorf("destination height = %v, want 56", dest.H)
	}
	if dest.X != 12 || dest.W != iui.DrawerWidth-24 {
		t.Errorf("destination X=%v W=%v, want X=12 W=%v", dest.X, dest.W, iui.DrawerWidth-24)
	}

	// Clicking the scrim outside the drawer dismisses it without clicking through.
	tt.ClickAt(ui.Point{X: 380, Y: 400})
	tt.Advance(300 * time.Millisecond)
	if open.Peek() {
		t.Fatal("expected backdrop click to dismiss drawer")
	}
	if underClicks != 0 {
		t.Errorf("underClicks = %d after backdrop click, want 0", underClicks)
	}
	if closedCount != 1 {
		t.Errorf("closedCount = %d, want 1", closedCount)
	}

	// Reopen and select a destination: closes drawer and fires onSelect.
	open.Set(true)
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("Realms"); err != nil {
		t.Fatalf("click destination: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if selected != "realms" {
		t.Errorf("selected = %q, want realms", selected)
	}
	if open.Peek() {
		t.Error("expected selecting a destination to close the drawer")
	}
	if closedCount != 2 {
		t.Errorf("closedCount = %d, want 2", closedCount)
	}

	// Reopen and dismiss with Escape.
	open.Set(true)
	tt.Advance(300 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(300 * time.Millisecond)
	if open.Peek() {
		t.Error("expected Escape to dismiss drawer")
	}
	if closedCount != 3 {
		t.Errorf("closedCount = %d, want 3", closedCount)
	}
}

func TestDrawerEndSideAndNarrowClamp(t *testing.T) {
	var open *ui.Signal[bool]
	tt := ui.NewTester(func() {
		open = ui.NewSignal(true)
		iui.Drawer(open, iui.DrawerOptions{
			Label: "End drawer",
			Side:  iui.DrawerEnd,
		}, func() {
			iui.DrawerSection("Details")
			iui.DrawerDivider()
			ui.Text("Room info")
		})
	}, 320, 640)
	defer tt.Close()

	tt.Advance(300 * time.Millisecond)
	panel, ok := tt.Find("End drawer")
	if !ok {
		t.Fatalf("end drawer not found: %q", tt.Texts())
	}
	// On a 320 DIP window, drawer width clamps to 320 - 56 = 264 DIP so a
	// scrim strip stays tappable, anchored to the right edge.
	wantW := float32(320 - 56)
	if panel.W != wantW {
		t.Errorf("clamped width = %v, want %v", panel.W, wantW)
	}
	if panel.X != 320-wantW {
		t.Errorf("end drawer X = %v, want %v", panel.X, 320-wantW)
	}
	if !tt.HasText("Details") || !tt.HasText("Room info") {
		t.Errorf("missing drawer content: %q", tt.Texts())
	}
}
