package e2e

import (
	"fmt"
	"io"
	"os"

	"src.solsynth.dev/islandui/iuf"
)

// showInactiveMaximized is the app of
// TestShowInactiveMaximizedKeepsForeground: it shows a maximized window
// without the focus, prints whether it is maximized, and quits once its
// input closes.
func showInactiveMaximized() {
	iuf.App.WhenReady(func() {
		w := iuf.NewWindow(iuf.WindowOptions{Title: "maximized", Width: 400, Height: 300, Maximized: true, Hidden: true})
		w.ShowInactive()
		fmt.Println(w.IsMaximized())
		go func() {
			io.Copy(io.Discard, os.Stdin)
			iuf.App.Quit()
		}()
	})
	if err := iuf.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
