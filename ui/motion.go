package ui

import (
	"math"
	"time"
)

// Animation says how a value goes to a new target: along an easing curve
// for Duration, or, when Duration is zero, with a spring, which keeps the
// value's velocity when the target changes again on the way. The zero
// Animation is Smooth's spring:
//
//	hover := &ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}}
//	lift := &ui.Transition{Animation: ui.Snappy}
type Animation struct {
	// Duration and Ease make a curve: Ease, EaseOut when nil, over
	// Duration.
	Duration time.Duration
	Ease     Easing
	// Spring is the spring of an Animation without a Duration.
	Spring SpringOptions
	// Delay is how long a value keeps going as it was after its target
	// changes, before it heads for the new one.
	Delay time.Duration
	// NonMotion says that an animated value (NewAnimated, AnimateTo)
	// moves nothing on screen, as an opacity or a crossfade: it still
	// animates while the desktop asks for less motion, where other values
	// go to their targets at once. Leave it off for a position, a size, a
	// scale or a scroll. A Transition knows what it moves, and does not
	// read it.
	NonMotion bool
	// Oklab mixes colors on the way in Oklab rather than sRGB: the
	// midpoints of two saturated colors keep their lightness and
	// saturation rather than going through a dull, darker middle.
	Oklab bool
}

// Springs that settle without bouncing, with a little bounce, and with a
// visible one, as SwiftUI's of the same names; Smooth is the zero
// Animation's.
var (
	Smooth = Animation{Spring: SpringOptions{Duration: defaultSpringDuration}}
	Snappy = Animation{Spring: SpringOptions{Duration: defaultSpringDuration, Bounce: 0.15}}
	Bouncy = Animation{Spring: SpringOptions{Duration: defaultSpringDuration, Bounce: 0.3}}
)

const (
	defaultSpringDuration = 500 * time.Millisecond
	snappyBounce          = 0.15
	bouncyBounce          = 0.3
)

// SmoothSpring returns a critically damped spring (no overshoot) with the
// given period, mirroring SwiftUI's .smooth(duration:extraBounce:). A zero
// duration uses the 500 ms default. Optional extraBounce is added to 0.
func SmoothSpring(duration time.Duration, extraBounce ...float64) Animation {
	return springPreset(duration, 0, extraBounce)
}

// SnappySpring returns a crisp spring (base bounce 0.15) with the given
// period, mirroring SwiftUI's .snappy(duration:extraBounce:). A zero
// duration uses the 500 ms default. Optional extraBounce is added to 0.15.
func SnappySpring(duration time.Duration, extraBounce ...float64) Animation {
	return springPreset(duration, snappyBounce, extraBounce)
}

// BouncySpring returns a playful spring (base bounce 0.3) with the given
// period, mirroring SwiftUI's .bouncy(duration:extraBounce:). A zero
// duration uses the 500 ms default. Optional extraBounce is added to 0.3.
func BouncySpring(duration time.Duration, extraBounce ...float64) Animation {
	return springPreset(duration, bouncyBounce, extraBounce)
}

func springPreset(duration time.Duration, baseBounce float64, extraBounce []float64) Animation {
	if len(extraBounce) > 1 {
		panic("ui: spring preset takes at most one extraBounce")
	}
	if duration == 0 {
		duration = defaultSpringDuration
	}
	bounce := baseBounce
	if len(extraBounce) == 1 {
		bounce += extraBounce[0]
	}
	a := Animation{Spring: SpringOptions{Duration: duration, Bounce: bounce}}
	a.Spring.physics() // validate duration and bounce now
	return a
}

// SpringResponse returns a spring configured with Apple's classic
// response and dampingFraction parameters: response is the approximate
// duration of one oscillation in seconds, and dampingFraction is 1.0 for
// critical damping (no bounce), < 1.0 for underdamped (bouncy), or > 1.0
// for overdamped.
func SpringResponse(response, dampingFraction float64) Animation {
	finiteMotion("spring", response, dampingFraction)
	if response <= 0 || dampingFraction <= 0 {
		panic("ui: SpringResponse requires positive response and dampingFraction")
	}
	d := time.Duration(response * float64(time.Second))
	var bounce float64
	if dampingFraction <= 1 {
		bounce = 1 - dampingFraction
	} else {
		bounce = 1/dampingFraction - 1
	}
	a := Animation{Spring: SpringOptions{Duration: d, Bounce: bounce}}
	a.Spring.physics()
	return a
}

