package richtext

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestEditorCaretGlide(t *testing.T) {
	doc := NewDocument(NewText("hello world\nsecond line"))
	var ed *editor
	prev := madeEditor
	madeEditor = func(e *editor) { ed = e }
	defer func() { madeEditor = prev }()

	tt := ui.NewTester(func() {
		Editor(doc, EditorOptions{
			Label:      "body",
			CaretGlide: 120 * time.Millisecond,
		}).Style(style.Width(320), style.Height(160)).AutoFocus()
	}, 360, 200)
	defer tt.Close()

	tt.Frame()
	if ed == nil {
		t.Fatal("editor was not created")
	}
	doc.SetSelection(len("hello world"), len("hello world"))
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	// 1. Move within the same paragraph (Home).
	tt.Key(0, ui.KeyHome)
	if !ed.caretAnim.valid {
		t.Fatal("caret glide did not start")
	}
	from := ed.caretAnim.from
	to := ed.caretAnim.to
	if from == to {
		t.Fatalf("caret did not move: %+v", ed.caretAnim)
	}
	tt.Advance(40 * time.Millisecond)
	if !ed.caretAnim.moving || ed.caretAnim.last == from || ed.caretAnim.last == to {
		t.Fatalf("caret is not between old and new: %+v", ed.caretAnim)
	}
	tt.Advance(200 * time.Millisecond)
	if ed.caretAnim.moving {
		t.Fatalf("caret glide never settled: %+v", ed.caretAnim)
	}
	if ed.caretAnim.last != to {
		t.Fatalf("caret settled at %+v, want %+v", ed.caretAnim.last, to)
	}

	// 2. Move across paragraphs (Down).
	tt.Key(0, ui.KeyDown)
	pFrom := ed.caretAnim.from
	pTo := ed.caretAnim.to
	if pTo.Y <= pFrom.Y {
		t.Fatalf("expected cross-paragraph glide downward: from=%+v to=%+v", pFrom, pTo)
	}
	tt.Advance(40 * time.Millisecond)
	if !ed.caretAnim.moving || ed.caretAnim.last.Y <= pFrom.Y || ed.caretAnim.last.Y >= pTo.Y {
		t.Fatalf("cross-paragraph caret is not between lines: from=%+v last=%+v to=%+v", pFrom, ed.caretAnim.last, pTo)
	}
	tt.Advance(200 * time.Millisecond)
	if ed.caretAnim.moving || ed.caretAnim.last != pTo {
		t.Fatalf("cross-paragraph caret glide did not settle at %+v: %+v", pTo, ed.caretAnim)
	}
}
