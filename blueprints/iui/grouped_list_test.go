package iui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestGroupedListClicksAndBadge(t *testing.T) {
	clicked := ""
	tt := ui.NewTester(func() {
		GroupedList([]GroupedListItem{
			{
				Icon:    NotificationsIcon,
				Title:   "Notifications",
				Badge:   5,
				OnClick: func() { clicked = "notifications" },
			},
			{
				Icon:     SettingsIcon,
				Title:    "App Settings",
				Subtitle: "Appearance and server",
				OnClick:  func() { clicked = "settings" },
			},
			{
				Icon:    LogoutIcon,
				Title:   "Logout",
				Danger:  true,
				OnClick: func() { clicked = "logout" },
			},
		}, GroupedListOptions{Title: "Account"})
	}, 420, 340)

	if !tt.HasText("Account") || !tt.HasText("Notifications") || !tt.HasText("5") {
		t.Fatalf("expected section title, Notifications row and badge 5")
	}
	if !tt.HasText("App Settings") || !tt.HasText("Appearance and server") {
		t.Fatalf("expected App Settings row with subtitle")
	}
	if err := tt.Click("App Settings"); err != nil {
		t.Fatalf("click App Settings: %v", err)
	}
	if clicked != "settings" {
		t.Fatalf("clicked = %q, want settings", clicked)
	}
	if err := tt.Click("Logout"); err != nil {
		t.Fatalf("click Logout: %v", err)
	}
	if clicked != "logout" {
		t.Fatalf("clicked = %q, want logout", clicked)
	}
}
