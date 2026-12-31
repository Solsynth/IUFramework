//go:build ios || android

package iuf

import "src.solsynth.dev/islandui/iuf/internal/platform"

func systemFileManager() platform.FileManager { return nil }
