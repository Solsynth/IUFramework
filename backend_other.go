//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64 || loong64)) && !(windows && (amd64 || arm64)) && !js && !ios && !android

package iuf

import (
	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/unsupported"
)

func newBackend() platform.Backend { return unsupported.New() }

func systemFileManager() platform.FileManager { return nil }
