package main

import (
	"fmt"

	"src.solsynth.dev/islandui/iuf/blueprints/md3"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func wrapRow(children func()) ui.Element {
	return ui.Row().Style(s.Of(
		s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Align(s.Center),
	)).Children(children)
}

func pageHead(t *md3.Theme, title, description string) {
	ui.Column().Style(s.Gap(6), s.Align(s.Start), s.MaxWidth(720)).Children(func() {
		ui.Text(title).Style(t.Text(md3.TypeHeadlineMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)))
		if description != "" {
			ui.Text(description).Style(
				t.Text(md3.TypeBodyMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
			)
		}
	})
}

func demoCard(t *md3.Theme, title string, body func()) ui.Element {
	return md3.FilledCard(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Start)).Children(func() {
			ui.Text(title).Style(
				t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
			)
			body()
		})
	}, md3.CardOptions{Theme: t})
}

func presetFor(theme *md3.Theme) themePreset {
	for _, p := range themePresets {
		if p.Theme == theme {
			return p
		}
	}
	return themePresets[0]
}

func hexColor(c s.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func (g *gallery) overviewPage(k galleryKey) {
	t := k.Theme
	pageHead(t, "Material 3 blueprint", "Token-driven Material Design 3 components for IUF: ref palettes become sys roles, comp bindings choose components, and every component is built on ui's headless bases.")
	ui.Box().Style(s.Of(
		s.Width(s.Fill), s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(16), s.Align(s.Start),
	)).Children(func() {
		for _, item := range []struct{ Title, Body string }{
			{"Ref", "Six tonal palettes — primary, secondary, tertiary, neutral, neutral variant and error — with tones 0 to 100."},
			{"Sys", "Semantic color roles, 15 typescale roles, shape corners, state-layer opacities and motion durations."},
			{"Comp", "Component bindings for buttons, icon buttons, cards and text fields. Components never name a raw color or radius."},
		} {
			it := item
			md3.ElevatedCard(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
					ui.Text(it.Title).Style(
						t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
					)
					ui.Text(it.Body).Style(
						t.Text(md3.TypeBodyMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
					)
				})
			}, md3.CardOptions{Theme: t})
		}
	})

	demoCard(t, "Core buttons", func() {
		wrapRow(func() {
			md3.FilledButton("Filled", md3.ButtonOptions{Theme: t, OnClick: g.click})
			md3.TonalButton("Tonal", md3.ButtonOptions{Theme: t, OnClick: g.click})
			md3.OutlinedButton("Outlined", md3.ButtonOptions{Theme: t, OnClick: g.click})
			md3.TextButton("Text", md3.ButtonOptions{Theme: t, OnClick: g.click})
			md3.ElevatedButton("Elevated", md3.ButtonOptions{Theme: t, OnClick: g.click})
		})
		g.clicksText(t)
	})

	ui.Column().Style(s.MaxWidth(420), s.Align(s.Start)).Children(func() {
		md3.OutlinedCard(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
				ui.Text("Interactive card").Style(
					t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
				)
				ui.Text("Click anywhere on the card. It has Material state layers and focus behaviour.").Style(
					t.Text(md3.TypeBodyMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
				)
				g.clicksText(t)
			})
		}, md3.CardOptions{Theme: t, OnClick: g.click})
	})
}

