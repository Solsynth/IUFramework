package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// SelectOptions configures a styled drop-down.
type SelectOptions struct {
	Label       string
	Placeholder string
	Hint        string
	HintTone    Tone
	Size        FieldSize
	Invalid     bool
	Disabled    bool
}

// Select is a drop-down drawn as the same filled, rounded well as TextField:
// a floating caption, the chosen value in the field text style and the
// chevron at the trailing edge. options is a slice, function, signal or memo
// of the values, as with ui.Select.
func Select[V ui.ListValue[string]](selected *ui.Signal[string], options V, opts ...SelectOptions) ui.Element {
	return buildSelect(selected, options, nil, firstSelectOptions(opts))
}

// SelectNamed is Select with display names for its values.
func SelectNamed[V ui.ListValue[string]](selected *ui.Signal[string], options V, name func(string) string, opts ...SelectOptions) ui.Element {
	return buildSelect(selected, options, name, firstSelectOptions(opts))
}

func firstSelectOptions(opts []SelectOptions) SelectOptions {
	if len(opts) > 0 {
		return opts[0]
	}
	return SelectOptions{}
}

func buildSelect[V ui.ListValue[string]](selected *ui.Signal[string], options V, name func(string) string, o SelectOptions) ui.Element {
	m := metricsFor(o.Size)
	hasLabel := o.Label != ""
	focused := ui.NewSignal(false)

	display := name
	if o.Placeholder != "" {
		base := name
		display = func(v string) string {
			if v == "" {
				return o.Placeholder
			}
			if base != nil {
				return base(v)
			}
			return v
		}
	}
	boxStyle := s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Height(m.height),
		s.Radius(RadiusInput), s.BorderWidth(1.5), s.BorderColor(s.Transparent),
		s.Background(FieldFill),
		s.Hover(s.Background(FieldFillHover)),
		s.FocusWithin(s.Background(FieldFillFocus), s.BorderColor(Primary)),
		s.Disabled(s.Background(FieldFill), s.Cursor(s.CursorDefault)),
	)
	if o.Invalid {
		boxStyle = s.Of(boxStyle,
			s.BorderColor(Error),
			s.FocusWithin(s.Background(FieldFillFocus), s.BorderColor(Error)),
		)
	}

	wrap := ui.AnimatedView(fieldAnim, fieldViewTransition).BaseStyle(s.Of(
		s.Width(s.Fill), s.Gap(6), s.Font(FontSans),
	))
	wrap.Children(func() {
		box := ui.Box().BaseStyle(boxStyle)
		if o.Disabled {
			box.Disabled(true)
		}
		box.Children(func() {
			var trigger ui.Element
			if display != nil {
				trigger = ui.SelectNamed(selected, options, display)
			} else {
				trigger = ui.Select(selected, options)
			}
			trigger.Style(s.Of(
				s.Width(s.Fill), s.MinWidth(0), s.Height(m.height),
				s.Radius(RadiusInput), s.BorderWidth(0),
				s.Background(s.Transparent),
				s.Hover(s.Background(s.Transparent)),
				s.Pressed(s.Background(s.Transparent)),
				s.Padding(m.textTop, m.inset, m.textBottom, m.inset),
				s.Font(FontSans), s.FontSize(FontBodySize), s.LineHeight(1.4),
				s.TextColor(BaseContent),
				s.Disabled(s.TextColor(Dim.Alpha(0.45))),
			))
			trigger.OnFocus(func(on bool) { focused.Set(on) })
			trigger.OnChange(func() { wrap.SetChanged() })
			if o.Disabled {
				trigger.Disabled(true)
			}
			if hasLabel {
				trigger.Label(o.Label)
			}
			if hasLabel {
				labelColor := Faint
				if o.Invalid {
					labelColor = Error
				}
				lbl := ui.Text(o.Label).Style(
					FieldLabelStyle,
					s.Position(s.Absolute), s.InsetStart(m.inset), s.ZIndex(2), s.NoWrap(true),
					s.FontSize(m.labelFloat), s.LineHeight(1.2), s.Font(FontSans),
					s.Top(m.labelTop), s.FontWeight(s.Semibold),
					s.LetterSpacing(0.03*m.labelFloat),
					s.Dynamic(func() s.Attr {
						c := labelColor
						if focused.Get() && !o.Invalid {
							c = Primary
						}
						return s.Of(s.TextColor(c))
					}),
				)
				lbl.Role(ui.RoleNone)
			}
		})
		if o.Hint != "" {
			c := Faint
			switch {
			case o.Invalid:
				c = Error
			case o.HintTone == ToneWarning:
				c = Warning
			}
			ui.Text(o.Hint).Style(
				s.Font(FontSans), s.FontSize(11), s.LineHeight(1.4), s.TextColor(c),
			)
		}
	})
	return wrap
}
