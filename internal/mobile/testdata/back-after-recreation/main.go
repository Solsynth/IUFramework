// Run on a dedicated Android test device with the check beside this file.
package main

import (
	"log"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/ui"
)

func main() {
	iuf.App.OnDidBecomeActive(func() { log.Print("back-check: active") })
	iuf.App.WhenReady(func() {
		open := ui.NewSignal(true)
		iuf.NewWindow(iuf.WindowOptions{Content: ui.View(func() {
			ui.Text("Behind the dialog")
			ui.Dialog(open, func(ui.Element) { ui.Text("Dismiss with Back") })
			ui.Effect(func() { log.Printf("back-check: dialog %t", open.Get()) })
		})})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
