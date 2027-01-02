package ui

import (
	"slices"
	"time"
)

const (
	// barFlashHold is how long an overlay scroll bar stays visible after
	// scrolling, barFlashFadeIn how long it takes to fade in, and
	// barFlashFade how long it takes to fade out (instant when ReduceMotion
	// is set).
	barFlashHold   = 700 * time.Millisecond
	barFlashFadeIn = 150 * time.Millisecond
	barFlashFade   = 250 * time.Millisecond
)

// barFlash tracks a scroll container's bar opacity: shown briefly after
// scrolling, or while the pointer is over the bar area or drags a thumb,
// fading in and out.
type barFlash struct {
	id     nodeID
	gen    uint32
	until  time.Time // scroll hold deadline; zero when not holding for a scroll
	from   float32
	since  time.Time
	on     bool
	moving bool
}

// barFlashBlocked reports whether id's scroll bars cannot fade: hidden or
// permanently visible, or hidden on both axes.
func barFlashBlocked(xe *nodeExt) bool {
	if xe == nil {
		return true
	}
	b := xe.scroll.bars
	if b != nil {
		if b.mode != ScrollbarAuto {
			return true
		}
		if b.hide&(barHideX|barHideY) == barHideX|barHideY {
			return true
		}
	}
	return false
}

// barFlashOf returns the opacity animation of id's bars, nil if none.
func (e *engine) barFlashOf(id nodeID) *barFlash {
	if len(e.barFlashes) == 0 || id == 0 || int(id) >= len(e.nodes) {
		return nil
	}
	gen := e.n(id).gen
	for i := range e.barFlashes {
		if f := &e.barFlashes[i]; f.id == id && f.gen == gen {
			return f
		}
	}
	return nil
}

// barClock returns the time bar animations run from: the frame's time
// while a frame runs, else the clock.
func (e *engine) barClock() time.Time {
	if e.inFrame && !e.now.IsZero() {
		return e.now
	}
	return e.clock()
}

// barWantAt reports whether f's bars should show at at: held by the
// pointer over their area, by a drag, or by a scroll flash.
func (e *engine) barWantAt(f *barFlash, at time.Time) bool {
	return !f.until.IsZero() && at.Before(f.until) || e.barOver == f.id || e.barDrag.id == f.id
}

// barAlphaAt returns f's opacity at at, fading toward its current target.
func (e *engine) barAlphaAt(f *barFlash, at time.Time) float32 {
	if e.reduceMotion {
		if f.on {
			return 1
		}
		return 0
	}
	dur := barFlashFade
	target := float32(0)
	if f.on {
		dur, target = barFlashFadeIn, 1
	}
	if f.since.IsZero() || !at.After(f.since) {
		return min(max(f.from, 0), 1)
	}
	if d := at.Sub(f.since); d < dur {
		return f.from + (target-f.from)*float32(d)/float32(dur)
	}
	return target
}

// setBarOn turns f toward on at at, starting from its opacity there.
func (e *engine) setBarOn(f *barFlash, on bool, at time.Time) {
	if f.on == on && !f.since.IsZero() {
		return
	}
	f.from = e.barAlphaAt(f, at)
	f.since, f.on, f.moving = at, on, true
}

// holdBars starts showing id's bars for the pointer or a drag, fading
// them in when they were hidden.
func (e *engine) holdBars(id nodeID) {
	if id == 0 || e.prefs.AlwaysShowScrollbars {
		return
	}
	xe := e.ext[id]
	if xe == nil || barFlashBlocked(xe) {
		return
	}
	now := e.barClock()
	if f := e.barFlashOf(id); f != nil {
		e.setBarOn(f, true, now)
		return
	}
	e.barFlashes = append(e.barFlashes, barFlash{id: id, gen: e.n(id).gen, since: now, on: true, moving: true})
}

// releaseBars starts hiding id's bars once the pointer and any drag have
// left them, fading them out unless a scroll holds them.
func (e *engine) releaseBars(id nodeID) {
	if id == 0 || e.prefs.AlwaysShowScrollbars {
		return
	}
	xe := e.ext[id]
	if xe == nil || barFlashBlocked(xe) {
		return
	}
	now := e.barClock()
	if f := e.barFlashOf(id); f != nil {
		e.setBarOn(f, e.barWantAt(f, now), now)
		return
	}
	if e.barOver == id || e.barDrag.id == id {
		return
	}
	e.barFlashes = append(e.barFlashes, barFlash{id: id, gen: e.n(id).gen, from: 1, since: now, on: false, moving: true})
}

// flashBars shows the overlay scroll bars of id briefly after scrolling,
// when the desktop uses overlay scroll bars and the container's bars are
// auto. Continuous scrolls update the deadline in place with zero
// allocations.
func (e *engine) flashBars(id nodeID) {
	if e.barDrag.id == id || e.prefs.AlwaysShowScrollbars || e.touch != nil && e.lastTouch {
		return
	}
	xe := e.ext[id]
	if barFlashBlocked(xe) {
		return
	}
	n := e.n(id)
	if n.flags&flagRemoved != 0 {
		return
	}
	base := e.barClock()
	until := base.Add(barFlashHold)
	if f := e.barFlashOf(id); f != nil {
		f.until = until
		e.setBarOn(f, true, base)
	} else {
		e.barFlashes = append(e.barFlashes, barFlash{id: id, gen: n.gen, until: until, since: base, on: true, moving: true})
	}
	if e.barFlashStop == nil {
		e.armBarFlash()
	}
}

