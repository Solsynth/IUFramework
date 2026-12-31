package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// SideNavItem is one row in a SideNav.
type SideNavItem struct {
	Key    string
	Label  string
	Icon   Icon
	Active bool
}

// SideNavOptions configures a SideNav.
type SideNavOptions struct {
	// Collapsed hides labels and centers the icons, for the shell's icon rail.
	Collapsed *ui.Signal[bool]
	Footer    func()
}

// SideNav is the console sidebar: rows with icons, an active row filled with
// the brand-tinted stock, and an optional footer.
func SideNav(items []SideNavItem, onSelect func(item SideNavItem), opts ...SideNavOptions) ui.Element {
	var o SideNavOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	collapsed := func() bool { return o.Collapsed != nil && o.Collapsed.Get() }
	// AnimatedView scopes navAnim over the whole list: the label wrapper's
	// fade, the icons' color change and any row reflow animate together with
	// the rail's width.
	nav := ui.AnimatedView(navAnim, navViewTransition).BaseStyle(s.Of(
		s.Grow(1), s.MinHeight(0), s.MinWidth(0),
		s.Gap(4), s.Font(FontSans), s.Justify(s.Start),
	))
	nav.Children(func() {
		list := ui.Column().Style(s.Gap(2), s.MinWidth(0))
		list.Children(func() {
			for _, item := range items {
				it := item
				// The row keeps the same horizontal padding in both states.
				// At 56 px the 36 px inner row is exactly the 16 px icon with
				// 10 px either side, so the icon stays at the same x while
				// the rail folds: no re-justify jump.
				row := ui.ButtonBase().Label(it.Label).Style(s.Of(
					s.Width(s.Fill), s.MinHeight(40), s.Direction(s.Horizontal),
					s.Align(s.Center), s.Justify(s.Start),
					s.Padding(8, 10), s.Radius(RadiusControl),
					s.Font(FontSans), s.FontSize(13), s.FontWeight(s.Medium), s.LineHeight(1.3),
					s.Background(s.Transparent), s.TextColor(Dim),
					s.Hover(s.Background(RaisedHover), s.TextColor(BaseContent)),
					s.When(it.Active, s.Of(
						s.Background(Tint), s.TextColor(BaseContent), s.FontWeight(s.Semibold),
					)),
					buttonMotion,
				))
				addRipple(row, RadiusControl, BaseContent, ripplePressed)
				if onSelect != nil {
					row.OnClick(func() { onSelect(it) })
				}
				row.Children(func() {
					if !it.Icon.empty() {
						it.Icon.Element(16).Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								if it.Active {
									return s.Of(s.TextColor(Primary))
								}
								return s.Of(s.TextColor(Faint))
							}),
						)
					}
					// The label fills the rest of the row instead of being
					// removed by Show: as the rail narrows, the wrapper
					// narrows with it and clips the caption, while its
					// opacity fades on navAnim. Expanding runs the same
					// morph in reverse, so the caption slides out with the
					// rail edge rather than popping in.
					labelWrap := ui.Box().Style(s.Of(
						s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							if collapsed() {
								return s.Of(s.Opacity(0))
							}
							return s.Of(s.Opacity(1))
						}),
					))
					labelWrap.Children(func() {
						ui.Text(it.Label).Style(
							s.PaddingStart(10), s.MinWidth(0), s.NoWrap(true), s.MaxLines(1),
						).Role(ui.RoleNone)
					})
				})
			}
		})
		if o.Footer != nil {
			foot := ui.Column().Style(s.MarginTop(s.AutoMargin), s.PaddingTop(8))
			foot.Children(o.Footer)
		}
	})
	return nav
}

// ShellOptions configures an AppShell.
type ShellOptions struct {
	TitleBar      func()
	Sidebar       func()
	SidebarFooter func()
	Content       func()
	Collapsed     *ui.Signal[bool]
	// Flush gives Content the body without the shell's scroll container or
	// padding: the content fills the body and owns its scroll, as a
	// virtualized feed's List does.
	Flush bool
}

// AppShell is the console shell: a titlebar over a sidebar that can collapse
// to an icon rail, with the content owning its own scroll.
func AppShell(o ShellOptions) ui.Element {
	shell := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip),
		s.Background(Base100), s.TextColor(BaseContent), s.Font(FontSans),
	))
	shell.Children(func() {
		if o.TitleBar != nil {
			top := ui.Column().Style(
				s.Width(s.Fill), s.NoShrink(true),
				s.Background(Base100.Alpha(0.92)),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(LineSoft.Alpha(0.60)),
			)
			top.Children(o.TitleBar)
		}
		body := ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0),
			s.Align(s.Stretch),
		)
		body.Children(func() {
			if o.Sidebar != nil || o.SidebarFooter != nil {
				side := ui.Column().Style(s.Of(
					s.AlignSelf(s.Stretch), s.MinHeight(0), s.NoShrink(true),
					s.Radius(RadiusCard), s.Overflow(s.Clip),
					s.Background(Raised.Alpha(0.85)),
					s.MarginTop(12), s.MarginBottom(12), s.MarginStart(12),
					s.Dynamic(func() s.Attr {
						if o.Collapsed != nil && o.Collapsed.Get() {
							return s.Of(s.Width(56))
						}
						return s.Of(s.Width(264))
					}),
					shellMotion,
				))
				side.Children(func() {
					if o.Sidebar != nil {
						scroll := ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Padding(10, 10))
						scroll.Children(o.Sidebar)
					}
					if o.SidebarFooter != nil {
						foot := ui.Column().Style(
							s.NoShrink(true), s.Padding(10),
							s.BorderWidth(1, 0, 0, 0), s.BorderColor(LineSoft.Alpha(0.55)),
						)
						foot.Children(o.SidebarFooter)
					}
				})
			}
			if o.Flush {
				content := ui.Column().Style(
					s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip),
				)
				content.Children(func() {
					if o.Content != nil {
						o.Content()
					}
				})
				return
			}
			content := ui.ScrollView().Style(
				s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(SpacePage),
			)
			content.Children(func() {
				if o.Content != nil {
					o.Content()
				}
			})
		})
	})
	return shell
}
