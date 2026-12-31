//go:build ios

package mobile

import (
	"src.solsynth.dev/islandui/iuf/internal/kqueue"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func (*Backend) NewFileWatch(notify func(platform.FileWatchNotice)) (platform.FileWatch, error) {
	return kqueue.New(notify)
}
