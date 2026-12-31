//go:build darwin && !ios && !iuf_noinspector && !ios

package automation

import (
	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/darwin"
)

// chooseMenuItem chooses an item of the application menu by the titles
// along its path, as the menu bar does. Main thread only.
func chooseMenuItem(_ *iuf.Window, path []string) error {
	return darwin.TestPerformMenuItem(path...)
}
