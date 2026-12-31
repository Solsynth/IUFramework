//go:build ios || android

package core

import "src.solsynth.dev/islandui/iuf/internal/platform"

func systemFileManager() platform.FileManager { return nil }
