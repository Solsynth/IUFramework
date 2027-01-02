package ui

import (
	"math"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/reactive"
	"src.solsynth.dev/islandui/iuf/internal/scene"
	"src.solsynth.dev/islandui/iuf/style"
)

const (
	menuLiftOpenDur  = 220 * time.Millisecond
	menuLiftCloseDur = 170 * time.Millisecond
	menuLiftScale    = float32(1.03)
	menuLiftBlur     = float32(12)
	menuLiftMargin   = float32(12)
	menuLiftReserve  = float32(280)
	menuLiftFallback = float32(12)
)

// ContextMenuPreview sets an optional function returning the element to
// paint as the floating preview while el's context menu is open on
// platforms that lift context menus (iOS). Returning an existing element
// in the tree lifts and repaints that element directly; returning a newly
// built element mounts and lays it out at el's width as the preview (useful
// when el has a transparent background). Returning the zero Element falls
// back to lifting el itself.
//
// It may be called before or after ContextMenu.
func (el Element) ContextMenuPreview(build func() Element) Element {
	if id := el.node(); id != 0 {
		el.c.e.x(id).moreOf().menuPreview = build
	}
	return el
}

// menuLifter is the interface engine holds so apps without context menus
// do not link menuLift's code.
type menuLifter interface {
	beforePaint(e *engine)
	tick(e *engine, now time.Time)
	animating() bool
	needsPaint() bool
	paint(e *engine, pw, ph int, s float32, corner float32) bool
	close()
}

type menuLift struct {
	e *engine

	// target is the existing node being lifted (either the menu trigger's
	// element or an attached element returned by ContextMenuPreview).
	// customRoot is non-zero when ContextMenuPreview returned a newly
	// created detached element.
	target     nodeID
	targetGen  uint32
	customRoot nodeID
	root       *reactive.Owner
	scope      *Theme

	// copied tracks an attached node repainted with p.copying so
	// beforePaint taints it for the next normal frame.
	copied    nodeID
	copiedGen uint32

	srcRect     Rect
	dstRect     Rect
	targetScale float32
	radii       [4]float32
	fallbackBG  style.Color
	hasFallback bool

	layers   map[*effectState]*effectState
	bgCanvas *scene.Image

	progress  float32
	from      float32
	closing   bool
	startTime time.Time
	dirty     bool
	laidW     float32
	laidH     float32
}

// startMenuLift creates and installs a menuLift for trigger id, returning
// the anchor rectangle in window DIPs for the native menu and an onClosing
// callback to start the dismiss animation.
func (e *engine) startMenuLift(id nodeID) (anchor platform.Rect, onClosing func()) {
	if prev, _ := e.menuLift.(*menuLift); prev != nil {
		prev.dispose(e)
		e.menuLift = nil
	}
	src := e.shownBox(id)
	if src.W <= 0 || src.H <= 0 {
		return platform.Rect{}, nil
	}
	l := &menuLift{
		e:           e,
		target:      id,
		targetGen:   e.n(id).gen,
		srcRect:     src,
		targetScale: menuLiftScale,
		dirty:       true,
		startTime:   e.now,
	}
	if l.startTime.IsZero() {
		l.startTime = e.clock()
	}

	var previewFn func() Element
	if xe := e.ext[id]; xe != nil {
		previewFn = xe.more.menuPreview
	}
	if previewFn != nil {
		holder := e.alloc(kindBox)
		l.root = reactive.NewRoot()
		var got Element
		l.root.Run(func() {
			defer e.ctx.enter()()
			savedParent, savedBefore := e.ctx.parent, e.ctx.before
			e.ctx.parent, e.ctx.before = holder, 0
			defer func() { e.ctx.parent, e.ctx.before = savedParent, savedBefore }()
			got = previewFn()
		})
		if pid := got.node(); pid != 0 && e.alive(pid, e.n(pid).gen) {
			if e.n(pid).parent == holder {
				// Newly constructed preview element built under holder.
				e.detach(pid)
				e.remove(holder)
				l.target = 0
				l.targetGen = 0
				l.customRoot = pid
				l.scope = e.scopedTheme(id)
			} else if e.n(pid).parent != 0 {
				// Existing element already attached in the tree: lift it directly.
				e.remove(holder)
				l.target = pid
				l.targetGen = e.n(pid).gen
				l.srcRect = e.shownBox(pid)
				l.scope = e.scopedTheme(pid)
			} else {
				e.remove(holder)
			}
		} else {
			e.remove(holder)
		}
	}
	if l.customRoot == 0 {
		l.scope = e.scopedTheme(l.target)
		l.computeFallbackBG(e)
		l.radii = l.nodeRadii(e, l.target)
	} else {
		l.layoutCustom(e)
		n := e.n(l.customRoot)
		if n.w > 0 && n.h > 0 {
			l.srcRect = Rect{
				X: src.X + (src.W-n.w)/2,
				Y: src.Y + (src.H-n.h)/2,
				W: n.w,
				H: n.h,
			}
		}
		l.radii = l.nodeRadii(e, l.customRoot)
	}

	l.computeDstRect(e)
	if e.reduceMotion || e.instant {
		l.progress = 1
	}
	e.menuLift = l
	e.paintDirty = paintDirtyMany
	e.wake()

	r := l.dstRect
	return platform.Rect{
		X:      int(math.Round(float64(r.X))),
		Y:      int(math.Round(float64(r.Y))),
		Width:  int(math.Round(float64(r.W))),
		Height: int(math.Round(float64(r.H))),
	}, l.startClosing
}

