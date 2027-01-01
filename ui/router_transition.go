package ui

import (
	"time"

	sa "src.solsynth.dev/islandui/iuf/internal/styleattr"
	"src.solsynth.dev/islandui/iuf/style"
)

// PageTransitionContext describes a navigation for a custom page transition
// (Router.CustomTransition, Route.CustomTransition, Router.WithCustomTransition).
type PageTransitionContext struct {
	// From and To are the locations of the outgoing and incoming pages,
	// as "/notes" and "/notes/42?tab=info".
	From, To string
	// Kind is how the router navigated (Push, Replace, Back, Forward).
	Kind NavigationKind
	// Step is the direction in history: above 0 going forward (Push,
	// Forward, ReplaceForward, Reset), below 0 going back (Back), and
	// 0 for Replace.
	Step int
	// RTL reports whether the router's stage is laid out right-to-left.
	RTL bool
	// ReduceMotion reports whether the system asks for less motion.
	ReduceMotion bool
}

// PageMotion configures the start and end styles and optional per-page
// animation for one page (incoming or outgoing) of a PageTransitionSpec.
type PageMotion struct {
	// From is the starting style applied over the page's base style,
	// for example style.Of(style.Opacity(0), style.TranslatePercent(0, 100)).
	// The zero value starts from the resting page style.
	From style.Attr
	// To is the ending style applied over the page's base style.
	// The zero value ends at the resting page style (opacity 1, identity pose).
	To style.Attr
	// Animation overrides the transition's Animation for this page alone,
	// allowing separate enter and exit durations, easings or delays.
	Animation *Animation
}

// PageTransitionSpec describes how the incoming and outgoing pages animate
// during a custom page transition.
//
// Each page animates from its From style to its To style, resolved over the
// default full-stage page style. Leave Outgoing zero (both From and To zero)
// to hide the outgoing page immediately while only the incoming page animates.
type PageTransitionSpec struct {
	// Incoming configures the entering page's animation.
	Incoming PageMotion
	// Outgoing configures the leaving page's animation. When both From and
	// To are zero, the outgoing page hides immediately.
	Outgoing PageMotion

	// OutgoingOnTop paints the outgoing page above the incoming page during
	// the transition (for example when dismissing or going back). By default
	// the incoming page paints on top.
	OutgoingOnTop bool

	// Clip clips the router's stage to its bounds during the transition.
	Clip bool

	// Match enables shared-element (Transition.Match) matching from the
	// outgoing page to the incoming page during this transition.
	Match bool

	// Animation is the default animation for both pages when their own
	// PageMotion.Animation is nil. When nil, the route's or router's
	// Animation is used, falling back to 250 ms EaseOut.
	Animation *Animation
}

// PageTransitionFunc builds a PageTransitionSpec for a navigation.
// Returning nil shows the page at once, as PageNone does.
type PageTransitionFunc func(PageTransitionContext) *PageTransitionSpec

// navTransition holds a per-navigation transition override set via
// Router.WithTransition, Router.WithAnimation or Router.WithCustomTransition.
type navTransition struct {
	transition    PageTransition
	hasTransition bool
	custom        PageTransitionFunc
	anim          *Animation
}

// TransitionNav is a one-shot navigation handle on a Router that applies a
// transition or animation override to the single Push, Replace, ReplaceForward,
// Reset, Back, Forward or Go call made on it.
//
//	router.WithTransition(ui.PageSlideUp).Push("/compose")
//	router.WithTransition(ui.PageNone).Back()
//	router.WithCustomTransition(myTransition).Push("/detail")
type TransitionNav struct {
	r    *Router
	over navTransition
}

// WithTransition returns a navigation handle that overrides the page
// transition (and optionally the animation) for the next navigation.
func (r *Router) WithTransition(t PageTransition, anim ...Animation) TransitionNav {
	if len(anim) > 1 {
		panic("ui: WithTransition takes at most one Animation")
	}
	over := navTransition{transition: t, hasTransition: true}
	if len(anim) == 1 {
		a := anim[0]
		over.anim = &a
	}
	return TransitionNav{r: r, over: over}
}

// WithAnimation returns a navigation handle that overrides the transition
// animation for the next navigation, keeping the router's or route's transition.
func (r *Router) WithAnimation(a Animation) TransitionNav {
	return TransitionNav{r: r, over: navTransition{anim: &a}}
}

// WithCustomTransition returns a navigation handle that uses fn for the next
// navigation.
func (r *Router) WithCustomTransition(fn PageTransitionFunc) TransitionNav {
	return TransitionNav{r: r, over: navTransition{custom: fn}}
}

