package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// GroupedListItem is one interactive row inside a GroupedList.
type GroupedListItem struct {
	Icon     Icon
	Title    string
	Subtitle string
	Badge    int
	Trailing func()
	Danger   bool
	Disabled bool
	OnClick  func()
}

// GroupedListOptions configures a GroupedList.
type GroupedListOptions struct {
	// Title is an optional section heading above the group.
	Title string
	// Background overrides the default CardBg tile color.
	Background s.Color
}

// GroupedList renders IslandUI grouped rows: 16 DIP outer corners, 4 DIP
// inner corners, a 2 DIP gap between items, and an optional section title.
func GroupedList(items []GroupedListItem, opts ...GroupedListOptions) ui.Element {
	var o GroupedListOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	bg := CardBg
	if o.Background != (s.Color{}) {
		bg = o.Background
	}
	const (
		outer float32 = 16
		inner float32 = 4
	)

	el := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.Gap(6), s.Font(FontSans),
	))
	el.Children(func() {
		if o.Title != "" {
			ui.Text(o.Title).Style(s.Of(
				s.Font(FontSans), s.FontSize(12), s.FontWeight(s.Semibold),
				s.LetterSpacing(0.2), s.TextColor(Dim), s.Padding(0, 10),
			))
		}
		rows := ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(2)))
		rows.Children(func() {
			n := len(items)
			for i, item := range items {
				it := item
				tl, tr := inner, inner
				bl, br := inner, inner
				if i == 0 {
					tl, tr = outer, outer
				}
				if i == n-1 {
					bl, br = outer, outer
				}
				ink := BaseContent
				if it.Danger {
					ink = Error
				}
				btn := ui.ButtonBase().Label(it.Title).Style(s.Of(
					s.Direction(s.Horizontal), s.Width(s.Fill), s.MinHeight(46),
					s.Padding(10, 16), s.Gap(14),
					s.Align(s.Center), s.Justify(s.SpaceBetween),
					s.Radius(tl, tr, br, bl),
					s.Background(bg), s.TextColor(ink),
					s.Hover(s.Background(CardBgHover)),
					s.Pressed(s.Background(Base300)),
					s.Disabled(s.Opacity(0.5)),
					buttonMotion,
				))
				if !it.Disabled {
					addRippleCorners(btn, tl, tr, br, bl, ink, ripplePressed)
				}
				if it.Disabled {
					btn.Disabled(true)
				}
				if it.OnClick != nil {
					btn.OnClick(it.OnClick)
				}
				btn.Children(func() {
					ui.Row().Style(s.Of(
						s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(14),
						s.Grow(1), s.MinWidth(0),
					)).Children(func() {
						if !it.Icon.empty() {
							ui.Box().Style(s.Of(s.Position(s.Relative), s.NoShrink(true))).Children(func() {
								it.Icon.Element(22).Style(s.TextColor(ink))
								if it.Badge > 0 {
									ui.Box().Style(s.Of(
										s.Position(s.Absolute), s.Top(-4), s.Right(-6),
										s.MinWidth(16), s.Height(16), s.Padding(0, 4),
										s.Radius(RadiusCapsule), s.Background(Error),
										s.Align(s.Center), s.Justify(s.Center),
									)).Children(func() {
										ui.Text(formatBadgeCount(it.Badge)).Style(s.Of(
											s.Font(FontSans), s.FontSize(10), s.FontWeight(s.Bold),
											s.TextColor(ErrorContent), s.NoWrap(true),
										))
									})
								}
							})
						}
						ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
							ui.Text(it.Title).Style(s.Of(
								s.Font(FontSans), s.FontSize(14), s.FontWeight(s.Medium),
								s.TextColor(ink), s.SingleLine(true),
							))
							if it.Subtitle != "" {
								ui.Text(it.Subtitle).Style(s.Of(
									s.Font(FontSans), s.FontSize(12),
									s.TextColor(Dim), s.SingleLine(true),
								))
							}
						})
					})
					if it.Trailing != nil {
						it.Trailing()
					} else {
						ChevronRightIcon.Element(18).Style(s.TextColor(Faint), s.NoShrink(true))
					}
				})
			}
		})
	})
	return el
}

func formatBadgeCount(n int) string {
	if n > 99 {
		return "99+"
	}
	if n <= 0 {
		return ""
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
