package iui

import (
	"testing"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestUserAvatarInitials(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		// A single Latin word keeps two letters.
		{"alice", "AL"},
		{"meil", "ME"},
		{"TG94672", "TG"},
		// A single letter stays one.
		{" A ", "A"},
		// Multi-word Latin names take the first letter of each word.
		{"Alice Zhang", "AZ"},
		{"john doe", "JD"},
		{"GoatCraft Pigeon", "GP"},
		// CJK names show one character, even in a mixed name.
		{"太阳", "太"},
		{"李四", "李"},
		{"开发 | Develop", "开"},
		{"摸鱼 | General", "摸"},
		// Emoji stay one whole grapheme.
		{"😀", "😀"},
		{"👨‍👩‍👧", "👨‍👩‍👧"},
		{"🇨🇳 team", "🇨🇳"},
		// Blank names have no fallback text.
		{"", ""},
		{"   ", ""},
	}
	for _, tc := range cases {
		if got := initials(tc.name); got != tc.want {
			t.Errorf("initials(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestUserAvatarExplicitSize(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
			UserAvatar("Alice", nil, AvatarOptions{SizePx: 92})
		})
	}, 120, 120, ui.TesterOptions{})
	defer tt.Close()
	rect, ok := tt.Find("Alice")
	if !ok {
		t.Fatalf("avatar not found; texts = %q", tt.Texts())
	}
	if rect.W != 92 || rect.H != 92 {
		t.Fatalf("avatar size = %.0fx%.0f, want 92x92", rect.W, rect.H)
	}
}

func TestUserAvatarRendersInitialsOnPrimaryContainer(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tt := ui.NewTesterWith(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0)))).Children(func() {
				ui.Box().Style(s.Of(s.Padding(8))).Children(func() {
					UserAvatar("Alice", nil, AvatarOptions{Size: AvatarLg})
				})
			})
		}, 64, 64, ui.TesterOptions{Dark: dark})
		if !tt.HasText("AL") {
			t.Fatalf("dark=%v: avatar texts = %q, want AL", dark, tt.Texts())
		}
		img := tt.Image()
		// The top band of the circle carries the fill, clear of the glyph.
		r, g, b, _ := img.At(8+24, 8+4).RGBA()
		wantR, wantG, wantB := uint32(0xde), uint32(0xe0), uint32(0xff)
		if dark {
			wantR, wantG, wantB = 0x39, 0x43, 0x79
		}
		if r>>8 != wantR || g>>8 != wantG || b>>8 != wantB {
			t.Errorf("dark=%v: avatar fill = #%02x%02x%02x, want #%02x%02x%02x",
				dark, r>>8, g>>8, b>>8, wantR, wantG, wantB)
		}
		tt.Close()
	}
}
