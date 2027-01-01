package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// FieldSize is the height tier of a field, matching the button size it sits
// beside. SizeMedium, SizeSmall and SizeXSmall are the tiers.
type FieldSize = ButtonSize

const (
	FieldMedium = SizeMedium
	FieldSmall  = SizeSmall
	FieldXSmall = SizeXSmall
)

// FieldOptions configures a styled text field.
type FieldOptions struct {
	Label       string
	Placeholder string
	Hint        string
	HintTone    Tone
	Size        FieldSize
	Password    bool
	Invalid     bool
	Disabled    bool
}

// FieldElement is a TextField or TextArea, with its editable control exposed
// for focus or selection.
type FieldElement struct {
	ui.Element
	Input *ui.TextInputElement
	Area  *ui.TextAreaElement
}

// Focus moves keyboard focus into the field.
func (f *FieldElement) Focus(opts ...ui.FocusOptions) {
	if f.Input != nil {
		f.Input.Focus(opts...)
	} else if f.Area != nil {
		f.Area.Focus(opts...)
	}
}

// CaretGlideDuration is how long the caret eases to a new position in IUI
// text fields, matching the terminal's animated cursor. Raw ui.TextInput and
// ui.TextArea controls built outside IUI's fields pass it to CaretGlide.
const CaretGlideDuration = 90 * time.Millisecond

type fieldMetrics struct {
	height     float32
	inset      float32
	labelRest  float32
	labelFloat float32
	labelTop   float32
	textTop    float32
	textBottom float32
}

func metricsFor(size FieldSize) fieldMetrics {
	switch size {
	case FieldXSmall:
		return fieldMetrics{38, 11, 12, 9, 4, 15, 3}
	case FieldMedium:
		return fieldMetrics{52, 16, 13.5, 10.5, 7, 21, 7}
	default:
		return fieldMetrics{48, 14, 13, 10, 6, 19, 5}
	}
}

// TextField is a filled well with a floating caption: the console's single
// field shape. At rest the caption sits centered on the value line; on focus,
// or once there is a value, it rises to the top edge.
func TextField(value *ui.Signal[string], opts ...FieldOptions) *FieldElement {
	return buildField(value, firstFieldOptions(opts), false)
}

// TextArea is a multi-line TextField.
func TextArea(value *ui.Signal[string], opts ...FieldOptions) *FieldElement {
	return buildField(value, firstFieldOptions(opts), true)
}

func firstFieldOptions(opts []FieldOptions) FieldOptions {
	if len(opts) > 0 {
		return opts[0]
	}
	return FieldOptions{}
}

