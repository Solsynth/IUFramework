//go:build iuf_nodownload

package ffi

import "src.solsynth.dev/islandui/iuf/internal/nativelib"

var fetch func(f nativelib.File, path string) error
