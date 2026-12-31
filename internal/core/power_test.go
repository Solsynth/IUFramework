//go:build !js

package core

import (
	"errors"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/wait"
)

func TestDockMenuAndRelaunch(t *testing.T) {
	m := NewMenu([]*MenuItem{{Label: "New Window", ID: "new"}})
	App.Dock.SetMenu(m)
	if App.Dock.Menu() != m {
		t.Error("Dock.Menu")
	}
	dm := onMainValue(func() any { return fb.DockMenu })
	if dm == nil || len(fb.DockMenu.Items) != 1 || fb.DockMenu.Items[0].Label != "New Window" {
		t.Errorf("dock menu = %+v", dm)
	}
	App.Dock.SetMenu(nil)
	if onMainValue(func() bool { return fb.DockMenu != nil }) {
		t.Error("SetMenu(nil) kept the menu")
	}

	// A relaunch whose quit is canceled does nothing. Before the windows
	// close, it lets the app it starts take the foreground, which the
	// app gives up as they close (Windows).
	canceled := make(chan struct{}, 1)
	allowed := onMainValue(func() int { return fb.ForegroundAllowed })
	off := App.OnBeforeQuit(func(e *QuitEvent) {
		if fb.ForegroundAllowed != allowed+1 {
			t.Errorf("the foreground was passed on %d times before the quit", fb.ForegroundAllowed-allowed)
		}
		e.PreventDefault()
		canceled <- struct{}{}
	})
	defer off()
	App.Relaunch("--after-restart")
	select {
	case <-canceled:
	case <-time.After(wait.Guard):
		t.Fatal("Relaunch did not start quitting")
	}
	if onMainValue(func() bool { return App.relaunch || App.relaunchArgs != nil }) {
		t.Error("a canceled relaunch is still pending, or its arguments")
	}
}

func TestPermissionHandler(t *testing.T) {
	w, fw := testWindow(t, WindowOptions{})
	ask := func(kinds []string, origin string) bool {
		return onMainValue(func() bool { return fw.H.PermissionRequested(kinds, origin) })
	}
	// By default the app's own pages get what they ask for.
	if !ask([]string{"camera"}, "iuf://localhost") || ask([]string{"camera"}, "https://evil.example") {
		t.Error("default permission decisions")
	}
	var got PermissionRequest
	w.Page().SetPermissionHandler(func(req PermissionRequest) bool {
		got = req
		return req.Origin == "https://meet.example"
	})
	if !ask([]string{"camera", "microphone"}, "https://meet.example") || ask([]string{"geolocation"}, "iuf://localhost") {
		t.Error("the handler's decisions were not applied")
	}
	if got.Origin != "iuf://localhost" || len(got.Permissions) != 1 || got.Permissions[0] != PermissionGeolocation {
		t.Errorf("last request = %+v", got)
	}
	w.Page().SetPermissionHandler(nil)
	if !ask([]string{"camera"}, "iuf://localhost") {
		t.Error("SetPermissionHandler(nil) did not restore the default")
	}
}

func TestClearBrowsingDataFake(t *testing.T) {
	before := onMainValue(func() int { return fb.Cleared })
	if err := App.ClearBrowsingData(); err != nil {
		t.Fatal(err)
	}
	if onMainValue(func() int { return fb.Cleared }) != before+1 {
		t.Error("the backend did not clear")
	}
}

// After the event loop has stopped, ClearBrowsingData fails with
// errLoopStopped instead of waiting forever for work the loop dropped,
// as Session.ClearData and the dialogs do.
func TestClearBrowsingDataAfterShutdown(t *testing.T) {
	loop.setClosed(true)
	defer loop.setClosed(false)
	done := make(chan error, 1)
	go func() { done <- App.ClearBrowsingData() }()
	if err := wait.For(t, "ClearBrowsingData to return", done); !errors.Is(err, errLoopStopped) {
		t.Errorf("ClearBrowsingData after shutdown = %v, want %v", err, errLoopStopped)
	}
}
