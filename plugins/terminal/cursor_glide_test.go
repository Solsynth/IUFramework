package terminal

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/style"
)

// GlideCursor eases the cursor from its old cell to the new one instead of
// jumping, and stops asking for frames once it arrives.
func TestGlideCursorGlidesBetweenCells(t *testing.T) {
	loadLib(t)
	th := &Theme{Foreground: style.Hex("#c0c0c0"), Background: style.Hex("#000000"), Cursor: style.Hex("#00ff00")}
	term, err := New(Options{Conn: newPipe(), Theme: th, NoBlink: true, CursorPainter: GlideCursor(200 * time.Millisecond)})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	tt := newTester(func() { show(term) }, 400, 120)
	tt.Frame()
	term.Feed([]byte("\x1b[6G"))
	tt.Frame()
	tt.Advance(64 * time.Millisecond)
	img := tt.Image()
	s := term.v.scale
	y := int(cellCenterY(term, 0) * s)
	if y < 0 || y >= img.Bounds().Dy() {
		t.Fatalf("row y = %d outside image %v", y, img.Bounds())
	}
	minX, maxX := img.Bounds().Dx(), -1
	for x := 0; x < img.Bounds().Dx(); x++ {
		c := img.RGBAAt(x, y)
		if c.R == 0 && c.G > 200 && c.B == 0 {
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
		}
	}
	if maxX < 0 {
		t.Fatal("cursor not painted during glide")
	}
	x0, _ := cellCenter(term, 0, 0)
	x5, _ := cellCenter(term, 5, 0)
	mid := float32(minX+maxX) / 2 / s
	if mid <= x0+1 || mid >= x5-1 {
		t.Fatalf("cursor at %.1f, want between cell 0 (%.1f) and cell 5 (%.1f)", mid, x0, x5)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("glide kept asking for frames after settling")
	}
}

func cellCenterY(term *Terminal, row int) float32 {
	_, y := cellCenter(term, 0, row)
	return y
}
