//go:build ios || android

package appbackend

import (
	"src.solsynth.dev/islandui/iuf/internal/mobile"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// New makes the phones' backend, which the Swift and Kotlin hosts serve.
func New() platform.Backend { return mobile.New() }
