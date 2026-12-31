// Share shows the system's share sheet for text, a link and a file: the
// picker of macOS's sharing services, or Windows's share window. Linux has
// none, which the window says.
//
//	go run ./examples/share
package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"

	"src.solsynth.dev/islandui/iuf"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

var (
	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20))
	muted = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
)

type app struct {
	win    *iuf.Window
	text   *ui.Signal[string]
	file   string // a file of the text, to share as a file
	status *ui.Signal[string]
}

func (a *app) view() {
	ui.Column().Style(page).Children(func() {
		ui.TextInput(a.text).Label("Text").Style(s.Width(280))
		ui.Row().Style(s.Gap(8)).Children(func() {
			var text, link, file ui.Element
			text = ui.Button("Share text").OnClick(func() {
				a.share(text.Bounds(), iuf.ShareOptions{Text: a.text.Peek()})
			})
			link = ui.Button("Share link").OnClick(func() {
				a.share(link.Bounds(), iuf.ShareOptions{Title: "IUF", URL: "https://src.solsynth.dev/islandui/iuf"})
			})
			file = ui.PrimaryButton("Share file").OnClick(func() {
				if err := os.WriteFile(a.file, []byte(a.text.Peek()), 0o644); err != nil {
					a.status.Set(err.Error())
					return
				}
				a.share(file.Bounds(), iuf.ShareOptions{Files: []string{a.file}})
			})
		})
		ui.Text(a.status).Style(muted)
	})
}

// share shows the share sheet from the button, on a goroutine: Share waits
// until the sheet shows.
func (a *app) share(button ui.Rect, opts iuf.ShareOptions) {
	opts.X, opts.Y = float64(button.X), float64(button.Y)
	opts.Width, opts.Height = float64(button.W), float64(button.H)
	go func() {
		err := a.win.Share(opts)
		a.win.Update(func() {
			switch {
			case errors.Is(err, errors.ErrUnsupported):
				a.status.Set("This system has no share sheet")
			case err != nil:
				a.status.Set(err.Error())
			default:
				a.status.Set("Shown")
			}
		})
	}()
}

func main() {
	a := &app{
		text:   ui.NewSignal("Hello from IUF"),
		status: ui.NewSignal(""),
		file:   filepath.Join(os.TempDir(), "iuf-share.txt"),
	}
	iuf.App.WhenReady(func() {
		a.win = iuf.NewWindow(iuf.WindowOptions{
			Title:   "Share",
			Width:   400,
			Height:  200,
			Content: ui.View(a.view),
		})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
