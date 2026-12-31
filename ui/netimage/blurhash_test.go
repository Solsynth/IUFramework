package netimage

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestDecodeBlurhash(t *testing.T) {
	bm, err := DecodeBlurhash("L6PZfSi_.AyE_3t7t7R**0o#DgR4")
	if err != nil {
		t.Fatalf("decoding a known hash: %v", err)
	}
	if w, h := bm.Size(); w != blurhashSize || h != blurhashSize {
		t.Errorf("decoded size = %dx%d, want %d square", w, h, blurhashSize)
	}
	for _, bad := range []string{
		"",
		"abc",
		"L6PZfSi_.AyE_3t7t7R**0o#DgR4X",
		"`6PZfSi_.AyE_3t7t7R**0o#DgR4",
	} {
		if _, err := DecodeBlurhash(bad); err == nil {
			t.Errorf("DecodeBlurhash(%q) accepted a malformed hash", bad)
		}
	}
}

func TestBlurhashPlaceholderPaints(t *testing.T) {
	const hash = "L6PZfSi_.AyE_3t7t7R**0o#DgR4"
	stage := style.RGBA(0, 0, 0, 1)
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(64), style.Height(64), style.Background(stage)).Children(func() {
			BlurhashImage(hash)
		})
	}, 64, 64)
	defer tt.Close()
	tt.Frame()
	img := tt.Image()
	if c := img.RGBAAt(32, 32); c.R == 0 && c.G == 0 && c.B == 0 {
		t.Errorf("valid blurhash drew no colour (center = %v)", c)
	}

	tt2 := ui.NewTester(func() {
		ui.Box().Style(style.Width(64), style.Height(64), style.Background(stage)).Children(func() {
			BlurhashImage("not a hash")
		})
	}, 64, 64)
	defer tt2.Close()
	tt2.Frame()
	if c := tt2.Image().RGBAAt(32, 32); c.R != 0 || c.G != 0 || c.B != 0 {
		t.Errorf("malformed hash painted pixels: %v", c)
	}
}

// A picture waiting on the network shows its BlurHash in place of the plain
// placeholder colour.
func TestImageShowsBlurhashWhileLoading(t *testing.T) {
	const hash = "L6PZfSi_.AyE_3t7t7R**0o#DgR4"
	red := style.RGBA(255, 0, 0, 1)
	tt := ui.NewTester(func() {
		// A loopback URL is refused at once by the default client, so the
		// picture stays loading and its placeholder shows.
		Image("https://127.0.0.1:1/never.jpg", Options{Placeholder: red, Blurhash: hash}).
			Style(style.Width(64), style.Height(64))
	}, 64, 64)
	defer tt.Close()
	tt.Frame()
	c := tt.Image().RGBAAt(32, 32)
	if c.R == 255 && c.G == 0 && c.B == 0 {
		t.Errorf("BlurHash did not replace the placeholder colour: %v", c)
	}
}
