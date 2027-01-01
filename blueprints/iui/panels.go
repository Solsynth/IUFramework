package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// PanelOptions configures a ConsolePanel.
type PanelOptions struct {
	Title       string
	Description string
	Note        string
	Icon        Icon
	Tone        Tone
	Flush       bool
	Header      func()
	Footer      func()
}

// ConsolePanel is a grouped region of a page: a tonal plate with a caption,
// an optional description and icon, a body, and an optional footer.
func ConsolePanel(o PanelOptions, body func()) ui.Element {
	bg := Base200.Alpha(0.55)
	if o.Tone == ToneDanger {
		bg = Error.Alpha(0.08)
	}
	el := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.Radius(RadiusCard), s.Overflow(s.Clip), s.Background(bg),
		s.Font(FontSans), s.TextColor(BaseContent),
	))
	hasHeader := o.Title != "" || o.Description != "" || o.Note != "" || !o.Icon.empty() || o.Header != nil
	el.Children(func() {
		if hasHeader {
			header := ui.Row().Style(
				s.Direction(s.Horizontal), s.GapX(12), s.GapY(4), s.Wrap(true),
				s.Justify(s.SpaceBetween), s.Padding(16, 20, 6, 20),
			)
			if o.Description != "" {
				header.Style(s.Align(s.Start))
			} else {
				header.Style(s.Align(s.Center))
			}
			header.Children(func() {
				left := ui.Row().Style(s.Gap(12), s.Grow(1), s.MinWidth(0))
				if o.Description != "" {
					left.Style(s.Align(s.Start))
				} else {
					left.Style(s.Align(s.Center))
				}
				left.Children(func() {
					if !o.Icon.empty() {
						tone := o.Tone
						if tone == ToneNeutral {
							tone = TonePrimary
						}
						tile := ui.Box().Style(IconTileStyle(tone))
						tile.Children(func() {
							o.Icon.Element(16)
						})
					}
					copy := ui.Column().Style(s.Grow(1), s.MinWidth(0))
					copy.Children(func() {
						if o.Title != "" || o.Note != "" {
							row := ui.Row().Style(s.GapX(10), s.Wrap(true), s.Align(s.Center))
							row.Children(func() {
								if o.Title != "" {
									ui.Text(o.Title).Style(
										s.FontSize(12.5), s.FontWeight(s.Semibold),
										s.TextColor(BaseContent),
									)
								}
								if o.Note != "" {
									ui.Text(o.Note).Style(
										MonoStyle, s.FontSize(11), s.NoShrink(true),
									)
								}
							})
						}
						if o.Description != "" {
							ui.Text(o.Description).Style(
								s.Font(FontSans), s.FontSize(FontLabelSize),
								s.LineHeight(1.6), s.TextColor(Faint), s.MarginTop(4),
							)
						}
					})
				})
				if o.Header != nil {
					actions := ui.Row().Style(s.GapX(6), s.Wrap(true), s.Align(s.Center), s.Justify(s.End))
					actions.Children(o.Header)
				}
			})
		}
		bodyBox := ui.Column().Style(s.Width(s.Fill))
		if o.Flush {
			if hasHeader {
				bodyBox.Style(s.PaddingBottom(16))
			}
		} else {
			bodyBox.Style(s.Padding(16, 20))
		}
		bodyBox.Children(func() {
			if body != nil {
				body()
			}
		})
		if o.Footer != nil {
			foot := ui.Column().Style(
				s.Width(s.Fill), s.Padding(12, 20), s.Background(Base200.Alpha(0.40)),
			)
			foot.Children(o.Footer)
		}
	})
	return el
}

// PageHeaderOptions configures a PageHeader.
type PageHeaderOptions struct {
	Title       string
	Eyebrow     string
	Description string
	Leading     func()
	Meta        func()
	Actions     func()
}

