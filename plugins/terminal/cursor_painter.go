package terminal

import (
	"math"
	"time"

	"src.solsynth.dev/islandui/iuf/plugins/terminal/internal/vt"
	"src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// CursorPainter paints the cursor in place of the view's own
// (Options.CursorPainter), as an animated cursor that glides from cell to
// cell, leaves a trail or glows does. The view calls it twice a frame,
// once a layer (CursorPaint.Layer); each layer covers the whole view, so
// a painter may paint between two places of the cursor. One that animates
// asks for frames with p.RepaintNext or RepaintAfter until it rests, and
// reads the time with p.Now. It runs on the main thread, while the view
// paints: it paints, and changes nothing of the terminal.
type CursorPainter func(p *ui.Painter, c CursorPaint)

// CursorLayer is where a CursorPainter paints.
type CursorLayer int

const (
	// CursorUnder is over the background, under the rows' text.
	CursorUnder CursorLayer = iota
	// CursorOver is over the text, under an input method's composition
	// and the scroll bar.
	CursorOver
)

// CursorPaint is the cursor a CursorPainter paints.
type CursorPaint struct {
	Layer CursorLayer
	// Shown is false while the cursor is hidden, blinked off, out of view
	// or under an input method's composition; Cell is still its cell.
	Shown bool
	// Cell is the cursor's cell (two of them for a wide character), and
	// Rect what the view's own cursor fills of it: the cell for a block,
	// a thin part of it for a bar or an underline.
	Cell, Rect ui.Rect
	// Style is the cursor's shape, as programs set it; a block shows
	// hollow, the view's own, while the view is not Focused. Blinking
	// says it blinks, which Shown follows.
	Style             CursorStyle
	Focused, Blinking bool
	// Color is the cursor's, and TextColor that of the text under a block.
	Color, TextColor style.Color
	// Grid is the grid's box, and CellSize the size of a cell, in DIPs.
	Grid     ui.Rect
	CellSize ui.Size

	v                *view
	ox, oy, cw, base float32
	ch               float32
}

// DrawText paints the text of the cells under r in color c, clipped to
// r: the letter under a block cursor the painter moves.
func (c CursorPaint) DrawText(p *ui.Painter, r ui.Rect, col style.Color) {
	v := c.v
	if v == nil || c.cw <= 0 || c.ch <= 0 {
		return
	}
	p.Clip(r, 0, func() {
		y0 := max(int((r.Y-c.oy)/c.ch), 0)
		y1 := min(int((r.Y+r.H-c.oy)/c.ch), len(v.lines)-1)
		x0, x1 := int((r.X-c.ox)/c.cw)-1, int((r.X+r.W-c.ox)/c.cw)+1
		for y := y0; y <= y1; y++ {
			line := &v.lines[y]
			ry := c.oy + float32(y)*c.ch
			for _, run := range line.runs {
				for i, x := range run.cols {
					if int(x) >= x0 && int(x) <= x1 {
						p.Glyphs(run.glyphs[i:i+1], c.ox, ry+c.base+run.dy, col)
					}
				}
			}
			for _, b := range line.boxes {
				if b.x >= x0 && b.x <= x1 {
					drawBox(p, b.r, ui.Rect{X: c.ox + float32(b.x)*c.cw, Y: ry, W: c.cw, H: c.ch}, col)
				}
			}
		}
	})
}

// SetCursorPainter changes what paints the cursor, as
// Options.CursorPainter; nil gives it back to the view.
func (t *Terminal) SetCursorPainter(f CursorPainter) {
	t.mu.Lock()
	t.opts.CursorPainter = f
	t.painterGen++
	t.mu.Unlock()
	t.redraw()
}

// paintCursor has the view's CursorPainter, if any, paint the cursor's
// layer in the view's box r.
func (v *view) paintCursor(p *ui.Painter, layer CursorLayer, r ui.Rect) {
	f := v.painter
	if f == nil || v.theme == nil || v.scale == 0 {
		return
	}
	ox, oy, cw, ch, base := v.grid(r)
	cu := v.cursor
	shown, c, text, _ := v.cursorRect(ox, oy, cw, ch)
	x := cu.X
	if cu.WideTail && x > 0 {
		x--
	}
	w := cw
	if v.wideAt(cu.Y, x) {
		w *= 2
	}
	cell := ui.Rect{X: ox + float32(x)*cw, Y: oy + float32(cu.Y)*ch, W: w, H: ch}
	if c == (style.Color{}) {
		c, text = v.cursorColors()
	}
	f(p, CursorPaint{
		Layer: layer, Shown: shown.W > 0, Cell: cell, Rect: shown,
		Style: cursorStyleOf(cu.Style), Focused: v.focused, Blinking: cu.Blinking && !v.t.opts.NoBlink,
		Color: c, TextColor: text,
		Grid:     ui.Rect{X: ox, Y: oy, W: float32(v.cols) * cw, H: float32(v.rows) * ch},
		CellSize: ui.Size{Width: cw, Height: ch},
		v:        v, ox: ox, oy: oy, cw: cw, ch: ch, base: base,
	})
}

// cursorStyleOf returns the CursorStyle of the terminal's cursor style.
func cursorStyleOf(s vt.CursorStyle) CursorStyle {
	switch s {
	case vt.CursorBar:
		return CursorBar
	case vt.CursorUnderline:
		return CursorUnderline
	}
	return CursorBlock
}

// GlideCursor returns a CursorPainter that eases the cursor between cells
// over d, as the Flutter app's animated cursor does. A zero or negative d
// draws the cursor in place. The painter animates only while it paints and
// drives its own frames, so no timers run once the cursor rests.
func GlideCursor(d time.Duration) CursorPainter {
	if d <= 0 {
		d = 90 * time.Millisecond
	}
	var st glideCursor
	st.d = d
	return st.paint
}

type glideCursor struct {
	d        time.Duration
	have     bool
	grid     ui.Rect
	from     ui.Rect
	to       ui.Rect
	start    time.Time
	moving   bool
	finished bool
}

func (g *glideCursor) paint(p *ui.Painter, c CursorPaint) {
	if !c.Shown {
		return
	}
	now := p.Now()
	cur := g.at(now, c)
	if c.Layer == CursorUnder {
		if c.Style == CursorBlock && !c.Focused {
			p.Border(cur, c.Color, 1, 0)
		} else {
			p.Fill(cur, c.Color, 0)
		}
		if g.moving {
			p.RepaintNext()
		}
		return
	}
	if c.Layer == CursorOver && c.Style == CursorBlock && c.Focused {
		c.DrawText(p, cur, c.TextColor)
		if g.moving {
			p.RepaintNext()
		}
	}
}

// at advances the glide to now and returns the cursor shape in the cell's
// place relative to the grid.
func (g *glideCursor) at(now time.Time, c CursorPaint) ui.Rect {
	cell := c.Cell
	if !g.have || g.grid != c.Grid {
		g.have = true
		g.grid = c.Grid
		g.from, g.to = cell, cell
		g.moving = false
	} else if g.to != cell {
		prev := g.value(now)
		g.from = prev
		g.to = cell
		g.start = now
		g.moving = g.from != g.to
	}
	cur := g.value(now)
	if !g.moving {
		cur = g.to
	}
	scaleW := float32(1)
	if c.Cell.W > 0 {
		scaleW = cur.W / c.Cell.W
	}
	shape := ui.Rect{
		X: cur.X + (c.Rect.X - c.Cell.X),
		Y: cur.Y + (c.Rect.Y - c.Cell.Y),
		W: c.Rect.W * scaleW,
		H: c.Rect.H,
	}
	return shape
}

func (g *glideCursor) value(now time.Time) ui.Rect {
	if !g.moving {
		return g.to
	}
	t := float64(now.Sub(g.start)) / float64(g.d)
	if t >= 1 {
		g.moving = false
		return g.to
	}
	if t < 0 {
		t = 0
	}
	e := 1 - math.Pow(1-t, 3)
	return ui.Rect{
		X: g.from.X + (g.to.X-g.from.X)*float32(e),
		Y: g.from.Y + (g.to.Y-g.from.Y)*float32(e),
		W: g.from.W + (g.to.W-g.from.W)*float32(e),
		H: g.from.H + (g.to.H-g.from.H)*float32(e),
	}
}
