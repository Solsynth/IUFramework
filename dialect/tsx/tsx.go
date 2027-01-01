//go:build !js

// Package tsx is the TSX dialect of package dialect: it runs IUF native UI
// apps written in TSX. An app embeds its .tsx and .ts sources and hands them
// to package compiler, or compiles them with package bundler and runs the
// bundle with Run. Components are JavaScript functions that run once and
// return elements; signals wrap IUF's own reactive graph, so only what reads
// them updates.
//
// New and NewEntry return a dialect.Host that swaps in pushed bundles while
// keeping signal state; Run and RunEntry are their views. Under iuf dev the
// bundle named by dialect.DevBundleEnv is watched and swapped in place.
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
