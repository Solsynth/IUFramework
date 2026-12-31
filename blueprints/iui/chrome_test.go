package iui_test

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestShellAndChrome(t *testing.T) {
	nav := ""
	iconClicks := 0
	collapsed := ui.NewSignal(false)
	theme := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		iui.AppShell(iui.ShellOptions{
			Collapsed: collapsed,
			TitleBar: func() {
				iui.AppBar(iui.AppBarOptions{
					Claimed: true,
					Start: func() {
						iui.BrandLockup(iui.BrandLockupOptions{Name: "Console", Tagline: "Solar Network"})
					},
					Actions: func() {
						iui.ThemeToggle(theme)
						iui.IconButton("Reload", iui.SearchIcon, iui.ButtonOptions{
							Kind: iui.KindQuiet, Size: iui.SizeXSmall,
							OnClick: func() { iconClicks++ },
						})
					},
				}, func() {
					iui.AppBarNav([]iui.NavItem{
						{Key: "pools", Label: "Pools", Icon: iui.PlugIcon, Active: true},
						{Key: "nodes", Label: "Nodes", Icon: iui.PlugIcon},
					}, func(it iui.NavItem) { nav = it.Key })
				})
			},
			Sidebar: func() {
				iui.SideNav([]iui.SideNavItem{
					{Key: "overview", Label: "Overview", Icon: iui.PlugIcon, Active: true},
					{Key: "settings", Label: "Settings", Icon: iui.PlugIcon},
				}, nil, iui.SideNavOptions{Collapsed: collapsed})
			},
			SidebarFooter: func() {
				iui.UserAvatar("Ada Lovelace", nil, iui.AvatarOptions{Size: iui.AvatarSm})
			},
			Content: func() {
				iui.PageHeader(iui.PageHeaderOptions{
					Title: "Storage", Eyebrow: "Fleet",
					Description: "Pools and volumes on this node.",
					Actions: func() {
						iui.ButtonPrimary("Create pool")
						iui.Chip("Beta")
						iui.Note(iui.ToneSuccess, "All pools healthy")
						iui.IconTile(iui.PlugIcon, iui.TonePrimary)
						iui.AppMark(iui.AppMarkOptions{Name: "Storage Grid"})
					},
				})
				iui.ConsolePanel(iui.PanelOptions{
					Title: "Pools", Note: "3", Icon: iui.PlugIcon,
					Header: func() { iui.ButtonQuiet("Refresh") },
					Footer: func() { iui.Chip("Last checked now") },
				}, func() {
					iui.LoadingSkeleton(iui.SkeletonOptions{Variant: iui.SkeletonFeed, Rows: 1, Compact: true})
				})
				iui.PageFooter("© Solar Network", func() {
					iui.ButtonQuiet("Docs")
				})
			},
		})
	}, 760, 900)
	for _, want := range []string{"Console", "Solar Network", "Storage", "Create pool"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q: texts = %q", want, tt.Texts())
		}
	}
	if err := tt.Click("Nodes"); err != nil {
		t.Fatal(err)
	}
	if nav != "nodes" {
		t.Errorf("app bar nav selection = %q, want nodes", nav)
	}
	if err := tt.Click("Reload"); err != nil {
		t.Fatal(err)
	}
	if iconClicks != 1 {
		t.Errorf("icon clicks = %d, want 1", iconClicks)
	}
	if err := tt.Click("Switch to dark theme"); err != nil {
		t.Fatal(err)
	}
	if !theme.Peek() {
		t.Error("theme toggle did not set the signal")
	}
}
