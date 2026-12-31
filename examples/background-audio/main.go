// Background-audio plays a looping local tone and accepts lock-screen commands.
package main

import (
	_ "embed"
	"log"
	"math"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/audio"
	"src.solsynth.dev/islandui/iuf/nowplaying"
	"src.solsynth.dev/islandui/iuf/plugins/backgroundaudio"
	"src.solsynth.dev/islandui/iuf/ui"
)

//go:embed cover.png
var cover []byte

func main() {
	const rate = 24000
	samples := make([]float32, rate*8)
	for i := range samples {
		samples[i] = float32(0.08 * math.Sin(2*math.Pi*220*float64(i)/rate))
	}
	player := audio.NewSound(rate, 1, samples).NewPlayer().SetLoop(true)
	defer player.Close()
	defer nowplaying.NowPlaying.Control(player)()
	backgroundaudio.OnEvent(func(e backgroundaudio.Event) {
		log.Printf("audio: %+v", e)
		switch e.Kind {
		case backgroundaudio.Interrupted, backgroundaudio.FocusLost, backgroundaudio.FocusLostTransient, backgroundaudio.OutputRemoved:
			player.Pause()
		case backgroundaudio.Duck:
			player.SetVolume(0.2)
		case backgroundaudio.FocusGained:
			player.SetVolume(1)
		default:
			return
		}
		nowplaying.NowPlaying.Sync()
	})
	iuf.App.WhenReady(func() {
		iuf.NewWindow(iuf.WindowOptions{Title: "Background Audio", Content: ui.View(func() {
			ui.Column().Children(func() {
				ui.Button("Play tone").OnClick(func() {
					player.SetVolume(1)
					player.Play()
					nowplaying.NowPlaying.Set(nowplaying.NowPlayingInfo{Title: "Local tone", Artist: "IUF", Artwork: cover})
				})
				ui.Button("Stop and clear").OnClick(func() {
					player.Stop()
					nowplaying.NowPlaying.Clear()
				})
			})
		})})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
