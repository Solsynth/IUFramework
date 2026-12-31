package md3

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// ButtonVariant selects one of the five Material 3 button types.
type ButtonVariant uint8

const (
	ButtonFilled ButtonVariant = iota
	ButtonTonal
	ButtonOutlined
	ButtonText
	ButtonElevated
)

// ButtonOptions configures a Material 3 button.
type ButtonOptions struct {
	Variant  ButtonVariant
	Icon     *ui.SVG
	Disabled bool
	Tooltip  string
	OnClick  func()
	Theme    *Theme
}

// Button is a filled Material 3 button. Use one of the named constructors
// when the variant should be explicit.
func Button(label string, opts ...ButtonOptions) ui.Element {
	return button(label, firstButtonOptions(opts), nil)
}

// FilledButton is the highest-emphasis button.
func FilledButton(label string, opts ...ButtonOptions) ui.Element {
	o := firstButtonOptions(opts)
	o.Variant = ButtonFilled
	return button(label, o, nil)
}

// TonalButton is a filled tonal button for a secondary action.
func TonalButton(label string, opts ...ButtonOptions) ui.Element {
	o := firstButtonOptions(opts)
	o.Variant = ButtonTonal
	return button(label, o, nil)
}

// OutlinedButton is the medium-emphasis button with an outline.
func OutlinedButton(label string, opts ...ButtonOptions) ui.Element {
	o := firstButtonOptions(opts)
	o.Variant = ButtonOutlined
	return button(label, o, nil)
}

// TextButton is the lowest-emphasis button.
func TextButton(label string, opts ...ButtonOptions) ui.Element {
	o := firstButtonOptions(opts)
	o.Variant = ButtonText
	return button(label, o, nil)
}

// ElevatedButton is a filled button raised with a level 1 elevation.
func ElevatedButton(label string, opts ...ButtonOptions) ui.Element {
	o := firstButtonOptions(opts)
	o.Variant = ButtonElevated
	return button(label, o, nil)
}

// ButtonWithIcon is a button with a leading icon; it is shorthand for
// ButtonOptions{Icon: icon}.
func ButtonWithIcon(label string, icon *ui.SVG, opts ...ButtonOptions) ui.Element {
	o := firstButtonOptions(opts)
	o.Icon = icon
	return button(label, o, nil)
}

func firstButtonOptions(opts []ButtonOptions) ButtonOptions {
	if len(opts) > 0 {
		return opts[0]
	}
	return ButtonOptions{}
}

func buttonVariantTokens(t *Theme, variant ButtonVariant) ButtonVariantTokens {
	switch variant {
	case ButtonTonal:
		return t.Light.Comp.Button.Tonal
	case ButtonOutlined:
		return t.Light.Comp.Button.Outlined
	case ButtonText:
		return t.Light.Comp.Button.Text
	case ButtonElevated:
		return t.Light.Comp.Button.Elevated
	default:
		return t.Light.Comp.Button.Filled
	}
}

func button(label string, o ButtonOptions, iconOverride *ui.SVG) ui.Element {
	t := themeOf(o.Theme)
	v := buttonVariantTokens(t, o.Variant)
	icon := o.Icon
	if iconOverride != nil {
		icon = iconOverride
	}
	hasIcon := icon != nil
	el := ui.ButtonBase().BaseStyle(buttonStyle(t, v, hasIcon)).Label(label)
	el.FocusRingColor(t.Ref(t.Light.Comp.Focus.Indicator))
	el.FocusRingOffset(t.Light.Comp.Focus.Offset)
	if o.Disabled {
		el.Disabled(true)
	}
	if o.OnClick != nil {
		el.OnClick(o.OnClick)
	}
	if o.Tooltip != "" {
		el.Tooltip(o.Tooltip)
	}
	el.Children(func() {
		if hasIcon {
			ui.Icon(icon).Style(
				s.Width(v.IconSize), s.Height(v.IconSize), s.NoShrink(true),
			)
		}
		if label != "" {
			ui.Text(label).Style(t.Text(v.Label).Attr(), s.NoWrap(true))
		}
	})
	return el
}

func buttonStyle(t *Theme, v ButtonVariantTokens, hasIcon bool) s.Attr {
	state := t.State()
	pad := v.PaddingHorizontal
	if hasIcon {
		pad = v.WithIconPadding
	}
	height := v.Height
	slop := max((t.Light.Comp.TouchTarget-height)/2, 0)
	attr := s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Gap(v.IconGap), s.NoShrink(true),
		s.Height(height), s.MinWidth(height), s.Padding(0, pad),
		s.HitSlop(slop),
		s.Radius(t.Shape(v.Shape)),
		s.BorderWidth(v.OutlineWidth), s.BorderColor(t.Ref(v.OutlineColor)),
		s.Background(t.Ref(v.Container)),
		s.TextColor(t.Ref(v.Content)),
		t.Text(v.Label).Attr(),
		s.NoWrap(true),
		s.Hover(s.Background(stateColor(t, v.StateLayer, v.Container, state.Hover))),
		s.Focused(s.Background(stateColor(t, v.StateLayer, v.Container, state.Focus))),
		s.Pressed(s.Background(stateColor(t, v.StateLayer, v.Container, state.Pressed))),
		s.Disabled(
			s.Background(t.Ref(v.DisabledContainer)),
			s.TextColor(t.Ref(v.DisabledContent)),
			s.BorderColor(t.Ref(v.DisabledOutline)),
			Elevation(0),
		),
		stateMotion,
	)
	if v.Elevation > 0 {
		attr = s.Of(attr, Elevation(v.Elevation))
		if v.HoverElevation != v.Elevation {
			attr = s.Of(attr, s.Hover(s.Background(stateColor(t, v.StateLayer, v.Container, state.Hover)), Elevation(v.HoverElevation)))
		}
		if v.HoverElevation != v.Elevation || v.PressedElevation != v.Elevation {
			attr = s.Of(attr, s.Pressed(s.Background(stateColor(t, v.StateLayer, v.Container, state.Pressed)), Elevation(v.PressedElevation)))
		}
	}
	return attr
}

