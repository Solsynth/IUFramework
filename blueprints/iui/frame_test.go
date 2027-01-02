package iui_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestFrameBackgroundTintsPagePanel(t *testing.T) {
	red := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := range 4 {
		for x := range 4 {
			red.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	bg := ui.NewSignal[ui.ImageSource](ui.NewBitmap(red))
	tt := ui.NewTester(func() {
		iui.Frame(iui.FrameOptions{
			Title:      "Solar Network",
			Wide:       func() bool { return false },
			Background: func() ui.ImageSource { return bg.Get() },
			Content: func() {
				ui.Box().Label("page").Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
			},
		})
	}, 300, 200)
	defer tt.Close()

	// The picture sits over the panel surface at 20% opacity, so a red
	// picture warms the near-white page surface behind transparent content.
	img := tt.Image()
	r, g, b, _ := img.RGBAAt(150, 100).RGBA()
	if r>>8 < 240 || g>>8 > 225 || b>>8 > 225 {
		t.Errorf("background pixel = %d,%d,%d, want red-tinted Base100", r>>8, g>>8, b>>8)
	}

	bg.Set(nil)
	tt.Frame()
	img = tt.Image()
	r, g, b, _ = img.RGBAAt(150, 100).RGBA()
	if r>>8 < 240 || g>>8 < 235 || b>>8 < 235 {
		t.Errorf("without background pixel = %d,%d,%d, want Base100", r>>8, g>>8, b>>8)
	}
}

func TestFrameRailFolds(t *testing.T) {
	wide := ui.NewSignal(true)
	chosen := ""
	tt := ui.NewTester(func() {
		iui.Frame(iui.FrameOptions{
			Title: "Solar Network",
			Wide:  wide.Get,
			Rail: func() {
				iui.NavRail([]iui.RailItem{
					{Key: "explore", Label: "Explore", Icon: iui.CompassIcon, Active: true, Invert: true},
					{Key: "profile", Label: "Account", Badge: 1, Custom: func(bool) ui.Element {
						return iui.UserAvatar("Ada", nil, iui.AvatarOptions{Size: iui.AvatarSm})
					}},
				}, func(it iui.RailItem) {
					if it.Key == "explore" {
						chosen = it.Key
					}
				}, iui.NavRailOptions{Footer: func() {
					iui.ButtonQuiet("Menu", iui.ButtonOptions{Size: iui.SizeXSmall})
				}})
			},
			Content: func() {
				ui.Box().Label("page").Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(iui.Base100)))
			},
		})
	}, 1000, 600)

	if !tt.HasText("Solar Network") || !tt.HasText("Explore") || !tt.HasText("Menu") {
		t.Fatalf("missing frame texts: %q", tt.Texts())
	}
	page, ok := tt.Find("page")
	if !ok {
		t.Fatal("page not found")
	}
	if page.X < iui.RailWidth-2 {
		t.Errorf("page starts at %.1f, want the rail before it (%.1f)", page.X, iui.RailWidth)
	}
	// Rail tooltips must appear to the right of the rail so the top item's
	// tooltip never collides with the title bar or macOS traffic lights.
	exploreBox, ok := tt.Find("Explore")
	if !ok {
		t.Fatal("Explore rail button not found")
	}
	tt.MoveTo(ui.Point{X: exploreBox.X + exploreBox.W/2, Y: exploreBox.Y + exploreBox.H/2})
	tt.Advance(800 * time.Millisecond)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "Explore")
	if !ok {
		t.Fatal("Explore rail tooltip did not appear")
	}
	if tip.Bounds.X < exploreBox.X+exploreBox.W {
		t.Errorf("rail tooltip X=%.1f, want right of button (%.1f)", tip.Bounds.X, exploreBox.X+exploreBox.W)
	}
	if tip.Bounds.Y < iui.TitleBarHeight {
		t.Errorf("rail tooltip Y=%.1f overlaps title bar (height %.1f)", tip.Bounds.Y, iui.TitleBarHeight)
	}

	if err := tt.Click("Explore"); err != nil {
		t.Fatal(err)
	}
	if chosen != "explore" {
		t.Errorf("rail click = %q", chosen)
	}

	wide.Set(false)
	tt.Advance(400 * time.Millisecond)
	page2, _ := tt.Find("page")
	if page2.X > 2 {
		t.Errorf("page starts at %.1f after the rail folded, want 0", page2.X)
	}
	if page2.W < page.W+60 {
		t.Errorf("page width %.1f after folding, was %.1f", page2.W, page.W)
	}
}

