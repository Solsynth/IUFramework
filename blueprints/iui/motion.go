package iui

import (
	"time"

	"src.solsynth.dev/islandui/iuf/ui"
)

// IslandUI's easing curves, as CSS's cubic-bezier values.
var (
	EaseOut   = ui.CubicBezier(0.33, 1, 0.68, 1)
	EaseIn    = ui.CubicBezier(0.32, 0, 0.67, 0)
	EaseInOut = ui.CubicBezier(0.65, 0, 0.35, 1)
	EaseBack  = ui.CubicBezier(0.34, 1.56, 0.64, 1)
	// EaseMorph is IslandUI's cubic-bezier(0.2, 0.7, 0.2, 1): the curve
	// for things that change place or size, as a field caption rising, the
	// sidebar rail folding and a region growing.
	EaseMorph = ui.CubicBezier(0.2, 0.7, 0.2, 1)
)

// Duration tokens, matching IslandUI's --duration-fast/base/slow.
const (
	DurationFast = 120 * time.Millisecond
	DurationBase = 180 * time.Millisecond
	DurationSlow = 260 * time.Millisecond
)

// buttonMotion is the default 180 ms ease-out transition of the console.
// Opacity and Pose are part of it so a control entering or leaving fades
// and scales as one.
var buttonMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Colors:    true,
	Opacity:   true,
	Radius:    true,
	Shadow:    true,
	Pose:      true,
})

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

// navAnim is the sidebar rail's fold and its labels' fade: one 220 ms curve
// so the rail edge and the labels disappear together.
var navAnim = ui.Animation{Duration: 220 * time.Millisecond, Ease: EaseMorph}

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
var indicatorAnim = ui.SnappySpring(320 * time.Millisecond)

// noteMotion is the inline note reveal: fade and slide in over 160 ms.
var noteMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 160 * time.Millisecond, Ease: EaseOut},
	Opacity:      true,
	Position:     true,
	ExitDuration: DurationFast,
	ExitEase:     EaseIn,
})

// dialogMotion is the confirmation dialog: a short scale and lift with an
// easeOutBack arrival and a faster ease-in exit.
var dialogMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: EaseBack},
	Opacity:      true,
	Pose:         true,
	ExitDuration: 140 * time.Millisecond,
	ExitEase:     EaseIn,
})

// noticeMotion is the status stack's enter and leave: a short slide and fade.
var noticeMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	ExitDuration: 150 * time.Millisecond,
	ExitEase:     EaseIn,
})

// menuMotion is the IslandUI dropdown entrance: a short fade and scale with
// an easeOutBack settle.
var menuMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: DurationBase, Ease: EaseBack},
	Opacity:      true,
	Pose:         true,
	ExitDuration: DurationFast,
	ExitEase:     EaseIn,
})

// snackbarMotion is IslandUI's floating snackbar show and hide: a 300 ms
// easeOutCubic slide-and-fade in and a 250 ms easeInCubic slide-and-fade out,
// plus smooth vertical repositioning when stacked snackbars enter or leave.
var snackbarMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseOut},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	ExitDuration: 250 * time.Millisecond,
	ExitEase:     EaseIn,
})

// refreshPillMotion animates RefreshableView's floating hover pill, pull
// disc and refreshing spinner indicator.
var refreshPillMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	Colors:       true,
	Shadow:       true,
	ExitDuration: DurationFast,
	ExitEase:     EaseIn,
})
