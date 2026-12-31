package iui_test

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestSnackbarShowAndHideAnimation(t *testing.T) {
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(20, 20, 24)))
		iui.Snackbar()
	}, 900, 600)
	defer tt.Close()

	// Sample the snackbar's resting bottom-center region (card sits at bottom 16, ~52px tall -> y ~ 558).
	sampleBrightness := func(y int) uint32 {
		px := tt.Image().RGBAAt(450, y)
		return uint32(px.R) + uint32(px.G) + uint32(px.B)
	}
	bg := sampleBrightness(558)

	// Trigger a snackbar and verify it animates in.
	id := c.AddToast(ui.Toast{
		ID:      "saved",
		Title:   "Saved changes",
		Timeout: iui.SnackbarDuration,
	})
	tt.Advance(48 * time.Millisecond)
	if !tt.HasText("Saved changes") {
		t.Fatalf("snackbar missing after show: %q", tt.Texts())
	}
	if !tt.Animating() {
		t.Error("expected snackbar enter animation to be running")
	}
	midEnter := sampleBrightness(558)

	// After the 300 ms enter animation settles, it should rest near the bottom center.
	tt.Advance(350 * time.Millisecond)
	if tt.Animating() {
		t.Error("expected snackbar enter animation to have settled")
	}
	settled := sampleBrightness(558)
	if settled <= bg {
		t.Errorf("settled snackbar brightness = %d, want brighter than bg %d", settled, bg)
	}
	if midEnter >= settled {
		t.Errorf("mid-enter brightness = %d, want less than settled %d (fading/sliding in)", midEnter, settled)
	}
	r, ok := tt.Find("Saved changes")
	if !ok {
		t.Fatalf("snackbar missing after settle: %q", tt.Texts())
	}
	if r.W > 400 {
		t.Errorf("snackbar width = %v, want <= 400", r.W)
	}
	if center := r.X + r.W/2; center < 430 || center > 470 {
		t.Errorf("snackbar center x = %v, want centered around 450", center)
	}

	// Closing should animate out over 250 ms rather than snapping away.
	c.CloseToast(id)
	tt.Advance(80 * time.Millisecond)
	if !tt.Animating() {
		t.Error("expected snackbar exit animation to be running after close")
	}
	midExit := sampleBrightness(558)
	if midExit <= bg || midExit >= settled {
		t.Errorf("mid-exit brightness = %d, want between bg %d and settled %d", midExit, bg, settled)
	}

	// Once the 250 ms exit finishes, the snackbar is gone and idle.
	tt.Advance(250 * time.Millisecond)
	if tt.Animating() {
		t.Error("expected snackbar exit animation to have finished")
	}
	if tt.HasText("Saved changes") {
		t.Errorf("snackbar still present after exit: %q", tt.Texts())
	}
	afterExit := sampleBrightness(558)
	if afterExit != bg {
		t.Errorf("after-exit brightness = %d, want background %d", afterExit, bg)
	}
}

func TestSnackbarTimeoutAnimatesOut(t *testing.T) {
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		iui.Snackbar()
	}, 900, 600)
	defer tt.Close()

	c.AddToast(ui.Toast{
		ID:      "copied",
		Title:   "Copied link",
		Timeout: iui.SnackbarDuration,
	})
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("Copied link") {
		t.Fatalf("snackbar missing: %q", tt.Texts())
	}

	// Advance just past the 1500 ms timeout; the 250 ms exit animation should be running.
	tt.Advance(1150 * time.Millisecond)
	if !tt.Animating() {
		t.Error("expected snackbar exit animation to run on timeout")
	}

	// Advance past the 250 ms exit animation; it should now be gone.
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("Copied link") {
		t.Errorf("snackbar stayed past timeout and exit: %q", tt.Texts())
	}
}

func TestSnackbarPassThroughAndHoverPause(t *testing.T) {
	var c *ui.Context
	clicks := 0
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Button("Behind").OnClick(func() { clicks++ })
		})
		iui.Snackbar()
	}, 900, 600)
	defer tt.Close()

	c.AddToast(ui.Toast{
		ID:      "hello",
		Title:   "Hello world",
		Timeout: iui.SnackbarDuration,
	})
	tt.Advance(350 * time.Millisecond)

	// Clicking a button outside the snackbar must still work.
	if err := tt.Click("Behind"); err != nil {
		t.Fatalf("click behind snackbar: %v", err)
	}
	if clicks != 1 {
		t.Errorf("clicks = %d, want 1", clicks)
	}

	// Hovering over the snackbar pauses its auto-dismiss timer.
	r, ok := tt.Find("Hello world")
	if !ok {
		t.Fatalf("snackbar missing: %q", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(2 * time.Second)
	if !tt.HasText("Hello world") {
		t.Error("snackbar dismissed while hovered")
	}

	// Moving away resumes the timer and animates it out.
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Advance(2 * time.Second)
	if tt.HasText("Hello world") {
		t.Errorf("snackbar stayed after unhovering: %q", tt.Texts())
	}
}
