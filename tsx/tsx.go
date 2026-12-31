//go:build !js

// Package tsx runs IUF apps written in TSX. An app embeds its .tsx and .ts
// sources and hands them to package compiler, or compiles them with
// package bundler and runs the bundle with Run. Components are JavaScript
// functions that run once and return elements; signals wrap IUF's own
// reactive graph, so only what reads them updates.
//
// The JSX compiler (package bundler) lowers TSX into calls of __jsx, __if,
// __each and __frag, which the runtime installs, and imports "iuf" for the
// host elements, signals and components below.
package tsx

import (
	"embed"
)

//go:embed prelude.js
var preludeFS embed.FS

func preludeSource() string {
	b, err := preludeFS.ReadFile("prelude.js")
	if err != nil {
		panic(err)
	}
	return string(b)
}
