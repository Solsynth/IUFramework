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
