//go:build !js

package e2e

import (
	"sync/atomic"
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/transfer"
	"src.solsynth.dev/islandui/iuf/ui"
	"src.solsynth.dev/islandui/iuf/ui/richtext"
)

// TestRichTextEditor drives a rich text editor in a window through the
// system: the Format menu bolds what an input method then composes, the
// Edit menu pastes HTML another app copied with its formats, and undoes
// it.
func TestRichTextEditor(t *testing.T) {
	prev := iuf.App.Menu()
	defer iuf.App.SetMenu(prev)
	iuf.App.SetMenu(iuf.NewMenu([]*iuf.MenuItem{
		{Label: "App", Submenu: []*iuf.MenuItem{{Role: iuf.RoleQuit}}},
		{Role: iuf.RoleEditMenu},
		{Role: iuf.RoleFormatMenu},
	}))
	doc := richtext.NewDocument(richtext.NewText("Hello "))
	var frames atomic.Int32
	view := func() {
		ui.Box().Style(fill).Draw(countFrames(&frames)).Children(func() {
			richtext.Editor(doc, richtext.EditorOptions{Label: "Note"}).Style(fill).Focus()
		})
	}
	w := newWindow(t, iuf.WindowOptions{Title: "Rich text", Width: 420, Height: 220, Content: ui.View(view)})
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	// In the middle of the content, whatever the frame takes of the
	// window: Windows 11's menu bar, which IUF draws taller, left the
	// content short of where a fixed point was.
	b := w.ContentBounds()
	if !click(w, float64(b.Width)/2, float64(b.Height)/2) {
		t.Skip("native click automation unavailable")
	}
	runs := func() string {
		var s string
		iuf.RunOnMain(func() {
			for _, r := range doc.Text().Runs(0, doc.Text().Len()) {
				a := r.Attributes
				text := r.Text
				if a.Bold() {
					text = "*" + text + "*"
				}
				if a.Italic {
					text = "_" + text + "_"
				}
				s += text + "|"
			}
		})
		return s
	}
	// Bold at the caret, then an input method's text takes it.
	if err := activateMenu(w, "Format", "Bold"); err != nil {
		t.Skipf("menu automation unavailable: %v", err)
	}
	eventually(t, "bold typing attributes", func() bool {
		var bold bool
		iuf.RunOnMain(func() { bold = doc.Formatting().Bold == richtext.FormatOn })
		return bold
	})
	// A composition at the caret, then its commit, as an input method
	// sends them.
	if !composeOver(w, "世界", 2, false, -1, 0) {
		t.Skip("input method automation unavailable")
	}
	composeOver(w, "世界", 2, true, -1, 0)
	eventually(t, "the composition committed in bold", func() bool { return runs() == "Hello |*世界*|" })
	// HTML pasted keeps its formats; one undo takes it back.
	err := iuf.Clipboard.Write(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.HTML, []byte("<p><i>again</i></p>")),
		transfer.Bytes(transfer.Text, []byte("again")),
	)))
	if err != nil {
		t.Fatal(err)
	}
	if err := activateMenu(w, "Edit", "Paste"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the HTML pasted", func() bool { return runs() == "Hello |*世界*|_again_|" })
	if err := activateMenu(w, "Edit", "Undo"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the paste undone", func() bool { return runs() == "Hello |*世界*|" })
	// RTF alone, as TextEdit copies it, pastes with its formats too.
	err = iuf.Clipboard.Write(transfer.New(transfer.NewItem(
		transfer.Bytes(richtext.RTF, []byte(`{\rtf1\ansi{\fonttbl\f0 Helvetica;}\f0 \b rtf\b0 }`)),
		transfer.Bytes(transfer.Text, []byte("rtf")),
	)))
	if err != nil {
		t.Fatal(err)
	}
	if err := activateMenu(w, "Edit", "Paste"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the RTF pasted", func() bool { return runs() == "Hello |*世界rtf*|" })
}
