//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64 || loong64)) && !(windows && (amd64 || arm64)) && !js

package e2e

import (
	"errors"
	"testing"

	"src.solsynth.dev/islandui/iuf"
)

// Platforms without a backend run no GUI tests.
func activateMenu(*iuf.Window, ...string) error { return errors.New("unsupported") }

func menuItemEnabled(*iuf.Window, ...string) (bool, error) { return false, errors.ErrUnsupported }

func pressShortcut(string, bool) (bool, bool) { return false, false }

func endSheet(*iuf.Window) (bool, bool) { return false, false }

func recentDocumentRecorded(string) (recorded, supported bool) { return false, false }

func click(*iuf.Window, float64, float64) bool { return false }

func appClick(*iuf.Window, float64, float64) bool { return false }

func clickPage(*iuf.Window, float64, float64) bool { return false }

func heldAppClick(*iuf.Window, float64, float64) bool { return false }

func drag(*iuf.Window, [][2]float64) bool { return false }

func sideButton(*iuf.Window, bool) bool { return false }

func pinch(*iuf.Window, float64, float64, float64) (float64, bool) { return 0, false }

func wheel(*iuf.Window, float64, float64) bool { return false }

func webViewAttached(*iuf.Window) (bool, bool) { return false, false }

// Collection behaviors and deactivating the app are macOS's.
func collectionBehavior(*iuf.Window) (uint, bool)               { return 0, false }
func becomesKeyOnlyIfNeeded(*iuf.Window) (bool, bool)           { return false, false }
func deactivateApp() bool                                       { return false }
func material(*iuf.Window) (string, int, float64, bool, bool)   { return "", 0, 0, false, false }
func materialState(*iuf.Window) (int, bool)                     { return 0, false }
func roundedBacking(*iuf.Window) (bool, float64, float64, bool) { return false, 0, 0, false }
func windowBacking(*iuf.Window) (bool, float64, bool)           { return false, 0, false }
func appActive() (bool, bool)                                   { return false, false }

func dockDevTools(*iuf.Window) bool { return false }

func dockedDevToolsPlace(*iuf.Window) string { return "" }

func dismissPopups() (int, bool) { return 0, false }

func setDroppedFiles(*iuf.Window, []string) bool { return false }

// The progress bar is shown by the shell, out of the app's reach.
func dockTileImage() ([]byte, bool) { return nil, false }

func defaultURLHandler(string) (string, bool) { return "", false }

func dockMenu(int) ([]string, bool) { return nil, false }

// Posting key events needs the accessibility permission on macOS.
func pressCtrlShiftK() bool { return false }

// Only Linux binds global shortcuts through a desktop portal.
func usePortalShortcuts() (func(), bool) { return nil, false }

func pressKeys(...string) bool { return false }

// Only macOS windows have a toolbar.
func fullScreenHidesToolbar(*iuf.Window) (bool, bool) { return false, false }

// Only macOS windows have traffic lights.
func trafficLights(*iuf.Window) (float64, float64, bool) { return 0, 0, false }
func setWindowAppearance(*iuf.Window, bool)              {}

func movePointer(int, int) bool               { return false }
func pressButton(bool) bool                   { return false }
func resizeCursor(*iuf.Window) (string, bool) { return "", false }

func menuBarShown(*iuf.Window) (bool, bool)                { return false, false }
func activateAccelerator(*iuf.Window, string) (bool, bool) { return false, false }
func enterMenuBar(*iuf.Window, string) (bool, bool, bool)  { return false, false, false }
func openMenus(*iuf.Window, byte) bool                     { return false }
func closeMenus()                                          {}

func titleButtons(*iuf.Window) ([]string, bool) { return nil, false }
func pressTitleButton(*iuf.Window, string) bool { return false }

func topNonClient(*iuf.Window) (int32, int32, bool) { return 0, 0, false }

func menuBarColors(*iuf.Window) (uint32, uint32, bool) { return 0, 0, false }

func titleButtonColor(*iuf.Window, string) (uint8, uint8, uint8, bool) { return 0, 0, 0, false }

func composition(*iuf.Window) (bool, bool, bool) { return false, false, false }
func canCompose() bool                           { return false }
func loseComposition(bool) bool                  { return false }

func failWebViews(int) bool { return false }

// A Control-click is a secondary click on macOS only.
func controlClick(*iuf.Window, float64, float64) bool { return false }

func secondaryClickAsPrimary(*iuf.Window, float64, float64) bool { return false }

// Input methods, file drops and assistive technology are only automated
// on macOS.
func composeOver(*iuf.Window, string, int, bool, int, int) bool { return false }
func inputClient(*iuf.Window) ([2]int, string, bool)            { return [2]int{}, "", false }
func dropFiles(*iuf.Window, float64, float64, []string) (bool, bool, bool) {
	return false, false, false
}
func accessibility(*iuf.Window) ([]accessNode, bool)         { return nil, false }
func accessPerform(*iuf.Window, string, string, string) bool { return false }

