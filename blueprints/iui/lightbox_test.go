package iui_test

import (
	"image"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func pixelAt(img *image.RGBA, x, y int) [3]uint32 {
	r, g, b, _ := img.At(x, y).RGBA()
	return [3]uint32{r >> 8, g >> 8, b >> 8}
}

func nearRGB(a, b [3]uint32) bool {
	for i := range a {
		d := int(a[i]) - int(b[i])
		if d < 0 {
			d = -d
		}
		if d > 10 {
			return false
		}
	}
	return true
}

// TestLightboxProgrammaticZoomAnimates proves the zoom controls head for
// their scale over time while a pinch follows the fingers at once.
func TestLightboxProgrammaticZoomAnimates(t *testing.T) {
	state := ui.NewSignal[*iui.LightboxState](nil)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff")))
		iui.Lightbox(state, iui.LightboxOptions{TopInset: 32, Labels: iui.LightboxLabels{Close: "Close", Image: "Image"}})
	}, 600, 400)
	defer tt.Close()

	const hash = "L6PZfSi_.AyE_3t7t7R**0o#DgR4"
	state.Set(&iui.LightboxState{Items: []iui.LightboxItem{{
		URL: "https://127.0.0.1:1/a.jpg", Title: "First", Blurhash: hash, Width: 1000, Height: 1000,
	}}})
	tt.Advance(400 * time.Millisecond)

	// The fitted 400x400 picture covers x=100..500 of the 600x400 stage;
	// (80,200) is stage black until the picture is zoomed past 1.1x.
	before := pixelAt(tt.Image(), 80, 200)
	if !nearRGB(before, [3]uint32{9, 9, 11}) {
		t.Fatalf("baseline pixel at (80,200) = %v, want the stage color", before)
	}

	// A pinch follows the fingers at once, from the fitted scale.
	tt.Pinch(ui.Point{X: 300, Y: 200}, 2)
	tt.Frame()
	if tt.Animating() {
		t.Error("pinch animated instead of following the fingers")
	}
	if got := pixelAt(tt.Image(), 80, 200); nearRGB(got, before) {
		t.Errorf("pinch did not zoom at once: pixel at (80,200) = %v", got)
	}

	// 0 heads back to the fitted scale; the picture still covers the
	// pixel on its way there.
	tt.Key(0, ui.Key0)
	if !tt.Animating() {
		t.Error("reset view jumped instead of animating")
	}
	if got := pixelAt(tt.Image(), 80, 200); nearRGB(got, before) {
		t.Errorf("reset view snapped: pixel at (80,200) = %v", got)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.Animating() {
		t.Error("reset view never settled")
	}
	if got := pixelAt(tt.Image(), 80, 200); !nearRGB(got, before) {
		t.Errorf("reset view left the picture zoomed: pixel = %v, want %v", got, before)
	}

	// = zooms in over time: the first frame still shows the fitted
	// picture, and the settled picture reaches past the pixel.
	tt.Key(0, ui.KeyEqual)
	if !tt.Animating() {
		t.Error("zoom in jumped instead of animating")
	}
	if got := pixelAt(tt.Image(), 80, 200); !nearRGB(got, before) {
		t.Errorf("zoom in snapped: pixel at (80,200) = %v", got)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.Animating() {
		t.Error("zoom in never settled")
	}
	if got := pixelAt(tt.Image(), 80, 200); nearRGB(got, before) {
		t.Errorf("zoom in did not zoom the picture: pixel at (80,200) = %v", got)
	}
}

// TestLightboxRotateAnimates proves the rotate control turns the picture
// over time and Reset view turns it back the same way.
func TestLightboxRotateAnimates(t *testing.T) {
	state := ui.NewSignal[*iui.LightboxState](nil)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff")))
		iui.Lightbox(state, iui.LightboxOptions{TopInset: 32, Labels: iui.LightboxLabels{Close: "Close", Image: "Image"}})
	}, 600, 400)
	defer tt.Close()

	const hash = "L6PZfSi_.AyE_3t7t7R**0o#DgR4"
	state.Set(&iui.LightboxState{Items: []iui.LightboxItem{{
		URL: "https://127.0.0.1:1/a.jpg", Title: "First", Blurhash: hash, Width: 1000, Height: 2000,
	}}})
	tt.Advance(400 * time.Millisecond)

	// The portrait picture fits 200x400 centered, covering x=200..400 of
	// the 600x400 stage; turned 90 degrees it covers x=100..500, so
	// (120,200) is stage black until the turn lands.
	stage := pixelAt(tt.Image(), 120, 200)
	if !nearRGB(stage, [3]uint32{9, 9, 11}) {
		t.Fatalf("baseline pixel at (120,200) = %v, want the stage color", stage)
	}

	tt.Key(0, ui.KeyR)
	if !tt.Animating() {
		t.Error("rotate jumped instead of animating")
	}
	if got := pixelAt(tt.Image(), 120, 200); !nearRGB(got, stage) {
		t.Errorf("rotate snapped: pixel at (120,200) = %v", got)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.Animating() {
		t.Error("rotate never settled")
	}
	turned := pixelAt(tt.Image(), 120, 200)
	if nearRGB(turned, stage) {
		t.Errorf("rotate did not turn the picture: pixel at (120,200) = %v", turned)
	}

	tt.Key(0, ui.Key0)
	if !tt.Animating() {
		t.Error("reset view jumped instead of animating the turn back")
	}
	if got := pixelAt(tt.Image(), 120, 200); nearRGB(got, stage) {
		t.Errorf("reset view snapped upright: pixel at (120,200) = %v", got)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.Animating() {
		t.Error("reset view never settled")
	}
	if got := pixelAt(tt.Image(), 120, 200); !nearRGB(got, stage) {
		t.Errorf("reset view left the picture turned: pixel = %v, want %v", got, stage)
	}
}

func TestLightboxNavigationZoomAndSafeArea(t *testing.T) {
	state := ui.NewSignal[*iui.LightboxState](nil)
	tt := ui.NewTester(func() {
		ui.Box().Label("page").Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff")))
		iui.Lightbox(state, iui.LightboxOptions{
			TopInset: 32,
			Labels:   iui.LightboxLabels{Close: "Close", Previous: "Previous", Next: "Next", Image: "Image"},
		})
	}, 600, 400)
	defer tt.Close()

	const hash = "L6PZfSi_.AyE_3t7t7R**0o#DgR4"
	state.Set(&iui.LightboxState{Items: []iui.LightboxItem{
		{URL: "https://127.0.0.1:1/a.jpg", Title: "First", Blurhash: hash, Width: 1000, Height: 1000, Meta: "Image · 1 MB"},
		{URL: "https://127.0.0.1:1/b.jpg", Title: "Second", Blurhash: hash, Width: 1000, Height: 1000, Meta: "Image · 2 MB"},
	}, Index: 0})
	tt.Advance(200 * time.Millisecond)

	// The top bar stays below the title bar inset.
	closeBox, ok := tt.Find("Close")
	if !ok {
		t.Fatalf("close button missing: %q", tt.Texts())
	}
	if closeBox.Y < 32+8-1 {
		t.Errorf("close button Y = %.1f, overlaps the 32 DIP title bar", closeBox.Y)
	}
	if !tt.HasText("First") || !tt.HasText("1 / 2 · Image · 1 MB") {
		t.Fatalf("first picture missing: %q", tt.Texts())
	}
	if tt.HasText("Previous") {
		t.Error("previous chevron showed on the first picture")
	}
	if err := tt.Click("Next"); err != nil {
		t.Fatalf("next chevron: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Second") || !tt.HasText("2 / 2 · Image · 2 MB") {
		t.Fatalf("next did not move: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if !tt.HasText("First") {
		t.Errorf("Left did not go back: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.HasText("Second") {
		t.Errorf("Right did not go forward: %q", tt.Texts())
	}

	// A square picture fills 400x400 centered in the 600x400 stage, so a
	// pixel at x=50 is stage black; pinching to 2x covers it with the
	// picture's BlurHash.
	tt.Advance(300 * time.Millisecond)
	before := pixelAt(tt.Image(), 50, 200)
	tt.Pinch(ui.Point{X: 300, Y: 200}, 2)
	tt.Advance(100 * time.Millisecond)
	zoomed := pixelAt(tt.Image(), 50, 200)
	if zoomed == before {
		t.Errorf("pinch did not zoom the picture: pixel at (50,200) stayed %v", before)
	}
	if err := tt.Click("Reset view"); err != nil {
		t.Fatalf("reset view: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if got := pixelAt(tt.Image(), 50, 200); !nearRGB(got, before) {
		t.Errorf("Reset view left the picture zoomed: pixel = %v, want %v", got, before)
	}

	// Wheel zoom and the keyboard's zoom and reset work as well.
	tt.Scroll(ui.Point{X: 300, Y: 200}, 0, -120)
	tt.Advance(100 * time.Millisecond)
	if got := pixelAt(tt.Image(), 50, 200); got == before {
		t.Error("wheel did not zoom the picture")
	}
	tt.Key(0, ui.Key0)
	tt.Advance(250 * time.Millisecond)
	if got := pixelAt(tt.Image(), 50, 200); !nearRGB(got, before) {
		t.Errorf("0 key did not reset the view: pixel = %v, want %v", got, before)
	}

	// Tapping the picture hides the controls and tapping again shows them.
	tt.ClickAt(ui.Point{X: 300, Y: 200})
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Close") {
		t.Error("tapping the picture did not hide the controls")
	}
	tt.ClickAt(ui.Point{X: 300, Y: 200})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Close") {
		t.Fatal("tapping again did not show the controls")
	}

	// Swiping the picture sideways moves to the previous picture.
	tt.Drag(ui.Point{X: 160, Y: 200}, ui.Point{X: 320, Y: 200})
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("First") {
		t.Errorf("swipe right did not go back: %q", tt.Texts())
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.Peek() != nil {
		t.Error("Escape did not close the lightbox")
	}
	if tt.HasText("Second") {
		t.Errorf("lightbox stayed on screen: %q", tt.Texts())
	}
}
