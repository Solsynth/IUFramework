package iui

import (
	"time"

	"src.solsynth.dev/islandui/iuf/ui"
)

// IslandUI's easing curves, tuned for a crisp, fast-out / smooth-decelerate feel.
var (
	EaseOut   = ui.CubicBezier(0.22, 1, 0.36, 1)
	EaseIn    = ui.CubicBezier(0.4, 0, 1, 1)
	EaseInOut = ui.CubicBezier(0.45, 0, 0.2, 1)
	EaseBack  = ui.CubicBezier(0.22, 1.28, 0.36, 1)
	// EaseMorph is IslandUI's cubic-bezier(0.2, 0.72, 0.2, 1): a crisp
	// fast-launch, silky-settle curve for elements changing place or size,
	// such as a field caption rising, the sidebar rail folding, a detail
	// pane opening, or a collapsible region expanding.
	EaseMorph = ui.CubicBezier(0.2, 0.72, 0.2, 1)
)

// Duration tokens, matching IslandUI's --duration-fast/base/slow.
const (
	DurationFast = 120 * time.Millisecond
	DurationBase = 180 * time.Millisecond
	DurationSlow = 240 * time.Millisecond
)

// ButtonMotion is the default 180 ms crisp ease-out transition for buttons
// and interactive controls. Opacity and Pose are included so controls
// entering, leaving, or scaling on press animate as one.
var ButtonMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Colors:    true,
	Opacity:   true,
	Radius:    true,
	Shadow:    true,
	Pose:      true,
})

// CardMotion animates interactive cards, tiles, and list rows on hover,
// press, or selection change.
var CardMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Colors:    true,
	Shadow:    true,
	Radius:    true,
	Pose:      true,
})

// ContentMotion fades and gently lifts content regions when swapping between
// loading, empty, error, and loaded states or switching tabs.
var ContentMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Opacity:      true,
	Pose:         true,
	ExitDuration: DurationFast,
	ExitEase:     EaseIn,
})

// FloatMotion animates floating controls, badges, popovers, and overlays
// entering, leaving, or repositioning.
var FloatMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	Colors:       true,
	Shadow:       true,
	ExitDuration: DurationFast,
	ExitEase:     EaseIn,
})

// HeaderMotion animates floating headers and chrome morphing between flat
// and elevated pill states.
var HeaderMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Colors:       true,
	Radius:       true,
	Shadow:       true,
	Opacity:      true,
	Pose:         true,
	ExitDuration: DurationFast,
	ExitEase:     EaseIn,
})

// CollapseMotion animates expandable/collapsible panels and disclosures
// smoothly along EaseMorph.
var CollapseMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: DurationSlow, Ease: EaseMorph},
	Height:       true,
	Opacity:      true,
	Pose:         true,
	ExitDuration: DurationBase,
	ExitEase:     EaseIn,
})

// PaneMotion animates split-view detail panes and resizable panels along
// EaseMorph.
var PaneMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: DurationSlow, Ease: EaseMorph},
	Width:     true,
	Opacity:   true,
})

// DrawerMotion slides a modal navigation drawer in from its window edge along
// EaseMorph and back out cleanly on dismiss.
var DrawerMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: DurationSlow, Ease: EaseMorph},
	Pose:         true,
	Opacity:      true,
	ExitDuration: DurationBase,
	ExitEase:     EaseIn,
})

var buttonMotion = ButtonMotion

// fieldAnim is the field's change of state: the floating caption's rise and
// the well's fill and ring, over 160 ms along the morph curve.
var fieldAnim = ui.Animation{Duration: 160 * time.Millisecond, Ease: EaseMorph}

// fieldViewTransition scopes fieldAnim over a whole field: the caption's
// place (Position) and size change (Pose scale), its color, and the well's
// fill, border and any shadow move as one.
var fieldViewTransition = ui.Transition{
	Animation: fieldAnim,
	Colors:    true,
	Opacity:   true,
	Radius:    true,
	Shadow:    true,
	Pose:      true,
	Position:  true,
}

// navAnim is the sidebar rail's fold and its labels' fade: one 200 ms curve
// so the rail edge and the labels disappear together.
var navAnim = ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseMorph}

// navViewTransition scopes navAnim over the sidebar list. It leaves Size
// out: the rail's width layout already drives each child's width every
// frame, so a size track on a label would only lag behind the rail.
var navViewTransition = ui.Transition{
	Animation: navAnim,
	Colors:    true,
	Opacity:   true,
	Radius:    true,
	Shadow:    true,
	Pose:      true,
	Position:  true,
}

// shellMotion animates the sidebar rail width along navAnim.
var shellMotion = ui.Animate(&ui.Transition{
	Animation: navAnim,
	Width:     true,
})

// indicatorAnim flies a selection pill from one tab to another, as Flutter's
// Hero does for a shared element. The spring is crisp enough to read as a
// single movement, not a bounce.
var indicatorAnim = ui.SnappySpring(280 * time.Millisecond)

// HeroMotion times a shared-element flight, as a thumbnail flying into a
// Lightbox: the same crisp spring as a selection pill's move.
var HeroMotion = indicatorAnim

// noteMotion is the inline note reveal: fade and slide in over 160 ms.
var noteMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 160 * time.Millisecond, Ease: EaseOut},
	Opacity:      true,
	Position:     true,
	ExitDuration: DurationFast,
	ExitEase:     EaseIn,
})

// dialogMotion is the confirmation dialog: a short scale and lift with a
// subtle EaseBack arrival and a crisp ease-in exit.
var dialogMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: EaseBack},
	Opacity:      true,
	Pose:         true,
	ExitDuration: 130 * time.Millisecond,
	ExitEase:     EaseIn,
})

// noticeMotion is the status stack's enter and leave: a short slide and fade.
var noticeMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	ExitDuration: 130 * time.Millisecond,
	ExitEase:     EaseIn,
})

// menuMotion is the IslandUI dropdown entrance: a short fade and scale with
// a subtle EaseBack settle.
var menuMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: DurationBase, Ease: EaseBack},
	Opacity:      true,
	Pose:         true,
	ExitDuration: 110 * time.Millisecond,
	ExitEase:     EaseIn,
})

// snackbarMotion is IslandUI's floating snackbar show and hide: a 240 ms
// crisp ease-out slide-and-fade in and a 180 ms ease-in slide-and-fade out,
// plus smooth vertical repositioning when stacked snackbars enter or leave.
var snackbarMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: DurationSlow, Ease: EaseOut},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	ExitDuration: DurationBase,
	ExitEase:     EaseIn,
})

// refreshPillMotion animates RefreshableView's floating hover pill, pull
// disc and refreshing spinner indicator.
var refreshPillMotion = FloatMotion
