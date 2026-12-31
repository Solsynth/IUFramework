package ui

import "math"

// Easing presets, after CSS's and easings.net's standard curves. Each
// takes the fraction of an animation's duration run, from 0 to 1, and
// returns how far the value has gone: from 0 to 1, but for the Back
// curves, which overshoot and come back. Give one to an Animation's
// Ease, to a Keyframe's Ease, or to a Tween's.
//
//	fade := ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOutCubic}
//	pop := ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.EaseOutBack}
//
// EaseIn, EaseOut and EaseInOut are cubics; EaseInCubic, EaseOutCubic and
// EaseInOutCubic name them for a set that spells each power out.
func EaseInCubic(t float32) float32    { return EaseIn(t) }
func EaseOutCubic(t float32) float32   { return EaseOut(t) }
func EaseInOutCubic(t float32) float32 { return EaseInOut(t) }

// Sine curves.
func EaseInSine(t float32) float32 {
	return 1 - float32(math.Cos(float64(t)*math.Pi/2))
}

func EaseOutSine(t float32) float32 {
	return float32(math.Sin(float64(t) * math.Pi / 2))
}

func EaseInOutSine(t float32) float32 {
	return float32(-(math.Cos(math.Pi*float64(t)) - 1) / 2)
}

// Quadratic curves.
func EaseInQuad(t float32) float32 { return t * t }

func EaseOutQuad(t float32) float32 {
	u := 1 - t
	return 1 - u*u
}

func EaseInOutQuad(t float32) float32 {
	if t < 0.5 {
		return 2 * t * t
	}
	u := 1 - t
	return 1 - 2*u*u
}

// Quartic curves.
func EaseInQuart(t float32) float32 { return t * t * t * t }

func EaseOutQuart(t float32) float32 {
	u := 1 - t
	return 1 - u*u*u*u
}

func EaseInOutQuart(t float32) float32 {
	if t < 0.5 {
		return 8 * t * t * t * t
	}
	u := 1 - t
	return 1 - 8*u*u*u*u
}

// Quintic curves.
func EaseInQuint(t float32) float32 { return t * t * t * t * t }

func EaseOutQuint(t float32) float32 {
	u := 1 - t
	return 1 - u*u*u*u*u
}

func EaseInOutQuint(t float32) float32 {
	if t < 0.5 {
		return 16 * t * t * t * t * t
	}
	u := 1 - t
	return 1 - 16*u*u*u*u*u
}

// Exponential curves.
func EaseInExpo(t float32) float32 {
	if t <= 0 {
		return 0
	}
	return float32(math.Exp2(10*float64(t) - 10))
}

func EaseOutExpo(t float32) float32 {
	if t >= 1 {
		return 1
	}
	return 1 - float32(math.Exp2(-10*float64(t)))
}

func EaseInOutExpo(t float32) float32 {
	switch {
	case t <= 0:
		return 0
	case t >= 1:
		return 1
	case t < 0.5:
		return float32(math.Exp2(20*float64(t)-10)) / 2
	}
	return float32(2-math.Exp2(-20*float64(t)+10)) / 2
}

// Circular curves.
func EaseInCirc(t float32) float32 {
	return 1 - float32(math.Sqrt(math.Max(0, 1-float64(t*t))))
}

func EaseOutCirc(t float32) float32 {
	u := float64(t - 1)
	return float32(math.Sqrt(math.Max(0, 1-u*u)))
}

func EaseInOutCirc(t float32) float32 {
	if t < 0.5 {
		t2 := float64(t)
		return float32((1 - math.Sqrt(math.Max(0, 1-4*t2*t2))) / 2)
	}
	t2 := float64(2 - 2*t)
	return float32((math.Sqrt(math.Max(0, 1-t2*t2)) + 1) / 2)
}

// Back curves, which first pull back past their start (ease in) or
// overshoot past their end and come back (ease out): a slight anticipation
// or a pop.
const (
	backC1 = 1.70158
	backC3 = backC1 + 1
)

func EaseInBack(t float32) float32 {
	return backC3*t*t*t - backC1*t*t
}

func EaseOutBack(t float32) float32 {
	u := t - 1
	return 1 + backC3*u*u*u + backC1*u*u
}

func EaseInOutBack(t float32) float32 {
	const c2 = backC1 * 1.525
	if t < 0.5 {
		u := 2 * t
		return (u * u * ((c2+1)*u - c2)) / 2
	}
	u := 2*t - 2
	return (u*u*((c2+1)*u+c2) + 2) / 2
}

// Material Design 3 easing curves, from
// https://m3.material.io/styles/motion/easing-and-duration/applying-easing-duration.
// Recommended pairings: begin and end on screen with EaseM3Standard (500 ms),
// enter with EaseM3EmphasizedDecelerate (400 ms), exit with
// EaseM3EmphasizedAccelerate (200 ms).
func EaseM3Standard(t float32) float32 {
	return solveCubicBezier(0.2, 0, 0, 1, t)
}

func EaseM3StandardDecelerate(t float32) float32 {
	return solveCubicBezier(0, 0, 0, 1, t)
}

func EaseM3StandardAccelerate(t float32) float32 {
	return solveCubicBezier(0.3, 0, 1, 1, t)
}

func EaseM3EmphasizedDecelerate(t float32) float32 {
	return solveCubicBezier(0.05, 0.7, 0.1, 1, t)
}

func EaseM3EmphasizedAccelerate(t float32) float32 {
	return solveCubicBezier(0.3, 0, 0.8, 0.15, t)
}

// IBM Carbon Design System easing curves, from
// https://www.carbondesignsystem.com/building-blocks/foundations/motion/overview.
// Productive curves are crisp and utilitarian (dense UI, tables, toggles);
// Expressive curves are slower and more dramatic (modals, hero entrances).
func EaseCarbonProductiveStandard(t float32) float32 {
	return solveCubicBezier(0.2, 0, 0.38, 0.9, t)
}

func EaseCarbonProductiveEntrance(t float32) float32 {
	return solveCubicBezier(0, 0, 0.38, 0.9, t)
}

func EaseCarbonProductiveExit(t float32) float32 {
	return solveCubicBezier(0.2, 0, 1, 0.9, t)
}

func EaseCarbonExpressiveStandard(t float32) float32 {
	return solveCubicBezier(0.4, 0.14, 0.3, 1, t)
}

func EaseCarbonExpressiveEntrance(t float32) float32 {
	return solveCubicBezier(0, 0, 0.3, 1, t)
}

func EaseCarbonExpressiveExit(t float32) float32 {
	return solveCubicBezier(0.4, 0.14, 1, 1, t)
}
