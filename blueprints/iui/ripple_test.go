package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestRipple(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(40), s.Align(s.Start),
		)).Children(func() {
			iui.CopyButton("sk-1234", iui.CopyOptions{Label: "Copy key"})
		})
	}, 320, 180)
	r, ok := tt.Find("Copy key")
	if !ok {
		t.Fatal("button not found")
	}
	center := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	sample := ui.Point{X: r.X + 5, Y: center.Y}
	tt.MoveTo(center)
	base := pixelAt(tt.Image(), int(sample.X), int(sample.Y))
	tt.PressButton(center, 0, 1)
	tt.Advance(120 * time.Millisecond)
	during := pixelAt(tt.Image(), int(sample.X), int(sample.Y))
	duringDiff := absDiff(int(base[0]), int(during[0])) +
		absDiff(int(base[1]), int(during[1])) +
		absDiff(int(base[2]), int(during[2]))
	if duringDiff < 6 {
		t.Errorf("ripple did not paint inside the button: before %v, during %v", base, during)
	}
	tt.ReleaseButton(center, 0)
	tt.Advance(220 * time.Millisecond)
	after := pixelAt(tt.Image(), int(sample.X), int(sample.Y))
	afterDiff := absDiff(int(base[0]), int(after[0])) +
		absDiff(int(base[1]), int(after[1])) +
		absDiff(int(base[2]), int(after[2]))
	if afterDiff >= duringDiff {
		t.Errorf("ripple did not fade after release: before %v, during %v, after %v", base, during, after)
	}
}