func (l *menuLift) computeFallbackBG(e *engine) {
	id := l.target
	bg := e.theme.Resolve(e.paintStyle(id).Background)
	if bg.A == 255 {
		l.hasFallback = false
		return
	}
	for p := e.n(id).parent; p != 0; p = e.n(p).parent {
		c := e.theme.Resolve(e.paintStyle(p).Background)
		if c.A == 255 {
			l.fallbackBG = c
			l.hasFallback = true
			return
		}
	}
	if e.cur != nil && e.cur.Background.A == 255 {
		c := e.cur.Background
		l.fallbackBG = style.Color{R: c.R, G: c.G, B: c.B, A: c.A}
		l.hasFallback = true
		return
	}
	if e.theme.Dark {
		l.fallbackBG = style.RGB(28, 28, 30)
	} else {
		l.fallbackBG = style.RGB(255, 255, 255)
	}
	l.hasFallback = true
}

func (l *menuLift) nodeRadii(e *engine, id nodeID) [4]float32 {
	out := e.paintStyle(id).radii()
	if out == ([4]float32{}) && l.hasFallback {
		return [4]float32{menuLiftFallback, menuLiftFallback, menuLiftFallback, menuLiftFallback}
	}
	return out
}

func (l *menuLift) layoutCustom(e *engine) {
	if l.customRoot == 0 {
		return
	}
	maxW := max(min(l.srcRect.W, e.width-2*menuLiftMargin), 1)
	if l.laidW == maxW && l.laidH == e.height && !layoutDirty(e.n(l.customRoot)) {
		return
	}
	savedTheme := e.theme
	if l.scope != nil {
		e.theme = e.drawnScoped(l.scope)
	}
	w, h := e.measure(l.customRoot, maxW, inf)
	w = min(max(w, 1), maxW)
	h = max(h, 1)
	e.place(l.customRoot, 0, 0)
	e.layWIndep, e.layHIndep = true, true
	e.arrange(l.customRoot, w, h)
	e.layWIndep, e.layHIndep = false, false
	e.theme = savedTheme
	l.laidW, l.laidH = maxW, e.height
}

func (l *menuLift) computeDstRect(e *engine) {
	src := l.srcRect
	topPad := max(float32(e.insets.Top), 20) + menuLiftMargin
	botPad := max(float32(e.insets.Bottom), 20) + menuLiftMargin
	availW := max(e.width-2*menuLiftMargin, 1)
	availH := max(e.height-topPad-botPad, 1)

	scale := menuLiftScale
	if src.W*scale > availW {
		scale = min(scale, availW/max(src.W, 1))
	}
	if src.H*scale > availH {
		scale = min(scale, availH/max(src.H, 1))
	}
	l.targetScale = scale

	dw := src.W * scale
	dh := src.H * scale
	dx := src.X - (dw-src.W)/2
	dx = max(menuLiftMargin, min(dx, e.width-menuLiftMargin-dw))

	dy := src.Y - (dh-src.H)/2
	reserve := min(menuLiftReserve, availH*0.45)

	fitsBelow := dy+dh <= e.height-botPad-reserve
	fitsAbove := dy >= topPad+reserve
	if !fitsBelow && !fitsAbove {
		if dh <= availH-reserve {
			dy = e.height - botPad - reserve - dh
		} else {
			dy = topPad
		}
	}
	dy = max(topPad, min(dy, e.height-botPad-dh))

	l.dstRect = Rect{X: dx, Y: dy, W: dw, H: dh}
}

func (l *menuLift) startClosing() {
	if l.closing {
		return
	}
	l.closing = true
	l.from = l.progress
	l.startTime = l.e.now
	if l.startTime.IsZero() {
		l.startTime = l.e.clock()
	}
	if l.e.reduceMotion || l.e.instant {
		l.progress = 0
	}
	l.dirty = true
	l.e.wake()
}

func (l *menuLift) close() {
	l.startClosing()
}

