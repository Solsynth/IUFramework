//go:build linux && !android && (amd64 || arm64 || loong64)

package e2e

import (
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/linux"
	"src.solsynth.dev/islandui/iuf/ui"
)

func gtkCriticals() (n int) {
	iuf.RunOnMain(func() { n = linux.TestGTKCriticals() })
	return n
}

// TestFlyoutIsNoGtkWindow has the app's calls that go through its windows
// meet a flyout, a GtkPopover on Linux rather than a GtkWindow: none hands
// it to GTK's calls of windows, which would log criticals, showing the
// app again leaves a flyout that was hidden hidden, and the flyout keeps
// the keyboard as the parent is told active again.
func TestFlyoutIsNoGtkWindow(t *testing.T) {
	before := gtkCriticals()
	content := func(s string) *ui.Content { return ui.View(func() { ui.Text(s) }) }
	w := newWindow(t, iuf.WindowOptions{Width: 300, Height: 200, X: 60, Y: 60, Content: content("parent")})
	w.Focus()
	eventually(t, "the parent focused", w.IsFocused)
	fl := iuf.NewFlyout(iuf.FlyoutOptions{Parent: w, Anchor: iuf.Rectangle{X: 10, Y: 10}, Width: 200, Height: 120, Focusable: true, Content: content("flyout")})
	defer fl.Destroy()
	eventually(t, "the flyout focused", func() bool { return iuf.FocusedWindow() == fl })
	// On X11 the popover's grab takes X's focus from the parent and gives
	// it back, which GDK tells as the parent active again, at times after
	// the flyout took the keyboard: the flyout keeps it.
	iuf.RunOnMain(func() { linux.TestNotifyActive(w.NativeHandle()) })
	if iuf.FocusedWindow() != fl {
		t.Error("the parent took the keyboard from its flyout as GTK told it active again")
	}
	if !iuf.App.IsActive() {
		t.Error("App.IsActive = false while a flyout has the keyboard")
	}
	iuf.App.Focus()
	other := iuf.NewFlyout(iuf.FlyoutOptions{Parent: w, Anchor: iuf.Rectangle{X: 10, Y: 150}, Width: 120, Height: 60, Hidden: true, Content: content("hidden")})
	defer other.Destroy()
	iuf.App.Show()
	iuf.RunOnMain(func() {})
	if other.IsVisible() {
		t.Error("App.Show showed a hidden flyout")
	}
	if n := gtkCriticals() - before; n != 0 {
		t.Errorf("GTK's calls of windows were given %d objects that are none", n)
	}
}