func TestBottomNavFabAndPill(t *testing.T) {
	clicked := ""
	fab, pill := 0, 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12))).Children(func() {
			iui.BottomNav([]iui.RailItem{
				{Key: "grid", Label: "Dashboard", Icon: iui.GridIcon},
				{Key: "explore", Label: "Explore", Icon: iui.CompassIcon, Active: true, Invert: true},
				{Key: "chat", Label: "Chat", Icon: iui.ChatListIcon},
				{Key: "me", Label: "Account", Badge: 1, Custom: func(bool) ui.Element {
					return iui.UserAvatar("Ada", nil, iui.AvatarOptions{Size: iui.AvatarSm})
				}},
			}, func(it iui.RailItem) { clicked = it.Key })
			iui.Fab("Compose", iui.EditIcon, func() { fab++ })
			iui.PillButton("Refresh", iui.RefreshIcon, iui.ButtonOptions{OnClick: func() { pill++ }})
		})
	}, 400, 300)
	if err := tt.Click("Dashboard"); err != nil {
		t.Fatal(err)
	}
	if clicked != "grid" {
		t.Errorf("bottom nav click = %q", clicked)
	}
	if err := tt.Click("Compose"); err != nil {
		t.Fatal(err)
	}
	if fab != 1 {
		t.Errorf("fab clicks = %d", fab)
	}
	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	if pill != 1 {
		t.Errorf("pill clicks = %d", pill)
	}
}

func TestFadeEdgesFollowScroll(t *testing.T) {
	red := s.RGB(220, 30, 30)
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))).Children(func() {
			iui.ScrollView(iui.ScrollOptions{State: state, Extent: 40}, func() {
				ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(600), s.Background(red)))
			})
		})
	}, 200, 200)
	defer tt.Close()

	// At the top, nothing is faded: the first pixel row is the content's red.
	img := tt.Image()
	if r, g, b, _ := img.At(100, 0).RGBA(); r>>8 < 200 || g>>8 > 80 {
		t.Errorf("top pixel at rest = %d,%d,%d, want the red content", r>>8, g>>8, b>>8)
	}
	tt.Scroll(ui.Point{X: 100, Y: 100}, 0, 100)
	tt.Advance(200 * time.Millisecond)
	img = tt.Image()
	// Now the top edge fades to the page background (light), and the
	// bottom edge too while more content lies below.
	if r, g, b, _ := img.At(100, 0).RGBA(); g>>8 < 150 || b>>8 < 150 {
		t.Errorf("top pixel after scrolling = %d,%d,%d, want the fade", r>>8, g>>8, b>>8)
	}
	if _, g, b, _ := img.At(100, 199).RGBA(); g>>8 < 100 || b>>8 < 100 {
		t.Errorf("bottom pixel mid-scroll = g%d b%d, want the fade", g>>8, b>>8)
	}
	tt.Scroll(ui.Point{X: 100, Y: 100}, 0, 1000)
	tt.Advance(300 * time.Millisecond)
	img = tt.Image()
	if r, g, b, _ := img.At(100, 199).RGBA(); r>>8 < 200 || g>>8 > 80 {
		t.Errorf("bottom pixel at the end = %d,%d,%d, want the red content", r>>8, g>>8, b>>8)
	}
}

func TestHScrollHoverButtons(t *testing.T) {
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12))).Children(func() {
			iui.HScroll(iui.HScrollOptions{
				State: state,
				Content: func() {
					for range 10 {
						ui.Box().Style(s.Of(s.Width(90), s.Height(48), s.Radius(12), s.Background(iui.CardBg)))
					}
				},
			}).Label("Friends")
		})
	}, 320, 120)
	defer tt.Close()

	if tt.HasText("Scroll forward") {
		t.Fatalf("forward chevron shows before hovering the edge")
	}
	tt.MoveTo(ui.Point{X: 300, Y: 40})
	tt.Frame()
	if !tt.HasText("Scroll forward") {
		t.Fatalf("forward chevron did not show at the right edge: %q", tt.Texts())
	}
	if !tt.Animating() {
		t.Error("the hover chevron did not animate in")
	}
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Scroll forward"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	if state.X() <= 0 {
		t.Errorf("forward click left scroll at x=%.1f", state.X())
	}
	tt.MoveTo(ui.Point{X: 22, Y: 40})
	tt.Frame()
	if !tt.HasText("Scroll back") {
		t.Fatalf("back chevron did not show at the left edge: %q", tt.Texts())
	}
	before := state.X()
	if err := tt.Click("Scroll back"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	if state.X() >= before {
		t.Errorf("back click left scroll at x=%.1f, was %.1f", state.X(), before)
	}
}

// A narrow frame lets a scroll container that goes on under the bottom inset
// paint into it, as IUF's insets do, rather than clipping it at the safe area.
func TestFrameExtendsScrollUnderBottomSafeArea(t *testing.T) {
	red := s.RGB(220, 30, 30)
	tt := ui.NewTester(func() {
		iui.Frame(iui.FrameOptions{
			Title: "Solar Network",
			Wide:  func() bool { return false },
			Content: func() {
				ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
					ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(2000), s.Background(red)))
				})
			},
		})
	}, 300, 600)
	defer tt.Close()
	tt.SetInsets(20, 0, 34, 0)
	tt.Frame()
	img := tt.Image()
	b := img.Bounds()
	// 10 DIPs above the window's bottom is inside the bottom inset: the
	// scroll content shows there, not the frame's background.
	if r, g, bl, _ := img.RGBAAt(b.Min.X+150, b.Min.Y+590).RGBA(); r>>8 < 200 || g>>8 > 80 || bl>>8 > 80 {
		t.Errorf("bottom inset pixel = %d,%d,%d, want the scroll content's red", r>>8, g>>8, bl>>8)
	}
}
