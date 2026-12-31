package md3

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// TextFieldVariant selects the filled or outlined Material 3 text field.
type TextFieldVariant uint8

const (
	TextFieldFilled TextFieldVariant = iota
	TextFieldOutlined
)

// TextFieldOptions configures a Material 3 text field.
type TextFieldOptions struct {
	Variant      TextFieldVariant
	Label        string
	Placeholder  string
	Supporting   string
	LeadingIcon  *ui.SVG
	TrailingIcon *ui.SVG
	Multiline    bool
	Rows         int
	Disabled     bool
	Invalid      bool
	Theme        *Theme
}

// TextFieldElement is a text field with its editable control exposed for
// focus or selection.
type TextFieldElement struct {
	ui.Element
	Input *ui.TextInputElement
	Area  *ui.TextAreaElement
}

// Focus moves keyboard focus into the field.
func (f *TextFieldElement) Focus(opts ...ui.FocusOptions) {
	if f.Input != nil {
		f.Input.Focus(opts...)
	} else if f.Area != nil {
		f.Area.Focus(opts...)
	}
}

// TextField is a filled Material 3 text field.
func TextField(value *ui.Signal[string], opts ...TextFieldOptions) *TextFieldElement {
	return buildField(value, firstFieldOptions(opts))
}

// FilledTextField is a filled Material 3 text field.
func FilledTextField(value *ui.Signal[string], opts ...TextFieldOptions) *TextFieldElement {
	o := firstFieldOptions(opts)
	o.Variant = TextFieldFilled
	return buildField(value, o)
}

// OutlinedTextField is an outlined Material 3 text field.
func OutlinedTextField(value *ui.Signal[string], opts ...TextFieldOptions) *TextFieldElement {
	o := firstFieldOptions(opts)
	o.Variant = TextFieldOutlined
	return buildField(value, o)
}

// TextArea is a multiline filled Material 3 text field.
func TextArea(value *ui.Signal[string], opts ...TextFieldOptions) *TextFieldElement {
	o := firstFieldOptions(opts)
	o.Multiline = true
	return buildField(value, o)
}

// FilledTextArea is a multiline filled text field.
func FilledTextArea(value *ui.Signal[string], opts ...TextFieldOptions) *TextFieldElement {
	o := firstFieldOptions(opts)
	o.Variant = TextFieldFilled
	o.Multiline = true
	return buildField(value, o)
}

// OutlinedTextArea is a multiline outlined text field.
func OutlinedTextArea(value *ui.Signal[string], opts ...TextFieldOptions) *TextFieldElement {
	o := firstFieldOptions(opts)
	o.Variant = TextFieldOutlined
	o.Multiline = true
	return buildField(value, o)
}

func firstFieldOptions(opts []TextFieldOptions) TextFieldOptions {
	if len(opts) > 0 {
		return opts[0]
	}
	return TextFieldOptions{}
}

func fieldVariantTokens(t *Theme, variant TextFieldVariant) TextFieldVariantTokens {
	if variant == TextFieldOutlined {
		return t.Light.Comp.TextField.Outlined
	}
	return t.Light.Comp.TextField.Filled
}

