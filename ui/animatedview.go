package ui

// AnimatedView returns a container whose descendants automatically animate
// changes to paint properties (colors, opacity, radius, shadow, clip inset,
// pose) and layout properties (size and position) using anim.
//
// Any descendant can override or opt out with its own ui.Animate: a
// Transition with Animation.Duration < 0 disables animation for that
// element, and a Transition with Match, Fly, Enter, or Exit uses its own
// settings.
//
// Optional transition overrides customize which properties animate across
// the subtree. When omitted, all paint and layout properties animate.
//
//	ui.AnimatedView(ui.SnappySpring(400 * time.Millisecond)).Children(func() {
//		// Expanding panels, photo zooms, sibling shifts, and style changes
//		// all animate together in sync.
//	})
func AnimatedView(anim Animation, overrides ...Transition) Element {
	if len(overrides) > 1 {
		panic("ui: AnimatedView takes at most one Transition override")
	}
	el := here().add(kindBox)
	id := el.node()
	if id == 0 {
		return el
	}
	e := el.c.e
	var tr Transition
	if len(overrides) == 1 {
		tr = overrides[0]
		if tr.Animation.Duration == 0 && tr.Animation.Spring == (SpringOptions{}) && tr.Animation.Ease == nil {
			tr.Animation = anim
		}
	} else {
		tr = Transition{
			Animation: anim,
			Colors:    true,
			Opacity:   true,
			Radius:    true,
			Shadow:    true,
			ClipInset: true,
			Pose:      true,
			Position:  true,
			Size:      true,
		}
	}
	e.x(id).moreOf().animScope = &tr
	e.animScoped = true
	if e.motion == nil {
		e.motion = motionCode{}
	}
	return el
}

// effectiveTransition returns the explicit Transition on st if set, or the
// nearest enclosing AnimatedView's Transition when animScoped is true.
func (e *engine) effectiveTransition(id nodeID, st *cstyle) *Transition {
	if tr := transitionOf(st); tr != nil {
		return tr
	}
	if !e.animScoped {
		return nil
	}
	if x := e.ext[id]; x != nil && x.more.animScope != nil {
		return nil
	}
	for p := e.n(id).parent; p != 0; p = e.n(p).parent {
		if x := e.ext[p]; x != nil && x.more.animScope != nil {
			return x.more.animScope
		}
	}
	return nil
}