func (l *menuLift) animating() bool {
	if l.closing {
		return l.progress > 0
	}
	return l.progress < 1
}

func (l *menuLift) needsPaint() bool {
	return l.dirty || l.animating()
}

func (l *menuLift) beforePaint(e *engine) {
	if l.copied != 0 && e.alive(l.copied, l.copiedGen) {
		e.taint(l.copied)
	}
	l.copied = 0
}

func (l *menuLift) tick(e *engine, now time.Time) {
	if !l.closing {
		if l.progress < 1 {
			if e.reduceMotion || e.instant {
				l.progress = 1
			} else {
				u := float32(now.Sub(l.startTime)) / float32(menuLiftOpenDur)
				u = max(0, min(1, u))
				l.progress = easeOutCubic(u)
			}
			l.dirty = true
		}
		return
	}
	if l.progress > 0 {
		if e.reduceMotion || e.instant {
			l.progress = 0
		} else {
			u := float32(now.Sub(l.startTime)) / float32(menuLiftCloseDur)
			u = max(0, min(1, u))
			l.progress = l.from * (1 - easeOutCubic(u))
		}
		l.dirty = true
	}
	if l.progress <= 0 {
		l.dispose(e)
		e.menuLift = nil
		// Ensure the next normal frame paints fresh without copying stale
		// op ranges recorded while painting into bgCanvas.
		e.prev.Frame = 0
		e.paintDirty = paintDirtyMany
	}
}

func (l *menuLift) dispose(e *engine) {
	if l.copied != 0 && e.alive(l.copied, l.copiedGen) {
		e.taint(l.copied)
	}
	l.copied = 0
	if l.bgCanvas != nil {
		l.bgCanvas.Transient = true
		l.bgCanvas = nil
	}
	if l.root != nil {
		l.root.Dispose()
		l.root = nil
	}
	if l.customRoot != 0 && e.alive(l.customRoot, e.n(l.customRoot).gen) {
		e.remove(l.customRoot)
		l.customRoot = 0
	}
}

func easeOutCubic(t float32) float32 {
	inv := 1 - t
	return 1 - inv*inv*inv
}