func (g *gallery) buttonsPage(k galleryKey) {
	t := k.Theme
	pageHead(t, "Buttons", "Five Material 3 button variants, leading icons, disabled roles and four icon-button variants. Press and hold to see the Material ripple; each 40dp container has a 48dp touch target.")

	demoCard(t, "Variants without icons", func() {
		wrapRow(func() {
			md3.FilledButton("Filled", md3.ButtonOptions{Theme: t, OnClick: g.click})
			md3.TonalButton("Tonal", md3.ButtonOptions{Theme: t, OnClick: g.click})
			md3.OutlinedButton("Outlined", md3.ButtonOptions{Theme: t, OnClick: g.click})
			md3.TextButton("Text", md3.ButtonOptions{Theme: t, OnClick: g.click})
			md3.ElevatedButton("Elevated", md3.ButtonOptions{Theme: t, OnClick: g.click})
		})
	})
	demoCard(t, "With leading icons", func() {
		wrapRow(func() {
			md3.FilledButton("Create pool", md3.ButtonOptions{Theme: t, Icon: addIcon, OnClick: g.click})
			md3.TonalButton("Repair", md3.ButtonOptions{Theme: t, Icon: checkIcon, OnClick: g.click})
			md3.OutlinedButton("Preview", md3.ButtonOptions{Theme: t, Icon: searchIcon, OnClick: g.click})
			md3.TextButton("Dismiss", md3.ButtonOptions{Theme: t, Icon: noteIcon, OnClick: g.click})
			md3.ElevatedButton("Publish", md3.ButtonOptions{Theme: t, Icon: addIcon, OnClick: g.click})
		})
	})
	demoCard(t, "Disabled states", func() {
		wrapRow(func() {
			md3.FilledButton("Disabled filled", md3.ButtonOptions{Theme: t, Disabled: true})
			md3.TonalButton("Disabled tonal", md3.ButtonOptions{Theme: t, Disabled: true})
			md3.OutlinedButton("Disabled outlined", md3.ButtonOptions{Theme: t, Disabled: true})
			md3.TextButton("Disabled text", md3.ButtonOptions{Theme: t, Disabled: true})
			md3.ElevatedButton("Disabled elevated", md3.ButtonOptions{Theme: t, Disabled: true})
		})
	})
	demoCard(t, "Icon buttons", func() {
		wrapRow(func() {
			md3.IconButton("Add standard", addIcon, md3.IconButtonOptions{Theme: t, OnClick: g.click})
			md3.FilledIconButton("Add filled", addIcon, md3.IconButtonOptions{Theme: t, OnClick: g.click})
			md3.TonalIconButton("Add tonal", addIcon, md3.IconButtonOptions{Theme: t, OnClick: g.click})
			md3.OutlinedIconButton("Add outlined", addIcon, md3.IconButtonOptions{Theme: t, OnClick: g.click})
			md3.OutlinedIconButton("Add disabled", addIcon, md3.IconButtonOptions{Theme: t, Disabled: true})
		})
	})
	g.clicksText(t)
}

func (g *gallery) cardsPage(k galleryKey) {
	t := k.Theme
	pageHead(t, "Cards", "Elevated, filled and outlined cards, with interactive state layers, elevation changes and the Material ripple.")

	ui.Box().Style(s.Of(
		s.Width(s.Fill), s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(16), s.Align(s.Start),
	)).Children(func() {
		for _, item := range []struct {
			Title, Body string
			Variant     md3.CardVariant
		}{
			{"Elevated card", "Surface container low at elevation 1.", md3.CardElevated},
			{"Filled card", "Surface container highest at elevation 0.", md3.CardFilled},
			{"Outlined card", "Surface with a 1dp outline-variant border.", md3.CardOutlined},
		} {
			it := item
			md3.Card(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
					ui.Text(it.Title).Style(
						t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
					)
					ui.Text(it.Body).Style(
						t.Text(md3.TypeBodyMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
					)
					md3.TextButton("Open "+it.Title, md3.ButtonOptions{Theme: t, OnClick: g.click})
				})
			}, md3.CardOptions{Theme: t, Variant: it.Variant})
		}
	})

	ui.Column().Style(s.MaxWidth(420), s.Align(s.Start)).Children(func() {
		md3.ElevatedCard(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
				ui.Text("Interactive card").Style(
					t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
				)
				ui.Text("Hover, focus and press add Material state layers and change elevation.").Style(
					t.Text(md3.TypeBodyMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
				)
				g.clicksText(t)
			})
		}, md3.CardOptions{Theme: t, OnClick: g.click})
	})
	ui.Column().Style(s.MaxWidth(420), s.Align(s.Start)).Children(func() {
		md3.FilledCard(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
				ui.Text("Disabled card").Style(
					t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
				)
				ui.Text("Disabled container and content roles; clicks are ignored.").Style(
					t.Text(md3.TypeBodyMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
				)
			})
		}, md3.CardOptions{Theme: t, Disabled: true, OnClick: g.click})
	})
}

