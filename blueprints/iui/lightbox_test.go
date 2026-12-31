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
	tt.Advance(100 * time.Millisecond)
	if got := pixelAt(tt.Image(), 50, 200); !nearRGB(got, before) {
		t.Errorf("Reset view left the picture zoomed: pixel = %v, want %v", got, before)
	}

	// Wheel zoom and the keyboard's zoom and reset work as well.
	tt.Scroll(ui.Point{X: 300, Y: 200}, 0, -40)
	tt.Advance(100 * time.Millisecond)
	if got := pixelAt(tt.Image(), 50, 200); got == before {
		t.Error("wheel did not zoom the picture")
	}
	tt.Key(0, ui.Key0)
	tt.Advance(100 * time.Millisecond)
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
