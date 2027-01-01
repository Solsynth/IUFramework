package ui

import (
	"image/color"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/style"
)

func TestAnimatedViewAnimatesHeightAndPosition(t *testing.T) {
	big := NewSignal(false)
	tt := NewTester(func() {
		Column().Style(style.Width(300)).Children(func() {
			AnimatedView(Animation{Duration: 200 * time.Millisecond, Ease: Linear}).Style(style.Width(style.Fill)).Children(func() {
				Box().Style(style.Width(style.Fill), style.Align(style.Start)).Children(func() {
					Show(big,
						func() { Box().Style(style.Width(100), style.Height(140)) },
						func() { Box().Style(style.Width(50), style.Height(40)) },
					)
				})
			})
			Text("Below")
		})
	}, 300, 400)

	before, ok := tt.Find("Below")
	if !ok {
		t.Fatal("missing Below text")
	}
	big.Set(true)
	tt.Advance(100 * time.Millisecond)
	mid, _ := tt.Find("Below")
	if mid.Y <= before.Y || mid.Y >= before.Y+100 {
		t.Errorf("expected Below to animate smoothly inside AnimatedView: before=%v mid=%v", before.Y, mid.Y)
	}
	tt.Advance(150 * time.Millisecond)
	after, _ := tt.Find("Below")
	if diff := after.Y - (before.Y + 100); diff < -0.5 || diff > 0.5 {
		t.Errorf("settled Below Y=%v, want %v", after.Y, before.Y+100)
	}
}

func TestAnimatedViewChildOptOut(t *testing.T) {
	big := NewSignal(false)
	tt := NewTester(func() {
		Column().Style(style.Width(300)).Children(func() {
			AnimatedView(Animation{Duration: 200 * time.Millisecond, Ease: Linear}).Style(style.Width(style.Fill)).Children(func() {
				Box().Style(style.Width(style.Fill), style.Align(style.Start),
					Animate(&Transition{Animation: Animation{Duration: -1}})).Children(func() {
					Show(big,
						func() { Box().Style(style.Width(100), style.Height(140)) },
						func() { Box().Style(style.Width(50), style.Height(40)) },
					)
				})
			})
			Text("Below")
		})
	}, 300, 400)

	before, _ := tt.Find("Below")
	big.Set(true)
	tt.Frame()
	after, _ := tt.Find("Below")
	if diff := after.Y - (before.Y + 100); diff < -0.5 || diff > 0.5 {
		t.Errorf("opted-out child did not snap immediately: before=%v after=%v", before.Y, after.Y)
	}
}

func TestAnimatedViewNestedOverride(t *testing.T) {
	big := NewSignal(false)
	tt := NewTester(func() {
		Column().Style(style.Width(300)).Children(func() {
			AnimatedView(Animation{Duration: 600 * time.Millisecond, Ease: Linear}).Children(func() {
				AnimatedView(Animation{Duration: 100 * time.Millisecond, Ease: Linear}).Children(func() {
					Box().Style(style.Width(style.Fill), style.Align(style.Start)).Children(func() {
						Show(big,
							func() { Box().Style(style.Width(100), style.Height(120)) },
							func() { Box().Style(style.Width(50), style.Height(20)) },
						)
					})
				})
			})
			Text("Below")
		})
	}, 300, 400)

	before, _ := tt.Find("Below")
	big.Set(true)
	tt.Advance(120 * time.Millisecond)
	after, _ := tt.Find("Below")
	if diff := after.Y - (before.Y + 100); diff < -0.5 || diff > 0.5 {
		t.Errorf("inner 100ms AnimatedView did not override outer 600ms: before=%v after=%v", before.Y, after.Y)
	}
}

// An AnimatedView placed against its parent's bottom edge grows upward: its
// content lays out at the size it is going to, so while its size is on the
// way the box shows no more than it is, and nothing it holds paints below
// the box, as past the parent's edge.
func TestAnimatedViewBottomGrowClipsContent(t *testing.T) {
	big := NewSignal(false)
	red, green := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}
	tt := NewTester(func() {
		Box().Style(style.Width(300), style.Height(400), style.Background(style.RGBA(0, 0, 0, 1))).Children(func() {
			AnimatedView(Animation{Duration: 200 * time.Millisecond, Ease: Linear}).Style(style.Of(
				style.Position(style.Absolute), style.Left(12), style.Right(12), style.Bottom(12),
			)).Children(func() {
				Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
					Show(big, func() {
						Box().Style(style.Width(style.Fill), style.Height(60), style.Background(style.RGBA(255, 0, 0, 1)))
					})
					Box().Style(style.Width(style.Fill), style.Height(40), style.Background(style.RGBA(0, 255, 0, 1)))
				})
			})
		})
	}, 300, 400)

	// At rest: 40 high, its bottom 12 above the parent's (388).
	if px := tt.Image().RGBAAt(150, 370); px != green {
		t.Fatalf("before: pixel at 370 = %v, want green", px)
	}
	big.Set(true)
	tt.Advance(100 * time.Millisecond)
	// Halfway: 73 high, from y 315 to 388. Its content is 106 high, so the
	// green row (laid out from 381 down) is cut at 388: what shows below
	// the box is the parent's background, not the row.
	img := tt.Image()
	if px := img.RGBAAt(150, 360); px != red {
		t.Errorf("mid: pixel at 360 = %v, want red", px)
	}
	if px := img.RGBAAt(150, 396); px != (color.RGBA{0, 0, 0, 255}) {
		t.Errorf("mid: green row painted below its box at 396: %v, want black", px)
	}
	tt.Advance(150 * time.Millisecond)
	img = tt.Image()
	if px := img.RGBAAt(150, 300); px != red {
		t.Errorf("settled: pixel at 300 = %v, want red", px)
	}
	if px := img.RGBAAt(150, 370); px != green {
		t.Errorf("settled: pixel at 370 = %v, want green", px)
	}
}
