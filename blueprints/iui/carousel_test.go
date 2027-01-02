package iui_test

import (
	"fmt"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func advanceUntil(tt *ui.Tester, what string, cond func() bool) bool {
	for i := 0; i < 120; i++ {
		if cond() {
			return true
		}
		tt.Advance(16 * time.Millisecond)
	}
	return cond()
}

func TestCarouselCardsPeekAndStep(t *testing.T) {
	st := ui.NewScrollState()
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(500)).Children(func() {
			iui.Carousel(iui.CarouselOptions{
				State: st, Gap: 8, Fraction: 0.75, AspectRatio: 1, MaxHeight: 500,
				PrevLabel: "Back", NextLabel: "Forward",
			}, 3, func(i int) ui.Element {
				return ui.Box().Label(fmt.Sprintf("card-%d", i)).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	}, 600, 560)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	c0, ok := tt.Find("card-0")
	if !ok {
		t.Fatal("card 0 not found")
	}
	c1, ok := tt.Find("card-1")
	if !ok {
		t.Fatal("card 1 not found")
	}
	if d := c0.W - 375; d < -1 || d > 1 {
		t.Errorf("card width = %.1f, want 75%% of 500 = 375", c0.W)
	}
	if d := c1.X - (c0.X + c0.W + 8); d < -1 || d > 1 {
		t.Errorf("card 1 X = %.1f, want %.1f (gap 8)", c1.X, c0.X+c0.W+8)
	}

	// Hovering the right edge reveals the forward chevron and clicking it
	// glides one card over.
	tt.MoveTo(ui.Point{X: 490, Y: c0.Y + c0.H/2})
	tt.Frame()
	if !advanceUntil(tt, "the forward arrow", func() bool { return tt.HasText("Forward") }) {
		t.Fatalf("forward chevron missing: %q", tt.Texts())
	}
	if err := tt.Click("Forward"); err != nil {
		t.Fatalf("forward chevron: %v", err)
	}
	if !advanceUntil(tt, "the first snap", func() bool { return st.X() > 380 && st.X() < 386 }) {
		t.Errorf("after Forward scroll X = %.1f, want one card (383)", st.X())
	}

	tt.MoveTo(ui.Point{X: 10, Y: c0.Y + c0.H/2})
	tt.Frame()
	if !advanceUntil(tt, "the back arrow", func() bool { return tt.HasText("Back") }) {
		t.Fatalf("back chevron missing: %q", tt.Texts())
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("back chevron: %v", err)
	}
	if !advanceUntil(tt, "the way back", func() bool { return st.X() < 1 }) {
		t.Errorf("after Back scroll X = %.1f, want 0", st.X())
	}
}

// TestCarouselSingleCardFillsStrip proves a lone card takes the whole strip
// instead of Fraction of it or the MaxItemWidth cap, so no chevron appears.
func TestCarouselSingleCardFillsStrip(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(500)).Children(func() {
			iui.Carousel(iui.CarouselOptions{
				Gap: 8, Fraction: 0.75, MaxItemWidth: 300, AspectRatio: 1, MaxHeight: 500,
				PrevLabel: "Back", NextLabel: "Forward",
			}, 1, func(i int) ui.Element {
				return ui.Box().Label("only-card").Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	}, 600, 560)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	card, ok := tt.Find("only-card")
	if !ok {
		t.Fatal("single card not found")
	}
	if d := card.W - 500; d < -1 || d > 1 {
		t.Errorf("single card width = %.1f, want full strip width 500", card.W)
	}
	tt.MoveTo(ui.Point{X: 490, Y: card.Y + card.H/2})
	tt.Frame()
	if tt.HasText("Forward") {
		t.Error("single-card strip offered a forward chevron")
	}
	tt.MoveTo(ui.Point{X: 10, Y: card.Y + card.H/2})
	tt.Frame()
	if tt.HasText("Back") {
		t.Error("single-card strip offered a back chevron")
	}
}

// TestCarouselEdgeFades proves the strip fades only the edges that still
// have cards beyond them, blending into the configured fade color.
func TestCarouselEdgeFades(t *testing.T) {
	st := ui.NewScrollState()
	white := s.Hex("#ffffff")
	black := s.Hex("#000000")
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Background(black),
			s.Align(s.Start), s.Justify(s.Start),
		)).Children(func() {
			ui.Box().Style(s.Of(s.Width(500))).Children(func() {
				iui.Carousel(iui.CarouselOptions{
					State: st, Gap: 8, Fraction: 0.75, AspectRatio: 2.5, MaxHeight: 200,
					Background: white, FadeColor: black,
				}, 3, func(i int) ui.Element {
					return ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(white)))
				})
			})
		})
	}, 600, 300)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)

	dark := func(at [3]uint32) bool { return at[0] < 100 && at[1] < 100 && at[2] < 100 }
	whitePx := func(at [3]uint32) bool { return at[0] > 200 && at[1] > 200 && at[2] > 200 }

	if got := pixelAt(tt.Image(), 300, 100); !whitePx(got) {
		t.Errorf("middle of first card = %v, want white", got)
	}
	if got := pixelAt(tt.Image(), 2, 100); !whitePx(got) {
		t.Errorf("left edge at start = %v, want no fade", got)
	}
	if got := pixelAt(tt.Image(), 497, 100); !dark(got) {
		t.Errorf("right edge at start = %v, want the fade", got)
	}

	st.ScrollTo(120, 0)
	tt.Advance(300 * time.Millisecond)
	if got := pixelAt(tt.Image(), 2, 100); !dark(got) {
		t.Errorf("left edge after scrolling = %v, want the fade", got)
	}

	st.ScrollTo(1e9, 0)
	tt.Advance(300 * time.Millisecond)
	if got := pixelAt(tt.Image(), 497, 100); !whitePx(got) {
		t.Errorf("right edge at the end = %v, want no fade", got)
	}
}
