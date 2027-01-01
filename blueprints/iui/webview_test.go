package iui_test

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	"src.solsynth.dev/islandui/iuf/icons"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestWebViewLoadingOverlayShowsTitleProgressAndPercent(t *testing.T) {
	progress := ui.NewSignal[float32](0.64)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
			iui.WebViewLoadingOverlay(iui.WebViewLoadingOptions{
				Icon:        iui.GlyphIcon(icons.MaterialArticle),
				Title:       "iluc.cn",
				StatusLabel: "Loading…",
				Progress:    progress.Get,
				Label:       "Blog loading",
			})
		})
	}, 360, 300)
	defer tt.Close()
	if !tt.HasText("iluc.cn") {
		t.Fatalf("missing title; texts=%q", tt.Texts())
	}
	if !tt.HasText("Loading… · 64%") {
		t.Fatalf("missing status/percent; texts=%q", tt.Texts())
	}
	if row, ok := tt.Find("iluc.cn"); !ok {
		t.Fatal("title not laid out")
	} else if row.W > 300 || row.X < 0 {
		t.Fatalf("overlay content overflows: %+v", row)
	}
	progress.Set(1)
	tt.Frame()
	if !tt.HasText("Loading… · 100%") {
		t.Fatalf("percent did not follow progress; texts=%q", tt.Texts())
	}
}
