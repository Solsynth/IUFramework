//go:build windows && (amd64 || arm64)

package appbackend

import (
	"src.solsynth.dev/islandui/iuf/internal/platform"
	win "src.solsynth.dev/islandui/iuf/internal/windows"
)

// New makes Windows' backend.
func New() platform.Backend { return win.New() }
