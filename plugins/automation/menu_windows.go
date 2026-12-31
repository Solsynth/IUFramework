//go:build windows && (amd64 || arm64) && !iuf_noinspector

package automation

import (
	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/windows"
)

// chooseMenuItem chooses an item of the window's menu bar, which shows
// the application menu, by the labels along its path. Main thread only.
func chooseMenuItem(w *iuf.Window, path []string) error {
	return windows.TestActivateMenuItem(w.NativeHandle(), path...)
}
