package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// shellMotion animates the sidebar's rail width; its labels leave at once
// and the rail's contents reflow at each frame.
var shellMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Width:     true,
})

// navLabelMotion fades a sidebar label as the rail collapses and expands.
var navLabelMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: EaseOut},
	Opacity:   true,
})

// SideNavItem is one row in a SideNav.
type SideNavItem struct {
	Key    string
	Label  string
	Icon   *ui.SVG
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
	nav := ui.Column().BaseStyle(s.Of(
		s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Gap(4), s.Font(FontSans), s.Justify(s.Start),
	))
	nav.Children(func() {
		list := ui.Column().Style(s.Gap(2), s.MinWidth(0))
		list.Children(func() {
			for _, item := range items {
				it := item
				row := ui.ButtonBase().Label(it.Label).Style(s.Of(
					s.Width(s.Fill), s.MinHeight(40), s.Direction(s.Horizontal),
					s.Align(s.Center), s.Gap(10),
					s.Padding(8, 12), s.Radius(RadiusControl),
					s.Font(FontSans), s.FontSize(13), s.FontWeight(s.Medium), s.LineHeight(1.3),
					s.Background(s.Transparent), s.TextColor(Dim),
					s.Hover(s.Background(RaisedHover), s.TextColor(BaseContent)),
					s.Dynamic(func() s.Attr {
						if collapsed() {
							return s.Of(s.Justify(s.Center), s.PaddingStart(0), s.PaddingEnd(0), s.Gap(0))
						}
						return s.Of(s.Justify(s.Start))
					}),
					s.When(it.Active, s.Of(
						s.Background(Tint), s.TextColor(BaseContent), s.FontWeight(s.Semibold),
					)),
					buttonMotion,
				))
				if onSelect != nil {
					row.OnClick(func() { onSelect(it) })
				}
				row.Children(func() {
					if it.Icon != nil {
						icon := Faint
						if it.Active {
							icon = Primary
						}
						ui.Icon(it.Icon).Style(
							s.Width(16), s.Height(16), s.NoShrink(true),
							s.TextColor(icon),
						)
					}
					ui.Show(func() bool { return !collapsed() }, func() {
						ui.Text(it.Label).Style(
							s.MinWidth(0), s.NoWrap(true), s.MaxLines(1),
							navLabelMotion, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
						)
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
