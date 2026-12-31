//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64 || loong64)) && !(windows && (amd64 || arm64)) && !js && !ios && !android

package core

import "src.solsynth.dev/islandui/iuf/internal/platform"

func systemFileManager() platform.FileManager { return nil }
