package markdown

import (
	"slices"
	"testing"

	"src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
	"src.solsynth.dev/islandui/iuf/ui/markdown/parser"
)

// InlineEmote makes an object of an emote, told the name, text size and
// whether it stands alone, and its element shows and clicks in place.
func TestInlineEmote(t *testing.T) {
	type call struct {
		name       string
		size       float32
		standalone bool
	}
	var calls []call
	var clicked []string
	o := &Options{
		Extensions: parser.Default | parser.ExtEmotes,
		InlineEmote: func(name string, size float32, standalone bool) (InlineObject, bool) {
			calls = append(calls, call{name, size, standalone})
			return InlineObject{
				Width: 40, Height: 32, Depth: 4,
				Element: func() ui.Element {
					return ui.Box().Label("emote:" + name).Style(style.Of(style.Width(style.Fill), style.Height(style.Fill))).OnClick(func() {
						clicked = append(clicked, name)
					})
				},
			}, true
		},
	}
	src := "say :pack+wave: now\n\n:pack+solo:\n"
	tt, st := rvView(t, src, o)
	if got, want := rvParaText(t, st, 1), "say \uFFFC now"; got != want {
		t.Errorf("text %q, want %q", got, want)
	}
	if got, want := rvParaText(t, st, 2), "\uFFFC"; got != want {
		t.Errorf("solo text %q, want %q", got, want)
	}
	if len(calls) != 2 {
		t.Fatalf("asked %+v", calls)
	}
	if calls[0].name != "pack+wave" || calls[0].standalone || calls[1].name != "pack+solo" || !calls[1].standalone {
		t.Errorf("asked %+v", calls)
	}
	if _, ok := tt.Find("emote:pack+wave"); !ok {
		t.Fatalf("emote element not shown: %q", tt.Texts())
	}
	if err := tt.Click("emote:pack+wave"); err != nil {
		t.Fatalf("click emote: %v", err)
	}
	if !slices.Equal(clicked, []string{"pack+wave"}) {
		t.Errorf("clicked %q", clicked)
	}
	// It copies as its source.
	if r, ok := tt.Find("say \uFFFC now"); ok {
		tt.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
	} else {
		t.Fatalf("no text in %q", tt.Texts())
	}
	tt.Command("selectAll")
	tt.Command("copy")
	if got, want := tt.Clipboard(), "say :pack+wave: now\n\n:pack+solo:"; got != want {
		t.Errorf("copied %q, want %q", got, want)
	}
}

// Without InlineEmote an emote shows as its source text.
func TestInlineEmoteFallback(t *testing.T) {
	o := &Options{Extensions: parser.Default | parser.ExtEmotes}
	_, st := rvView(t, "hi :pack+wave:\n", o)
	if got, want := rvParaText(t, st, 1), "hi :pack+wave:"; got != want {
		t.Errorf("text %q, want %q", got, want)
	}
}
