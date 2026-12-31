package md3

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// CardVariant selects one of the three Material 3 card types.
type CardVariant uint8

const (
	CardElevated CardVariant = iota
	CardFilled
	CardOutlined
)

// CardOptions configures a Material 3 card.
type CardOptions struct {
	Variant  CardVariant
	Disabled bool
	OnClick  func()
	Theme    *Theme
}

// Card is an elevated Material 3 card. Provide its content as body.
func Card(body func(), opts ...CardOptions) ui.Element {
	return card(body, firstCardOptions(opts))
}

// ElevatedCard is a surface-container-low card at elevation 1.
func ElevatedCard(body func(), opts ...CardOptions) ui.Element {
	o := firstCardOptions(opts)
	o.Variant = CardElevated
	return card(body, o)
}

// FilledCard is a surface-container-highest card at elevation 0.
func FilledCard(body func(), opts ...CardOptions) ui.Element {
	o := firstCardOptions(opts)
	o.Variant = CardFilled
	return card(body, o)
}

// OutlinedCard is a surface card with a 1dp outline-variant border.
func OutlinedCard(body func(), opts ...CardOptions) ui.Element {
	o := firstCardOptions(opts)
	o.Variant = CardOutlined
	return card(body, o)
}

func firstCardOptions(opts []CardOptions) CardOptions {
	if len(opts) > 0 {
		return opts[0]
	}
	return CardOptions{}
}

func cardVariantTokens(t *Theme, variant CardVariant) CardVariantTokens {
	switch variant {
	case CardFilled:
		return t.Light.Comp.Card.Filled
	case CardOutlined:
		return t.Light.Comp.Card.Outlined
	default:
		return t.Light.Comp.Card.Elevated
	}
}

func card(body func(), o CardOptions) ui.Element {
	t := themeOf(o.Theme)
	v := cardVariantTokens(t, o.Variant)
	state := t.State()
	style := s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Start),
		s.Padding(v.Padding), s.Radius(t.Shape(v.Shape)),
		s.BorderWidth(v.OutlineWidth), s.BorderColor(t.Ref(v.OutlineColor)),
		s.Background(t.Ref(v.Container)), s.TextColor(t.Ref(v.Content)),
		s.Disabled(s.Background(t.Ref(v.DisabledContainer)), s.TextColor(t.Ref(v.DisabledContent)), s.BorderColor(t.Ref(v.DisabledOutline)), Elevation(0)),
		stateMotion,
	)
	if v.Elevation > 0 {
		style = s.Of(style, Elevation(v.Elevation))
	}
	var el ui.Element
	if o.OnClick != nil {
		style = s.Of(style,
			s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Start), s.NoShrink(false),
			s.MinHeight(t.Light.Comp.TouchTarget),
			s.Hover(s.Background(stateColor(t, v.StateLayer, v.Container, state.Hover))),
			s.Focused(s.Background(stateColor(t, v.StateLayer, v.Container, state.Focus))),
		)
		if v.HoverElevation != v.Elevation {
			style = s.Of(style, s.Hover(Elevation(v.HoverElevation)))
		}
		if v.HoverElevation != v.Elevation || v.PressedElevation != v.Elevation {
			style = s.Of(style, s.Pressed(Elevation(v.PressedElevation)))
		}
		el = ui.ButtonBase().BaseStyle(style)
		el.FocusRingColor(t.Ref(t.Light.Comp.Focus.Indicator))
		el.FocusRingOffset(t.Light.Comp.Focus.Offset)
		if o.Disabled {
			el.Disabled(true)
		} else {
			el.OnClick(o.OnClick)
		}
	} else {
		el = ui.Column().BaseStyle(style)
		if o.Disabled {
			el.Disabled(true)
		}
	}
	if o.OnClick != nil && !o.Disabled {
		addRipple(el, t.Shape(v.Shape), t.Ref(v.StateLayer), state.Pressed)
	}
	el.Children(func() {
		if body != nil {
			body()
		}
	})
	return el
}
