// Gallery tours the Material Design 3 blueprint (blueprints/md3): token-driven
// buttons, cards, text fields and the ref -> sys -> comp token system.
//
//	go run ./examples/md3-gallery
package main

import (
	"fmt"
	"log"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/blueprints/md3"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

type pageDef struct {
	Key   string
	Label string
	Icon  *ui.SVG
}

var pages = []pageDef{
	{"overview", "Overview", icon(`<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>`)},
	{"buttons", "Buttons", icon(`<rect x="3" y="6" width="18" height="12" rx="6"/><path d="M8 12h8"/>`)},
	{"cards", "Cards", icon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/>`)},
	{"text-fields", "Text fields", icon(`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 10h10M7 14h6"/>`)},
	{"tokens", "Tokens", icon(`<circle cx="7" cy="7" r="3"/><circle cx="17" cy="7" r="3"/><circle cx="7" cy="17" r="3"/><circle cx="17" cy="17" r="3"/>`)},
}

type themePreset struct {
	Name  string
	Seed  string
	Theme *md3.Theme
}

var themePresets = []themePreset{
	{Name: "Baseline", Seed: md3.BaselineSeedHex, Theme: md3.NewThemeFromRef(md3.BaselineRef())},
	{Name: "Teal", Seed: "#006A6A", Theme: md3.NewTheme(s.Hex("#006A6A"))},
	{Name: "Green", Seed: "#386A20", Theme: md3.NewTheme(s.Hex("#386A20"))},
	{Name: "Amber", Seed: "#7D5700", Theme: md3.NewTheme(s.Hex("#7D5700"))},
	{Name: "Rose", Seed: "#8E4585", Theme: md3.NewTheme(s.Hex("#8E4585"))},
}

func icon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	sunIcon    = icon(`<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>`)
	moonIcon   = icon(`<path d="M20 14.5A8.5 8.5 0 0 1 9.5 4 8.5 8.5 0 1 0 20 14.5Z"/>`)
	addIcon    = icon(`<path d="M12 5v14M5 12h14"/>`)
	searchIcon = icon(`<circle cx="10.5" cy="10.5" r="6.5"/><path d="m15.5 15.5 4.5 4.5"/>`)
	checkIcon  = icon(`<path d="m5 12 4.5 4.5L19 7"/>`)
	userIcon   = icon(`<circle cx="12" cy="8" r="3.5"/><path d="M5 20c1-4 3.7-6 7-6s6 2 7 6"/>`)
	noteIcon   = icon(`<path d="M5 4h14v16H5zM8 8h8M8 12h8M8 16h5"/>`)
)

type gallery struct {
	page      *ui.Signal[string]
	theme     *ui.Signal[*md3.Theme]
	themeName *ui.Signal[string]
	dark      *ui.Signal[bool]

	clicks *ui.Signal[int]
	name   *ui.Signal[string]
	email  *ui.Signal[string]
	notes  *ui.Signal[string]
	search *ui.Signal[string]
}

func newGallery(start string) *gallery {
	if start == "" {
		start = "overview"
	}
	first := themePresets[0]
	return &gallery{
		page:      ui.NewSignal(start),
		theme:     ui.NewSignal(first.Theme),
		themeName: ui.NewSignal(first.Name),
		dark:      ui.NewSignal(false),
		clicks:    ui.NewSignal(0),
		name:      ui.NewSignal(""),
		email:     ui.NewSignal(""),
		notes:     ui.NewSignal(""),
		search:    ui.NewSignal(""),
	}
}

type galleryKey struct {
	Page  string
	Theme *md3.Theme
	Dark  bool
}

func (g *gallery) view() {
	c := ui.Current()
	ui.Effect(func() {
		t := g.theme.Get()
		if g.dark.Get() {
			c.SetTheme(md3.DarkUITheme(t))
		} else {
			c.SetTheme(md3.LightUITheme(t))
		}
	})
	ui.DynamicOn(func() galleryKey {
		return galleryKey{Page: g.page.Get(), Theme: g.theme.Get(), Dark: g.dark.Get()}
	}, func(k galleryKey) {
		g.shell(k)
	})
}

func (g *gallery) shell(k galleryKey) {
	t := k.Theme
	ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip),
		s.Background(t.Color(md3.ColorBackground)),
		s.TextColor(t.Color(md3.ColorOnSurface)),
		s.Font(md3.FontFamily),
	)).Children(func() {
		g.topBar(k)
		ui.Row().Style(s.Of(
			s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Align(s.Stretch),
		)).Children(func() {
			g.nav(k)
			ui.ScrollView().Style(s.Of(
				s.Grow(1), s.MinWidth(0), s.MinHeight(0),
			)).Children(func() {
				ui.Column().Style(s.Of(
					s.Width(s.Fill), s.MaxWidth(1080), s.Padding(28, 32), s.Gap(24), s.Align(s.Start),
				)).Children(func() {
					g.pageBody(k)
				})
			})
		})
	})
}

