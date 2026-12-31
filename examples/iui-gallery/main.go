// Gallery tours the IslandUI blueprint (blueprints/iui): styled console
// components built on ui's headless elements.
//
//	go run ./examples/iui-gallery
package main

import (
	"fmt"
	"log"
	"slices"
	"time"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

type pageDef struct {
	Key   string
	Label string
	Icon  iui.Icon
}

var pages = []pageDef{
	{"overview", "Overview", icon(`<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>`)},
	{"motion", "Motion", icon(`<path d="M3 12h4l2.5-6 4 12L16 9l2 3h3"/>`)},
	{"actions", "Actions", icon(`<path d="M4 7h10M18 7h2M4 17h2M10 17h10"/><circle cx="16" cy="7" r="2"/><circle cx="8" cy="17" r="2"/>`)},
	{"fields", "Fields", icon(`<rect x="3" y="5" width="18" height="14" rx="3"/><path d="M7 10h10M7 14h6"/>`)},
	{"navigation", "Navigation", icon(`<path d="M4 6h16M4 12h16M4 18h10"/>`)},
	{"panels", "Panels", icon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M9 9v11"/>`)},
	{"feedback", "Feedback", icon(`<path d="M12 3a9 9 0 1 1 0 18 9 9 0 0 1 0-18Z"/><path d="M12 8v5M12 16h.01"/>`)},
	{"reading", "Reading", icon(`<path d="M5 4h14v16H5z"/><path d="M8 8h8M8 12h8M8 16h5"/>`)},
}

func icon(shapes string) iui.Icon {
	return iui.SVGIcon(ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`)))
}

var (
	sidebarIcon = icon(`<path d="M4 5h16v14H4zM9 5v14"/>`)
	keyIcon     = icon(`<circle cx="8" cy="15" r="3"/><path d="m10.5 12.5 7-7M15 8l2 2M17.5 5.5l2 2"/>`)
)

type gallery struct {
	page      *ui.Signal[string]
	collapsed *ui.Signal[bool]
	dark      *ui.Signal[bool]
	locale    *ui.Signal[string]
	account   *ui.Signal[*iui.Account]

	notices   *ui.Signal[[]iui.Notice]
	noticeSeq int

	clicks        *ui.Signal[int]
	name          *ui.Signal[string]
	email         *ui.Signal[string]
	bio           *ui.Signal[string]
	query         *ui.Signal[string]
	tab           *ui.Signal[string]
	confirmOpen   *ui.Signal[bool]
	confirmResult *ui.Signal[string]

	travel   *ui.Signal[bool]
	expanded *ui.Signal[bool]
}

func newGallery(start string) *gallery {
	if start == "" {
		start = "overview"
	}
	return &gallery{
		page:          ui.NewSignal(start),
		collapsed:     ui.NewSignal(false),
		dark:          ui.NewSignal(false),
		locale:        ui.NewSignal("en"),
		account:       ui.NewSignal(&iui.Account{Name: "Ada Lovelace", Handle: "ada"}),
		notices:       ui.NewSignalFunc([]iui.Notice{}, slices.Equal),
		clicks:        ui.NewSignal(0),
		name:          ui.NewSignal(""),
		email:         ui.NewSignal(""),
		bio:           ui.NewSignal(""),
		query:         ui.NewSignal(""),
		tab:           ui.NewSignal("overview"),
		confirmOpen:   ui.NewSignal(false),
		confirmResult: ui.NewSignal("No confirmation yet"),
		travel:        ui.NewSignal(false),
		expanded:      ui.NewSignal(false),
	}
}

func (g *gallery) addNotice(tone iui.Tone, message string) {
	g.noticeSeq++
	next := append(slices.Clone(g.notices.Peek()), iui.Notice{
		ID: fmt.Sprintf("notice-%d", g.noticeSeq), Message: message, Tone: tone,
	})
	if len(next) > 3 {
		next = next[len(next)-3:]
	}
	g.notices.Set(next)
}

func (g *gallery) dismissNotice(id string) {
	items := g.notices.Peek()
	out := make([]iui.Notice, 0, len(items))
	for _, it := range items {
		if it.ID != id {
			out = append(out, it)
		}
	}
	g.notices.Set(out)
}

func (g *gallery) view() {
	c := ui.Current()
	ui.Effect(func() {
		if g.dark.Get() {
			c.SetTheme(iui.DarkTheme())
		} else {
			c.SetTheme(iui.LightTheme())
		}
	})
	iui.AppShell(iui.ShellOptions{
		Collapsed: g.collapsed,
		TitleBar:  func() { g.titleBar() },
		Sidebar: func() {
			ui.DynamicOn(g.page.Get, func(page string) { g.sidebar(page) })
		},
		SidebarFooter: func() { g.sidebarFooter() },
		Content: func() {
			ui.DynamicOn(g.page.Get, func(page string) { g.pageBody(page) })
		},
	})
	iui.StatusNotice(g.notices, g.dismissNotice)
	iui.ConfirmAction(g.confirmOpen, iui.ConfirmOptions{
		Title:       "Delete storage pool?",
		Body:        "This removes the pool and every volume in it. The operation cannot be undone.",
		Action:      "Delete pool",
		Tone:        iui.ToneDanger,
		CancelLabel: "Cancel",
		OnConfirm: func() {
			g.confirmOpen.Set(false)
			g.confirmResult.Set("Pool deleted")
			g.addNotice(iui.ToneSuccess, "Storage pool deleted")
		},
		OnCancel: func() {
			g.confirmOpen.Set(false)
			g.confirmResult.Set("Cancelled")
		},
	})
}

func (g *gallery) titleBar() {
	iui.AppBar(iui.AppBarOptions{
		Claimed: true,
		Start: func() {
			iui.IconButton("Toggle sidebar", sidebarIcon, iui.ButtonOptions{
				Kind: iui.KindQuiet, Size: iui.SizeXSmall,
				OnClick: func() { g.collapsed.Set(!g.collapsed.Peek()) },
			})
			iui.BrandLockup(iui.BrandLockupOptions{Name: "IslandUI", Tagline: "blueprint gallery"})
		},
		Actions: func() {
			iui.ThemeToggle(g.dark)
			iui.LocaleSwitch(g.locale, []iui.LocaleOption{
				{Value: "en", Label: "English"},
				{Value: "zh", Label: "简体中文"},
				{Value: "ja", Label: "日本語"},
			}, iui.LocaleOptions{Label: "Language"})
			g.accountMenu()
		},
	}, func() {
		ui.DynamicOn(g.page.Get, func(page string) {
			items := make([]iui.NavItem, 0, len(pages))
			for _, p := range pages {
				items = append(items, iui.NavItem{
					Key: p.Key, Label: p.Label, Icon: p.Icon, Active: p.Key == page,
				})
			}
			iui.AppBarNav(items, func(it iui.NavItem) { g.page.Set(it.Key) })
		})
	})
}

func (g *gallery) accountMenu() ui.Element {
	return iui.AccountMenu(g.account, []iui.AccountMenuItem{
		{Label: "Profile", Icon: iui.UserIcon, OnClick: func() { g.addNotice(iui.ToneInfo, "Profile opened") }},
		{Label: "API keys", Icon: keyIcon, OnClick: func() { g.addNotice(iui.ToneInfo, "API keys opened") }},
	}, iui.AccountMenuOptions{
		OnSignIn: func() {
			g.account.Set(&iui.Account{Name: "Ada Lovelace", Handle: "ada"})
			g.addNotice(iui.ToneSuccess, "Signed in as Ada Lovelace")
		},
		OnSignOut: func() {
			g.account.Set(nil)
			g.addNotice(iui.ToneNeutral, "Signed out")
		},
	})
}

func (g *gallery) sidebar(page string) {
	items := make([]iui.SideNavItem, 0, len(pages))
	for _, p := range pages {
		items = append(items, iui.SideNavItem{
			Key: p.Key, Label: p.Label, Icon: p.Icon, Active: p.Key == page,
		})
	}
	iui.SideNav(items, func(item iui.SideNavItem) { g.page.Set(item.Key) }, iui.SideNavOptions{
		Collapsed: g.collapsed,
	})
}

func (g *gallery) sidebarFooter() {
	ui.Column().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		iui.UserAvatar("Ada Lovelace", nil, iui.AvatarOptions{Size: iui.AvatarMd})
		ui.Column().Style(s.Of(
			s.Gap(2), s.Align(s.Center), s.Overflow(s.Clip),
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: iui.EaseMorph},
				Opacity:   true,
				Height:    true,
			}),
			s.Dynamic(func() s.Attr {
				if g.collapsed.Get() {
					return s.Of(s.Height(0), s.Opacity(0))
				}
				return s.Of(s.Height(34), s.Opacity(1))
			}),
		)).Children(func() {
			ui.Text("Ada Lovelace").Style(
				s.Font(iui.FontSans), s.FontSize(12), s.FontWeight(s.Semibold),
				s.TextColor(iui.BaseContent), s.NoWrap(true),
			)
			ui.Text(func() string { return "Locale: " + g.locale.Get() }).Style(
				iui.MonoStyle, s.FontSize(10.5), s.NoWrap(true),
			)
		})
	})
}

func (g *gallery) pageBody(page string) {
	switch page {
	case "motion":
		g.motionPage()
	case "actions":
		g.actionsPage()
	case "fields":
		g.fieldsPage()
	case "navigation":
		g.navigationPage()
	case "panels":
		g.panelsPage()
	case "feedback":
		g.feedbackPage()
	case "reading":
		g.readingPage()
	default:
		g.overviewPage()
	}
}

func main() {
	g := newGallery("overview")
	iuf.App.WhenReady(func() {
		iuf.NewWindow(iuf.WindowOptions{
			Title:    "IslandUI Blueprint Gallery",
			Width:    1120,
			Height:   760,
			MinWidth: 760, MinHeight: 540,
			StateKey: "iui-gallery",
			Content:  ui.View(g.view),
		})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
