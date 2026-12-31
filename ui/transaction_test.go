package ui

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/style"
)

func TestSpringResponse(t *testing.T) {
	crit := SpringResponse(0.4, 1.0)
	if crit.Spring.Duration != 400*time.Millisecond || crit.Spring.Bounce != 0 {
		t.Fatalf("critical SpringResponse(0.4, 1.0) = %+v, want 400ms bounce 0", crit.Spring)
	}
	bouncy := SpringResponse(0.35, 0.8)
	if bouncy.Spring.Duration != 350*time.Millisecond || bouncy.Spring.Bounce <= 0.19 || bouncy.Spring.Bounce >= 0.21 {
		t.Fatalf("bouncy SpringResponse(0.35, 0.8) = %+v, want 350ms bounce ~0.2", bouncy.Spring)
	}
	over := SpringResponse(0.5, 1.25)
	if over.Spring.Bounce >= 0 {
		t.Fatalf("overdamped SpringResponse(0.5, 1.25) bounce = %v, want < 0", over.Spring.Bounce)
	}
	defer func() {
		if r := recover(); r == nil {
			t.Error("SpringResponse with non-positive response did not panic")
		}
	}()
	_ = SpringResponse(0, 0.8)
}

func TestWithAnimationAndWithoutAnimation(t *testing.T) {
	var x *Animated
	tt := NewTester(func() {
		x = NewAnimated(0, Animation{Duration: 500 * time.Millisecond, Ease: Linear})
		Button("Go").OnClick(func() {
			WithAnimation(Animation{Duration: 100 * time.Millisecond, Ease: Linear}, func() {
				x.Set(100)
			})
		})
		Button("Snap").OnClick(func() {
			WithoutAnimation(func() {
				x.Set(250)
			})
		})
	}, 200, 100)

	if err := tt.Click("Go"); err != nil {
		t.Fatal(err)
	}
	v0 := x.Peek()
	tt.Advance(20 * time.Millisecond)
	v1 := x.Peek()
	// 100ms linear moves far faster than the 500ms default (which would be <10 at this point).
	if v0 <= 0 || v1 <= v0 || v1 >= 100 {
		t.Errorf("WithAnimation(100ms Linear) progressed from %v to %v, want strictly between 0 and 100", v0, v1)
	}
	if v1 < 30 {
		t.Errorf("WithAnimation(100ms Linear) only reached %v, expected override of 500ms default", v1)
	}
	tt.Advance(120 * time.Millisecond)
	if v := x.Peek(); v != 100 || !x.Settled() {
		t.Errorf("after WithAnimation = %v (settled %v), want 100", v, x.Settled())
	}

	if err := tt.Click("Snap"); err != nil {
		t.Fatal(err)
	}
	if v := x.Peek(); v != 250 || !x.Settled() {
		t.Errorf("after WithoutAnimation = %v (settled %v), want 250 immediately", v, x.Settled())
	}
}

func TestTransactionSpeedAndCompletion(t *testing.T) {
	var x *Animated
	done := false
	immediate := false

	tt := NewTester(func() {
		x = NewAnimated(0, Animation{Duration: 200 * time.Millisecond, Ease: Linear})
		Button("Fast").OnClick(func() {
			tx := &Transaction{Speed: 2.0}
			tx.OnComplete(func() { done = true })
			WithTransaction(tx, func() {
				x.Set(100)
			})
		})
		Button("Noop").OnClick(func() {
			tx := &Transaction{}
			tx.OnComplete(func() { immediate = true })
			WithTransaction(tx, func() {})
		})
	}, 200, 100)

	if err := tt.Click("Noop"); err != nil {
		t.Fatal(err)
	}
	if !immediate {
		t.Error("empty transaction OnComplete did not fire immediately")
	}

	if err := tt.Click("Fast"); err != nil {
		t.Fatal(err)
	}
	// Speed 2.0 scales 200ms -> 100ms, so it moves twice as fast as normal.
	v0 := x.Peek()
	tt.Advance(16 * time.Millisecond)
	v1 := x.Peek()
	if v0 <= 0 || v1 <= v0 || v1 >= 100 {
		t.Errorf("Speed 2.0 progressed from %v to %v, want strictly between 0 and 100", v0, v1)
	}
	if v1 < 30 {
		t.Errorf("Speed 2.0 only reached %v, expected 2x speed over 200ms default", v1)
	}
	if done {
		t.Error("OnComplete fired before animation settled")
	}
	tt.Advance(120 * time.Millisecond)
	if v := x.Peek(); v != 100 || !x.Settled() {
		t.Errorf("after settle with Speed 2.0, value = %v (settled %v), want 100", v, x.Settled())
	}
	if !done {
		t.Error("OnComplete did not fire after transaction settled")
	}
}

func TestWithAnimationOverridesTransition(t *testing.T) {
	open := NewSignal(false)
	tt := NewTester(func() {
		Box().Style(style.Dynamic(func() style.Attr {
			x := float32(0)
			if open.Get() {
				x = 100
			}
			return style.Of(
				style.Width(20), style.Height(20),
				style.X(x),
				Animate(&Transition{Animation: Animation{Duration: 500 * time.Millisecond, Ease: Linear}, Pose: true}),
			)
		}))
		Button("Open").OnClick(func() {
			WithAnimation(Animation{Duration: 100 * time.Millisecond, Ease: Linear}, func() {
				open.Set(true)
			})
		})
	}, 200, 100)

	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(120 * time.Millisecond)
	if tt.Animating() {
		t.Error("transition kept animating past the 100ms WithAnimation override")
	}
}

func TestPhaseAnimatorCycle(t *testing.T) {
	var p *Phase[string]
	tt := NewTester(func() {
		p = PhaseAnimator([]string{"idle", "pulse", "settle"}, PhaseOptions[string]{
			Animation: func(string) Animation {
				return Animation{Duration: 50 * time.Millisecond, Ease: Linear}
			},
			Hold: 50 * time.Millisecond,
		})
		Button("Run").OnClick(func() { p.Trigger() })
		Button("Reset").OnClick(func() { p.Reset() })
	}, 100, 100)

	if got := p.Peek(); got != "idle" {
		t.Fatalf("initial phase = %q, want idle", got)
	}
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if got := p.Peek(); got != "pulse" {
		t.Errorf("after Trigger phase = %q, want pulse", got)
	}
	tt.Advance(110 * time.Millisecond)
	if got := p.Peek(); got != "settle" {
		t.Errorf("after 110ms phase = %q, want settle", got)
	}
	tt.Advance(110 * time.Millisecond)
	if got := p.Peek(); got != "idle" {
		t.Errorf("after cycle completes phase = %q, want idle", got)
	}
	// Further time should not start another cycle when Repeat is false.
	tt.Advance(300 * time.Millisecond)
	if got := p.Peek(); got != "idle" {
		t.Errorf("after waiting past non-repeating cycle phase = %q, want idle", got)
	}

	// Reset stops mid-cycle.
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if got := p.Peek(); got != "idle" {
		t.Errorf("after Reset phase = %q, want idle", got)
	}
}