// Animation overrides the animation on this navigation handle.
func (n TransitionNav) Animation(a Animation) TransitionNav {
	n.over.anim = &a
	return n
}

func (n TransitionNav) cloneOverride() *navTransition {
	o := n.over
	return &o
}

// Push navigates to target with this handle's transition override, and
// an optional value for the new entry, as Router.Push takes.
func (n TransitionNav) Push(target string, value ...any) {
	v, has := navValue(value)
	n.r.pushWith(target, n.cloneOverride(), v, has)
}

// Replace replaces the current page with target using this handle's transition override.
func (n TransitionNav) Replace(target string, value ...any) {
	v, has := navValue(value)
	n.r.replaceWith(target, 0, n.cloneOverride(), v, has)
}

// ReplaceForward replaces the current page with target with forward motion and
// this handle's transition override.
func (n TransitionNav) ReplaceForward(target string, value ...any) {
	v, has := navValue(value)
	n.r.replaceWith(target, 1, n.cloneOverride(), v, has)
}

// Reset resets the history to target using this handle's transition override.
func (n TransitionNav) Reset(target string, value ...any) {
	v, has := navValue(value)
	n.r.resetWith(target, n.cloneOverride(), v, has)
}

// Back goes back one entry using this handle's transition override.
func (n TransitionNav) Back() { n.r.goWith(-1, n.cloneOverride()) }

// Forward goes forward one entry using this handle's transition override.
func (n TransitionNav) Forward() { n.r.goWith(1, n.cloneOverride()) }

// Go moves n entries through the history using this handle's transition override.
func (n TransitionNav) Go(delta int) { n.r.goWith(delta, n.cloneOverride()) }

// activeOverride returns the per-navigation override if it belongs to the
// router's current revision.
func (r *Router) activeOverride() *navTransition {
	if r.nextOver != nil && r.nextOverRev == r.signal().Peek() {
		return r.nextOver
	}
	return nil
}

// resolveTransition resolves the effective built-in transition or custom
// transition function for a navigation from old to pg.
func (r *Router) resolveTransition(owner *routePage, over *navTransition) (PageTransition, PageTransitionFunc) {
	if over != nil {
		if over.custom != nil {
			return PageAuto, over.custom
		}
		if over.hasTransition {
			return over.transition, nil
		}
	}
	if r.step < 0 {
		if owner.exitCustom != nil {
			return PageAuto, owner.exitCustom
		}
		if owner.hasExitTransition {
			return owner.exitTransition, nil
		}
	}
	if owner.custom != nil {
		return PageAuto, owner.custom
	}
	if owner.hasTransition {
		return owner.transition, nil
	}
	if r.CustomTransition != nil {
		return PageAuto, r.CustomTransition
	}
	return r.Transition, nil
}

// backTransition returns the built-in transition and optional custom function
// that would be used when going back from pg.
func (pg *routePage) backTransition() (PageTransition, PageTransitionFunc) {
	if pg.exitCustom != nil {
		return PageAuto, pg.exitCustom
	}
	if pg.hasExitTransition {
		return pg.exitTransition, nil
	}
	if pg.custom != nil {
		return PageAuto, pg.custom
	}
	if pg.hasTransition {
		return pg.transition, nil
	}
	if pg.view.r.CustomTransition != nil {
		return PageAuto, pg.view.r.CustomTransition
	}
	return pg.view.r.Transition, nil
}

// resolveAnimation returns the effective Animation for a navigation.
func (pg *routePage) resolveAnimation(kind PageTransition, dir int, back bool, over *navTransition) Animation {
	if over != nil && over.anim != nil {
		return *over.anim
	}
	if back && pg.exitAnim != nil {
		return *pg.exitAnim
	}
	if pg.anim != nil {
		return *pg.anim
	}
	if back && pg.view.r.ExitAnimation != nil {
		return *pg.view.r.ExitAnimation
	}
	if a := pg.view.r.Animation; a != nil {
		return *a
	}
	return defaultPageAnimation(kind, dir)
}

func defaultPageAnimation(kind PageTransition, dir int) Animation {
	switch kind {
	case PageMatch:
		return Animation{Duration: matchTime, Ease: EaseM3Standard}
	case PageSlideFade:
		if dir == 0 {
			return Animation{Duration: fadeTime, Ease: EaseOutQuart}
		}
		// Material 3's standard easing: smooth launch from rest, fast mid-travel,
		// and a long, silky deceleration tail.
		return Animation{Duration: slideFadeTime, Ease: EaseM3Standard}
	case PageScale, PageFadeThrough, PageSharedAxisX, PageSharedAxisY:
		if dir == 0 && kind != PageFadeThrough {
			return Animation{Duration: fadeTime, Ease: EaseOutQuart}
		}
		return Animation{Duration: materialPageTime, Ease: EaseM3Standard}
	}
	if dir == 0 {
		return Animation{Duration: fadeTime, Ease: EaseOutQuart}
	}
	return Animation{Duration: slideTime, Ease: EaseOutQuart}
}

