//go:build linux && !android && (amd64 || arm64 || loong64)

package e2e

import (
	"sync/atomic"
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/linux"
	"src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// TestMenuBarPressEnablesEditItems checks that a press of the menu bar
// makes its edit items as the content can act on them before a menu
// opens. GtkGestureClick's pressed passes the number of presses where a
// handler of the instance and the user data alone finds its data: such a
// handler ran another function, and the items kept the state they had.
func TestMenuBarPressEnablesEditItems(t *testing.T) {
	var frames atomic.Int32
	view := func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Draw(countFrames(&frames)).Children(func() {
			ui.Text("nothing to copy")
		})
	}
	w := newWindow(t, iuf.WindowOptions{Title: "Menu bar press", Width: 400, Height: 200, Content: ui.View(view)})
	iuf.App.SetMenu(iuf.NewMenu([]*iuf.MenuItem{{Label: "Edit", Submenu: []*iuf.MenuItem{{Role: iuf.RoleCopy}}}}))
	defer iuf.App.SetMenu(nil)
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	shown := func() bool {
		var on bool
		var err error
		iuf.RunOnMain(func() { on, err = linux.TestMenuItemShownEnabled(w.NativeHandle(), "Edit", "Copy") })
		if err != nil {
			t.Fatal(err)
		}
		return on
	}
	if !shown() {
		t.Fatal("Edit > Copy is disabled before anything asked the content")
	}
	var pressed bool
	iuf.RunOnMain(func() { pressed = linux.TestPressMenuBar(w.NativeHandle()) })
	if !pressed {
		t.Fatal("the menu bar has no click gesture")
	}
	if shown() {
		t.Error("Edit > Copy is enabled after a press of the menu bar, with nothing to copy")
	}
}

// TestMenuBuildsReleased checks that a menu bar built anew lets go of the
// last one: its items' actions, and the functions connected to its
// widgets' signals, which hold its window. (GTK 4.24's GtkPopoverMenuBar
// keeps a reference of the submenus it showed for good, so that they are
// not watched.)
func TestMenuBuildsReleased(t *testing.T) {
	var frames atomic.Int32
	view := func() {
		ui.Column().Draw(countFrames(&frames)).Children(func() { ui.Text("menus") })
	}
	menu := func() *iuf.Menu {
		return iuf.NewMenu([]*iuf.MenuItem{
			{Label: "File", Submenu: []*iuf.MenuItem{{Label: "Recent", Submenu: []*iuf.MenuItem{{Label: "Notes"}}}}},
			{Label: "Edit", Submenu: []*iuf.MenuItem{{Role: iuf.RoleCopy}, {Label: "Hidden", Hidden: true}}},
		})
	}
	w := newWindow(t, iuf.WindowOptions{Title: "Menu builds", Width: 400, Height: 200, Content: ui.View(view)})
	iuf.App.SetMenu(menu())
	defer iuf.App.SetMenu(nil)
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	var watches []func() int
	var funcs int
	iuf.RunOnMain(func() {
		for _, path := range [][]string{{"File", "Recent", "Notes"}, {"Edit", "Copy"}, {"Edit", "Hidden"}} {
			alive, err := linux.TestWatchMenuItem(w.NativeHandle(), path...)
			if err != nil {
				t.Errorf("%v: %v", path, err)
				continue
			}
			watches = append(watches, alive)
		}
		funcs = linux.TestConnectedFuncs()
	})
	if t.Failed() {
		return
	}
	for range 3 {
		iuf.App.SetMenu(menu())
	}
	eventually(t, "the first menu bar's actions finalized", func() (gone bool) {
		iuf.RunOnMain(func() {
			gone = true
			for _, alive := range watches {
				gone = gone && alive() == 0
			}
		})
		return gone
	})
	eventually(t, "the functions of the menu bars built before forgotten", func() (ok bool) {
		iuf.RunOnMain(func() { ok = linux.TestConnectedFuncs() <= funcs })
		return ok
	})
}
