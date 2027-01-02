package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// ChatBubbleConnectedRadius is the default soft corner radius (in DIP) used
// on avatar-side corners where consecutive bubbles from the same sender
// connect, matching Telegram's grouped bubble silhouette.
const ChatBubbleConnectedRadius float32 = 6

// ChatBubblePopSpring is the bouncy spring used when a newly arriving chat
// bubble pops into the timeline.
var ChatBubblePopSpring = ui.BouncySpring(380 * time.Millisecond)

// ChatBubbleMorphSpring is the bouncy spring used when a user-sent chat
// bubble morphs from the composer into its position in the timeline.
var ChatBubbleMorphSpring = ui.BouncySpring(420 * time.Millisecond)

// ChatBubbleMotion smoothly morphs a bubble's connected corners when a
// follow-up message from the same sender arrives below it, and fades its
// opacity across sending/sent state transitions.
var ChatBubbleMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Radius:    true,
	Colors:    true,
	Opacity:   true,
})

// ChatBubbleEnterMotion returns a bouncy spring enter transition for a newly
// arriving chat bubble, with an optional stagger delay.
func ChatBubbleEnterMotion(delay time.Duration) s.Attr {
	anim := ChatBubblePopSpring
	anim.Delay = delay
	return ui.Animate(&ui.Transition{
		Animation: anim,
		Colors:    true,
		Opacity:   true,
		Radius:    true,
		Pose:      true,
	})
}

// ChatBubbleMorphMotion returns a bouncy shared-element flight transition
// that morphs a newly sent chat bubble from a matching composer anchor into
// its resting position in the timeline. ScaleContent keeps the bubble's text
// laid out at its final width so lines never re-wrap or flash mid-flight.
func ChatBubbleMorphMotion(matchTag any) s.Attr {
	return ui.Animate(&ui.Transition{
		Animation:    ChatBubbleMorphSpring,
		Match:        matchTag,
		Fly:          true,
		ScaleContent: true,
		Colors:       true,
		Opacity:      true,
		Radius:       true,
		Pose:         true,
	})
}

// ChatBubbleOptions configures a ChatBubble.
type ChatBubbleOptions struct {
	// Own selects the outgoing primary-container surface and ink. When OwnFn is
	// set, OwnFn takes precedence and updates reactively.
	Own   bool
	OwnFn func() bool
	// ConnectsAbove softens the top-left corner when another bubble from the
	// same sender sits directly above this one.
	ConnectsAbove func() bool
	// ConnectsBelow softens the bottom-left corner when another bubble from the
	// same sender sits directly below this one.
	ConnectsBelow func() bool
	// Radius is the corner radius of free corners; 16 when zero.
	Radius float32
	// ConnectedRadius is the corner radius of connected avatar-side corners;
	// ChatBubbleConnectedRadius (6) when zero.
	ConnectedRadius float32
	// MaxWidth caps the bubble width; 580 when zero.
	MaxWidth float32
	// Highlight, when set and true, tints the bubble with ChatBubbleFlashBg
	// and animates with ChatBubbleMotion, as when the timeline jumps to the
	// message.
	Highlight func() bool
}

// ChatBubble is IslandUI's messenger-style chat bubble: shrink-wrapped to its
// content, clipping full-bleed quotes and attachments to its outline, with
// softly rounded connected avatar-side corners that morph smoothly as sender
// groups form.
func ChatBubble(o ChatBubbleOptions, content func()) ui.Element {
	rad := o.Radius
	if rad <= 0 {
		rad = 16
	}
	connRad := o.ConnectedRadius
	if connRad <= 0 {
		connRad = ChatBubbleConnectedRadius
	}
	if connRad > rad {
		connRad = rad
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
			tl = connRad
		}
		bl := rad
		if o.ConnectsBelow != nil && o.ConnectsBelow() {
			bl = connRad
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
		if o.Highlight != nil && o.Highlight() {
			bg = ChatBubbleFlashBg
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
