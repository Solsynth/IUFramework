//go:build darwin && !ios

package nowplaying

import "src.solsynth.dev/islandui/iuf/internal/darwin"

// link links MediaPlayer.framework and the code that serves it, which
// apps that show what they play only have.
func link() { darwin.LinkNowPlaying() }
