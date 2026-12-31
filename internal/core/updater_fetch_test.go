//go:build !js

package core

import "src.solsynth.dev/islandui/iuf/internal/updatehttp"

// Tests fetch updates as the builds with updates do (updater_start.go).
func init() { httpGet = updatehttp.Get }
