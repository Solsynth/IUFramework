package iui_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestChromeRowsAreHorizontal(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(600), s.Padding(16), s.Gap(16))).Children(func() {
			ui.Box().Label("lockup").Children(func() {
				iui.BrandLockup(iui.BrandLockupOptions{Name: "Brand", Tagline: "Tagline"})
			})
			iui.AppBarNav([]iui.NavItem{
				{Key: "a", Label: "Alpha"},
				{Key: "b", Label: "Beta"},
			}, nil)
			iui.PageHeader(iui.PageHeaderOptions{
				Title: "Heading",
				Actions: func() {
					iui.ButtonPrimary("Act")
				},
			})
			iui.ButtonPrimary("Solo")
		})
	}, 640, 420)

	lockup, ok := tt.Find("lockup")
	if !ok {
		t.Fatal("lockup not found")
	}
	if lockup.H > 48 {
		t.Errorf("BrandLockup is stacked vertically: height %.1f", lockup.H)
	}
	alpha, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("Alpha not found")
	}
	beta, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("Beta not found")
	}
	if math.Abs(float64(alpha.Y-beta.Y)) > 1 {
		t.Errorf("AppBarNav wrapped: Alpha y=%.1f Beta y=%.1f", alpha.Y, beta.Y)
	}
	if beta.X <= alpha.X {
		t.Errorf("AppBarNav not horizontal: Alpha x=%.1f Beta x=%.1f", alpha.X, beta.X)
	}
	heading, ok := tt.Find("Heading")
	if !ok {
		t.Fatal("Heading not found")
	}
	act, ok := tt.Find("Act")
	if !ok {
		t.Fatal("Act not found")
	}
	if math.Abs(float64(act.Y-heading.Y)) > 2 {
		t.Errorf("PageHeader actions are below the title: heading y=%.1f action y=%.1f", heading.Y, act.Y)
	}
	solo, ok := tt.Find("Solo")
	if !ok {
		t.Fatal("Solo not found")
	}
	if solo.W > 200 {
		t.Errorf("Button stretched to its column: width %.1f", solo.W)
	}
}

func TestSidebarCollapseAnimates(t *testing.T) {
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		iui.AppShell(iui.ShellOptions{
			Collapsed: collapsed,
			TitleBar: func() {
				iui.AppBar(iui.AppBarOptions{}, func() {
					iui.ButtonQuiet("Toggle", iui.ButtonOptions{
						OnClick: func() { collapsed.Set(!collapsed.Peek()) },
					})
				})
			},
			Sidebar: func() {
				iui.SideNav([]iui.SideNavItem{
					{Key: "overview", Label: "Overview", Active: true},
				}, nil, iui.SideNavOptions{Collapsed: collapsed})
			},
			Content: func() {
				ui.Text("Content").Style(s.FontSize(14))
			},
		})
	}, 700, 400)
	r0, ok := tt.Find("Content")
	if !ok {
		t.Fatal("Content not found")
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(90 * time.Millisecond)
	mid, _ := tt.Find("Content")
	tt.Advance(250 * time.Millisecond)
	end, _ := tt.Find("Content")
	if !(mid.X < r0.X && mid.X > end.X) {
		t.Errorf("sidebar width did not animate: start %.1f, mid %.1f, end %.1f", r0.X, mid.X, end.X)
	}
	if end.X >= r0.X-150 {
		t.Errorf("sidebar did not collapse enough: start %.1f, end %.1f", r0.X, end.X)
	}
}

func TestNoticeEntersWithMotion(t *testing.T) {
	items := ui.NewSignalFunc([]iui.Notice{}, slices.Equal)
	tt := ui.NewTester(func() {
		iui.StatusNotice(items, nil)
	}, 400, 220)
	items.Set([]iui.Notice{{ID: "n1", Message: "Saved", Tone: iui.ToneSuccess}})
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid, ok := tt.Find("Saved")
	if !ok {
		t.Fatal("notice not found")
	}
	tt.Advance(260 * time.Millisecond)
	end, ok := tt.Find("Saved")
	if !ok {
		t.Fatal("notice disappeared")
	}
	if mid.Y <= end.Y {
		t.Errorf("notice did not slide in: mid y=%.2f, end y=%.2f", mid.Y, end.Y)
	}
}
