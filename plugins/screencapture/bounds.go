package screencapture

// This file has no build constraint: the conversion of Windows' pixels
// is arithmetic, tested on every platform.

import (
	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/platform"
	winbackend "src.solsynth.dev/islandui/iuf/internal/windows"
)

// windowBounds returns where a window whose frame is r, in the screen's
// pixels, is on Windows in the coordinates of screen.Display: through the
// backend's own conversion of its windows' bounds, in the scale of the
// display of displays the window is the most on, at fallback DPI
// without displays.
func windowBounds(displays []winbackend.PixelDisplay, fallback int, r platform.Rect) iuf.Rectangle {
	return iuf.Rectangle(winbackend.PixelRectToDIP(displays, fallback, r))
}
