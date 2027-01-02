package iui

import (
	"testing"
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestChatBubbleConnectsMorphsRadius(t *testing.T) {
	below := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ChatBubble(ChatBubbleOptions{
			Own:           true,
			ConnectsBelow: below.Get,
		}, func() {
			ui.Text("Hello IslandUI")
		})
	}, 400, 120)
	defer tt.Close()

	if !tt.HasText("Hello IslandUI") {
		t.Fatal("chat bubble text should render")
	}
	below.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("changing connected corner state should animate the bubble radius")
	}
}

func TestChatBubbleMorphsFromComposerAnchor(t *testing.T) {
	type testTag struct{ seq int }
	sent := ui.NewSignal(false)
	seq := ui.NewSignal(0)

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.SpaceBetween), s.Padding(16))).Children(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(60))).Children(func() {
				ui.Show(sent.Get, func() {
					b := ChatBubble(ChatBubbleOptions{Own: true}, func() {
						ui.Text("Morphing hello")
					})
					b.Style(ChatBubbleMorphMotion(testTag{seq: 0}))
				})
			})
			ui.Box().Style(s.Of(
				s.Width(180), s.Height(38), s.Radius(18), s.Background(FrameBg),
				s.Dynamic(func() s.Attr {
					return ui.Animate(&ui.Transition{Match: testTag{seq: seq.Get()}, Fly: true})
				}),
			))
		})
	}, 400, 320)
	defer tt.Close()

	// Advance seq and show the sent bubble in the same frame so it matches the
	// previous frame's anchor rect.
	seq.Set(1)
	sent.Set(true)
	tt.Frame()
	if !tt.HasText("Morphing hello") {
		t.Fatal("sent bubble should render")
	}
	if !tt.Animating() {
		t.Fatal("sent bubble should morph from the composer anchor")
	}
	tt.Advance(100 * time.Millisecond)
	if !tt.Animating() {
		t.Fatal("bouncy morph spring should still be in flight at 100ms")
	}
}

func TestChatBubbleEnterMotionAnimates(t *testing.T) {
	show := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16))).Children(func() {
			ui.Show(show.Get, func() {
				b := ChatBubble(ChatBubbleOptions{}, func() {
					ui.Text("Incoming bouncy")
				})
				b.Style(
					ChatBubbleEnterMotion(0),
					s.Enter(s.Opacity(0), s.Pose(s.Transform{Y: 16, Scale: 0.82, OriginX: s.Frac(0), OriginY: s.Frac(1)})),
				)
			})
		})
	}, 400, 120)
	defer tt.Close()

	show.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("incoming chat bubble should animate with bouncy enter motion")
	}
}

// TestChatBubbleHighlightFlashes proves the jump-to-message highlight tints
// the bubble background over ChatBubbleMotion and back again.
func TestChatBubbleHighlightFlashes(t *testing.T) {
	flash := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(Base100))).Children(func() {
			ChatBubble(ChatBubbleOptions{Highlight: flash.Get}, func() {
				ui.Box().Style(s.Of(s.Width(120), s.Height(40)))
			})
		})
	}, 200, 80)
	defer tt.Close()

	base := tt.Image().RGBAAt(20, 20)
	flash.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("highlighting the bubble should animate its background")
	}
	tt.Advance(300 * time.Millisecond)
	lit := tt.Image().RGBAAt(20, 20)
	if lit == base {
		t.Fatalf("highlight left the bubble background at %v", base)
	}
	flash.Set(false)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("clearing the highlight should animate the background back")
	}
	tt.Advance(300 * time.Millisecond)
	if got := tt.Image().RGBAAt(20, 20); got != base {
		t.Fatalf("cleared highlight left the bubble at %v, want %v", got, base)
	}
}