// armBarFlash schedules the single hold timer for the earliest pending
// overlay scroll bar flash that is still holding.
func (e *engine) armBarFlash() {
	if e.barFlashStop != nil {
		e.barFlashStop()
		e.barFlashStop = nil
	}
	now := e.clock()
	var earliest time.Time
	for i := range e.barFlashes {
		f := &e.barFlashes[i]
		if !f.until.IsZero() && now.Before(f.until) && (earliest.IsZero() || f.until.Before(earliest)) {
			earliest = f.until
		}
	}
	if earliest.IsZero() {
		return
	}
	e.barFlashStop = e.schedule(earliest.Sub(now), e.wakeBarFlashes)
}

// wakeBarFlashes runs when the earliest overlay scroll bar hold ends:
// containers still holding re-arm the timer, those already shown by hover
// or drag drop the hold silently, and the rest wake a frame to fade out
// (or hide at once under ReduceMotion).
func (e *engine) wakeBarFlashes() {
	e.barFlashStop = nil
	if e.prefs.AlwaysShowScrollbars || e.touch != nil && e.lastTouch {
		e.barFlashes = e.barFlashes[:0]
		e.barFading = false
		return
	}
	now := e.clock()
	kept := e.barFlashes[:0]
	var earliest time.Time
	for i := range e.barFlashes {
		f := e.barFlashes[i]
		if !e.alive(f.id, f.gen) {
			continue
		}
		xe := e.ext[f.id]
		if barFlashBlocked(xe) {
			continue
		}
		if !f.until.IsZero() && !now.Before(f.until) {
			at := f.until
			f.until = time.Time{}
			want := e.barWantAt(&f, at)
			if want != f.on {
				f.from, f.since, f.on, f.moving = e.barAlphaAt(&f, at), at, want, true
			}
			if !want {
				if e.reduceMotion {
					e.mark(f.id, dirtyPaint)
					continue
				}
				e.mark(f.id, dirtyPaint)
			}
		}
		if f.until.IsZero() && !e.barWantAt(&f, now) && (e.reduceMotion || e.barAlphaAt(&f, now) <= 0) {
			e.mark(f.id, dirtyPaint)
			continue
		}
		if !f.until.IsZero() && (earliest.IsZero() || f.until.Before(earliest)) {
			earliest = f.until
		}
		kept = append(kept, f)
	}
	e.barFlashes = kept
	if !earliest.IsZero() {
		e.barFlashStop = e.schedule(max(earliest.Sub(now), 0), e.wakeBarFlashes)
	}
}

// clearBarFlash drops the bar opacity animation of id (or all of them
// when id is 0) and cancels the hold timer once none remain.
func (e *engine) clearBarFlash(id nodeID) {
	for i := len(e.barFlashes) - 1; i >= 0; i-- {
		if id == 0 || e.barFlashes[i].id == id {
			e.barFlashes = slices.Delete(e.barFlashes, i, i+1)
		}
	}
	if len(e.barFlashes) == 0 {
		if e.barFlashStop != nil {
			e.barFlashStop()
			e.barFlashStop = nil
		}
		e.barFading = false
	}
}

// tickBarFlashes advances overlay scroll bar opacity to now: silent once
// settled (the hold timer wakes the frame when fading starts), repainting
// each frame while fading in or out unless ReduceMotion snaps it.
func (e *engine) tickBarFlashes(now time.Time) {
	e.barFading = false
	if len(e.barFlashes) == 0 {
		return
	}
	if e.prefs.AlwaysShowScrollbars || e.touch != nil && e.lastTouch {
		e.clearBarFlash(0)
		return
	}
	kept := e.barFlashes[:0]
	animating := false
	for i := range e.barFlashes {
		f := e.barFlashes[i]
		if !e.alive(f.id, f.gen) {
			continue
		}
		xe := e.ext[f.id]
		if barFlashBlocked(xe) {
			continue
		}
		if !f.until.IsZero() && !now.Before(f.until) {
			at := f.until
			f.until = time.Time{}
			want := e.barWantAt(&f, at)
			if want != f.on {
				f.from, f.since, f.on, f.moving = e.barAlphaAt(&f, at), at, want, true
			}
		}
		want := e.barWantAt(&f, now)
		if want != f.on {
			f.from, f.since, f.on, f.moving = e.barAlphaAt(&f, now), now, want, true
		}
		if f.moving {
			alpha := e.barAlphaAt(&f, now)
			e.mark(f.id, dirtyPaint)
			if e.reduceMotion || want && alpha >= 1 || !want && alpha <= 0 {
				f.moving = false
				if !want {
					continue
				}
			} else {
				animating = true
			}
			kept = append(kept, f)
			continue
		}
		if !want {
			e.mark(f.id, dirtyPaint)
			continue
		}
		kept = append(kept, f)
	}
	e.barFlashes = kept
	e.barFading = animating
	if len(e.barFlashes) == 0 {
		if e.barFlashStop != nil {
			e.barFlashStop()
			e.barFlashStop = nil
		}
		e.barFading = false
	}
}

// barFlashVisible reports whether id's bars are shown or fading in or out
// by a scroll flash or hover animation.
func (e *engine) barFlashVisible(id nodeID) bool {
	f := e.barFlashOf(id)
	if f == nil {
		return false
	}
	now := e.now
	if now.IsZero() {
		now = e.clock()
	}
	if !f.until.IsZero() && now.Before(f.until) {
		return true
	}
	if f.on {
		return true
	}
	return e.barAlphaAt(f, now) > 0
}

// barFlashAlpha returns the opacity (0..1) of id's bar animation.
func (e *engine) barFlashAlpha(id nodeID) float32 {
	f := e.barFlashOf(id)
	if f == nil {
		return 0
	}
	now := e.now
	if now.IsZero() {
		now = e.clock()
	}
	return e.barAlphaAt(f, now)
}