// PageHeader is the page title block: the only display type on the page.
func PageHeader(o PageHeaderOptions) ui.Element {
	el := ui.Row().BaseStyle(s.Of(
		s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(16), s.Align(s.Start),
		s.Justify(s.SpaceBetween), s.MarginBottom(28), s.Font(FontSans),
	))
	el.Children(func() {
		main := ui.Row().Style(s.Gap(16), s.Align(s.Start), s.MinWidth(0), s.Grow(1))
		main.Children(func() {
			if o.Leading != nil {
				o.Leading()
			}
			col := ui.Column().Style(s.MinWidth(0), s.Grow(1))
			col.Children(func() {
				if o.Eyebrow != "" {
					ui.Text(o.Eyebrow).Style(EyebrowStyle, s.MarginBottom(4))
				}
				ui.Text(o.Title).Style(
					TitleStyle, s.FontSize(26.4), s.LineHeight(1.12),
					s.LetterSpacing(-0.53), s.TextColor(BaseContent),
				)
				if o.Description != "" {
					ui.Text(o.Description).Style(
						VoiceStyle, s.FontSize(13), s.MarginTop(8), s.MaxWidth(460),
					)
				}
				if o.Meta != nil {
					o.Meta()
				}
			})
		})
		if o.Actions != nil {
			actions := ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center))
			actions.Children(o.Actions)
		}
	})
	return el
}

// PageFooter is the quiet close of a page: a copyright line on the left and
// links on the right, under a soft top rule.
func PageFooter(copyright string, links func()) ui.Element {
	el := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.BorderWidth(1, 0, 0, 0), s.BorderColor(LineSoft),
		s.PaddingTop(16), s.Font(FontSans),
	))
	el.Children(func() {
		row := ui.Row().Style(
			s.GapX(16), s.GapY(6), s.Wrap(true), s.Align(s.Center),
			s.Justify(s.SpaceBetween), s.FontSize(FontLabelSize), s.TextColor(Faint),
		)
		row.Children(func() {
			if copyright != "" {
				ui.Text(copyright).Style(s.TextColor(Faint))
			}
			if links != nil {
				l := ui.Row().Style(s.GapX(16), s.GapY(4), s.Wrap(true), s.Align(s.Center), s.MarginStart(s.AutoMargin))
				l.Children(links)
			}
		})
	})
	return el
}

// EmptyStateOptions configures an EmptyState.
type EmptyStateOptions struct {
	Icon   Icon
	Title  string
	Body   string
	Action func()
}

// EmptyState is an invitation: a tinted glyph, a plain sentence about what
// is missing, and the action that fills it.
func EmptyState(o EmptyStateOptions) ui.Element {
	el := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(10),
		s.Padding(28, 20), s.Font(FontSans), s.TextAlign(s.Center),
		ContentMotion, s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0)),
	))
	el.Children(func() {
		if !o.Icon.empty() {
			tile := ui.Box().Style(s.Of(
				s.Width(40), s.Height(40), s.Radius(RadiusCard),
				s.Background(Base300.Alpha(0.60)), s.TextColor(Faint),
				s.Align(s.Center), s.Justify(s.Center),
			))
			tile.Children(func() { o.Icon.Element(18) })
		}
		if o.Title != "" {
			style := s.Of(s.TextColor(Dim), s.FontSize(13), s.FontWeight(s.Semibold), s.LineHeight(1.35))
			if o.Body != "" {
				style = s.Of(s.TextColor(Faint), s.FontSize(FontLabelSize), s.FontWeight(s.Regular))
			}
			ui.Text(o.Title).Style(style)
		}
		if o.Body != "" {
			ui.Text(o.Body).Style(
				s.FontSize(13), s.LineHeight(1.6), s.TextColor(Dim),
				s.MaxWidth(384), s.MarginTop(4),
			)
		}
		if o.Action != nil {
			action := ui.Row().Style(s.Gap(8), s.MarginTop(4), s.Justify(s.Center))
			action.Children(o.Action)
		}
	})
	return el
}
