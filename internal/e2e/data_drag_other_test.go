//go:build !(darwin && !ios) && !(windows && (amd64 || arm64)) && !js

package e2e

import (
	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/transfer"
)

func dropNativeData(*iuf.Window, float64, float64, transfer.Data, transfer.Operation) (transfer.Operation, bool, bool) {
	return transfer.None, false, false
}