func (g *gallery) textFieldsPage(k galleryKey) {
	t := k.Theme
	pageHead(t, "Text fields", "Filled and outlined text fields, multiline areas, floating labels, support text, icons, invalid and disabled states.")

	md3.FilledCard(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(560), s.Gap(18), s.Align(s.Start)).Children(func() {
			md3.FilledTextField(g.name, md3.TextFieldOptions{
				Theme: t, Label: "Full name", Placeholder: "Ada Lovelace",
				Supporting: "Shown on your profile", LeadingIcon: userIcon,
			})
			md3.OutlinedTextField(g.email, md3.TextFieldOptions{
				Theme: t, Label: "Email", Placeholder: "ada@example.com",
				Supporting: "We never share your email", TrailingIcon: checkIcon,
			})
			md3.FilledTextArea(g.notes, md3.TextFieldOptions{
				Theme: t, Label: "Notes", Placeholder: "Write a short note", Rows: 3,
				Supporting: "Markdown is welcome", LeadingIcon: noteIcon,
			})
			md3.OutlinedTextField(g.search, md3.TextFieldOptions{
				Theme: t, Label: "Search components", Placeholder: "Start typing",
				LeadingIcon: searchIcon, TrailingIcon: checkIcon,
			})
			md3.OutlinedTextField(ui.NewSignal(""), md3.TextFieldOptions{
				Theme: t, Label: "API key", Placeholder: "sk_live_…",
				Supporting: "This key is invalid", Invalid: true,
			})
			md3.OutlinedTextField(ui.NewSignal("read only"), md3.TextFieldOptions{
				Theme: t, Label: "Pool ID", Supporting: "Read only", Disabled: true,
			})
			ui.Text(func() string {
				return fmt.Sprintf("Name: %q · Email: %q · Notes: %d chars · Search: %q",
					g.name.Get(), g.email.Get(), len(g.notes.Get()), g.search.Get())
			}).Style(t.Text(md3.TypeBodySmall).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)))
		})
	}, md3.CardOptions{Theme: t})
}