// IconButtonVariant selects one of the four Material 3 icon button types.
type IconButtonVariant uint8

const (
	IconButtonStandard IconButtonVariant = iota
	IconButtonFilled
	IconButtonTonal
	IconButtonOutlined
)

// IconButtonOptions configures a Material 3 icon button.
type IconButtonOptions struct {
	Variant  IconButtonVariant
	Disabled bool
	Tooltip  string
	OnClick  func()
	Theme    *Theme
}

// IconButton is the standard icon button: a transparent 40dp container with
// a 48dp touch target and an on-surface-variant icon.
func IconButton(label string, icon *ui.SVG, opts ...IconButtonOptions) ui.Element {
	return iconButton(label, icon, firstIconButtonOptions(opts))
}

// FilledIconButton is an icon button filled with the primary color.
func FilledIconButton(label string, icon *ui.SVG, opts ...IconButtonOptions) ui.Element {
	o := firstIconButtonOptions(opts)
	o.Variant = IconButtonFilled
	return iconButton(label, icon, o)
}

// TonalIconButton is an icon button in the secondary container colors.
func TonalIconButton(label string, icon *ui.SVG, opts ...IconButtonOptions) ui.Element {
	o := firstIconButtonOptions(opts)
	o.Variant = IconButtonTonal
	return iconButton(label, icon, o)
}

// OutlinedIconButton is an icon button with a 1dp outline.
func OutlinedIconButton(label string, icon *ui.SVG, opts ...IconButtonOptions) ui.Element {
	o := firstIconButtonOptions(opts)
	o.Variant = IconButtonOutlined
	return iconButton(label, icon, o)
}

func firstIconButtonOptions(opts []IconButtonOptions) IconButtonOptions {
	if len(opts) > 0 {
		return opts[0]
	}
	return IconButtonOptions{}
}

func iconButtonVariantTokens(t *Theme, variant IconButtonVariant) IconButtonVariantTokens {
	switch variant {
	case IconButtonFilled:
		return t.Light.Comp.IconButton.Filled
	case IconButtonTonal:
		return t.Light.Comp.IconButton.Tonal
	case IconButtonOutlined:
		return t.Light.Comp.IconButton.Outlined
	default:
		return t.Light.Comp.IconButton.Standard
	}
}

func iconButton(label string, icon *ui.SVG, o IconButtonOptions) ui.Element {
	t := themeOf(o.Theme)
	v := iconButtonVariantTokens(t, o.Variant)
	state := t.State()
	size := v.Size
	slop := max((t.Light.Comp.TouchTarget-size)/2, 0)
	style := s.Of(
		s.Width(size), s.Height(size), s.MinWidth(size), s.MinHeight(size), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center), s.Padding(0), s.Gap(0),
		s.HitSlop(slop),
		s.Radius(t.Shape(v.Shape)),
		s.BorderWidth(v.OutlineWidth), s.BorderColor(t.Ref(v.OutlineColor)),
		s.Background(t.Ref(v.Container)), s.TextColor(t.Ref(v.Content)),
		s.Hover(s.Background(stateColor(t, v.StateLayer, v.Container, state.Hover))),
		s.Focused(s.Background(stateColor(t, v.StateLayer, v.Container, state.Focus))),
		s.Pressed(s.Background(stateColor(t, v.StateLayer, v.Container, state.Pressed))),
		s.Disabled(
			s.Background(t.Ref(v.DisabledContainer)),
			s.TextColor(t.Ref(v.DisabledContent)),
			s.BorderColor(t.Ref(v.DisabledOutline)),
			Elevation(0),
		),
		stateMotion,
	)
	el := ui.ButtonBase().BaseStyle(style).Label(label)
	el.FocusRingColor(t.Ref(t.Light.Comp.Focus.Indicator))
	el.FocusRingOffset(t.Light.Comp.Focus.Offset)
	if o.Disabled {
		el.Disabled(true)
	}
	if o.OnClick != nil {
		el.OnClick(o.OnClick)
	}
	tip := o.Tooltip
	if tip == "" {
		tip = label
	}
	if tip != "" {
		el.Tooltip(tip)
	}
	el.Children(func() {
		ui.Icon(icon).Style(
			s.Width(v.IconSize), s.Height(v.IconSize), s.NoShrink(true),
		)
	})
	return el
}
