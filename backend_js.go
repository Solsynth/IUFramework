//go:build js

package iuf

import (
	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/web"
)

func newBackend() platform.Backend { return web.New() }

func systemFileManager() platform.FileManager { return nil }
