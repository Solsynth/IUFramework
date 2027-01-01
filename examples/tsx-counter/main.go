//go:build !js

// Counter is a counter written in TSX and rendered by IUF's native UI.
//
// The TSX is compiled ahead of time into app.bundle.js, which the binary
// embeds; the app links package tsx alone, not the compiler or esbuild.
// After editing App.tsx, run `go generate` in this directory.
//
//	go run ./examples/tsx-counter
package main

import (
	_ "embed"
	"log"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/dialect/tsx"
	"src.solsynth.dev/islandui/iuf/ui"
)

//go:generate go run ../../cmd/iuf tsx -o app.bundle.js .
//go:embed app.bundle.js
var bundle string

func main() {
	view := tsx.Run(bundle)
	iuf.App.WhenReady(func() {
		iuf.NewWindow(iuf.WindowOptions{
			Title:   "TSX Counter",
			Width:   360,
			Height:  260,
			Content: ui.View(view),
		})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