// runCustomTransition executes a user-supplied PageTransitionSpec.
func (v *routeView) runCustomTransition(old, pg *routePage, spec *PageTransitionSpec, defaultAnim Animation) bool {
	if spec == nil {
		return false
	}
	e := v.c.e
	if e.motion == nil {
		e.motion = motionCode{}
	}
	baseAnim := defaultAnim
	if spec.Animation != nil {
		baseAnim = *spec.Animation
	}
	inAnim := baseAnim
	if spec.Incoming.Animation != nil {
		inAnim = *spec.Incoming.Animation
	}
	outAnim := baseAnim
	if spec.Outgoing.Animation != nil {
		outAnim = *spec.Outgoing.Animation
	}

	page := pageStyle()
	over := style.Of(page, style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0))
	if spec.Clip {
		v.stage.baseStyle(page, style.Overflow(style.Clip))
		v.stageClipped = true
	}

	hasOut := sa.OpOf(&spec.Outgoing.From) != nil || sa.OpOf(&spec.Outgoing.To) != nil
	resolve := func(base, extra style.Attr) cstyle {
		if sa.OpOf(&extra) == nil {
			return e.styles.resolveAttrs(base)
		}
		return e.styles.resolveAttrs(base, extra)
	}
	front := func(p *routePage) {
		e.unlink(p.frame.id)
		e.insert(v.stage.id, p.frame.id, 0)
	}
	move := func(p *routePage, from, to cstyle, anim Animation) {
		tr := &Transition{
			Animation: anim,
			Opacity:   true,
			Pose:      true,
			ClipInset: true,
			Radius:    true,
			Shadow:    true,
			Colors:    true,
		}
		p.frame.baseResolved(&to)
		e.animateWith(p.frame.id, &from, &to, tr, anim)
	}

	pages := [2]*routePage{old, pg}
	if !hasOut {
		old.hide()
		pages[0] = nil
		move(pg, resolve(page, spec.Incoming.From), resolve(page, spec.Incoming.To), inAnim)
	} else if spec.OutgoingOnTop {
		front(old)
		move(pg, resolve(page, spec.Incoming.From), resolve(page, spec.Incoming.To), inAnim)
		move(old, resolve(over, spec.Outgoing.From), resolve(over, spec.Outgoing.To), outAnim)
	} else {
		front(pg)
		move(old, resolve(page, spec.Outgoing.From), resolve(page, spec.Outgoing.To), outAnim)
		move(pg, resolve(over, spec.Incoming.From), resolve(over, spec.Incoming.To), inAnim)
	}
	if spec.Match {
		e.rematch(pg.frame.id)
	}

	v.moving = pages
	if pages[0] != nil {
		e.inertRoots = append(e.inertRoots, old.frame.id)
	}
	total := inAnim.length() + inAnim.Delay
	if hasOut {
		if d := outAnim.length() + outAnim.Delay; d > total {
			total = d
		}
	}
	v.settle = e.settleAfter(total, v.done)
	v.watch = newFrameLoop(e, func(Frame) bool {
		if v.settle == nil {
			return false
		}
		if e.instant {
			v.done()
			return false
		}
		return true
	})
	v.watch.Start()
	return true
}

// withScale returns s with its Pose.Scale set to sc.
func withScale(s cstyle, sc float32) cstyle {
	s.Pose.Scale = sc
	s.mark(sa.UPoseScale)
	return s
}

// withYPercent returns s with its Pose.YPercent set to y.
func withYPercent(s cstyle, y float32) cstyle {
	s.Pose.YPercent = y
	s.mark(sa.UPoseYPercent)
	return s
}

// withX returns s with its Pose.X set to x.
func withX(s cstyle, x float32) cstyle {
	s.Pose.X = x
	s.mark(sa.UPoseX)
	return s
}

// withY returns s with its Pose.Y set to y.
func withY(s cstyle, y float32) cstyle {
	s.Pose.Y = y
	s.mark(sa.UPoseY)
	return s
}

// Durations and distances for the Material-style page transitions.
const (
	materialPageTime   = 280 * time.Millisecond
	sharedAxisDistance = 30
)