func (g *gallery) topBar(k galleryKey) {
	t := k.Theme
	ui.Row().Style(s.Of(
		s.Width(s.Fill), s.MinHeight(64), s.Padding(12, 24), s.Gap(12), s.Align(s.Center),
		s.Background(t.Color(md3.ColorSurfaceContainer)),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Color(md3.ColorOutlineVariant)),
	)).Children(func() {
		ui.Box().Style(s.Of(
			s.Width(36), s.Height(36), s.MinWidth(36), s.MinHeight(36),
			s.Radius(t.Shape(md3.CornerFull)), s.Background(t.Color(md3.ColorPrimary)),
			s.Align(s.Center), s.Justify(s.Center),
		)).Children(func() {
			ui.Text("M").Style(t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnPrimary)))
		})
		ui.Column().Style(s.MinWidth(0)).Children(func() {
			ui.Text("Material 3").Style(t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)))
			ui.Text("blueprint gallery").Style(t.Text(md3.TypeBodySmall).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)))
		})
		ui.Spacer()
		ui.Box().Style(s.Of(
			s.Padding(6, 12), s.Radius(t.Shape(md3.CornerSmall)),
			s.Background(t.Color(md3.ColorSurfaceContainerHighest)),
			s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
		)).Children(func() {
			ui.Text(func() string { return g.themeName.Get() }).Style(t.Text(md3.TypeLabelMedium).Attr())
		})
		if k.Dark {
			md3.FilledIconButton("Switch to light preview", sunIcon, md3.IconButtonOptions{
				Theme: t, OnClick: func() { g.dark.Set(false) },
			})
		} else {
			md3.OutlinedIconButton("Switch to dark preview", moonIcon, md3.IconButtonOptions{
				Theme: t, OnClick: func() { g.dark.Set(true) },
			})
		}
	})
}

func (g *gallery) nav(k galleryKey) {
	t := k.Theme
	ui.Column().Style(s.Of(
		s.Width(220), s.NoShrink(true), s.Padding(12), s.Gap(4),
		s.Background(t.Color(md3.ColorSurfaceContainerLow)),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(t.Color(md3.ColorOutlineVariant)),
	)).Children(func() {
		for _, p := range pages {
			it := p
			var el ui.Element
			if it.Key == k.Page {
				el = md3.TonalButton(it.Label, md3.ButtonOptions{
					Theme: t, Icon: it.Icon,
					OnClick: func() { g.page.Set(it.Key) },
				})
			} else {
				el = md3.TextButton(it.Label, md3.ButtonOptions{
					Theme: t, Icon: it.Icon,
					OnClick: func() { g.page.Set(it.Key) },
				})
			}
			el.Style(s.Width(s.Fill), s.Justify(s.Start))
		}
	})
}

func (g *gallery) pageBody(k galleryKey) {
	switch k.Page {
	case "buttons":
		g.buttonsPage(k)
	case "cards":
		g.cardsPage(k)
	case "text-fields":
		g.textFieldsPage(k)
	case "tokens":
		g.tokensPage(k)
	default:
		g.overviewPage(k)
	}
}

func (g *gallery) click() {
	g.clicks.Set(g.clicks.Peek() + 1)
}

func (g *gallery) clicksText(theme *md3.Theme) ui.Element {
	return ui.Text(func() string {
		return fmt.Sprintf("Clicks: %d", g.clicks.Get())
	}).Style(theme.Text(md3.TypeLabelLarge).Attr(), s.TextColor(theme.Color(md3.ColorPrimary)))
}

func main() {
	g := newGallery("overview")
	iuf.App.WhenReady(func() {
		iuf.NewWindow(iuf.WindowOptions{
			Title:    "Material 3 Blueprint Gallery",
			Width:    1160,
			Height:   800,
			MinWidth: 820, MinHeight: 560,
			StateKey: "md3-gallery",
			Content:  ui.View(g.view),
		})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
