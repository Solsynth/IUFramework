package iui

import (
	"math"
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// ProgressRingOptions configures a ProgressRing.
type ProgressRingOptions struct {
	// Size is the diameter in DIPs; 24 when zero.
	Size float32
	// Stroke is the ring's thickness in DIPs; 3 when zero.
	Stroke float32
	// Color paints the progress arc; Primary when zero.
	Color s.Color
	// Track paints the full circle under the arc; LineSoft when zero.
	Track s.Color
	// Value returns the fraction 0..1, or a negative number for an
	// indeterminate spinner whose arc turns while the work's extent is
	// unknown (a file still being prepared). nil is zero.
	Value func() float32
	// Label names the ring for assistive technology.
	Label string
}

// Material 3's indeterminate circular indicator: the arc grows over the
// first half of each cycle and shrinks over the second, while the ring turns
// a full turn every 2222 ms. The cycle and rotation match Android's
// progress_indeterminate_material and progress_indeterminate_rotation.
const (
	spinCycle = 1333 * time.Millisecond
	spinTurn  = 2222 * time.Millisecond
)

// fastOutSlowIn is Material's standard easing, cubic-bezier(0.4, 0, 0.2, 1),
// which the indeterminate arc uses to grow and shrink.
var fastOutSlowIn = ui.CubicBezier(0.4, 0, 0.2, 1)

// ProgressRing draws a Material 3 circular progress indicator: a track
// circle with a rounded progress arc starting at the top, or an
// indeterminate arc that grows, shrinks and turns while Value is negative.
// The ring paints itself on the element's box; put content (a status glyph)
// over it in a Stack.
func ProgressRing(opts ...ProgressRingOptions) ui.Element {
	var o ProgressRingOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Size <= 0 {
		o.Size = 24
	}
	if o.Stroke <= 0 {
		o.Stroke = 3
	}
	if o.Color == (s.Color{}) {
		o.Color = Primary
	}
	if o.Track == (s.Color{}) {
		o.Track = LineSoft
	}
	el := ui.Box().Style(s.Of(s.Width(o.Size), s.Height(o.Size), s.NoShrink(true))).Role(ui.RoleProgress)
	if o.Label != "" {
		el.Label(o.Label)
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius := (min(r.W, r.H) - o.Stroke) / 2
		if radius <= 0 {
			return
		}
		if o.Track != (s.Color{}) {
			var track ui.Path
			track.Circle(cx, cy, radius)
			p.StrokePath(&track, o.Stroke, o.Track)
		}
		value := float32(0)
		if o.Value != nil {
			value = o.Value()
		}
		sweep := float32(0)
		if value < 0 {
			now := p.Now()
			u := float32(now.UnixNano()%int64(spinCycle)) / float32(spinCycle)
			head := fastOutSlowIn(min(u/0.5, 1))
			tail := float32(0)
			if u > 0.5 {
				tail = fastOutSlowIn((u - 0.5) / 0.5)
			}
			turn := float32(now.UnixNano()%int64(spinTurn)) / float32(spinTurn)
			// The heading is measured clockwise from the top, matching
			// drawRingArc's angle convention.
			start := tail*1.5*math.Pi + turn*2*math.Pi + u*0.5*math.Pi
			sweep = max(head*1.5*math.Pi-tail*1.5*math.Pi, 0.001)
			drawRingArc(p, cx, cy, radius, o.Stroke, start, sweep, o.Color)
			// Keep turning until the caller stops drawing an indeterminate
			// value.
			p.RepaintAfter(16 * time.Millisecond)
			return
		}
		if value > 1 {
			value = 1
		}
		sweep = value * 2 * math.Pi
		if sweep <= 0 {
			return
		}
		drawRingArc(p, cx, cy, radius, o.Stroke, 0, sweep, o.Color)
	})
	if o.Value != nil {
		ui.Effect(func() {
			_ = o.Value()
			el.Repaint()
		})
	}
	return el
}

// drawRingArc strokes an arc of radius r around cx, cy from start (radians,
// clockwise from the top at 0) through sweep, with round ends.
func drawRingArc(p *ui.Painter, cx, cy, r, width, start, sweep float32, color s.Color) {
	// A full circle needs no endpoints that meet at the top: stroking a
	// closed circle keeps its join clean.
	if sweep >= 2*math.Pi-0.001 {
		var full ui.Path
		full.Circle(cx, cy, r)
		p.StrokePath(&full, width, color)
		return
	}
	const maxSeg = math.Pi / 24
	n := max(2, int(math.Ceil(float64(sweep/maxSeg))))
	var path ui.Path
	for i := 0; i <= n; i++ {
		a := start + sweep*float32(i)/float32(n)
		x := cx + r*float32(math.Sin(float64(a)))
		y := cy - r*float32(math.Cos(float64(a)))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Cap(ui.RoundCap)
	p.StrokePath(&path, width, color)
}
