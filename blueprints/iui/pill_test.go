package iui

import (
	"testing"
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestPillHeaderCustomContentRenders(t *testing.T) {
	tt := ui.NewTester(func() {
		PillHeader(PillHeaderOptions{
			Content: func() {
				ui.Row().Style(s.Of(
					s.Direction(s.Horizontal), s.Height(s.Fill),
					s.Align(s.Center), s.Gap(8), s.Padding(0, 12),
				)).Children(func() {
					ui.Text("Ada").Style(s.Of(s.FontWeight(s.Semibold), s.SingleLine(true)))
					ui.Text("Online").Style(s.Of(s.FontSize(11), s.SingleLine(true)))
				})
			},
		})
	}, 420, 120)
	defer tt.Close()
	if !tt.HasText("Ada") || !tt.HasText("Online") {
		t.Fatalf("custom header content missing: texts=%q", tt.Texts())
	}
	band, ok := tt.Find("Ada")
	if !ok {
		t.Fatal("custom content not found")
	}
	if band.Y < PillSideGutter || band.Y > HeaderHeight {
		t.Errorf("custom content outside header band: y=%.1f", band.Y)
	}
}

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

func TestPillHeaderIsSplitAndTall(t *testing.T) {
	backClicks, moreClicks := 0, 0
	showLeading := ui.NewSignal(true)
	surfaced := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Label("header-band").Children(func() {
			PillHeader(PillHeaderOptions{
				Title:       "Inbox",
				Icon:        SearchIcon,
				ShowLeading: showLeading.Get,
				Leading: func() {
					PillNavButton("Back", CloseIcon, func() { backClicks++ })
				},
				Trailing: func() {
					PillHeaderAction("More", SearchIcon, func() { moreClicks++ })
				},
				Surfaced: surfaced.Get,
			})
		})
	}, 720, 160)
	defer tt.Close()

	band, ok := tt.Find("header-band")
	if !ok {
		t.Fatal("header band missing")
	}
	if HeaderHeight < 64 || band.H != HeaderHeight {
		t.Fatalf("pill header band height = %v, want %v (>= 64)", band.H, HeaderHeight)
	}
	if PillSplitSize != 48 {
		t.Fatalf("pill capsule height = %v, want Solian's 48", PillSplitSize)
	}
	back, ok := tt.Find("Back")
	if !ok {
		t.Fatal("leading nav button missing")
	}
	title, ok := tt.Find("Inbox")
	if !ok {
		t.Fatal("title missing")
	}
	more, ok := tt.Find("More")
	if !ok {
		t.Fatal("trailing action missing")
	}
	if back.W != PillSplitSize || back.H != PillSplitSize {
		t.Errorf("leading circle = %vx%v, want %v", back.W, back.H, PillSplitSize)
	}
	if back.X+back.W > title.X {
		t.Errorf("leading circle overlaps title capsule: circle right=%.1f title x=%.1f", back.X+back.W, title.X)
	}
	if title.X+title.W >= more.X {
		t.Errorf("title capsule and trailing capsule are one chunk: title right=%.1f more x=%.1f", title.X+title.W, more.X)
	}
	if more.W != 40 || more.H != 40 {
		t.Errorf("trailing action = %vx%v, want 40x40", more.W, more.H)
	}
	if more.X+more.W > 720-PillSideGutter {
		t.Errorf("trailing action past the gutter: right=%.1f", more.X+more.W)
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if backClicks != 1 || moreClicks != 1 {
		t.Errorf("clicks = back %d more %d, want 1 each", backClicks, moreClicks)
	}
	showLeading.Set(false)
	tt.Frame()
	if _, ok := tt.Find("Back"); ok {
		t.Fatal("leading circle should hide")
	}
	surfaced.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("surfacing the header should animate")
	}
	tt.Advance(300 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("surfaced header did not settle")
	}
}
