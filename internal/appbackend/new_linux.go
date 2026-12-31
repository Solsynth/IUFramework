//go:build linux && !android && (amd64 || arm64 || loong64)

package appbackend

import (
	"src.solsynth.dev/islandui/iuf/internal/linux"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// New makes Linux's backend.
func New() platform.Backend { return linux.New() }
