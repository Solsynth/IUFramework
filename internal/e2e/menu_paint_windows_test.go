//go:build windows && (amd64 || arm64)

package e2e

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/wait"
	win "src.solsynth.dev/islandui/iuf/internal/windows"
)

// menuPainted reports whether the popup menu the app shows is painted.
func menuPainted() (painted, ok bool) {
	iuf.RunOnMain(func() { painted, ok = win.TestMenuPainted() })
	return
}

// TestPopupMenuPainted checks that a popup menu is painted as it opens.
// Windows 11 sometimes shows one without invalidating it: the flyout's
// snapshot (WM_PRINT) has the menu's background alone, and no WM_PAINT
// follows, so the menu is a blank card until the pointer enters an item,
// which invalidates that item and draws it.
func TestPopupMenuPainted(t *testing.T) {
	w := newWindow(t, iuf.WindowOptions{Width: 300, Height: 200})
	w.Page().LoadHTML("<p>menu</p>", "")
	waitFor(t, w, "document.readyState === 'complete'")
	menu := iuf.NewMenu([]*iuf.MenuItem{{Label: "One"}, {Label: "Two"}})
	done := make(chan struct{})
	go func() {
		menu.PopupAt(w, 20, 20)
		close(done)
	}()
	t.Cleanup(func() { iuf.RunOnMain(win.TestEndMenu) })
	eventually(t, "the menu painted as it opened", func() bool {
		painted, ok := menuPainted()
		return ok && painted
	})
	iuf.RunOnMain(win.TestEndMenu)
	select {
	case <-done:
	case <-time.After(wait.Guard):
		t.Fatal("the menu did not return after it ended")
	}
}
