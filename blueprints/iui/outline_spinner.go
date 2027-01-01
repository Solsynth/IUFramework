package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// OutlineSpinnerOptions configures an OutlineSpinner.
type OutlineSpinnerOptions struct {
	// Radius is the corner radius of the outline the arc laps;
	// RadiusCapsule (the default when zero) follows the box's own height
	// as a capsule.
	Radius float32
	// Stroke is the arc's thickness in DIPs; 2 when zero.
	Stroke float32
	// Color paints the arc; Primary when zero.
	Color s.Color
	// Label names the spinner for assistive technology.
	Label string
}

// OutlineSpinner paints an arc that laps its own box's outline, so a
// loading surface follows its shape rather than showing a separate round
// ring: Solian's pill headers spin the capsule's edge while they sync.
// One lap takes 1.1 seconds and the arc covers about a quarter of the
// perimeter. The spinner fills its box; put it over the surface it laps.
func OutlineSpinner(opts ...OutlineSpinnerOptions) ui.Element {
	var o OutlineSpinnerOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Radius <= 0 {
		o.Radius = RadiusCapsule
	}
	if o.Stroke <= 0 {
		o.Stroke = 2
	}
	if o.Color == (s.Color{}) {
		o.Color = Primary
	}
	el := ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).PassThrough(true)
	if o.Label != "" {
		el.Label(o.Label)
	}
	const (
		sweep  = float32(0.26)
		period = int64(1100 * time.Millisecond)
	)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		// Inset by half the stroke so its outer edge lands on the box's
		// outline rather than half a stroke outside it.
		box := ui.Rect{X: r.X + o.Stroke/2, Y: r.Y + o.Stroke/2, W: r.W - o.Stroke, H: r.H - o.Stroke}
		if box.W <= 0 || box.H <= 0 {
			return
		}
		start := float32(p.Now().UnixNano()%period) / float32(period)
		if start+sweep <= 1 {
			arc := outlinePath(box, o.Radius)
			arc.Cap(ui.RoundCap).Trim(start, start+sweep)
			p.StrokePath(&arc, o.Stroke, o.Color)
		} else {
			// The lap straddles the seam at the top of the outline: paint
			// the tail and the head separately.
			tail := outlinePath(box, o.Radius)
			tail.Cap(ui.RoundCap).Trim(start, 1)
			p.StrokePath(&tail, o.Stroke, o.Color)
			head := outlinePath(box, o.Radius)
			head.Cap(ui.RoundCap).Trim(0, start+sweep-1)
			p.StrokePath(&head, o.Stroke, o.Color)
		}
		p.RepaintAfter(16 * time.Millisecond)
	})
	return el
}

// outlinePath returns the outline of r rounded by radius, starting at the
// middle of its top edge and running clockwise, so an arc trimmed off it
// begins at the top as a lap does.
func outlinePath(r ui.Rect, radius float32) ui.Path {
	rad := min(radius, min(r.W, r.H)/2)
	var p ui.Path
	centerX, top, bottom, left := r.X+r.W/2, r.Y, r.Y+r.H, r.X
	right := r.X + r.W
	p.MoveTo(centerX, top)
	if rad <= 0 {
		p.LineTo(right, top).LineTo(right, bottom).LineTo(left, bottom).LineTo(left, top).Close()
		return p
	}
	const bezier = 0.5522848 // quarter-circle cubic control length
	c := rad * bezier
	p.LineTo(right-rad, top)
	p.CubeTo(right-rad+c, top, right, top+rad-c, right, top+rad)
	p.LineTo(right, bottom-rad)
	p.CubeTo(right, bottom-rad+c, right-rad+c, bottom, right-rad, bottom)
	p.LineTo(left+rad, bottom)
	p.CubeTo(left+rad-c, bottom, left, bottom-rad+c, left, bottom-rad)
	p.LineTo(left, top+rad)
	p.CubeTo(left, top+rad-c, left+rad-c, top, left+rad, top)
	p.Close()
	return p
}
