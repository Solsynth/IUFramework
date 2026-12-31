//go:build windows && (amd64 || arm64)

package e2e

import (
	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/windows"
	"src.solsynth.dev/islandui/iuf/transfer"
)

func dropNativeData(w *iuf.Window, x, y float64, d transfer.Data, ops transfer.Operation) (operation transfer.Operation, dropped, supported bool) {
	iuf.RunOnMain(func() { operation, dropped = windows.TestDropData(w.NativeHandle(), x, y, d, ops) })
	return operation, dropped, true
}
