package iui

import (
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

// Slider is the Material 3 slider: a 4 DIP track in the primary and
// secondary container tones, a 20 DIP primary handle with a 6 DIP gap to
// the track either side, and a state layer while hovered or pressed.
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
		track     = float32(4)
		trackHalf = track / 2
		handle    = float32(10)
		gap       = float32(6)
		halo      = float32(14)
	)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		f := sliderFraction(value.Peek(), lo, hi)
		state := float32(0)
		if p.Pressed() {
			state = 0.10
		} else if p.Hovered() {
			state = 0.08
		}
		if vertical {
			x := r.X + r.W/2
			top, bottom := r.Y+handle, r.Y+r.H-handle
			cy := bottom - (bottom-top)*f
			if state > 0 {
				p.Fill(ui.Rect{X: x - halo, Y: cy - halo, W: halo * 2, H: halo * 2}, Primary.Alpha(state), halo)
			}
			if fill := (r.Y + r.H) - (cy + handle + gap); fill > 0 {
				p.Fill(ui.Rect{X: x - trackHalf, Y: cy + handle + gap, W: track, H: fill}, Primary, trackHalf)
			}
			if rest := (cy - handle - gap) - r.Y; rest > 0 {
				p.Fill(ui.Rect{X: x - trackHalf, Y: r.Y, W: track, H: rest}, SecondaryContainer, trackHalf)
			}
			p.Fill(ui.Rect{X: x - handle, Y: cy - handle, W: handle * 2, H: handle * 2}, Primary, handle)
			return
		}
		y := r.Y + r.H/2
		left, right := r.X+handle, r.X+r.W-handle
		cx := left + (right-left)*f
		if state > 0 {
			p.Fill(ui.Rect{X: cx - halo, Y: y - halo, W: halo * 2, H: halo * 2}, Primary.Alpha(state), halo)
		}
		if fill := (cx - handle - gap) - r.X; fill > 0 {
			p.Fill(ui.Rect{X: r.X, Y: y - trackHalf, W: fill, H: track}, Primary, trackHalf)
		}
		if rest := (r.X + r.W) - (cx + handle + gap); rest > 0 {
			p.Fill(ui.Rect{X: cx + handle + gap, Y: y - trackHalf, W: rest, H: track}, SecondaryContainer, trackHalf)
		}
		p.Fill(ui.Rect{X: cx - handle, Y: y - handle, W: handle * 2, H: handle * 2}, Primary, handle)
	})
	ui.Effect(func() {
		_ = value.Get()
		el.Repaint()
	})
	return el
}

// sliderFraction returns where v lies from lo to hi, from 0 to 1.
func sliderFraction(v, lo, hi float64) float32 {
	if hi <= lo {
		return 0
	}
	return float32(max(0, min(1, (v-lo)/(hi-lo))))
}
