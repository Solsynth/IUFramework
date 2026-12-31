//go:build !(darwin && !ios) && !(windows && (amd64 || arm64))

package core

import "src.solsynth.dev/islandui/iuf/internal/platform"

var fileDragStarter = func(platform.Surface) platform.FileDrag {
	return nil
}
