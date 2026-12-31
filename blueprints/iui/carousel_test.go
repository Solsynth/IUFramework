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
