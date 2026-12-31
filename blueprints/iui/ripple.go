package iui

import (
	"math"
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// Material's ripple: a state-layer circle that grows from the pointer press
// to cover the control, then fades out on release.
const (
	rippleGrowDuration = 225 * time.Millisecond
	rippleFadeDuration = 150 * time.Millisecond
	// ripplePressed is Material's pressed state-layer opacity.
	ripplePressed float32 = 0.10
)

var (
	rippleGrowing = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: rippleGrowDuration, Ease: EaseOut},
		Pose:      true,
	})
	rippleFading = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: rippleFadeDuration},
		Opacity:   true,
	})
)

type rippleState struct {
	X, Y, R float32
	Grown   bool
	Shown   bool
}

// rippleInk is the state-layer ink over a button's fill: its content color
// on filled buttons, and the body ink on neutral ones.
func rippleInk(kind ButtonKind) s.Color {
	switch kind {
	case KindPrimary:
		return PrimaryContent
	case KindDanger:
		return ErrorContent
	default:
		return BaseContent
	}
}

// addRipple overlays Material's ripple on el, clipped to its corner radius.
// The ripple takes ink at opacity, as a state layer over the control's fill.
func addRipple(el ui.Element, radius float32, ink s.Color, opacity float32) ui.Element {
	return addRippleCorners(el, radius, radius, radius, radius, ink, opacity)
}

// addRippleCorners is addRipple for a control whose corners differ, with
// radii in the order s.Radius takes them: top left, top right, bottom right,
// bottom left.
func addRippleCorners(el ui.Element, tl, tr, br, bl float32, ink s.Color, opacity float32) ui.Element {
	el.Style(s.Position(s.Relative))
	c := ui.Current()
	state := ui.NewSignal(rippleState{})
	cancel := func() {}
	ui.OnCleanup(func() { cancel() })
	el.Children(func() {
		ui.Box().Style(s.Of(
			s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
			s.Overflow(s.Clip), s.Radius(tl, tr, br, bl),
		)).Children(func() {
			// The circle is a fixed 2×2 box scaled by the transform to the
			// press's radius and position, so growing and fading move no
			// layout: a press inside a snapping scroll container leaves
			// its scroll position alone.
			ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Left(0), s.Top(0),
				s.Width(2), s.Height(2), s.Radius(1),
				s.Background(ink.Alpha(opacity)),
				s.Dynamic(func() s.Attr {
					r := state.Get()
					st := s.Of(
						s.Pose(s.Transform{X: r.X - 1, Y: r.Y - 1, Scale: 0.01}),
						s.Opacity(0),
					)
					if r.Shown {
						st = s.Of(st, s.Opacity(1))
					} else {
						st = s.Of(st, rippleFading)
					}
					if r.Grown {
						st = s.Of(st, s.Pose(s.Transform{X: r.X - 1, Y: r.Y - 1, Scale: r.R}))
						if r.Shown {
							st = s.Of(st, rippleGrowing)
						}
					}
					return st
				}),
			))
		})
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			b := el.Bounds()
			far := float32(math.Hypot(
				float64(max(ev.X, b.W-ev.X)),
				float64(max(ev.Y, b.H-ev.Y)),
			))
			if far <= 0 {
				far = max(b.W, b.H) / 2
			}
			state.Set(rippleState{X: ev.X, Y: ev.Y, R: far, Shown: true})
			cancel()
			cancel = c.After(time.Millisecond, func() {
				cancel = func() {}
				if r := state.Peek(); r.Shown {
					r.Grown = true
					state.Set(r)
				}
			})
		case ui.PointerRelease, ui.PointerCancel:
			r := state.Peek()
			if !r.Shown {
				return
			}
			r.Shown, r.Grown = false, true
			state.Set(r)
		}
	})
	return el
}
