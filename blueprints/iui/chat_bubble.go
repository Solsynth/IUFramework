package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// ChatBubbleMotion smoothly morphs a bubble's connected corners when a
// follow-up message from the same sender arrives below it.
var ChatBubbleMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Radius:    true,
	Colors:    true,
})

// ChatBubbleOptions configures a ChatBubble.
type ChatBubbleOptions struct {
	// Own selects the outgoing primary-container surface and ink. When OwnFn is
	// set, OwnFn takes precedence and updates reactively.
	Own   bool
	OwnFn func() bool
	// ConnectsAbove squares the top-left corner when another bubble from the
	// same sender sits directly above this one.
	ConnectsAbove func() bool
	// ConnectsBelow squares the bottom-left corner when another bubble from the
	// same sender sits directly below this one.
	ConnectsBelow func() bool
	// Radius is the corner radius of free corners; 16 when zero.
	Radius float32
	// MaxWidth caps the bubble width; 580 when zero.
	MaxWidth float32
}

// ChatBubble is IslandUI's messenger-style chat bubble: shrink-wrapped to its
// content, clipping full-bleed quotes and attachments to its outline, with
// connected avatar-side corners that morph smoothly as sender groups form.
func ChatBubble(o ChatBubbleOptions, content func()) ui.Element {
	rad := o.Radius
	if rad <= 0 {
		rad = 16
	}
	maxW := o.MaxWidth
	if maxW <= 0 {
		maxW = 580
	}
	el := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fit), s.MaxWidth(maxW), s.MinWidth(0),
		s.Overflow(s.Clip),
		ChatBubbleMotion,
	)).Style(s.Dynamic(func() s.Attr {
		tl := rad
		if o.ConnectsAbove != nil && o.ConnectsAbove() {
			tl = 0
		}
		bl := rad
		if o.ConnectsBelow != nil && o.ConnectsBelow() {
			bl = 0
		}
		own := o.Own
		if o.OwnFn != nil {
			own = o.OwnFn()
		}
		bg := ChatBubbleBg
		ink := BaseContent
		if own {
			bg = ChatBubbleOwnBg
			ink = ChatBubbleOwnInk
		}
		return s.Of(
			s.Radius(tl, rad, rad, bl),
			s.Background(bg),
			s.TextColor(ink),
		)
	}))
	if content != nil {
		el.Children(content)
	}
	return el
}