func buildField(value *ui.Signal[string], o FieldOptions, area bool) *FieldElement {
	m := metricsFor(o.Size)
	boxStyle := s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Radius(RadiusInput),
		s.BorderWidth(1.5), s.BorderColor(s.Transparent),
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
	hasLabel := o.Label != ""
	focused := ui.NewSignal(false)
	placeholder := func() string {
		if o.Placeholder == "" {
			return ""
		}
		if !hasLabel || area || focused.Get() {
			return o.Placeholder
		}
		return ""
	}
	labelColor := func(focused bool) s.Color {
		switch {
		case o.Invalid:
			return Error
		case focused:
			return Primary
		default:
			return Faint
		}
	}
	el := ui.AnimatedView(fieldAnim, fieldViewTransition).BaseStyle(s.Of(
		s.Width(s.Fill), s.Gap(6), s.Font(FontSans),
	))
	fe := &FieldElement{Element: el}
	el.Children(func() {
		box := ui.Box().BaseStyle(boxStyle)
		if o.Disabled {
			box.Disabled(true)
		}
		box.Children(func() {
			if area {
				a := ui.TextAreaBase(value)
				a.CaretGlide(CaretGlideDuration)
				fe.Area = a
				a.Label(o.Label)
				a.BaseStyle(areaBaseStyle(m, hasLabel))
				a.FocusRing(false)
				a.Placeholder(placeholder)
				a.OnFocus(func(on bool) { focused.Set(on) })
				if o.Disabled {
					a.Disabled(true)
				}
				if o.Invalid {
					a.Invalid(true)
				}
			} else {
				in := ui.TextInputBase(value)
				in.CaretGlide(CaretGlideDuration)
				fe.Input = in
				in.Label(o.Label)
				in.BaseStyle(inputBaseStyle(m, hasLabel))
				in.FocusRing(false)
				in.Placeholder(placeholder)
				in.OnFocus(func(on bool) { focused.Set(on) })
				if o.Password {
					in.Password(true)
				}
				if o.Disabled {
					in.Disabled(true)
				}
				if o.Invalid {
					in.Invalid(true)
				}
			}
			if hasLabel {
				// The caption is laid out at its resting size and scaled
				// down when raised, rather than switching font size, so the
				// morph from the resting line to the top edge is continuous:
				// its top glides (Position) and its glyphs shrink (Pose) on
				// the same curve.
				raisedScale := m.labelFloat / m.labelRest
				restTop := (m.height - m.labelRest*1.2) / 2
				lbl := ui.Text(o.Label).Style(
					FieldLabelStyle,
					s.Position(s.Absolute), s.InsetStart(m.inset), s.ZIndex(2), s.NoWrap(true),
					s.FontSize(m.labelRest), s.LineHeight(1.2), s.Font(FontSans),
					s.Origin(0, 0),
					s.Dynamic(func() s.Attr {
						raised := area || focused.Get() || value.Get() != ""
						c := labelColor(focused.Get())
						if raised {
							return s.Of(
								s.Top(m.labelTop), s.Scale(raisedScale),
								s.FontWeight(s.Semibold), s.LetterSpacing(0.03*m.labelRest),
								s.TextColor(c),
							)
						}
						return s.Of(
							s.Top(restTop), s.Scale(1),
							s.FontWeight(s.Medium), s.LetterSpacing(0),
							s.TextColor(c),
						)
					}),
				)
				lbl.Role(ui.RoleNone)
				lbl.OnClick(func() { fe.Focus() })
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
	return fe
}

func inputBaseStyle(m fieldMetrics, hasLabel bool) s.Attr {
	top, bottom := m.textTop, m.textBottom
	if !hasLabel {
		// A bare field centers its text in the well.
		top = (m.height - 13.5*1.4) / 2
		bottom = top
	}
	return s.Of(
		s.Height(m.height), s.Width(s.Fill), s.MinWidth(0),
		s.PaddingTop(top), s.PaddingBottom(bottom),
		s.PaddingStart(m.inset), s.PaddingEnd(m.inset),
		s.Radius(RadiusInput), s.BorderWidth(0), s.Background(s.Transparent),
		s.Font(FontSans), s.FontSize(FontBodySize), s.LineHeight(1.4),
		s.TextColor(BaseContent), s.CaretColor(Primary), s.CaretWidth(CaretWidth),
		s.SelectionColor(Primary.Alpha(0.30)), s.PlaceholderColor(Faint.Alpha(0.80)),
		s.Disabled(s.TextColor(Dim.Alpha(0.45))),
	)
}

func areaBaseStyle(m fieldMetrics, hasLabel bool) s.Attr {
	top := m.textTop
	if !hasLabel {
		top = m.inset
	}
	return s.Of(
		s.MinHeight(2*m.height), s.Width(s.Fill), s.MinWidth(0),
		s.PaddingTop(top), s.PaddingBottom(10),
		s.PaddingStart(m.inset), s.PaddingEnd(m.inset),
		s.Radius(RadiusInput), s.BorderWidth(0), s.Background(s.Transparent),
		s.Font(FontSans), s.FontSize(FontBodySize), s.LineHeight(1.5),
		s.TextColor(BaseContent), s.CaretColor(Primary), s.CaretWidth(CaretWidth),
		s.SelectionColor(Primary.Alpha(0.30)), s.PlaceholderColor(Faint.Alpha(0.80)),
		s.Disabled(s.TextColor(Dim.Alpha(0.45))),
	)
}

// SearchOptions configures a SearchField.
type SearchOptions struct {
	Placeholder string
	Label       string
	ClearLabel  string
	Size        ButtonSize
	Disabled    bool
}

// SearchElement is a SearchField, with its input exposed for focus.
type SearchElement struct {
	ui.Element
	Input *ui.TextInputElement
}

// Focus moves keyboard focus into the search field.
func (s *SearchElement) Focus(opts ...ui.FocusOptions) {
	if s.Input != nil {
		s.Input.Focus(opts...)
	}
}

// SearchField is the console's capsule search / filter field.
func SearchField(query *ui.Signal[string], opts ...SearchOptions) *SearchElement {
	o := SearchOptions{Placeholder: "Search", Label: "Search", ClearLabel: "Clear search"}
	if len(opts) > 0 {
		o = opts[0]
		if o.ClearLabel == "" {
			o.ClearLabel = "Clear search"
		}
		if o.Label == "" {
			o.Label = o.Placeholder
		}
	}
	height, inset, fontSize := float32(40), float32(14), float32(13)
	if o.Size == SizeSmall {
		height, inset, fontSize = 32, 11, 12
	}
	wrapStyle := s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.MinWidth(0),
		s.Height(height), s.PaddingStart(inset), s.PaddingEnd(inset),
		s.Radius(RadiusCapsule), s.BorderWidth(1.5), s.BorderColor(s.Transparent),
		s.Background(FieldFill),
		s.Hover(s.Background(FieldFillHover)),
		s.FocusWithin(s.Background(FieldFillFocus), s.BorderColor(Primary)),
		s.Disabled(s.Background(FieldFill), s.Cursor(s.CursorDefault)),
	)
	wrap := ui.AnimatedView(fieldAnim, fieldViewTransition).BaseStyle(wrapStyle)
	if o.Disabled {
		wrap.Disabled(true)
	}
	se := &SearchElement{Element: wrap}
	wrap.Children(func() {
		SearchIcon.Element(14).Style(s.TextColor(Faint), s.NoShrink(true))
		in := ui.TextInputBase(query)
		in.CaretGlide(CaretGlideDuration)
		se.Input = in
		in.BaseStyle(s.Of(
			s.Grow(1), s.Height(s.Fill), s.MinWidth(0),
			s.PaddingTop(0), s.PaddingBottom(0), s.PaddingStart(0), s.PaddingEnd(0),
			s.Background(s.Transparent), s.BorderWidth(0),
			s.Font(FontSans), s.FontSize(fontSize), s.LineHeight(1.3),
			s.TextColor(BaseContent), s.CaretColor(Primary), s.CaretWidth(CaretWidth),
			s.SelectionColor(Primary.Alpha(0.30)), s.PlaceholderColor(Faint.Alpha(0.80)),
			s.Disabled(s.TextColor(Dim.Alpha(0.45))),
		))
		in.FocusRing(false)
		in.Search()
		in.Placeholder(o.Placeholder)
		in.Label(o.Label)
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				query.Set("")
				return true
			}
			return false
		})
		if o.Disabled {
			in.Disabled(true)
		}
		ui.Show(func() bool { return query.Get() != "" }, func() {
			clear := ui.ButtonBase().Style(s.Of(
				s.Width(20), s.Height(20), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center), s.Radius(RadiusCapsule),
				s.Background(s.Transparent), s.TextColor(Faint),
				s.Hover(s.Background(Base300.Alpha(0.70)), s.TextColor(BaseContent)),
				buttonMotion,
				s.Enter(s.Opacity(0), s.Scale(0.8)), s.Exit(s.Opacity(0), s.Scale(0.8)),
			)).Label(o.ClearLabel).Tooltip(o.ClearLabel)
			addRipple(clear, RadiusCapsule, BaseContent, ripplePressed)
			clear.OnClick(func() {
				query.Set("")
				in.Focus()
			})
			clear.Children(func() {
				CloseIcon.Element(12)
			})
		})
	})
	wrap.OnClick(func() {
		if !o.Disabled {
			se.Input.Focus()
		}
	})
	return se
}
