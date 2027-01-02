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

func TestAvatarWithStatusCutsTransparentGap(t *testing.T) {
	page, faceColor, dot := s.RGB(0, 255, 0), s.RGB(255, 0, 0), s.RGB(0, 0, 255)
	for _, scale := range []float32{1, 2} {
		img := ui.Render(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(page), s.Padding(8))).Children(func() {
				AvatarWithStatus(func() {
					ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(faceColor)))
				}, AvatarStatusOptions{Size: 48, BadgeSize: 16, Color: dot})
			})
		}, 64, 64, scale)
		at := func(x, y float32) (r, g, b uint8) {
			c := img.RGBAAt(int(x*scale), int(y*scale))
			return c.R, c.G, c.B
		}
		// The avatar sits at (8, 8) and is 48 across; its dot is centred at (48, 48).
		if r, g, b := at(47.5, 47.5); b < 240 || r > 15 || g > 15 {
			t.Errorf("scale %v: dot = (%d, %d, %d), want blue", scale, r, g, b)
		}
		if r, g, b := at(39.5, 48.5); g < 240 || r > 15 || b > 15 {
			t.Errorf("scale %v: gap = (%d, %d, %d), want the page behind it", scale, r, g, b)
		}
		if r, g, b := at(20.5, 32.5); r < 240 || g > 15 || b > 15 {
			t.Errorf("scale %v: avatar content = (%d, %d, %d), want red", scale, r, g, b)
		}
	}
	// Without a color there is no indicator and the avatar keeps its content.
	img := ui.Render(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(page), s.Padding(8))).Children(func() {
			AvatarWithStatus(func() {
				ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(faceColor)))
			}, AvatarStatusOptions{Size: 48, BadgeSize: 16})
		})
	}, 64, 64, 1)
	if c := img.RGBAAt(39, 48); c.R < 240 || c.G > 15 {
		t.Errorf("without an indicator the avatar is cut: %v", c)
	}
}

func TestAvatarWithStatusIconChip(t *testing.T) {
	page, faceColor, chip := s.RGB(0, 255, 0), s.RGB(255, 0, 0), s.RGB(0, 0, 255)
	img := ui.Render(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(page), s.Padding(8))).Children(func() {
			AvatarWithStatus(func() {
				ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(faceColor)))
			}, AvatarStatusOptions{Size: 48, Color: chip, Icon: UserIcon})
		})
	}, 64, 64, 1)
	// Default chip is 18 across, centred at (47, 47); its rim shows the fill.
	if c := img.RGBAAt(41, 48); c.B < 240 || c.R > 15 || c.G > 15 {
		t.Errorf("chip rim = %v, want blue", c)
	}
	// The gap still shows the page outside the chip.
	if c := img.RGBAAt(37, 48); c.G < 240 || c.R > 15 || c.B > 15 {
		t.Errorf("gap = %v, want the page behind it", c)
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
