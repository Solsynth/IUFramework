//go:build linux && !android && (amd64 || arm64 || loong64)

package nowplaying

import "src.solsynth.dev/islandui/iuf/internal/linux"

// link links the code that serves MPRIS, which apps that show what they
// play only have.
func link() { linux.LinkNowPlaying() }
