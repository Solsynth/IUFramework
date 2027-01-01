package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// BrandLockupOptions configures a BrandLockup.
type BrandLockupOptions struct {
	Name    string
	Tagline string
	Icon    Icon
	Image   *ui.Bitmap
}

// BrandLockup is the product lockup: a tinted mark tile, a bold wordmark and
// an optional faint tagline.
func BrandLockup(o BrandLockupOptions) ui.Element {
	el := ui.Row().BaseStyle(s.Of(
		s.Direction(s.Horizontal), s.Gap(10), s.Align(s.Center), s.MinWidth(0), s.Font(FontSans),
	))
	el.Children(func() {
		mark := ui.Box().Style(s.Of(
			s.Width(24), s.Height(24), s.NoShrink(true),
			s.Radius(RadiusMark), s.Overflow(s.Clip),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(Primary.Alpha(0.14)), s.TextColor(Primary),
		))
		mark.Children(func() {
			switch {
			case o.Image != nil:
				ui.Image(o.Image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			case !o.Icon.empty():
				o.Icon.Element(16)
			default:
				PlugIcon.Element(16)
			}
		})
		copy := ui.Column().Style(s.MinWidth(0), s.LineHeight(1.2))
		copy.Children(func() {
			ui.Text(o.Name).Style(
				s.FontSize(13), s.FontWeight(s.Bold), s.LetterSpacing(0.26),
				s.TextColor(BaseContent), s.NoWrap(true),
			)
			if o.Tagline != "" {
				ui.Text(o.Tagline).Style(
					s.FontSize(FontLabelSize), s.TextColor(Faint), s.NoWrap(true),
				)
			}
		})
	})
	return el
}

// AppBarOptions configures an AppBar.
type AppBarOptions struct {
	// Static keeps the bar in the flow instead of sticking to the top.
	Static bool
	// Claimed gives the bar its tonal plate at all times (the default is
	// transparent at rest, as the page's top has not moved).
	Claimed bool
	Start   func()
	Actions func()
}

// AppBar is the chrome strip above the page: start holds the drawer toggle
// and brand, content holds the centre navigation or search, and Actions holds
// the right rail.
func AppBar(o AppBarOptions, content func()) ui.Element {
	style := s.Of(
		s.Width(s.Fill), s.Font(FontSans),
		s.Background(s.Transparent),
	)
	if !o.Static {
		style = s.Of(style, s.Position(s.Sticky), s.Top(0), s.ZIndex(40))
	}
	if o.Claimed {
		style = s.Of(style,
			s.Background(Base100.Alpha(0.82)),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(LineSoft),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Spread: -22, Color: s.RGBA(0, 0, 0, 0.50)}),
		)
	}
	bar := ui.Box().BaseStyle(style)
	bar.Children(func() {
		row := ui.Row().Style(
			s.Width(s.Fill), s.Height(56), s.Align(s.Center), s.Gap(16),
			s.PaddingX(SpacePage),
		)
		row.Children(func() {
			if o.Start != nil {
				start := ui.Row().Style(s.Gap(10), s.Align(s.Center), s.NoShrink(true))
				start.Children(o.Start)
			}
			mid := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8))
			mid.Children(func() {
				if content != nil {
					content()
				}
			})
			if o.Actions != nil {
				actions := ui.Row().Style(s.Gap(6), s.Align(s.Center), s.NoShrink(true))
				actions.Children(o.Actions)
			}
		})
	})
	return bar
}

// NavItem is one destination in an AppBarNav.
type NavItem struct {
	Key   string
	Label string
	Icon  Icon
	// ActiveIcon replaces Icon while the item is active, for a filled
	// variant of the same glyph; an empty ActiveIcon draws Icon in both
	// states.
	ActiveIcon Icon
	Active     bool
}

var navTabStyle = s.Of(
	s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.NoShrink(true),
	s.Padding(6, 10), s.Radius(RadiusControl),
	s.Font(FontSans), s.FontSize(FontLabelSize), s.FontWeight(s.Medium),
	s.LetterSpacing(0.22), s.LineHeight(1.3), s.NoWrap(true),
	s.Background(s.Transparent), s.TextColor(Faint),
	s.Hover(s.Background(Base200.Alpha(0.70)), s.TextColor(Dim)),
	buttonMotion,
)

var navTabActiveStyle = s.Of(
	s.Background(Base300.Alpha(0.80)), s.TextColor(BaseContent),
)

// AppBarNav is the horizontal shelf strip. Entries scroll horizontally
// instead of wrapping and never shrink.
func AppBarNav(items []NavItem, onSelect func(item NavItem)) ui.Element {
	nav := ui.Row().BaseStyle(s.Of(
		s.Direction(s.Horizontal), s.Gap(6), s.Align(s.Center), s.MinWidth(0), s.Grow(1),
		s.Overflow(s.ScrollX), s.Font(FontSans),
	))
	nav.Children(func() {
		for _, item := range items {
			it := item
			tab := ui.ButtonBase().Style(s.Of(
				navTabStyle, s.When(it.Active, navTabActiveStyle),
			)).Label(it.Label)
			addRipple(tab, RadiusControl, BaseContent, ripplePressed)
			if onSelect != nil {
				tab.OnClick(func() { onSelect(it) })
			}
			tab.Children(func() {
				icon := it.Icon
				if it.Active && !it.ActiveIcon.empty() {
					icon = it.ActiveIcon
				}
				if !icon.empty() {
					icon.Element(14).Style(
						s.NoShrink(true),
						buttonMotion,
						s.Dynamic(func() s.Attr {
							if it.Active {
								return s.Of(s.TextColor(BaseContent))
							}
							return s.Of(s.TextColor(Faint))
						}),
					)
				}
				ui.Text(it.Label)
			})
		}
	})
	return nav
}

