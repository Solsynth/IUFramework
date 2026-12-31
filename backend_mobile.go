//go:build ios || android

package iuf

import (
	"src.solsynth.dev/islandui/iuf/internal/mobile"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func newBackend() platform.Backend { return mobile.New() }

func systemFileManager() platform.FileManager { return nil }
