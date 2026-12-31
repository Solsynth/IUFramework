//go:build linux && !android && (amd64 || arm64 || loong64)

package linux

import (
	"src.solsynth.dev/islandui/iuf/internal/inotify"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func (*Backend) NewFileWatch(notify func(platform.FileWatchNotice)) (platform.FileWatch, error) {
	return inotify.New(notify)
}
