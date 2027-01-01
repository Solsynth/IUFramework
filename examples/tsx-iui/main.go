//go:build !js

// IslandUI is an example written in TSX (JSX) with the IslandUI blueprint
// (blueprints/iui): the iui TSX module supplies Frame, NavRail, Note,
// buttons, avatars, Markdown and the blueprint's color tokens to the app.
//
// The TSX is compiled ahead of time into app.bundle.js, which the binary
// embeds; the app links dialect/tsx alone, not the compiler or esbuild.
// After editing App.tsx, run `go generate` in this directory.
//
//	go run ./examples/tsx-iui
package main

import (
	_ "embed"
	"log"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	_ "src.solsynth.dev/islandui/iuf/blueprints/iui/tsx"
	"src.solsynth.dev/islandui/iuf/dialect/tsx"
	"src.solsynth.dev/islandui/iuf/ui"
)

//go:generate go run ../../cmd/iuf tsx -o app.bundle.js .
//go:embed app.bundle.js
var bundle string

func content() func() {
	view := tsx.Run(bundle)
	return func() {
		ui.Current().SetThemes(iui.LightTheme(), iui.DarkTheme())
		view()
	}
}

func main() {
	iuf.App.WhenReady(func() {
		iuf.NewWindow(iuf.WindowOptions{
			Title:     "IslandUI × TSX",
			Width:     1120,
			Height:    760,
			MinWidth:  760,
			MinHeight: 540,
			StateKey:  "tsx-iui",
			Content:   ui.View(content()),
		})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
