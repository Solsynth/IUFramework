//go:build !js

package e2e

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/wait"
	"src.solsynth.dev/islandui/iuf/ui"
)

// TestHighRefreshRate checks that PageOptions.HighRefreshRate disables
// WebKit's 60 FPS rendering-update preference on main windows and embedded
// web views while keeping WebKit's default when unset, including for
// window.open() children without mutating the opener's preferences.
func TestHighRefreshRate(t *testing.T) {
	plain := newWindow(t, iuf.WindowOptions{Title: "Default refresh rate", Hidden: true})
	enabled, supported := highRefreshRate(plain, -1)
	if !supported {
		t.Skip("platform does not expose a WebKit 60 FPS preference")
	}
	if enabled {
		t.Error("a page without HighRefreshRate disabled the 60 FPS preference")
	}

	high := newWindow(t, iuf.WindowOptions{
		Title:  "High refresh rate",
		Hidden: true,
		Page:   iuf.PageOptions{HighRefreshRate: true},
	})
	if enabled, _ := highRefreshRate(high, -1); !enabled {
		t.Error("HighRefreshRate did not disable the 60 FPS preference on a window")
	}

	// Embedded web views inherit nothing from the host and honor their own option.
	host := newWindow(t, iuf.WindowOptions{
		Title:   "Web views high refresh rate",
		Hidden:  true,
		Content: ui.View(func() {}),
	})
	vDefault, err := host.NewWebView(iuf.WebViewOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer vDefault.Destroy()
	vHigh, err := host.NewWebView(iuf.WebViewOptions{Page: iuf.PageOptions{HighRefreshRate: true}})
	if err != nil {
		t.Fatal(err)
	}
	defer vHigh.Destroy()
	if enabled, _ := highRefreshRate(host, 0); enabled {
		t.Error("a web view without HighRefreshRate disabled the 60 FPS preference")
	}
	if enabled, _ := highRefreshRate(host, 1); !enabled {
		t.Error("HighRefreshRate did not disable the 60 FPS preference on a web view")
	}

	// window.open() from an opted-in opener: a child that leaves HighRefreshRate
	// unset gets WebKit's default back without changing the opener, and a child
	// that sets HighRefreshRate keeps it enabled.
	if err := high.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, high, "window.run")

	for _, childHigh := range []bool{false, true} {
		created := make(chan *iuf.Window, 1)
		off := iuf.App.OnWindowCreated(func(c *iuf.Window) { created <- c })
		high.Page().SetWindowOpenHandler(func(req iuf.WindowOpenRequest) *iuf.WindowOptions {
			return &iuf.WindowOptions{
				Hidden: true,
				Page:   iuf.PageOptions{HighRefreshRate: childHigh},
			}
		})
		if _, err := high.Page().Eval("void window.open('app://localhost/?hr=1')"); err != nil {
			off()
			t.Fatal(err)
		}
		var child *iuf.Window
		select {
		case child = <-created:
		case <-time.After(wait.Guard):
			off()
			t.Fatal("child window not created")
		}
		off()
		got, _ := highRefreshRate(child, -1)
		child.Destroy()
		if got != childHigh {
			t.Errorf("window.open child with HighRefreshRate=%v: got %v", childHigh, got)
		}
		if openerGot, _ := highRefreshRate(high, -1); !openerGot {
			t.Errorf("window.open child with HighRefreshRate=%v mutated opener's HighRefreshRate to false", childHigh)
		}
	}
}
