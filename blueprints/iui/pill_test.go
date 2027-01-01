package iui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestPillSurfaceLoadingSpinnerAnimates(t *testing.T) {
	loading := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		PillSurface(PillSurfaceOptions{
			Loading:      loading.Get,
			LoadingLabel: "Syncing",
		}, func() {
			ui.Text("All")
		})
	}, 320, 100)
	defer tt.Close()

	if !tt.HasText("All") {
		t.Fatal("pill content should render")
	}
	if _, ok := tt.Find("Syncing"); ok {
		t.Fatal("loading spinner should not render when idle")
	}
	loading.Set(true)
	tt.Frame()
	if _, ok := tt.Find("Syncing"); !ok {
		t.Fatal("loading spinner should render when loading")
	}
	if !tt.Animating() {
		t.Fatal("loading spinner should animate")
	}
}

func TestPillBarAndSplitBarRender(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			PillBar(PillBarOptions{}, func() {
				ui.Text("Room Title")
			})
			PillSplitBar(PillSplitBarOptions{
				Trailing: func() { ui.Text("Done") },
			}, func() {
				ui.Text("Inbox")
			})
		})
	}, 400, 180)
	defer tt.Close()

	for _, want := range []string{"Room Title", "Inbox", "Done"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in pill bars", want)
		}
	}
}
