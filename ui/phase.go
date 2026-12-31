package ui

import (
	"slices"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/reactive"
)

// PhaseOptions configures a PhaseAnimator.
type PhaseOptions[T comparable] struct {
	// Animation returns the Animation used when entering phase. When nil,
	// Smooth is used.
	Animation func(phase T) Animation
	// Hold is how long the animator waits on each phase after its animation
	// settles before advancing to the next.
	Hold time.Duration
	// Repeat keeps cycling through phases continuously once started (or
	// from mount when Repeat is true).
	Repeat bool
}

// Phase holds the reactive state of a PhaseAnimator.
type Phase[T comparable] struct {
	e      *engine
	phases []T
	opts   PhaseOptions[T]
	val    *Signal[T]
	idx    int
	active bool
	cancel func()
	gone   bool
}

// PhaseAnimator returns a SwiftUI-inspired state machine that steps through
// phases in order, wrapping each phase transition in WithAnimation so styles,
// Transitions, and Animated values watching Get animate automatically.
//
// When opts.Repeat is true, cycling begins immediately on mount. Otherwise,
// call Trigger to run one full cycle from the next phase back to phases[0].
func PhaseAnimator[T comparable](phases []T, opts ...PhaseOptions[T]) *Phase[T] {
	if len(phases) == 0 {
		panic("ui: PhaseAnimator requires at least one phase")
	}
	if len(opts) > 1 {
		panic("ui: PhaseAnimator takes at most one PhaseOptions")
	}
	c := top
	if c == &outside {
		panic("ui.PhaseAnimator called outside a window")
	}
	var o PhaseOptions[T]
	if len(opts) == 1 {
		o = opts[0]
	}
	if o.Hold < 0 {
		panic("ui: PhaseAnimator Hold must not be negative")
	}
	p := &Phase[T]{
		e:      c.e,
		phases: slices.Clone(phases),
		opts:   o,
		val:    NewSignal(phases[0]).OwnedWrite(),
	}
	reactive.OnCleanup(p.dispose)
	if o.Repeat {
		p.active = true
		p.scheduleNext()
	}
	return p
}

// Get returns the current phase and subscribes the caller to phase changes.
func (p *Phase[T]) Get() T { return p.val.Get() }

// Peek returns the current phase without subscribing.
func (p *Phase[T]) Peek() T { return p.val.Peek() }

// Index returns the index of the current phase.
func (p *Phase[T]) Index() int { return p.idx }

// Trigger starts stepping through the remaining phases and returns to
// phases[0] (or keeps cycling if Repeat is true).
func (p *Phase[T]) Trigger() {
	if p.gone || len(p.phases) < 2 {
		return
	}
	if p.active {
		return
	}
	p.active = true
	p.advance()
}

// Reset stops any active cycle and snaps back to phases[0].
func (p *Phase[T]) Reset() {
	p.stop()
	p.idx = 0
	p.val.Set(p.phases[0])
}

func (p *Phase[T]) stop() {
	p.active = false
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}

func (p *Phase[T]) dispose() {
	p.gone = true
	p.stop()
}

func (p *Phase[T]) animFor(phase T) Animation {
	if p.opts.Animation != nil {
		return p.opts.Animation(phase)
	}
	return Smooth
}

func (p *Phase[T]) advance() {
	if p.gone || !p.active || p.e.closed {
		return
	}
	next := (p.idx + 1) % len(p.phases)
	p.idx = next
	phase := p.phases[next]
	anim := p.animFor(phase)

	p.e.handle(func() {
		WithAnimation(anim, func() {
			p.val.Set(phase)
		})
	})

	if next == 0 && !p.opts.Repeat {
		p.active = false
		return
	}
	wait := anim.Delay + anim.length() + p.opts.Hold
	if p.e.reduceMotion && !anim.NonMotion {
		wait = max(p.opts.Hold, 16*time.Millisecond)
	}
	if wait <= 0 {
		wait = 16 * time.Millisecond
	}
	p.cancel = p.e.schedule(wait, func() {
		p.cancel = nil
		p.advance()
	})
}

func (p *Phase[T]) scheduleNext() {
	if p.gone || !p.active || len(p.phases) < 2 {
		return
	}
	wait := p.opts.Hold
	if wait <= 0 {
		wait = 16 * time.Millisecond
	}
	p.cancel = p.e.schedule(wait, func() {
		p.cancel = nil
		p.advance()
	})
}
