package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestRefreshableViewHoverAndSpinner(t *testing.T) {
	st := ui.NewScrollState()
	refreshing := ui.NewSignal(false)
	refreshes := 0

	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
			content := ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
				sv := ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).TrackScroll(st)
				sv.Children(func() {
					// Nested HScroll with its own OnPointerMove must not swallow
					// RefreshableView's top-edge hover detection.
					iui.HScroll(iui.HScrollOptions{
						Content: func() {
							for range 8 {
								ui.Box().Style(s.Of(s.Width(100), s.Height(60), s.Background(iui.CardBg)))
							}
						},
					})
					ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(900), s.NoShrink(true)))
				})
			})
			iui.RefreshableView(content, iui.RefreshableOptions{
				State:        st,
				Refreshing:   refreshing,
				LeadingInset: iui.HeaderHeight,
				Label:        "Refresh",
				OnRefresh: func() {
					refreshes++
					refreshing.Set(true)
				},
			})
		})
	}, 400, 600)
	defer tt.Close()

	// Hovering over the nested HScroll within the top zone shows the pill.
	tt.MoveTo(ui.Point{X: 200, Y: 30})
	tt.Frame()
	if !tt.Animating() {
		t.Error("hover refresh pill did not animate in")
	}
	tt.Advance(220 * time.Millisecond)
	if !tt.HasText("Refresh") {
		t.Fatalf("refresh pill missing on top-edge hover: %q", tt.Texts())
	}

	// Clicking Refresh triggers OnRefresh, hides the pill, and shows the spinner.
	if err := tt.Click("Refresh"); err != nil {
		t.Fatalf("click Refresh: %v", err)
	}
	tt.Advance(220 * time.Millisecond)
	if refreshes != 1 {
		t.Fatalf("refreshes = %d, want 1", refreshes)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Refresh"); ok {
		t.Errorf("hover pill stayed visible while refreshing")
	}
	if _, ok := tt.AccessByRole(ui.RoleProgress, "Refresh"); !ok {
		t.Errorf("refreshing spinner missing while refreshing=true")
	}

	// Ending the refresh hides the spinner.
	refreshing.Set(false)
	tt.Advance(220 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleProgress, "Refresh"); ok {
		t.Errorf("refreshing spinner stayed visible after refreshing=false")
	}

	// Moving out of the top hover zone dismisses the pill.
	tt.MoveTo(ui.Point{X: 200, Y: 300})
	tt.Advance(220 * time.Millisecond)
	if tt.HasText("Refresh") {
		t.Errorf("hover pill stayed visible after moving below the hover zone")
	}
}

func TestRefreshableViewPullGesture(t *testing.T) {
	st := ui.NewScrollState()
	refreshing := ui.NewSignal(false)
	refreshes := 0

	tt := ui.NewTester(func() {
		sv := ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).TrackScroll(st).Children(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(1200), s.NoShrink(true)))
		})
		iui.RefreshableView(sv, iui.RefreshableOptions{
			State:         st,
			Refreshing:    refreshing,
			PullThreshold: 60,
			Label:         "Refresh",
			OnRefresh:     func() { refreshes++ },
		})
	}, 400, 600)
	defer tt.Close()

	pt := ui.Point{X: 200, Y: 200}
	pull := func(dy float32, steps int) {
		tt.SendScroll(pt, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
		for range steps {
			tt.SendScroll(pt, ui.ScrollEvent{DY: dy, Precise: true, Phase: ui.ScrollMoved})
		}
		tt.SendScroll(pt, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
	}

	// Short pull does not trigger refresh.
	pull(-20, 2)
	tt.Advance(200 * time.Millisecond)
	if refreshes != 0 || refreshing.Peek() {
		t.Fatalf("short pull refreshed: refreshes=%d refreshing=%v", refreshes, refreshing.Peek())
	}

	// Pull canceled does not trigger refresh.
	tt.SendScroll(pt, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	tt.SendScroll(pt, ui.ScrollEvent{DY: -160, Precise: true, Phase: ui.ScrollMoved})
	tt.SendScroll(pt, ui.ScrollEvent{Precise: true, Phase: ui.ScrollCanceled})
	tt.Advance(200 * time.Millisecond)
	if refreshes != 0 || refreshing.Peek() {
		t.Fatalf("canceled pull refreshed: refreshes=%d refreshing=%v", refreshes, refreshing.Peek())
	}

	// Horizontal swipe at top does not trigger refresh.
	tt.SendScroll(pt, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	tt.SendScroll(pt, ui.ScrollEvent{DX: -120, DY: -10, Precise: true, Phase: ui.ScrollMoved})
	tt.SendScroll(pt, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
	tt.Advance(200 * time.Millisecond)
	if refreshes != 0 {
		t.Fatalf("horizontal swipe refreshed: refreshes=%d", refreshes)
	}

	// Momentum scroll at top does not trigger refresh.
	tt.SendScroll(pt, ui.ScrollEvent{Precise: true, Momentum: true, DY: -200, Phase: ui.ScrollMoved})
	tt.SendScroll(pt, ui.ScrollEvent{Precise: true, Momentum: true, Phase: ui.ScrollEnded})
	tt.Advance(200 * time.Millisecond)
	if refreshes != 0 {
		t.Fatalf("momentum scroll refreshed: refreshes=%d", refreshes)
	}

	// Pulling past threshold triggers refresh and sets refreshing=true.
	pull(-40, 4) // 160 raw -> 80 damped >= 60 threshold
	tt.Advance(200 * time.Millisecond)
	if refreshes != 1 || !refreshing.Peek() {
		t.Fatalf("full pull did not refresh: refreshes=%d refreshing=%v", refreshes, refreshing.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleProgress, "Refresh"); !ok {
		t.Errorf("spinner did not appear after pull refresh")
	}
	refreshing.Set(false)
	tt.Advance(200 * time.Millisecond)

	// Scrolling down first, then pulling past the top within the same gesture
	// must not trigger refresh.
	tt.Scroll(pt, 0, 120)
	tt.Frame()
	if st.Y() <= 0 {
		t.Fatalf("expected scrolled offset > 0, got %v", st.Y())
	}
	pull(-250, 2)
	tt.Advance(200 * time.Millisecond)
	if refreshes != 1 {
		t.Fatalf("gesture starting while scrolled refreshed: refreshes=%d, want 1", refreshes)
	}
}
