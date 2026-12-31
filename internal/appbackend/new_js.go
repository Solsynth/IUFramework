//go:build js

package appbackend

import (
	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/web"
)

// New makes the browsers' backend.
func New() platform.Backend { return web.New() }
