// Run on a dedicated Android test device with the check beside this file.
package main

import (
	"log"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/ui"
)

func main() {
	count := 0
	iuf.App.OnOpenURL(func(url string) {
		count++
		log.Printf("url-check: opened %d %s", count, url)
	})
	iuf.App.OnDidBecomeActive(func() { log.Printf("url-check: active %d", count) })
	iuf.App.WhenReady(func() {
		iuf.NewWindow(iuf.WindowOptions{Content: ui.View(func() { ui.Text("Link receiver") })})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
