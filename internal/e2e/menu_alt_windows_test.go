//go:build windows

package e2e

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/wait"
	win "src.solsynth.dev/islandui/iuf/internal/windows"
)

// Alt alone, or held with Control or Shift, keeps a popup menu IUF shows
// open, as it keeps open the menus of Windows 11 itself, WinUI's flyouts:
// the keyboard still reaches the menu afterwards to choose an item, which it
// couldn't were the menu gone.
func TestPageMenuKeepsOpenOnAlt(t *testing.T) {
	if !pageMenusHooked {
		t.Skip("right-clicking a page is not hooked here")
	}
	w := newWindow(t, iuf.WindowOptions{Title: "Alt menu", Width: 400, Height: 300})
	w.Page().LoadHTML(contextMenuPage, "")
	waitFor(t, w, "document.readyState === 'complete' && window.iuf")

	chosen := make(chan struct{}, 1)
	off := w.Page().OnContextMenu(func(e *iuf.ContextMenuEvent) {
		// The web view's items gone, one of IUF's own left: the keyboard's
		// first Down and Return reach it.
		for _, it := range e.Menu.Items() {
			if it.ID != "" {
				e.Menu.Remove(it.ID)
			}
		}
		e.Menu.Append(&iuf.MenuItem{Label: "Choose", Click: func(*iuf.MenuItem, *iuf.Window) {
			chosen <- struct{}{}
		}})
	})
	defer off()

	for _, c := range []struct {
		name string
		keys []byte
	}{
		{"Alt", []byte{0x12}},                    // VK_MENU
		{"Control then Alt", []byte{0x11, 0x12}}, // VK_CONTROL, which Windows takes for AltGr
		{"Shift then Alt", []byte{0x10, 0x12}},   // VK_SHIFT
	} {
		// The keyboard types in the window in front.
		front := false
		iuf.RunOnMain(func() { front = win.TestForeground(w.NativeHandle()) })
		if !front {
			t.Skip("the window cannot come to the front, where the keyboard types")
		}
		if !rightClickPage(w, 20, 20) {
			t.Fatalf("%s: right-clicking the page failed", c.name)
		}
		wait.Until(t, c.name+": the menu shown", func() bool { _, shown := pageMenu(); return shown })
		keys := c.keys
		iuf.RunOnMain(func() { win.TestPressKeys(keys...) })
		// The menu's own keys, after theirs: they reach it only if it
		// stayed open, as Windows 11's menus do.
		iuf.RunOnMain(func() { win.TestPressKeys(0x28, 0x0D) }) // VK_DOWN, VK_RETURN
		select {
		case <-chosen:
		case <-time.After(wait.Guard):
			if _, shown := pageMenu(); shown {
				t.Fatalf("%s: the menu stayed, and every key missed it", c.name)
			}
			t.Fatalf("%s: the menu left: the keyboard never chose its item", c.name)
		}
		wait.Until(t, c.name+": the menu closed", func() bool { _, shown := pageMenu(); return !shown })
	}
}

// Alt alone leaves the menus of a window's own menu bar, as Win32 has them
// leave: IUF keeps it open only in the popups it shows itself, not in the
// dropdowns Windows opens from the bar.
func TestMenuBarClosesOnAlt(t *testing.T) { menuBarClosesOnAlt(t, false) }

// A window's web view that WebView2 makes while the menus of its bar are
// open waits for them to close to take the keyboard: had it taken it, the
// page, another process's window, would read keys typed in the menus,
// which would stay as they are. WebView2 makes a window's web view
// whenever it can, later under load, as the keys of the menus come.
func TestMenuBarKeepsKeysFromLatePage(t *testing.T) { menuBarClosesOnAlt(t, true) }

func menuBarClosesOnAlt(t *testing.T, latePage bool) {
	prev := iuf.App.Menu()
	defer iuf.App.SetMenu(prev)
	iuf.App.SetMenu(iuf.NewMenu([]*iuf.MenuItem{{Label: "App", Submenu: []*iuf.MenuItem{{Label: "Item"}}}}))
	if latePage {
		// WebView2 fails the window's first web view: the window asks for
		// it again a second later, with its menus open by then.
		failWebViews(1)
		defer failWebViews(0)
	}
	w := newWindow(t, iuf.WindowOptions{Title: "Alt in the bar", Width: 400, Height: 300})
	eventually(t, "the menu bar on the window", func() bool { shown, _ := menuBarShown(w); return shown })
	if !openMenus(w, 0) {
		t.Skip("the window cannot come to the front, where the keyboard types")
	}
	defer closeMenus() // whatever failed: the menus' loop would hold the tests after
	// openMenus enters the bar from another goroutine: a key typed before
	// its loop starts goes to the window, or to its page, not to the bar.
	eventually(t, "the keyboard in the menu bar", func() bool { return inMenuLoop(w) })
	if latePage {
		w.Page().LoadHTML("<p>Late</p>", "")
		waitFor(t, w, "document.readyState === 'complete'")
		if !inMenuLoop(w) {
			t.Fatal("the menus closed as the page came")
		}
		// The page reads the keys typed while it has the keyboard, some
		// or all, as its thread or the menus' reads them first.
		in := false
		iuf.RunOnMain(func() { in = win.TestKeyboardInThread() })
		if !in {
			t.Error("the page took the keyboard from the open menus")
		}
	}
	// A Down in the bar opens its first menu, a menu of Windows'. The page,
	// another process's window, would read some of the keys typed in the
	// menus, had the bar not taken the keyboard from it.
	iuf.RunOnMain(func() { win.TestPressKeys(0x28) }) // VK_DOWN
	eventually(t, "the first menu of the bar open", func() bool { menus, _ := popupMenus(); return len(menus) > 0 })
	iuf.RunOnMain(func() { win.TestPressKeys(0x12) }) // VK_MENU
	eventually(t, "Alt to close the menu of the bar", func() bool { menus, _ := popupMenus(); return len(menus) == 0 })
}