const roleText, roleButton, roleCheckBox, roleTextField, roleSlider = "text", "button", "check box", "text field", "slider"

// roleListItem is the role of the rows of a List.
const roleListItem = "list item"

// Typing into native UI is only automated on macOS.
func clickAndType(*iuf.Window, float64, float64, string) bool { return false }
func compose(*iuf.Window, string, int, bool) bool             { return false }

// No platform reads native UI from a framebuffer of OpenGL's any more,
// and only Linux reads what the compositor shows of it.
func glSurface(*iuf.Window) (string, []byte, int, int, bool) { return "", nil, 0, 0, false }
func memoryUI(*testing.T) bool                               { return false }
func surfaceOnScreen(*iuf.Window) ([]byte, bool)             { return nil, false }

// Only Windows reads the screen over native UI.
func screenColor(*iuf.Window, float64, float64) (uint8, uint8, uint8, bool) { return 0, 0, 0, false }

// Only macOS has key-value observing.
func observe(*iuf.Window) (func(), bool) { return nil, false }

func rightClick(*iuf.Window, float64, float64) bool { return false }
func popupMenus() ([][]string, bool)                { return nil, false }
func choosePopupItem(string) bool                   { return false }
func popupItemEnabled(string) (bool, bool)          { return false, false }

// Input methods keep the keys typed while they compose from the content
// themselves here (GTK's filtering, IMM32's VK_PROCESSKEY), which a
// composition the test makes up does not show.
func pressKey(*iuf.Window, uint16, string) bool { return false }
func pressTab(*iuf.Window, bool) bool           { return false }

func pressKeyComposing(*iuf.Window, uint16, string, string, string) bool { return false }
func pressKeyComposingOver(*iuf.Window, uint16, string, string, string, int, int) bool {
	return false
}

func dragFiles(*iuf.Window, float64, float64, []string) (bool, bool) { return false, false }

func dropFilesFrom(*iuf.Window, float64, float64, float64, float64, []string) (bool, bool, bool) {
	return false, false, false
}

// AppKit's older accessibility API is macOS's.
func axAttribute(*iuf.Window, string, string) (string, bool, bool, bool) {
	return "", false, false, false
}

// keyboardTarget would say where keys typed now go, which only Windows'
// tests ask the system.
func keyboardTarget(*iuf.Window) string { return "" }

func pressEscape(*iuf.Window) bool { return false }

func documentChrome(*iuf.Window) (string, string, bool, bool, bool) {
	return "", "", false, false, false
}
func sheet(*iuf.Window) ([]string, []string, bool, bool) { return nil, nil, false, false }
func endSheetButton(*iuf.Window, int) bool               { return false }

// Panels' window styles are Windows'.
func panelStyles(*iuf.Window) (bool, bool, bool, bool) { return false, false, false, false }

func throttlingOff(*iuf.Window, bool) (bool, int)                   { return false, 0 }
func highRefreshRate(*iuf.Window, int) (bool, bool)                 { return false, false }
func mockCapture(*iuf.Window) bool                                  { return false }
func pageGestures(*iuf.Window, int) (bool, bool, bool)              { return false, false, false }
func pinchPage(*iuf.Window, int, float64, float64, ...float64) bool { return false }

// Right-clicking a page and reading the menu it opens are not hooked here.
const pageMenusHooked = false

const pageMenusDownload = false

func rightClickPage(*iuf.Window, float64, float64) bool { return false }
func pageMenu() ([]string, bool)                        { return nil, false }
func choosePageMenuItem(string) bool                    { return false }
func dismissPageMenu()                                  {}

func takeForeground(*iuf.Window) {}

func pressLetter(*iuf.Window, byte, bool) bool { return false }

func glassTint(*iuf.Window) (red, green, blue, alpha float64, ok bool) { return 0, 0, 0, 0, false }

func nativeGlassSupported() bool { return false }

func nativeGlass(*iuf.Window) (class string, frame [4]float64, style int, ok bool) {
	return "", frame, 0, false
}

func nativeGlassTint(*iuf.Window) (red, green, blue, alpha float64) { return 0, 0, 0, 0 }

func activateApp() {}

func hitView(*iuf.Window, float64, float64) string { return "" }

// Only X servers keep a keyboard's state for the tests after a test: see
// left_behind_linux_test.go.
func keyboardState() (state string, restore func()) { return "", func() {} }

// pointerOnContent moves nothing here: tests that open something under
// the pointer leave it where it is.
func pointerOnContent(*iuf.Window, float64, float64) {}

// accessCan reports whether assistive technology can do an action.
func accessCan(string) bool { return false }

// newScreenSampler: only Windows reads the screen over native UI without
// the main thread.
func newScreenSampler(*iuf.Window) pixelReader { return nil }