func buildField(value *ui.Signal[string], o TextFieldOptions) *TextFieldElement {
	t := themeOf(o.Theme)
	v := fieldVariantTokens(t, o.Variant)
	outlined := o.Variant == TextFieldOutlined
	state := t.State()
	height := v.Height
	inputText := t.Text(v.InputType)
	labelText := t.Text(v.LabelType)
	floatText := t.Text(v.FloatLabelType)
	supportText := t.Text(v.SupportingType)
	rows := o.Rows
	if rows <= 0 {
		rows = v.DefaultRows
	}
	padX := v.PaddingHorizontal
	hasLabel := o.Label != ""
	iconSpace := v.IconSize + v.IconGap
	leadPad := float32(0)
	if o.LeadingIcon != nil {
		leadPad = iconSpace
	}
	endPad := float32(0)
	if o.TrailingIcon != nil {
		endPad = iconSpace
	}
	startPad := padX + leadPad
	inputStart := startPad
	inputEnd := padX + endPad
	labelStart := startPad

	topPad, bottomPad := v.PaddingTop, v.PaddingBottom
	if o.Multiline {
		topPad, bottomPad = v.MultilinePaddingTop, v.MultilinePaddingBottom
	}
	minHeight := float32(rows)*inputText.Line + topPad + bottomPad
	if minHeight < height {
		minHeight = height
	}
	restTop := (height - labelText.Line) / 2
	floatTop := v.FloatingLabelTop
	if outlined {
		floatTop = -floatText.Line / 2
	}
	iconTop := (height - v.IconSize) / 2
	if o.Multiline {
		iconTop = v.MultilineIconTop
	}

	boxStyle := s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Position(s.Relative),
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Font(FontFamily), s.TextColor(t.Ref(v.Content)),
		stateMotion,
	)
	if o.Multiline {
		boxStyle = s.Of(boxStyle, s.MinHeight(minHeight))
	} else {
		boxStyle = s.Of(boxStyle, s.Height(height))
	}
	radius := t.Shape(v.Shape)
	if outlined {
		boxStyle = s.Of(boxStyle,
			s.Radius(radius),
			s.BorderWidth(v.OutlineWidth), s.BorderColor(t.Ref(v.Outline)),
			s.Background(s.Transparent),
			s.Hover(s.Background(stateColor(t, v.StateLayer, ColorRef{Role: ColorTransparent}, state.Hover)), s.BorderColor(t.Ref(v.StateLayer))),
			s.FocusWithin(s.BorderWidth(v.FocusOutlineWidth), s.BorderColor(t.Ref(v.Caret))),
			s.Invalid(s.BorderColor(t.Ref(v.Error))),
			s.Disabled(
				s.Background(s.Transparent),
				s.BorderWidth(v.OutlineWidth),
				s.BorderColor(t.Ref(v.DisabledOutline)),
			),
		)
	} else {
		boxStyle = s.Of(boxStyle,
			s.Radius(radius, radius, 0, 0),
			s.BorderWidth(0, 0, v.OutlineWidth, 0), s.BorderColor(t.Ref(v.Outline)),
			s.Background(t.Ref(v.Container)),
			s.Hover(
				s.Background(stateColor(t, v.StateLayer, v.Container, state.Hover)),
				s.BorderColor(t.Ref(v.StateLayer)),
			),
			s.FocusWithin(s.BorderWidth(0, 0, v.FocusOutlineWidth, 0), s.BorderColor(t.Ref(v.Caret))),
			s.Invalid(s.BorderColor(t.Ref(v.Error))),
			s.Disabled(
				s.Background(t.Ref(v.DisabledContainer)),
				s.BorderWidth(0, 0, v.OutlineWidth, 0),
				s.BorderColor(t.Ref(v.DisabledOutline)),
			),
		)
	}
	boxStyle = s.Of(boxStyle, s.Cursor(s.CursorText))

	fe := &TextFieldElement{}
	focused := ui.NewSignal(false)
	labelColor := func() s.Color {
		switch {
		case o.Disabled:
			return t.Ref(v.DisabledLabel)
		case o.Invalid:
			return t.Ref(v.Error)
		case focused.Get():
			return t.Ref(v.Caret)
		default:
			return t.Ref(v.Label)
		}
	}
	iconColor := t.Ref(v.Leading)
	trailColor := t.Ref(v.Trailing)
	if o.Disabled {
		iconColor, trailColor = t.Ref(v.DisabledContent), t.Ref(v.DisabledContent)
	} else if o.Invalid {
		iconColor, trailColor = t.Ref(v.Error), t.Ref(v.Error)
	}
	placeholder := func() string {
		if o.Placeholder == "" {
			return ""
		}
		if !hasLabel || o.Multiline || focused.Get() || value.Get() != "" {
			return o.Placeholder
		}
		return ""
	}
	labelForInput := o.Label
	if labelForInput == "" {
		labelForInput = o.Placeholder
	}

	el := ui.Column().BaseStyle(s.Of(s.Width(s.Fill), s.Gap(v.SupportingGap), s.Font(FontFamily)))
	fe.Element = el
	el.Children(func() {
		box := ui.Box().BaseStyle(boxStyle)
		if o.Disabled {
			box.Disabled(true)
		}
		if o.Invalid && !o.Disabled {
			box.Invalid(true)
		}
		box.OnClick(func() {
			if !o.Disabled {
				fe.Focus()
			}
		})
		box.Children(func() {
			base := s.Of(
				s.Width(s.Fill), s.MinWidth(0),
				s.PaddingTop(topPad), s.PaddingBottom(bottomPad),
				s.PaddingStart(inputStart), s.PaddingEnd(inputEnd),
				s.BorderWidth(0), s.Background(s.Transparent),
				t.Text(v.InputType).Attr(),
				s.TextColor(t.Ref(v.Content)),
				s.CaretColor(t.Ref(v.Caret)),
				s.SelectionColor(t.Ref(v.Selection)),
				s.PlaceholderColor(t.Ref(v.Placeholder)),
				s.Disabled(
					s.TextColor(t.Ref(v.DisabledContent)),
					s.PlaceholderColor(t.Ref(v.DisabledContent)),
				),
			)
			if o.Multiline {
				base = s.Of(base, s.MinHeight(minHeight))
				a := ui.TextAreaBase(value)
				fe.Area = a
				a.Label(labelForInput)
				a.BaseStyle(base)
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
				base = s.Of(base, s.Height(height))
				in := ui.TextInputBase(value)
				fe.Input = in
				in.Label(labelForInput)
				in.BaseStyle(base)
				in.FocusRing(false)
				in.Placeholder(placeholder)
				in.OnFocus(func(on bool) { focused.Set(on) })
				if o.Disabled {
					in.Disabled(true)
				}
				if o.Invalid {
					in.Invalid(true)
				}
			}
			if o.LeadingIcon != nil {
				ui.Icon(o.LeadingIcon).Style(
					s.Position(s.Absolute), s.InsetStart(v.IconInset), s.Top(iconTop),
					s.Width(v.IconSize), s.Height(v.IconSize), s.TextColor(iconColor),
				)
			}
			if o.TrailingIcon != nil {
				ui.Icon(o.TrailingIcon).Style(
					s.Position(s.Absolute), s.InsetEnd(v.IconInset), s.Top(iconTop),
					s.Width(v.IconSize), s.Height(v.IconSize), s.TextColor(trailColor),
				)
			}
			if hasLabel {
				lblInset := labelStart
				if outlined {
					lblInset -= v.LabelPaddingHorizontal
				}
				labelStyle := s.Of(
					s.Position(s.Absolute), s.InsetStart(lblInset), s.ZIndex(2), s.NoWrap(true),
					s.Dynamic(func() s.Attr {
						raised := focused.Get() || o.Multiline || value.Get() != ""
						text := labelText
						if raised {
							text = floatText
						}
						top := restTop
						if raised {
							top = floatTop
						}
						attrs := s.Of(text.Attr(), s.Top(top), s.TextColor(labelColor()))
						if outlined {
							attrs = s.Of(attrs, s.Padding(0, v.LabelPaddingHorizontal))
							if raised {
								attrs = s.Of(attrs, s.Background(t.Color(ColorSurface)))
							}
						}
						return attrs
					}),
				)
				lbl := ui.Text(o.Label).Style(labelStyle)
				lbl.Role(ui.RoleNone)
				lbl.OnClick(func() {
					if !o.Disabled {
						fe.Focus()
					}
				})
			}
		})
		if o.Supporting != "" {
			tone := t.Ref(v.Supporting)
			if o.Disabled {
				tone = t.Ref(v.DisabledContent)
			} else if o.Invalid {
				tone = t.Ref(v.Error)
			}
			ui.Text(o.Supporting).Style(
				supportText.Attr(), s.TextColor(tone), s.PaddingStart(padX),
			)
		}
	})
	return fe
}
