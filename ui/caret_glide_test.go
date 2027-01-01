package ui

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/style"
)

func TestTextFieldsGlideTheCaret(t *testing.T) {
	for _, area := range []bool{false, true} {
		name := "input"
		if area {
			name = "area"
		}
		t.Run(name, func(t *testing.T) {
			v := NewSignal("hello")
			var in *TextInputElement
			var ta *TextAreaElement
			tt := NewTester(func() {
				if area {
					ta = TextArea(v).CaretGlide(120 * time.Millisecond)
					ta.Label("field").Style(style.Width(220), style.Height(90)).AutoFocus()
				} else {
					in = TextInput(v).CaretGlide(120 * time.Millisecond)
					in.Label("field").Style(style.Width(220), style.Height(40)).AutoFocus()
				}
			}, 320, 140)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			tt.Key(0, KeyHome)
			var ed *textEdit
			if area {
				ed = ta.ed
			} else {
				ed = in.ed
			}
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
		})
	}
}
