package ui

import (
	"testing"

	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"

	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/surface"
	"src.solsynth.dev/islandui/iuf/style"
)

// The interface font of the desktop's settings changes while windows are
// open: each lays its text out in the new one, as a window opened then does.
func TestUIFontChanges(t *testing.T) {
	for family, data := range map[string][]byte{"IUF UI Sans": goregular.TTF, "IUF UI Mono": gomono.TTF} {
		if err := RegisterFont(data, family); err != nil {
			t.Fatal(err)
		}
	}
	family := "IUF UI Sans"
	open := func() (conn *surface.Conn, width func() float32) {
		var posted []func()
		conn = &surface.Conn{Surface: &testSurface{}, Post: func(fn func()) { posted = append(posted, fn) }, UIFont: func() string { return family }}
		var label Element
		View(func() {
			Column().Style(style.Align(style.Start)).Children(func() { label = Text("iiiii") })
		}).AttachContent(conn)
		t.Cleanup(conn.Detach)
		return conn, func() float32 {
			for len(posted) > 0 {
				fn := posted[0]
				posted = posted[1:]
				fn()
			}
			conn.Event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
			return label.Bounds().W
		}
	}
	a, widthA := open()
	b, widthB := open()
	sans := widthA()
	if w := widthB(); w != sans {
		t.Fatalf("the text is %v wide in one window, %v in another", sans, w)
	}
	family = "IUF UI Mono"
	a.ThemeChanged()
	b.ThemeChanged()
	gotA, gotB := widthA(), widthB()
	_, width := open()
	want := width()
	if want == sans {
		t.Fatalf("the text is %v wide in both fonts", want)
	}
	if gotA != want || gotB != want {
		t.Errorf("after the interface font changed the text is %v and %v wide in the windows open, want %v", gotA, gotB, want)
	}
}
