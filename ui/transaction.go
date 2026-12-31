package ui

import (
	"time"

	"src.solsynth.dev/islandui/iuf/internal/reactive"
)

// Transaction scopes animation behavior across a synchronous state flush,
// mirroring SwiftUI's Transaction: override the Animation for transitions
// and Animated values triggered inside WithTransaction, disable animations
// completely, scale playback speed, or attach completion hooks that run
// once the triggered animations settle.
type Transaction struct {
	// Animation, when non-nil, overrides the Animation used by any
	// Transition or Animated value changed during the transaction.
	Animation *Animation
	// DisablesAnimations snaps all changes made during the transaction
	// to their target values immediately.
	DisablesAnimations bool
	// Speed scales the timing of animations in the transaction: 2.0 runs
	// twice as fast, 0.5 twice as slow. Values <= 0 mean 1.0 (normal).
	Speed float64

	completions []func()
	maxSettle   time.Duration
}

// OnComplete registers fn to run once all animations started during this
// transaction have settled. If the transaction triggers no animations (or
// disables them), fn runs immediately when the transaction finishes.
func (t *Transaction) OnComplete(fn func()) {
	if fn != nil {
		t.completions = append(t.completions, fn)
	}
}

// recordSettle records the settle duration of an animation started during t.
func (t *Transaction) recordSettle(a Animation) {
	if d := a.Delay + a.length(); d > t.maxSettle {
		t.maxSettle = d
	}
}

// apply transforms a according to t, returning the effective Animation and
// whether animations are disabled.
func (t *Transaction) apply(a Animation) (Animation, bool) {
	if t == nil {
		return a, false
	}
	if t.DisablesAnimations {
		return a, true
	}
	if t.Animation != nil {
		a = *t.Animation
	}
	if t.Speed > 0 && t.Speed != 1 {
		a = scaleAnimationSpeed(a, t.Speed)
	}
	return a, false
}

// WithAnimation runs fn inside a Transaction carrying anim, so every
// Transition and Animated change triggered by fn's reactive flush animates
// with anim.
//
//	ui.WithAnimation(ui.SnappySpring(320*time.Millisecond), func() {
//		expanded.Set(true)
//	})
func WithAnimation(anim Animation, fn func()) {
	WithTransaction(&Transaction{Animation: &anim}, fn)
}

// WithoutAnimation runs fn inside a Transaction with DisablesAnimations
// set, snapping all transitions and Animated changes triggered by fn to
// their targets immediately.
func WithoutAnimation(fn func()) {
	WithTransaction(&Transaction{DisablesAnimations: true}, fn)
}

// WithTransaction runs fn with tx active on the current window's engine.
// Signal mutations inside fn are batched and flushed before the transaction
// pops, and any OnComplete hooks run once the longest triggered animation
// settles (or immediately if none started). Nested transactions save and
// restore the outer one.
func WithTransaction(tx *Transaction, fn func()) {
	if fn == nil {
		return
	}
	c := top
	if c == &outside || tx == nil {
		fn()
		if tx != nil {
			for _, done := range tx.completions {
				done()
			}
		}
		return
	}
	e := c.e
	prev := e.tx
	e.tx = tx
	defer func() {
		e.tx = prev
	}()
	handle(func() {
		fn()
		// Flush now so style bindings and transitions triggered inside fn
		// run while e.tx is still active, even when WithTransaction is
		// called inside an outer event handler (which is already batched).
		reactive.Flush()
	})
	if len(tx.completions) == 0 {
		return
	}
	hooks := tx.completions
	tx.completions = nil
	if tx.DisablesAnimations || tx.maxSettle <= 0 {
		for _, done := range hooks {
			done()
		}
		return
	}
	d := tx.maxSettle
	e.schedule(d, func() {
		if e.closed {
			return
		}
		e.handle(func() {
			for _, done := range hooks {
				done()
			}
		})
	})
}