// scaleAnimationSpeed returns a scaled by speed (> 0): speed 2 runs twice
// as fast (half the duration/period), speed 0.5 runs half as fast.
func scaleAnimationSpeed(a Animation, speed float64) Animation {
	if speed <= 0 || speed == 1 {
		return a
	}
	if a.Delay > 0 {
		a.Delay = time.Duration(float64(a.Delay) / speed)
	}
	if a.Duration > 0 {
		a.Duration = max(time.Nanosecond, time.Duration(float64(a.Duration)/speed))
		return a
	}
	if a.Spring.Stiffness != 0 || a.Spring.Damping != 0 {
		k := a.Spring.Stiffness
		if k == 0 {
			k = 170
		}
		c := a.Spring.Damping
		if c == 0 {
			c = 26
		}
		a.Spring.Stiffness = k * speed * speed
		a.Spring.Damping = c * speed
		return a
	}
	d := a.Spring.Duration
	if d == 0 {
		d = defaultSpringDuration
	}
	a.Spring.Duration = max(time.Nanosecond, time.Duration(float64(d)/speed))
	return a
}

// SpringOptions describe a spring, as one perceives it or physically.
//
// Duration and Bounce describe it as SwiftUI and Motion do: Duration is
// the spring's period (500 ms when zero), the time one swing would take
// undamped, and not the time it takes to come to rest, nor a curve's
// duration: with Bounce 0 it covers 95% of its way in about three
// quarters of Duration and rests after about one and a half
// (SettleTime). Bounce is how much it overshoots, from 0, settling
// without overshooting, toward 1, bouncing for ever; below 0 it arrives
// more slowly still.
//
// Mass, Stiffness and Damping describe it physically instead, as react
// spring does (1, 170 and 26 when zero), when Stiffness or Damping is set;
// setting them with Duration or Bounce panics.
//
// Precision is how close to its target a value rests there, in the units
// of what moves (colors and opacity from 0 to 1, lengths in DIPs, angles
// in degrees): 0.001 when zero.
//
// Velocity is how fast an animated value (Animated.Animate) sets off
// toward a new target, in its units per second, in place of the speed it
// has: a fling's, as Project tells where it comes to rest. A Transition's
// spring keeps the speed of what it moves, and does not read it.
type SpringOptions struct {
	// Duration is the spring's period, as SwiftUI's duration: not how
	// long it takes to rest (see SettleTime).
	Duration                 time.Duration
	Bounce                   float64
	Mass, Stiffness, Damping float64
	Precision                float64
	Velocity                 float32
}

// physics returns the mass, stiffness and damping of o, and the precision.
func (o SpringOptions) physics() (m, k, c, eps float64) {
	finiteMotion("spring", o.Bounce, o.Mass, o.Stiffness, o.Damping, o.Precision, float64(o.Velocity))
	if o.Mass < 0 || o.Stiffness < 0 || o.Damping < 0 || o.Precision < 0 || o.Duration < 0 {
		panic("ui: spring options must not be negative")
	}
	m, eps = o.Mass, o.Precision
	if m == 0 {
		m = 1
	}
	if eps == 0 {
		eps = 0.001
	}
	if o.Stiffness != 0 || o.Damping != 0 {
		if o.Duration != 0 || o.Bounce != 0 {
			panic("ui: a spring takes Duration and Bounce or Stiffness and Damping, not both")
		}
		k, c = o.Stiffness, o.Damping
		if k == 0 {
			k = 170
		}
		if c == 0 {
			c = 26
		}
	} else {
		if o.Bounce <= -1 || o.Bounce >= 1 {
			panic("ui: spring Bounce must be between -1 and 1")
		}
		d := o.Duration
		if d == 0 {
			d = defaultSpringDuration
		}
		// SwiftUI's: the period of the undamped spring is Duration, and
		// the damping ratio 1 - Bounce, or 1 / (1 + Bounce) below 0.
		w := 2 * math.Pi / d.Seconds()
		ratio := 1 - o.Bounce
		if o.Bounce < 0 {
			ratio = 1 / (1 + o.Bounce)
		}
		k, c = w*w*m, 2*ratio*w*m
	}
	if w, a := k/m, c/m; math.IsInf(w, 0) || math.IsInf(a, 0) || w == 0 || a == 0 || math.IsNaN(w) || math.IsNaN(a) {
		panic("ui: spring options exceed numerical range")
	}
	return m, k, c, eps
}

