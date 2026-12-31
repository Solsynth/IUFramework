//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64 || loong64)) && !(windows && (amd64 || arm64)) && !js && !ios && !android

package appbackend

import (
	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/unsupported"
)

// New makes the backend of platforms IUF has none for: it fails App.Run.
func New() platform.Backend { return unsupported.New() }
