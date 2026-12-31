//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64 || loong64)) && !(windows && (amd64 || arm64)) && !iuf_noinspector

package automation

import "src.solsynth.dev/islandui/iuf"

// chooseMenuItem has no menus to choose from on other platforms.
func chooseMenuItem(*iuf.Window, []string) error {
	return errorf(codeUnsupported, "this platform has no menus to choose from")
}