// Progress returns where a spring of o going from 0 to 1 is after t: 0
// at its start, past 1 where it overshoots, 1 once it rests. It follows
// the path of the values transitions move, for values that time sets
// rather than a target, as a video's frames do.
func (o SpringOptions) Progress(t time.Duration) float64 {
	m, k, c, _ := o.physics()
	if t <= 0 {
		return 0
	}
	x, _ := solveSpring(-1, 0, m, k, c, t.Seconds())
	return 1 + x
}

// SettleTime returns how long a spring of o going from 0 to 1 takes to
// come to rest: within Precision of 1, and as slow as that, to the
// millisecond, at most a minute.
func (o SpringOptions) SettleTime() time.Duration {
	m, k, c, eps := o.physics()
	x, v := -1.0, 0.0
	const step = time.Millisecond
	for t := step; t <= time.Minute; t += step {
		x, v = solveSpring(x, v, m, k, c, step.Seconds())
		if math.Abs(x) <= eps && math.Abs(v) <= eps*math.Sqrt(k/m) {
			return t
		}
	}
	return time.Minute
}

// finiteMotion panics unless the values of what are finite.
func finiteMotion(what string, v ...float64) {
	for _, n := range v {
		if math.IsNaN(n) || math.IsInf(n, 0) {
			panic("ui: " + what + " values must be finite")
		}
	}
}

// solveSpring returns where a damped spring at x from its rest, going at
// v, is after dt, and its velocity there, solved analytically, so that
// frames, however far apart, follow the same path.
func solveSpring(x, v, m, k, c, dt float64) (float64, float64) {
	if x == 0 && v == 0 {
		return 0, 0
	}
	w := math.Sqrt(k / m)
	a := (c / m) / 2
	switch d := a*a - w*w; {
	case math.Abs(d) < 1e-8*w*w:
		b := v + a*x
		decay := math.Exp(-a * dt)
		return (x + b*dt) * decay, (v - a*b*dt) * decay
	case d < 0:
		f := math.Sqrt(-d)
		sn, cs := math.Sincos(f * dt)
		b := (v + a*x) / f
		decay := math.Exp(-a * dt)
		y := x*cs + b*sn
		return y * decay, (f*(-x*sn+b*cs) - a*y) * decay
	default:
		f := math.Sqrt(d)
		r1 := -w * w / (a + f)
		r2 := -a - f
		c1 := (v - r2*x) / (r1 - r2)
		c2 := x - c1
		u, z := c1*math.Exp(r1*dt), c2*math.Exp(r2*dt)
		return u + z, r1*u + r2*z
	}
}

// Easing maps the time an animation has run, from 0 to 1 of its duration,
// to how far its value has gone, as CSS's timing functions do.
type Easing func(t float32) float32

// Lerp returns the linear interpolation from a to b at t.
func Lerp(a, b, t float32) float32 { return a + (b-a)*t }

// Interval maps t from the sub-range [start, end] to [0, 1] and applies ease
// when non-nil, landing on exactly 0 and 1 at the endpoints so callers can
// compare against 0 or 1 without floating-point drift.
func Interval(t, start, end float32, ease Easing) float32 {
	if end <= start {
		if t >= end {
			return 1
		}
		return 0
	}
	u := (t - start) / (end - start)
	if u <= 1e-6 {
		return 0
	}
	if u >= 1-1e-6 {
		return 1
	}
	if ease != nil {
		return ease(u)
	}
	return u
}

// Linear moves at one speed.
func Linear(t float32) float32 { return t }

// EaseIn starts slowly (a cubic).
func EaseIn(t float32) float32 { return t * t * t }

// EaseOut ends slowly (a cubic), as curves without an Ease do.
func EaseOut(t float32) float32 {
	u := 1 - t
	return 1 - u*u*u
}

// EaseInOut starts and ends slowly (a cubic).
func EaseInOut(t float32) float32 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	u := 2 - 2*t
	return 1 - u*u*u/2
}

// Bounce returns an easing that goes along ease and comes back, in the
// same time, as a pulse does.
func Bounce(ease Easing) Easing {
	return func(t float32) float32 {
		if t < 0.5 {
			return ease(2 * t)
		}
		return ease(2 - 2*t)
	}
}

