package ui

import (
	"errors"

	"src.solsynth.dev/islandui/iuf/internal/gpu/d3d11"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func init() {
	prepareGPU = func(_ platform.Surface, ready func()) bool { return d3d11.Prepare(ready) }
	dropPreparedGPU = d3d11.DropPrepared
}

func newGPURenderer(n platform.SurfaceNative) (gpuRenderer, error) {
	if n.HWND == 0 {
		return nil, errors.New("the surface has no window")
	}
	if n.Composed {
		// The window shows its material where the frames are transparent.
		return d3d11.NewComposed(n.HWND)
	}
	return d3d11.New(n.HWND)
}
