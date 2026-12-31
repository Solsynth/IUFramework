//go:build ios || android

package backgroundaudio

import (
	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/mobile"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func init() {
	var listening bool
	// Called on the main thread, each time the core sets what plays.
	mobile.MediaControls = func(h platform.AppHandler, host platform.PluginBackend) platform.NowPlaying {
		if !listening {
			listening = true
			iuf.Native("backgroundaudio").On("command", func(data []byte) { command(h, data) })
		}
		return controls{host}
	}
}