func (l *menuLift) paint(e *engine, pw, ph int, s float32, corner float32) bool {
	l.dirty = false
	t := l.progress
	if t <= 0 {
		return false
	}
	if l.customRoot != 0 {
		l.layoutCustom(e)
	}
	l.computeDstRect(e)

	if l.bgCanvas == nil {
		l.bgCanvas = scene.NewCanvas(pw, ph)
		l.bgCanvas.Transient = true
	} else if l.bgCanvas.W != pw || l.bgCanvas.H != ph {
		l.bgCanvas.Resize(pw, ph)
	}
	cur := e.cur
	bgScene := l.bgCanvas.Scene
	bgClear := cur.Background
	bgScene.Reset(pw, ph, bgClear)
	bgScene.Scale = s
	bgScene.MaskAtlas, bgScene.ColorAtlas, bgScene.Text = cur.MaskAtlas, cur.ColorAtlas, cur.Text

	under := e.opaqueUnder[:0]
	if bgScene.Background.A == 255 {
		under = append(under, opaqueBox{r: Rect{0, 0, e.width, e.height}, opaque: true})
	}
	bgPainter := Painter{
		e: e, s: bgScene, prev: bgScene, scale: s, opacity: 1,
		clip: Rect{0, 0, e.width, e.height}, under: under, holes: e.holes[:0], sameHoles: true,
	}
	bgPainter.node(e.root, 0, 0, [3]int32{}, [3]int32{}, true)
	lift, _ := e.matches.(lifter)
	if lift != nil {
		lift.paintLifted(&bgPainter, e.root)
	}
	for _, layer := range e.layers {
		var saved Stats
		if inspectorBuilt {
			saved = e.stats
		}
		if e.themed {
			e.withTheme(layer.root, func() { bgPainter.node(layer.root, 0, 0, [3]int32{}, [3]int32{}, true) })
		} else {
			bgPainter.node(layer.root, 0, 0, [3]int32{}, [3]int32{}, true)
		}
		if lift != nil {
			lift.paintLifted(&bgPainter, layer.root)
		}
		if inspectorBuilt && layer.flags&layerUncounted != 0 {
			e.stats = saved
		}
	}
	if e.gesture != nil {
		e.gesture.paint(&bgPainter)
	}
	if e.touch != nil {
		e.touch.paintTop(&bgPainter)
	}
	e.opaqueUnder = bgPainter.under[:0]
	e.holes, e.lastHoles = e.lastHoles[:0], bgPainter.holes

	l.bgCanvas.Changed()
	cur.Canvases = append(cur.Canvases, l.bgCanvas)
	imgIdx := cur.AddImage(l.bgCanvas)

	// Draw unblurred background first so screen edges never show a dark/transparent
	// halo from PassClear in ImageBlurPass, then draw the blurred background over it
	// expanded slightly past the viewport edge.
	cur.Ops = append(cur.Ops, scene.Op{
		Kind:     scene.OpImage,
		Rect:     scene.Rect{W: float32(pw), H: float32(ph)},
		Src:      scene.Rect{W: float32(pw), H: float32(ph)},
		ImageIdx: imgIdx,
	})
	blurPx := menuLiftBlur * t * s
	if blurPx > 0.25 {
		pad := 2 * blurPx
		cur.Ops = append(cur.Ops, scene.Op{
			Kind:     scene.OpImage,
			Rect:     scene.Rect{X: -pad, Y: -pad, W: float32(pw) + 2*pad, H: float32(ph) + 2*pad},
			Src:      scene.Rect{W: float32(pw), H: float32(ph)},
			ImageIdx: imgIdx,
			Blur:     blurPx,
		})
	}

	// Dimmed scrim over the blurred backdrop.
	scrimAlpha := float32(0.28)
	if e.theme.Dark {
		scrimAlpha = 0.48
	}
	cur.Ops = append(cur.Ops, scene.Op{
		Kind:  scene.OpFill,
		Rect:  scene.Rect{W: float32(pw), H: float32(ph)},
		Color: scene.Color{A: uint8(math.Round(float64(scrimAlpha * t * 255)))},
	})

	// Interpolated floating preview rectangle and scale.
	ix := l.srcRect.X + (l.dstRect.X-l.srcRect.X)*t
	iy := l.srcRect.Y + (l.dstRect.Y-l.srcRect.Y)*t
	iw := l.srcRect.W + (l.dstRect.W-l.srcRect.W)*t
	ih := l.srcRect.H + (l.dstRect.H-l.srcRect.H)*t
	k := 1 + (l.targetScale-1)*t

	p := &Painter{
		e: e, s: cur, prev: cur, scale: s, opacity: 1,
		clip: Rect{0, 0, e.width, e.height},
	}

	pr := [4]float32{
		l.radii[0] * s * k,
		l.radii[1] * s * k,
		l.radii[2] * s * k,
		l.radii[3] * s * k,
	}
	boxPx := scene.Rect{X: ix * s, Y: iy * s, W: iw * s, H: ih * s}
	// Soft floating elevation shadow behind the lifted preview.
	shadowBlur := (28 * t) * s
	shadowY := (12 * t) * s
	shadowAlpha := uint8(math.Round(float64(0.32 * t * 255)))
	cur.Ops = append(cur.Ops, scene.Op{
		Kind:       scene.OpShadow,
		Rect:       scene.Rect{X: boxPx.X, Y: boxPx.Y + shadowY, W: boxPx.W, H: boxPx.H},
		Radii:      pr,
		Continuous: continuousCorners,
		Color:      scene.Color{A: shadowAlpha},
		Blur:       shadowBlur,
		Cast:       boxPx,
		CastRadii:  pr,
	})

	// Fallback opaque rounded backing for transparent elements without a custom preview.
	if l.customRoot == 0 && l.hasFallback {
		cur.Ops = append(cur.Ops, scene.Op{
			Kind:       scene.OpFill,
			Rect:       boxPx,
			Radii:      pr,
			Continuous: continuousCorners,
			Color:      sceneColor(l.fallbackBG),
		})
	}

	if l.layers == nil {
		l.layers = map[*effectState]*effectState{}
	}
	savedTheme := e.theme
	if l.scope != nil {
		e.theme = e.drawnScoped(l.scope)
	}
	m := Matrix{A: k, D: k, X: ix, Y: iy}
	if l.customRoot != 0 {
		p.copying, p.copies = true, l.layers
		p.Transform(m, func() {
			p.node(l.customRoot, 0, 0, [3]int32{}, [3]int32{}, false)
		})
		p.copying, p.copies = false, nil
	} else if e.alive(l.target, l.targetGen) {
		n := e.n(l.target)
		p.copying, p.copies = true, l.layers
		p.Transform(m, func() {
			if l.hasFallback && (l.radii != [4]float32{}) {
				p.Clip(Rect{0, 0, l.srcRect.W, l.srcRect.H}, l.radii[0], func() {
					p.node(l.target, -n.x, -n.y, [3]int32{}, [3]int32{}, false)
				})
			} else {
				p.node(l.target, -n.x, -n.y, [3]int32{}, [3]int32{}, false)
			}
		})
		p.copying, p.copies = false, nil
		l.copied, l.copiedGen = l.target, l.targetGen
	}
	e.theme = savedTheme
	e.painter = *p
	return true
}
