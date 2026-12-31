package ui

import (
	"testing"
	"time"
)

type easingCase struct {
	name string
	fn   Easing
	// back curves overshoot or undershoot.
	back bool
}

var easingPresets = []easingCase{
	{"EaseInSine", EaseInSine, false},
	{"EaseOutSine", EaseOutSine, false},
	{"EaseInOutSine", EaseInOutSine, false},
	{"EaseInQuad", EaseInQuad, false},
	{"EaseOutQuad", EaseOutQuad, false},
	{"EaseInOutQuad", EaseInOutQuad, false},
	{"EaseInCubic", EaseInCubic, false},
	{"EaseOutCubic", EaseOutCubic, false},
	{"EaseInOutCubic", EaseInOutCubic, false},
	{"EaseInQuart", EaseInQuart, false},
	{"EaseOutQuart", EaseOutQuart, false},
	{"EaseInOutQuart", EaseInOutQuart, false},
	{"EaseInQuint", EaseInQuint, false},
	{"EaseOutQuint", EaseOutQuint, false},
	{"EaseInOutQuint", EaseInOutQuint, false},
	{"EaseInExpo", EaseInExpo, false},
	{"EaseOutExpo", EaseOutExpo, false},
	{"EaseInOutExpo", EaseInOutExpo, false},
	{"EaseInCirc", EaseInCirc, false},
	{"EaseOutCirc", EaseOutCirc, false},
	{"EaseInOutCirc", EaseInOutCirc, false},
	{"EaseInBack", EaseInBack, true},
	{"EaseOutBack", EaseOutBack, true},
	{"EaseInOutBack", EaseInOutBack, true},
}

func nearEase(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 1e-4
}

func TestEasingPresetsEndpoints(t *testing.T) {
	for _, c := range easingPresets {
		if got := c.fn(0); !nearEase(got, 0) {
			t.Errorf("%s(0) = %v, want 0", c.name, got)
		}
		if got := c.fn(1); !nearEase(got, 1) {
			t.Errorf("%s(1) = %v, want 1", c.name, got)
		}
	}
}

// Non-back curves stay within [0, 1] and move one way; in-out curves are
// symmetric about their middle, as 1 - f(1-t).
func TestEasingPresetsShape(t *testing.T) {
	for _, c := range easingPresets {
		if c.back {
			continue
		}
		prev := float32(0)
		for i := 1; i <= 100; i++ {
			v := c.fn(float32(i) / 100)
			if v < prev-1e-4 || v < -1e-4 || v > 1+1e-4 {
				t.Errorf("%s(%v) = %v after %v", c.name, float32(i)/100, v, prev)
				break
			}
			prev = v
		}
	}
	for _, c := range easingPresets {
		if c.back {
			continue
		}
		// Each ease-out curve is the mirror of the ease-in of its family.
		switch c.name {
		case "EaseOutSine", "EaseOutQuad", "EaseOutCubic", "EaseOutQuart", "EaseOutQuint", "EaseOutExpo", "EaseOutCirc":
		default:
			continue
		}
		inName := "EaseIn" + c.name[len("EaseOut"):]
		var in Easing
		for _, x := range easingPresets {
			if x.name == inName {
				in = x.fn
			}
		}
		if in == nil {
			t.Fatalf("no %s for %s", inName, c.name)
		}
		for _, u := range []float32{0.1, 0.25, 0.5, 0.75, 0.9} {
			if got, want := c.fn(u), 1-in(1-u); !nearEase(got, want) {
				t.Errorf("%s(%v) = %v, want 1-%s(%v) = %v", c.name, u, got, inName, 1-u, want)
			}
		}
	}
	for _, name := range []string{"Sine", "Quad", "Cubic", "Quart", "Quint", "Expo", "Circ"} {
		var f Easing
		for _, c := range easingPresets {
			if c.name == "EaseInOut"+name {
				f = c.fn
			}
		}
		if f == nil {
			t.Fatalf("no EaseInOut%s", name)
		}
		for _, u := range []float32{0.1, 0.25, 0.4, 0.6, 0.75, 0.9} {
			if got, want := f(u), 1-f(1-u); !nearEase(got, want) {
				t.Errorf("EaseInOut%s(%v) = %v, want 1 - f(1-t) = %v", name, u, got, want)
			}
		}
	}
}

// The Back curves overshoot: EaseOutBack goes past its end and returns,
// EaseInBack pulls back before it goes.
func TestEasingBackOvershoot(t *testing.T) {
	over, under := float32(0), float32(0)
	for i := 1; i < 100; i++ {
		u := float32(i) / 100
		over = max(over, EaseOutBack(u))
		under = min(under, EaseInBack(u))
	}
	if over <= 1.01 {
		t.Errorf("EaseOutBack peaks at %v, want past 1", over)
	}
	if under >= -0.01 {
		t.Errorf("EaseInBack dips to %v, want below 0", under)
	}
	if EaseInOutBack(0.5) != 0.5 {
		// at the middle the curve is on its way through, within rounding
		if v := EaseInOutBack(0.5); !nearEase(v, 0.5) {
			t.Errorf("EaseInOutBack(0.5) = %v, want 0.5", v)
		}
	}
}

// A preset works anywhere an Easing does: an Animated value, a Transition's
// curve and a Keyframe's.
func TestEasingPresetInAnimation(t *testing.T) {
	var x *Animated
	tt := NewTester(func() {
		x = NewAnimated(0, Animation{Duration: 100 * time.Millisecond, Ease: EaseOutBack})
	}, 10, 10)
	x.Set(10)
	tt.Advance(80 * time.Millisecond)
	if v := x.Peek(); v <= 0 || v > 11 {
		t.Errorf("EaseOutBack at 80%% = %v, want past the middle and within its overshoot", v)
	}
	tt.Advance(100 * time.Millisecond)
	if v := x.Peek(); !nearEase(v, 10) || !x.Settled() {
		t.Errorf("settled at %v = %v, want 10", x.Peek(), v)
	}
}
