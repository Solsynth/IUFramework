//go:build linux && !android && (amd64 || arm64 || loong64) && !iuf_noinspector && !android

package automation

import (
	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/linux"
)

// chooseMenuItem chooses an item of the window's menu bar, which shows
// the application menu, by the labels along its path. Main thread only.
func chooseMenuItem(w *iuf.Window, path []string) error {
	return linux.TestActivateMenuItem(w.NativeHandle(), path...)
}
