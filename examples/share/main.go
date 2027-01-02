// Share shows the system's share sheet for text, a link and a file: the
// picker of macOS's sharing services, Windows's share window, or a phone's
// sheet. Linux has none, which the window says.
//
// It also receives incoming shares and demonstrates iOS Share Sheet
// suggestions:
//   - Android: App.OnOpenShare (android.receiveSharedText in iuf.json) and
//     App.OnOpenFiles (fileAssociations in iuf.json).
//   - iOS: plugins/sharetarget, which embeds PlugIns/ShareExtension.appex
//     automatically and donates INSendMessageIntent share suggestions.
//   - Desktop: opened files via App.OnOpenFiles.
//
//	go run ./examples/share
//	go run ./cmd/iuf dev -platform ios examples/share
//	go run ./cmd/iuf dev -platform android examples/share
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/plugins/sharetarget"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

var (
	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Gap(12), s.Padding(20))
	muted = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	card  = s.Of(s.Padding(12), s.Gap(6), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8))
	label = s.Of(s.FontSize(12), s.FontWeight(s.Bold))
)

type receivedItem struct {
	id    int
	kind  string
	value string
}

type app struct {
	win      *iuf.Window
	text     *ui.Signal[string]
	file     string // a file of the text, to share as a file
	status   *ui.Signal[string]
	received *ui.Signal[[]receivedItem]
	nextID   int
}

func (a *app) record(kind, value string) {
	a.nextID++
	item := receivedItem{id: a.nextID, kind: kind, value: value}
	a.received.Set(append([]receivedItem{item}, a.received.Peek()...))
}

func (a *app) view() {
	ui.Column().Style(page).Children(func() {
		ui.TextInput(a.text).Label("Text").Style(s.Width(s.Fill))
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
		ui.Show(sharetarget.Supported, func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Button("Donate suggestions").OnClick(a.donateSuggestions)
				ui.Button("Clear suggestions").OnClick(a.clearSuggestions)
			})
		})
		ui.Divider()
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("Received").Style(label)
			ui.Show(func() bool { return len(a.received.Get()) > 0 }, func() {
				ui.Button("Clear").OnClick(func() {
					a.received.Set(nil)
					if sharetarget.Supported() {
						go sharetarget.ClearFiles(context.Background(), "")
					}
				})
			})
		})
		ui.Show(func() bool { return len(a.received.Get()) == 0 }, func() {
			ui.Text("No shares received yet. On iOS and Android, share text, a link, or a file to this app; on desktop, open a .txt file with it.").Style(muted)
		})
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.For(a.received, func(item receivedItem) string { return strconv.Itoa(item.id) }, func(item receivedItem) {
					ui.Column().Style(card).Children(func() {
						ui.Text(item.kind).Style(label)
						ui.Text(item.value).Style(muted)
					})
				})
			})
		})
	})
}

func (a *app) donateSuggestions() {
	go func() {
		ctx := context.Background()
		err := sharetarget.DonateSuggestion(ctx, sharetarget.Suggestion{
			ConversationID: "alice",
			DisplayName:    "Alice",
		})
		if err == nil {
			err = sharetarget.DonateSuggestion(ctx, sharetarget.Suggestion{
				ConversationID: "design-team",
				DisplayName:    "Design Team",
				IsGroup:        true,
				Recipients: []sharetarget.Recipient{
					{ID: "alice", Name: "Alice"},
					{ID: "bob", Name: "Bob"},
				},
			})
		}
		a.win.Update(func() {
			if err != nil {
				a.status.Set(err.Error())
			} else {
				a.status.Set("Donated Alice and Design Team to iOS Share Sheet")
			}
		})
	}()
}

func (a *app) clearSuggestions() {
	go func() {
		err := sharetarget.ClearSuggestions(context.Background())
		a.win.Update(func() {
			if err != nil {
				a.status.Set(err.Error())
			} else {
				a.status.Set("Cleared iOS share suggestions")
			}
		})
	}()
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

func formatIncomingShare(in sharetarget.IncomingShare) (kind, value string) {
	kind = "Shared (iOS)"
	if in.GroupName != "" {
		kind = "Shared to " + in.GroupName
	} else if in.ConversationID != "" {
		kind = "Shared to " + in.ConversationID
	}
	var lines []string
	if len(in.Recipients) > 0 {
		lines = append(lines, "Recipients: "+strings.Join(in.Recipients, ", "))
	}
	for _, t := range in.Texts {
		lines = append(lines, t)
	}
	if len(in.Texts) == 0 && in.Text != "" {
		lines = append(lines, in.Text)
	}
	for _, u := range in.URLs {
		lines = append(lines, u)
	}
	for _, f := range in.Files {
		lines = append(lines, f)
	}
	return kind, strings.Join(lines, "\n")
}

func main() {
	a := &app{
		text:     ui.NewSignal("Hello from IUF"),
		status:   ui.NewSignal(""),
		received: ui.NewSignalFunc[[]receivedItem](nil, slices.Equal),
		file:     filepath.Join(os.TempDir(), "iuf-share.txt"),
	}
	// Register before Run so shares or files that launch the app are received too.
	iuf.App.SetOpenFileExtensions("txt")
	sharetarget.OnReceived(func(in sharetarget.IncomingShare) {
		kind, value := formatIncomingShare(in)
		a.record(kind, value)
	})
	iuf.App.OnOpenShare(func(in iuf.IncomingShare) {
		switch {
		case in.Text != "" && in.URL != "":
			a.record("Shared text & link", in.Text+"\n"+in.URL)
		case in.URL != "":
			a.record("Shared link", in.URL)
		default:
			a.record("Shared text", in.Text)
		}
	})
	iuf.App.OnOpenFiles(func(paths []string) {
		a.record("Opened files", strings.Join(paths, "\n"))
	})
	iuf.App.WhenReady(func() {
		a.win = iuf.NewWindow(iuf.WindowOptions{
			Title:   "Share",
			Width:   420,
			Height:  400,
			Content: ui.View(a.view),
		})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
