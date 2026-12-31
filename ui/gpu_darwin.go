//go:build darwin

package ui

import (
	"errors"

	"src.solsynth.dev/islandui/iuf/internal/gpu/metal"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func newGPURenderer(n platform.SurfaceNative) (gpuRenderer, error) {
	if n.Layer == 0 {
		return nil, errors.New("the surface has no layer")
	}
	return metal.New(n.Layer)
}
