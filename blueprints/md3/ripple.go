package md3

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
)

var (
	rippleGrowing = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: rippleGrowDuration, Ease: ui.EaseOut},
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

// addRipple overlays the M3 ripple on el, clipped to the control's corner
// radius. The ripple takes the theme's pressed state-layer color and opacity,
// as the component tier defines it.
func addRipple(el ui.Element, radius float32, color s.Color, opacity float32) ui.Element {
	c := ui.Current()
	state := ui.NewSignal(rippleState{})
	cancel := func() {}
	ui.OnCleanup(func() { cancel() })
	el.Children(func() {
		ui.Box().Style(s.Of(
			s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
			s.Overflow(s.Clip), s.Radius(radius),
		)).Children(func() {
			ui.Box().Style(s.Dynamic(func() s.Attr {
				r := state.Get()
				st := s.Of(
					s.Position(s.Absolute),
					s.Left(r.X-r.R), s.Top(r.Y-r.R),
					s.Width(2*r.R), s.Height(2*r.R), s.Radius(r.R),
					s.Background(color.Alpha(opacity)),
					s.Scale(0.01), s.Opacity(0),
				)
				if r.Shown {
					st = s.Of(st, s.Opacity(1))
				} else {
					st = s.Of(st, rippleFading)
				}
				if r.Grown {
					st = s.Of(st, s.Pose(s.Transform{Scale: 1}))
					if r.Shown {
						st = s.Of(st, rippleGrowing)
					}
				}
				return st
			}))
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

// capsuleRadius keeps a full-radius shape's clip radius to the control's
// height, so a circular or pill ripple stays inside the visual container.
func capsuleRadius(radius, height float32) float32 {
	if height <= 0 {
		return radius
	}
	if half := height / 2; radius > half {
		return half
	}
	return radius
}
