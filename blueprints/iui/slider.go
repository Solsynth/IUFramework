package iui

import (
	"math"
	"strconv"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// SliderOptions configures a Slider.
type SliderOptions struct {
	// Label names the slider for assistive technology.
	Label string
	// Orientation lays the slider across (Horizontal, the zero value) or
	// up from lo at the bottom (Vertical).
	Orientation ui.Orientation
	// Step, when positive, snaps the value to lo and multiples of Step from
	// it; Page Up and Page Down move by LargeStep, or a tenth of the range.
	Step, LargeStep float64
}

// Slider is the Material 3 slider: a continuous rounded track with a raised
// active segment, a circular primary handle with a state layer, and the
// current value in a drop-shaped indicator above the handle while dragged.
// Press or drag it to set the value; the arrows, Page Up and Page Down and
// Home and End step it while it has focus. Name it with Label.
//
//	Slider(volume, 0, 100, SliderOptions{Label: "Volume"}).Style(s.Width(240))
func Slider(value *ui.Signal[float64], lo, hi float64, opts ...SliderOptions) ui.Element {
	var o SliderOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	vertical := o.Orientation == ui.Vertical
	el := ui.SliderBase(value, lo, hi, ui.SliderOptions{
		Orientation: o.Orientation, Step: o.Step, LargeStep: o.LargeStep,
	})
	// The padding holds the handle and its state layer at the ends, and
	// SliderBase maps the pointer across the content box inside it.
	base := s.Of(s.MinWidth(80), s.Radius(RadiusControl), s.Cursor(s.CursorPointer))
	if vertical {
		base = s.Of(base, s.Width(32), s.MinHeight(80), s.PaddingY(14))
	} else {
		base = s.Of(base, s.Height(32), s.PaddingX(14))
	}
	el.Style(base)
	if o.Label != "" {
		el.Label(o.Label)
	}
	const (
		pad        = float32(14)
		trackH     = float32(4)
		activeH    = float32(6)
		thumbR     = float32(10)
		haloR      = float32(18)
		indicatorH = float32(28)
	)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		f := sliderFraction(value.Peek(), lo, hi)
		pressed := p.Pressed()
		state := float32(0)
		switch {
		case pressed:
			state = 0.12
		case p.Hovered():
			state = 0.08
		}
		drawHandle := func(cx, cy float32) {
			if state > 0 {
				p.Fill(ui.Rect{X: cx - haloR, Y: cy - haloR, W: haloR * 2, H: haloR * 2}, Primary.Alpha(state), haloR)
			}
			p.Fill(ui.Rect{X: cx - thumbR, Y: cy - thumbR, W: thumbR * 2, H: thumbR * 2}, Primary, thumbR)
		}
		drawIndicator := func(cx, cy float32) {
			if !pressed {
				return
			}
			label := sliderValueLabel(value.Peek(), lo, hi)
			text := p.ShapeText(label, s.Of(
				s.Font(FontSans), s.FontSize(12), s.FontWeight(s.Semibold), s.NoWrap(true),
			), 0)
			bodyW := max(float32(28), text.Width+16)
			bodyH := indicatorH
			tipY := cy - thumbR - 3
			bodyBottom := tipY - 6
			bodyCX := cx
			if r.W > bodyW+8 {
				bodyCX = max(r.X+bodyW/2+4, min(bodyCX, r.X+r.W-bodyW/2-4))
			}
			tail := &ui.Path{}
			tail.MoveTo(cx, tipY).LineTo(cx-10, tipY-10).LineTo(cx+10, tipY-10).Close()
			p.FillPath(tail, Primary)
			p.Fill(ui.Rect{X: bodyCX - bodyW/2, Y: bodyBottom - bodyH, W: bodyW, H: bodyH}, Primary, bodyH/2)
			p.Text(text, bodyCX-text.Width/2, bodyBottom-bodyH/2-text.Height/2, PrimaryContent)
		}

		if vertical {
			x := r.X + r.W/2
			top := r.Y + pad
			bottom := r.Y + r.H - pad
			cy := bottom - (bottom-top)*f
			// Continuous inactive track, then the active segment up from the
			// bottom edge to the handle.
			if bottom > top {
				p.Fill(ui.Rect{X: x - trackH/2, Y: top, W: trackH, H: bottom - top}, PillBg, trackH/2)
			}
			if h := bottom - cy; h > 0 {
				p.Fill(ui.Rect{X: x - activeH/2, Y: cy, W: activeH, H: h}, Primary, min(activeH/2, h/2))
			}
			drawHandle(x, cy)
			drawIndicator(x, cy)
			return
		}

		y := r.Y + r.H/2
		left := r.X + pad
		right := r.X + r.W - pad
		cx := left + (right-left)*f
		if right > left {
			p.Fill(ui.Rect{X: left, Y: y - trackH/2, W: right - left, H: trackH}, PillBg, trackH/2)
		}
		if w := cx - left; w > 0 {
			p.Fill(ui.Rect{X: left, Y: y - activeH/2, W: w, H: activeH}, Primary, min(activeH/2, w/2))
		}
		drawHandle(cx, y)
		drawIndicator(cx, y)
	})
	ui.Effect(func() {
		_ = value.Get()
		el.Repaint()
	})
	return el
}

// sliderValueLabel formats a slider value for its drag indicator: whole
// numbers on wide ranges such as volume or minutes, one decimal place on
// narrow ranges such as crossfade or balance.
func sliderValueLabel(v, lo, hi float64) string {
	if hi-lo >= 20 {
		return strconv.FormatFloat(math.Round(v), 'f', 0, 64)
	}
	rounded := math.Round(v*10) / 10
	if rounded == 0 {
		rounded = 0
	}
	return strconv.FormatFloat(rounded, 'f', 1, 64)
}

// sliderFraction returns where v lies from lo to hi, from 0 to 1.
func sliderFraction(v, lo, hi float64) float32 {
	if hi <= lo {
		return 0
	}
	return float32(max(0, min(1, (v-lo)/(hi-lo))))
}