// Account is the signed-in identity shown by an AccountMenu.
type Account struct {
	Name   string
	Handle string
	Avatar *ui.Bitmap
}

// AccountMenuItem is one action in an AccountMenu.
type AccountMenuItem struct {
	Label   string
	Icon    Icon
	Tone    Tone
	OnClick func()
}

// AccountMenuOptions configures an AccountMenu.
type AccountMenuOptions struct {
	SignInLabel  string
	SignOutLabel string
	OnSignIn     func()
	OnSignOut    func()
}

// AccountMenu is the account control: an avatar dropdown when signed in, a
// primary button when signed out.
func AccountMenu(account *ui.Signal[*Account], items []AccountMenuItem, opts ...AccountMenuOptions) ui.Element {
	o := AccountMenuOptions{SignInLabel: "Sign in", SignOutLabel: "Sign out"}
	if len(opts) > 0 {
		if opts[0].SignInLabel != "" {
			o.SignInLabel = opts[0].SignInLabel
		}
		if opts[0].SignOutLabel != "" {
			o.SignOutLabel = opts[0].SignOutLabel
		}
		o.OnSignIn = opts[0].OnSignIn
		o.OnSignOut = opts[0].OnSignOut
	}
	open := ui.NewSignal(false)
	root := ui.Box().BaseStyle(s.Of(s.Shrink(0)))
	root.Children(func() {
		ui.Show(func() bool { return account.Get() != nil }, func() {
			ui.Dynamic(func() {
				a := account.Get()
				if a == nil {
					return
				}
				parts := ui.MenuBase(open)
				trigger := parts.Trigger
				trigger.Label(a.Name).Tooltip(a.Name).Style(s.Of(
					s.Padding(2), s.Radius(RadiusControl),
					s.Background(s.Transparent), s.Hover(s.Background(Base200)),
					buttonMotion,
					s.Enter(s.Opacity(0), s.Scale(0.9)), s.Exit(s.Opacity(0), s.Scale(0.9)),
				))
				addRipple(trigger, RadiusControl, BaseContent, ripplePressed)
				trigger.Children(func() {
					UserAvatar(a.Name, a.Avatar, AvatarOptions{Size: AvatarSm})
				})
				parts.Popup(func(panel ui.Element) {
					panel.Style(s.Of(
						s.Width(208), s.Padding(6), s.Radius(RadiusCard),
						s.Background(Base200), s.Font(FontSans), s.FontSize(12),
						s.Shadow(s.BoxShadow{Y: 24, Blur: 50, Spread: -28, Color: s.RGBA(0, 0, 0, 0.55)}),
						menuMotion, s.Origin(1, 0),
						s.Enter(s.Opacity(0), s.Y(-4), s.Scale(0.94)),
						s.Exit(s.Opacity(0), s.Y(-2), s.Scale(0.97)),
					))
					head := ui.Column().Style(s.Padding(6, 10, 8, 10))
					head.Children(func() {
						ui.Text(a.Name).Style(
							s.FontWeight(s.Bold), s.TextColor(BaseContent),
							s.NoWrap(true), s.MaxLines(1),
						)
						if a.Handle != "" {
							ui.Text("@"+a.Handle).Style(
								s.FontSize(FontLabelSize), s.TextColor(Faint),
								s.NoWrap(true), s.MaxLines(1),
							)
						}
					})
					for _, item := range items {
						it := item
						row := parts.Item().Style(menuRowStyleFor(it.Tone)).Label(it.Label)
						addRipple(row, RadiusControl, menuRowInk(it.Tone), ripplePressed)
						if it.OnClick != nil {
							row.OnClick(it.OnClick)
						}
						row.Children(func() {
							if !it.Icon.empty() {
								it.Icon.Element(14).Style(s.NoShrink(true))
							}
							ui.Text(it.Label)
						})
					}
					parts.Separator().Style(s.Height(6))
					signOut := parts.Item().Style(menuRowStyleFor(ToneDanger)).Label(o.SignOutLabel)
					addRipple(signOut, RadiusControl, menuRowInk(ToneDanger), ripplePressed)
					signOut.OnClick(func() {
						if o.OnSignOut != nil {
							o.OnSignOut()
						}
					})
					signOut.Children(func() { ui.Text(o.SignOutLabel) })
				})
			})
		}, func() {
			if o.OnSignIn != nil {
				signIn := Button(o.SignInLabel, ButtonOptions{Kind: KindPrimary, Size: SizeXSmall})
				signIn.Style(s.Enter(s.Opacity(0), s.Scale(0.94)), s.Exit(s.Opacity(0), s.Scale(0.96)))
				signIn.OnClick(o.OnSignIn)
			}
		})
	})
	return root
}

func menuRowInk(t Tone) s.Color {
	if t == ToneDanger {
		return Error
	}
	return BaseContent
}

func menuRowStyleFor(t Tone) s.Attr {
	if t == ToneDanger {
		return s.Of(
			menuRowStyle,
			s.TextColor(Error),
			s.Hover(s.Background(Error.Alpha(0.10)), s.TextColor(Error)),
			s.Focused(s.Background(Error.Alpha(0.10)), s.TextColor(Error)),
			s.Checked(s.TextColor(Error)),
		)
	}
	return menuRowStyle
}
