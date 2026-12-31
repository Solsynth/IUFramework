// Lottie shows an animation of shape layers, a null that they are
// parented to and a precomposition shown twice, with native playback
// controls.
//
//	go run ./examples/lottie
package main

import (
	_ "embed"
	"log"
	"time"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/plugins/lottie"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// orbit.json is an original fixture for this example, under IUF's license.
//
//go:embed orbit.json
var animationData []byte

// demo shows the animation through its player, with buttons for the
// player's controls.
type demo struct{ player *lottie.Player }

var (
	page     = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(16))
	title    = s.Of(s.FontSize(22), s.FontWeight(s.Bold))
	controls = s.Of(s.Direction(s.Horizontal), s.Gap(8))
	caption  = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
)

func (g *demo) view() {
	ui.Column().Style(page).Children(func() {
		ui.Text("Lottie, drawn by IUF").Style(title)
		lottie.View(g.player).Label("An orbiting success badge").Style(s.Width(300), s.Height(250))
		ui.Row().Style(controls).Children(func() {
			ui.Button("Play").OnClick(g.player.Play)
			ui.Button("Pause").OnClick(g.player.Pause)
			ui.Button("Reset").OnClick(g.player.Reset)
			ui.Button("Seek 1s").OnClick(func() { g.player.Seek(time.Second) })
		})
		ui.Text("Original JSON · 2 seconds · looping").Style(caption)
	})
}

func main() {
	animation, err := lottie.Load(animationData)
	if err != nil {
		log.Fatal(err)
	}
	g := &demo{player: animation.NewPlayer(lottie.PlayerOptions{Loop: true})}
	iuf.App.WhenReady(func() {
		iuf.NewWindow(iuf.WindowOptions{
			Title: "Lottie", Width: 460, Height: 450, Content: ui.View(g.view),
		})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