// CubicBezier returns the easing of the cubic Bézier curve from (0, 0) to
// (1, 1) through the control points (x1, y1) and (x2, y2), as CSS's
// cubic-bezier(): x1 and x2 within 0 and 1.
func CubicBezier(x1, y1, x2, y2 float32) Easing {
	finiteMotion("easing", float64(x1), float64(y1), float64(x2), float64(y2))
	if x1 < 0 || x1 > 1 || x2 < 0 || x2 > 1 {
		panic("ui: CubicBezier's x1 and x2 must be within 0 and 1")
	}
	return func(x float32) float32 {
		return solveCubicBezier(x1, y1, x2, y2, x)
	}
}

// solveCubicBezier evaluates the CSS cubic-bezier(x1, y1, x2, y2) curve at x
// without allocating a closure, so design-system easing presets add no init
// cost or binary size to apps that do not call them.
func solveCubicBezier(x1, y1, x2, y2, x float32) float32 {
	if x <= 0 || x >= 1 {
		return x
	}
	cx := 3 * float64(x1)
	bx := 3*float64(x2-x1) - cx
	ax := 1 - cx - bx
	cy := 3 * float64(y1)
	by := 3*float64(y2-y1) - cy
	ay := 1 - cy - by
	curveX := func(t float64) float64 { return ((ax*t+bx)*t + cx) * t }
	// Newton's method, then bisection where the slope is too flat.
	X := float64(x)
	t := X
	for range 8 {
		dx := (3*ax*t+2*bx)*t + cx
		if math.Abs(dx) < 1e-6 {
			break
		}
		e := curveX(t) - X
		if math.Abs(e) < 1e-7 {
			return float32(((ay*t+by)*t + cy) * t)
		}
		t -= e / dx
	}
	lo, hi := 0.0, 1.0
	t = X
	for range 40 {
		v := curveX(t)
		if math.Abs(v-X) < 1e-7 {
			break
		}
		if v < X {
			lo = t
		} else {
			hi = t
		}
		t = (lo + hi) / 2
	}
	return float32(((ay*t+by)*t + cy) * t)
}

// maxChannels is the most numbers one track moves: a pose's.
const maxChannels = 14

// track moves a few numbers together toward their targets, along one
// curve or with one spring, as a color's four channels: what a property
// of an element shows while it animates. It is retained on the node, and
// stepped by the frames' times, never by the view.
type track struct {
	n int
	// oklab says the channels of colors are Oklab's.
	oklab                   bool
	value, velocity, target [maxChannels]float64
	// at is the time value and velocity are of.
	at     time.Time
	moving bool
	// latch caps the first frame's elapsed step to maxFirst for tracks
	// created outside a frame, preventing a multi-frame jump when the
	// display link wakes from idle or page setup delays Frame 1.
	latch    bool
	maxFirst time.Duration
	// The spring's mass, stiffness and damping, and its precision.
	m, k, c, eps float64
	// The curve's, which went from from at start.
	curve    bool
	from     [maxChannels]float64
	start    time.Time
	duration time.Duration
	ease     Easing
	// A target that the values go to after a Delay, from pendingAt, with
	// pendingAnim.
	pending     bool
	pendingTo   [maxChannels]float64
	pendingAt   time.Time
	pendingAnim Animation
}

// goal returns where the values are headed.
func (t *track) goal() *[maxChannels]float64 {
	if t.pending {
		return &t.pendingTo
	}
	return &t.target
}

// near reports whether the values are within d of where they go, and
// go there now.
func (t *track) near(d float64) bool {
	if t.pending {
		return false
	}
	for i := range t.n {
		if math.Abs(t.value[i]-t.target[i]) >= d {
			return false
		}
	}
	return true
}

// jump sets the values at once, at rest.
func (t *track) jump(v []float64, now time.Time) {
	t.n = len(v)
	copy(t.value[:], v)
	copy(t.target[:], v)
	t.velocity = [maxChannels]float64{}
	t.moving, t.pending, t.latch, t.at = false, false, false, now
}

// shift moves channel i of the values by d, where they are and where they
// go, along with what they follow, as a scroll's content moving under it.
func (t *track) shift(i int, d float64) {
	if d == 0 {
		return
	}
	t.value[i] += d
	t.target[i] += d
	t.from[i] += d
	t.pendingTo[i] += d
}

