//go:build windows && (amd64 || arm64)

package nowplaying

import win "src.solsynth.dev/islandui/iuf/internal/windows"

// link links the code that serves the system's media controls, which apps
// that show what they play only have.
func link() { win.LinkNowPlaying() }
