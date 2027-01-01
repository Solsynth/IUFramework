package parser

import "testing"

// Emotes are parsed only with ExtEmotes, as :pack+slug:, and their name is
// the text between the colons.
func TestEmoteInline(t *testing.T) {
	d := New(Default | ExtEmotes)
	d.Set("hi :pack+wave: and :a-b_c+1:!")
	in := d.Inlines(1)
	var got []string
	for _, n := range in {
		if n.Kind == Emote {
			got = append(got, n.Text)
		}
	}
	if len(got) != 2 || got[0] != "pack+wave" || got[1] != "a-b_c+1" {
		t.Fatalf("emotes = %q, inlines = %+v", got, in)
	}

	off := New(Default)
	off.Set("hi :pack+wave:")
	for _, n := range off.Inlines(1) {
		if n.Kind == Emote {
			t.Fatalf("emote parsed without ExtEmotes: %+v", n)
		}
	}
}

// Text that only looks like an emote stays text.
func TestEmoteNotMatched(t *testing.T) {
	d := New(Default | ExtEmotes)
	d.Set("time 12:30, http://example.com, :noplus:, :a+b c:")
	for _, n := range d.Inlines(1) {
		if n.Kind == Emote {
			t.Fatalf("unexpected emote %q", n.Text)
		}
	}
}
