package ui

import (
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
