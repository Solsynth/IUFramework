package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// TypingDotsOptions configures a TypingDots indicator.
type TypingDotsOptions struct {
	// Color paints the dots; Dim when zero.
	Color s.Color
	// Uploading plays the upload variant: larger dots that bob higher, as
	// Solian's chat input shows while an attachment uploads.
	Uploading bool
	// Label names the indicator for assistive technology.
	Label string
}

// TypingDots paints the three bouncing dots of a chat typing indicator,
// matching Solian's ChatInput indicator: a 1.2 second loop where each dot
// rises, grows and brightens in turn. It costs only its painting while it
// shows, asking for the next frame without running a binding or laying
// anything out; while the desktop asks for less motion it rests at three
// quiet dots.
func TypingDots(opts ...TypingDotsOptions) ui.Element {
	var o TypingDotsOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Color == (s.Color{}) {
		o.Color = Dim
	}
	el := ui.Box().Style(s.Of(s.Width(28), s.Height(12))).PassThrough(true)
	if o.Label != "" {
		el.Label(o.Label)
	}
	const period = 1200 * time.Millisecond
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		phase := float32(p.Now().UnixNano()%int64(period)) / float32(period)
		if p.ReduceMotion() {
			phase = 0
		} else {
			p.AnimationFrame()
		}
		sizes := [3]float32{}
		lifts := [3]float32{}
		progresses := [3]float32{}
		var total float32
		for i := range 3 {
			u := phase - float32(i)*0.14
			if u < 0 {
				u++
			}
			var progress float32
			if u < 0.55 {
				progress = ui.EaseOutCubic(u / 0.55)
			} else {
				progress = 1 - ui.EaseInCubic((u-0.55)/0.45)
			}
			progresses[i] = progress

			v := phase - float32(i)*0.16
			if v < 0 {
				v++
			}
			if v < 0.5 {
				lifts[i] = ui.EaseOut(v / 0.5)
			} else {
				lifts[i] = 1 - ui.EaseIn((v-0.5)/0.5)
			}

			if o.Uploading {
				sizes[i] = 3 + progress*2.1
			} else {
				sizes[i] = 3.4 + progress*1.8
			}
			total += sizes[i] + 3 // 1.5 DIP margin on each side
		}
		lift := float32(1)
		base := float32(0.32)
		if o.Uploading {
			lift = 1.4
			base = 0.24
		}
		x := r.X + (r.W-total)/2
		cy := r.Y + r.H/2
		for i := range 3 {
			size := sizes[i]
			alpha := base + (1-base)*progresses[i]
			dot := ui.Rect{
				X: x + 1.5,
				Y: cy - lifts[i]*lift - size/2,
				W: size,
				H: size,
			}
			p.Fill(dot, o.Color.Alpha(alpha), size/2)
			x += size + 3
		}
	})
	return el
}
