//go:build !windows && !darwin && !(linux && !android && (amd64 || arm64 || loong64)) && !js && !android

package ui

import (
	"errors"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func newGPURenderer(platform.SurfaceNative) (gpuRenderer, error) {
	return nil, errors.New("no GPU renderer for this platform yet")
}
