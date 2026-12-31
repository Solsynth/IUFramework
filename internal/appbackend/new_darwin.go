//go:build darwin && !ios

package appbackend

import (
	"src.solsynth.dev/islandui/iuf/internal/darwin"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// New makes macOS's backend.
func New() platform.Backend { return darwin.New() }
