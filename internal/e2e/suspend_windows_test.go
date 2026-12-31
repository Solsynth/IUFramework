//go:build windows && (amd64 || arm64)

package e2e

import (
	"testing"

	"src.solsynth.dev/islandui/iuf"
	win "src.solsynth.dev/islandui/iuf/internal/windows"
)

// pageController reports whether the WebView2 controller of w's page is
// visible, and the page's MemoryUsageTargetLevel, -1 on runtimes without
// one.
func pageController(t *testing.T, w *iuf.Window) (visible bool, memoryTarget int) {
	t.Helper()
	var ok bool
	iuf.RunOnMain(func() { visible, memoryTarget, ok = win.TestPageController(w.NativeHandle()) })
	if !ok {
		t.Fatal("the window's page has no web view")
	}
	return visible, memoryTarget
}
