package iui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestFrameTitleBarMatchesWindowChrome(t *testing.T) {
	tt := ui.NewTester(func() {
		Frame(FrameOptions{
			Title:   "Solar Network",
			Content: func() { ui.Box().Label("page") },
		})
	}, 800, 500)
	if got := tt.HasText("Solar Network"); got != hasWindowChrome {
		t.Errorf("title bar shown = %v, want %v on this platform", got, hasWindowChrome)
	}
}

func TestFramePanelCornersMatchWindowChrome(t *testing.T) {
	cases := []struct {
		name   string
		wide   bool
		chrome bool
		tl, tr float32
	}{
		{"wide desktop rounds rail edge", true, true, PageRadius, 0},
		{"narrow desktop rounds top corners", false, true, PageRadius, PageRadius},
		{"wide phone rounds rail edge", true, false, PageRadius, 0},
		{"narrow phone stays square", false, false, 0, 0},
	}
	for _, tc := range cases {
		tl, tr, br, bl := panelCornerRadii(tc.wide, tc.chrome)
		if tl != tc.tl || tr != tc.tr || br != 0 || bl != 0 {
			t.Errorf("%s: radii = %v,%v,%v,%v, want %v,%v,0,0",
				tc.name, tl, tr, br, bl, tc.tl, tc.tr)
		}
	}
}