func (g *gallery) tokensPage(k galleryKey) {
	t := k.Theme
	pageHead(t, "Tokens", "Ref palettes become sys roles, and comp bindings resolve those roles. Pick a seed theme; the whole gallery rebuilds from its new tokens.")
	preset := presetFor(t)

	wrapRow(func() {
		for _, p := range themePresets {
			it := p
			if it.Theme == t {
				md3.FilledButton(it.Name, md3.ButtonOptions{Theme: t, OnClick: func() {
					g.theme.Set(it.Theme)
					g.themeName.Set(it.Name)
				}})
			} else {
				md3.OutlinedButton(it.Name, md3.ButtonOptions{Theme: t, OnClick: func() {
					g.theme.Set(it.Theme)
					g.themeName.Set(it.Name)
				}})
			}
		}
	})
	ui.Text(fmt.Sprintf("Seed %s · tones generated in Oklch; error remains Material's fixed error palette.", preset.Seed)).Style(
		t.Text(md3.TypeBodySmall).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
	)

	ui.Box().Style(s.Of(
		s.Width(s.Fill), s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(16), s.Align(s.Start),
	)).Children(func() {
		g.schemeCard(t, "Light scheme", k.Theme.Light)
		g.schemeCard(t, "Dark scheme", k.Theme.Dark)
	})

	md3.FilledCard(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.Text("Typescale").Style(
				t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
			)
			ui.Text("15 roles across display, headline, title, body and label.").Style(
				t.Text(md3.TypeBodySmall).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
			)
			ui.Box().Style(s.Of(
				s.Width(s.Fill), s.Columns(s.Repeat(3, s.Fr(1))), s.GapX(20), s.GapY(12), s.Align(s.Start),
			)).Children(func() {
				for _, item := range []struct {
					Name string
					Role md3.TypeRole
				}{
					{"Display large", md3.TypeDisplayLarge}, {"Display medium", md3.TypeDisplayMedium}, {"Display small", md3.TypeDisplaySmall},
					{"Headline large", md3.TypeHeadlineLarge}, {"Headline medium", md3.TypeHeadlineMedium}, {"Headline small", md3.TypeHeadlineSmall},
					{"Title large", md3.TypeTitleLarge}, {"Title medium", md3.TypeTitleMedium}, {"Title small", md3.TypeTitleSmall},
					{"Body large", md3.TypeBodyLarge}, {"Body medium", md3.TypeBodyMedium}, {"Body small", md3.TypeBodySmall},
					{"Label large", md3.TypeLabelLarge}, {"Label medium", md3.TypeLabelMedium}, {"Label small", md3.TypeLabelSmall},
				} {
					it := item
					st := t.Text(it.Role)
					ui.Column().Style(s.Gap(2), s.MinWidth(0)).Children(func() {
						ui.Text(it.Name).Style(
							t.Text(md3.TypeLabelMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
						)
						ui.Text("Material 3").Style(
							st.Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
						)
						ui.Text(fmt.Sprintf("%.0f / %.0f · weight %d", st.Size, st.Line, int(st.Weight))).Style(
							t.Text(md3.TypeLabelSmall).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
						)
					})
				}
			})
		})
	}, md3.CardOptions{Theme: t})

	md3.FilledCard(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.Text("Shapes").Style(
				t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
			)
			wrapRow(func() {
				for _, item := range []struct {
					Name  string
					Shape md3.CornerShape
				}{
					{"None", md3.CornerNone}, {"Extra small", md3.CornerExtraSmall},
					{"Small", md3.CornerSmall}, {"Medium", md3.CornerMedium},
					{"Large", md3.CornerLarge}, {"Extra large", md3.CornerExtraLarge},
					{"Full", md3.CornerFull},
				} {
					it := item
					ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Of(
							s.Width(64), s.Height(48),
							s.Radius(t.Shape(it.Shape)),
							s.Background(t.Color(md3.ColorPrimaryContainer)),
						))
						ui.Text(it.Name).Style(
							t.Text(md3.TypeLabelSmall).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
						)
					})
				}
			})
		})
	}, md3.CardOptions{Theme: t})
}

func (g *gallery) schemeCard(t *md3.Theme, title string, scheme md3.Scheme) {
	c := scheme.Sys.Color
	ui.Column().Style(s.Align(s.Start)).Children(func() {
		md3.FilledCard(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Start)).Children(func() {
				ui.Text(title).Style(
					t.Text(md3.TypeTitleMedium).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
				)
				for _, item := range []struct {
					Name  string
					Color s.Color
				}{
					{"Primary", c.Primary}, {"On primary", c.OnPrimary},
					{"Primary container", c.PrimaryContainer}, {"Secondary container", c.SecondaryContainer},
					{"Tertiary container", c.TertiaryContainer}, {"Surface", c.Surface},
					{"Surface container highest", c.SurfaceContainerHighest},
					{"Outline", c.Outline}, {"Error", c.Error},
				} {
					it := item
					ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Of(
							s.Width(28), s.Height(28), s.NoShrink(true),
							s.Radius(t.Shape(md3.CornerSmall)),
							s.Background(it.Color),
							s.BorderWidth(1), s.BorderColor(t.Color(md3.ColorOutlineVariant)),
						))
						ui.Text(it.Name).Style(
							t.Text(md3.TypeBodySmall).Attr(), s.TextColor(t.Color(md3.ColorOnSurface)),
						)
						ui.Spacer()
						ui.Text(hexColor(it.Color)).Style(
							t.Text(md3.TypeLabelSmall).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)),
						)
					})
				}
				ui.Text(fmt.Sprintf(
					"Contrast: primary %.1f:1 · surface text %.1f:1 · outline %.1f:1",
					md3.ContrastRatio(c.OnPrimary, c.Primary),
					md3.ContrastRatio(c.OnSurface, c.Surface),
					md3.ContrastRatio(c.Outline, c.Surface),
				)).Style(t.Text(md3.TypeLabelSmall).Attr(), s.TextColor(t.Color(md3.ColorOnSurfaceVariant)))
			})
		}, md3.CardOptions{Theme: t})
	})
}
