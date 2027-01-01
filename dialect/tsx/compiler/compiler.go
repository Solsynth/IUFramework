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
	"os"

	"src.solsynth.dev/islandui/iuf/dialect"
	"src.solsynth.dev/islandui/iuf/dialect/tsx"
	"src.solsynth.dev/islandui/iuf/dialect/tsx/bundler"
)

// App compiles fsys's entry and returns the view function that mounts
// the app's default or App export. Without a development bundle it
// panics when the app does not compile; use bundler.Compile to handle
// errors. Under `iuf dev` the live bundle (`IUF_DIALECT_BUNDLE`) is used
// and the embedded sources are only a fallback, so a broken embedded
// source does not stop the app from starting.
func App(fsys fs.FS, entry string) func() {
	if os.Getenv(dialect.DevBundleEnv) != "" {
		bundle, err := bundler.Compile(fsys, entry)
		if err != nil {
			return tsx.Run("")
		}
		return tsx.Run(bundle)
	}
	bundle, err := bundler.Compile(fsys, entry)
	if err != nil {
		panic(err)
	}
	return tsx.Run(bundle)
}
