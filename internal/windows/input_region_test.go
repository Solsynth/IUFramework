//go:build windows && (amd64 || arm64)

package windows

import "src.solsynth.dev/islandui/iuf/internal/platform"

// The core reaches a window's input region through the interface alone.
var _ platform.InputRegionWindow = (*window)(nil)
