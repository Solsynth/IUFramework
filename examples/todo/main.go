// Todo is a small but complete IUF app: typed services and events shared
// with a TypeScript frontend, persistence, dialogs, menus and multiple
// windows kept in sync. In examples/todo:
//
//	bun run dev    # live reload with the Vite dev server
//	bun run build  # the app and a disk image in build/
package main

import (
	"log"

	"src.solsynth.dev/islandui/iuf"
)

func main() {
	app := iuf.App
	// Set the name first: it determines the user data directory.
	app.SetName("Todo")

	store, err := OpenStore()
	if err != nil {
		log.Fatal(err)
	}
	iuf.Bind(store)

	app.WhenReady(func() {
		app.SetMenu(iuf.NewMenu([]*iuf.MenuItem{
			{Role: iuf.RoleAppMenu},
			{Label: "File", Submenu: []*iuf.MenuItem{
				{Label: "New Window", Accelerator: "CmdOrCtrl+N", Click: func(*iuf.MenuItem, *iuf.Window) { openWindow() }},
				{Label: "Export…", Accelerator: "CmdOrCtrl+E", Click: func(_ *iuf.MenuItem, w *iuf.Window) {
					go store.export(w)
				}},
				iuf.Separator(),
				{Role: iuf.RoleClose},
			}},
			{Role: iuf.RoleEditMenu},
			{Role: iuf.RoleViewMenu},
			{Role: iuf.RoleWindowMenu},
		}))
		openWindow()
	})
	// Keep the app alive in the Dock and reopen a window when clicked.
	app.OnWindowAllClosed(func() {})
	app.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			openWindow()
		}
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func openWindow() {
	iuf.NewWindow(iuf.WindowOptions{
		Title:           "Todo",
		Width:           460,
		Height:          640,
		MinWidth:        360,
		MinHeight:       420,
		TitleBarStyle:   iuf.TitleBarHidden,
		TitleBarHeight:  52,                             // the header's
		BackgroundColor: "light-dark(#f5f5f7, #1c1c1e)", // the page's --bg
		URL:             "/",                            // the frontend: devUrl in development, frontendDist once built
	})
}
