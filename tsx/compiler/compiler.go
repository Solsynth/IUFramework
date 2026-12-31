//go:build !js

// Package compiler compiles an embedded TSX app as it starts and returns
// the view function that runs it.
//
//	//go:embed *.tsx
//	var src embed.FS
//
//	iuf.NewWindow(iuf.WindowOptions{
//		Content: ui.View(compiler.App(src, "App.tsx")),
//	})
//
// A release build that compiles the bundle ahead can call tsx.Run with
// the bundle and leave package bundler and esbuild out.
package compiler

import (
	"io/fs"

	"src.solsynth.dev/islandui/iuf/tsx"
	"src.solsynth.dev/islandui/iuf/tsx/bundler"
)

// App compiles fsys's entry and returns the view function that mounts
// the app's default or App export. It panics when the app does not
// compile; use bundler.Compile to handle errors.
func App(fsys fs.FS, entry string) func() {
	bundle, err := bundler.Compile(fsys, entry)
	if err != nil {
		panic(err)
	}
	return tsx.Run(bundle)
}