// to heads the values, as they are at now, for target as a says, and
// reports whether they move.
func (t *track) to(target []float64, a Animation, now time.Time) bool {
	t.advance(now)
	var to [maxChannels]float64
	copy(to[:], target)
	if to == *t.goal() {
		return t.moving || t.pending
	}
	if a.Delay > 0 {
		t.pending, t.pendingTo, t.pendingAt, t.pendingAnim = true, to, now.Add(a.Delay), a
		t.pendingAnim.Delay = 0
		return true
	}
	t.pending = false
	t.latch = false
	t.retarget(to, a)
	return t.moving
}

// latchStart caps the track's first frame advance to maxFirst.
func (t *track) latchStart(maxFirst time.Duration) {
	if (t.moving || t.pending) && maxFirst > 0 {
		t.latch, t.maxFirst = true, maxFirst
	}
}

// retarget heads the values, as they are at t.at, for to.
func (t *track) retarget(to [maxChannels]float64, a Animation) {
	t.target = to
	if t.value == to {
		t.velocity, t.moving = [maxChannels]float64{}, false
		return
	}
	t.moving = true
	if a.Duration > 0 {
		t.curve, t.from, t.start, t.duration, t.ease = true, t.value, t.at, a.Duration, a.Ease
		if t.ease == nil {
			t.ease = EaseOut
		}
		return
	}
	t.curve = false
	t.m, t.k, t.c, t.eps = a.Spring.physics()
}

// advance moves the values to now, heading for a pending target when its
// delay is over on the way.
func (t *track) advance(now time.Time) {
	if t.latch {
		t.latch = false
		if t.maxFirst > 0 {
			if excess := now.Sub(t.at) - t.maxFirst; excess > 0 {
				t.at = t.at.Add(excess)
				if t.curve {
					t.start = t.start.Add(excess)
				}
				if t.pending {
					t.pendingAt = t.pendingAt.Add(excess)
				}
			}
		}
	}
	if t.pending && !now.Before(t.pendingAt) {
		t.step(t.pendingAt)
		t.pending = false
		t.retarget(t.pendingTo, t.pendingAnim)
	}
	t.step(now)
}

// step moves the values along their curve or spring to now.
func (t *track) step(now time.Time) {
	dt := now.Sub(t.at).Seconds()
	if t.at.IsZero() || dt <= 0 {
		// The first time, the same time, or a clock set back.
		t.at = now
		return
	}
	t.at = now
	if !t.moving {
		return
	}
	if t.curve {
		d := t.duration.Seconds()
		p := now.Sub(t.start).Seconds() / d
		if p >= 1 {
			t.value, t.velocity, t.moving = t.target, [maxChannels]float64{}, false
			return
		}
		p = max(p, 0)
		e := float64(t.ease(float32(p)))
		// The slope of the easing, for a spring taking over.
		const h = 1e-3
		lo, hi := max(p-h, 0), min(p+h, 1)
		slope := float64(t.ease(float32(hi))-t.ease(float32(lo))) / (hi - lo) / d
		for i := range t.n {
			span := t.target[i] - t.from[i]
			t.value[i] = t.from[i] + span*e
			t.velocity[i] = span * slope
		}
		return
	}
	rest := true
	limit := t.eps * math.Sqrt(t.k/t.m)
	for i := range t.n {
		x, v := solveSpring(t.value[i]-t.target[i], t.velocity[i], t.m, t.k, t.c, dt)
		t.value[i], t.velocity[i] = t.target[i]+x, v
		if math.Abs(x) > t.eps || math.Abs(v) > limit {
			rest = false
		}
	}
	if rest {
		t.value, t.velocity, t.moving = t.target, [maxChannels]float64{}, false
	}
}

// progress returns how far a value going by a has come after t, from 0
// to 1 (past it where a spring overshoots).
func (a *Animation) progress(t time.Duration) float64 {
	if a.Duration > 0 {
		if t >= a.Duration {
			return 1
		}
		ease := a.Ease
		if ease == nil {
			ease = EaseOut
		}
		return float64(ease(float32(t) / float32(a.Duration)))
	}
	return a.Spring.Progress(t)
}

// length returns how long a value going by a takes to arrive.
func (a *Animation) length() time.Duration {
	if a.Duration > 0 {
		return a.Duration
	}
	return a.Spring.SettleTime()
}
