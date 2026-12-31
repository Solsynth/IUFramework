//go:build !js && !(windows && (amd64 || arm64))

package e2e

import "src.solsynth.dev/islandui/iuf"

// firstFrameRevealed reports whether w shows its first frame once shown:
// only Windows keeps a window out of sight after it showed (cloaked).
func firstFrameRevealed(*iuf.Window) bool { return true }
