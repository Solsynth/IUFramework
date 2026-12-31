package iui_test

import (
	"strings"
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
	"src.solsynth.dev/islandui/iuf/ui/richtext"
)

func TestRichTextEditorToolbar(t *testing.T) {
	doc := richtext.NewDocument(richtext.NewText(""))
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12))).Children(func() {
			ed := iui.RichTextEditor(doc, iui.RichTextEditorOptions{
				Label:       "Body",
				Placeholder: "Write something",
				Toolbar:     true,
			})
			ed.Style(s.Of(s.Grow(1), s.MinHeight(0)))
		})
	}, 520, 360)
	if err := tt.Focus("Body"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	tt.Type("hello")
	if got := doc.Text().PlainText(); got != "hello" {
		t.Fatalf("text = %q, want hello", got)
	}
	doc.SetSelection(0, 5)
	tt.Frame()
	if err := tt.Click("Bold"); err != nil {
		t.Fatalf("click bold: %v", err)
	}
	if got := doc.Text().Markdown(); got != "**hello**" {
		t.Errorf("after bold markdown = %q, want **hello**", got)
	}
	if err := tt.Click("Bulleted list"); err != nil {
		t.Fatalf("click bullets: %v", err)
	}
	if got := doc.Text().Markdown(); !strings.Contains(got, "- ") {
		t.Errorf("after bullets markdown = %q, want a bullet", got)
	}
	// The link popover applies a URL to the selection.
	doc.SetSelection(0, doc.Text().Len())
	tt.Frame()
	if err := tt.Click("Link"); err != nil {
		t.Fatalf("click link: %v", err)
	}
	if err := tt.Focus("Link URL"); err != nil {
		t.Fatalf("focus link field: %v", err)
	}
	tt.Type("https://example.com")
	if err := tt.Click("Apply"); err != nil {
		t.Fatalf("apply link: %v", err)
	}
	if got := doc.Text().Markdown(); !strings.Contains(got, "(https://example.com)") {
		t.Errorf("after link markdown = %q", got)
	}
}
