package iui_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestChromeRowsAreHorizontal(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(600), s.Padding(16), s.Gap(16))).Children(func() {
			ui.Box().Label("lockup").Children(func() {
				iui.BrandLockup(iui.BrandLockupOptions{Name: "Brand", Tagline: "Tagline"})
			})
			iui.AppBarNav([]iui.NavItem{
				{Key: "a", Label: "Alpha"},
				{Key: "b", Label: "Beta"},
			}, nil)
			iui.PageHeader(iui.PageHeaderOptions{
				Title: "Heading",
				Actions: func() {
					iui.ButtonPrimary("Act")
				},
			})
			iui.ButtonPrimary("Solo")
		})
	}, 640, 420)

	lockup, ok := tt.Find("lockup")
	if !ok {
		t.Fatal("lockup not found")
	}
	if lockup.H > 48 {
		t.Errorf("BrandLockup is stacked vertically: height %.1f", lockup.H)
	}
	alpha, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("Alpha not found")
	}
	beta, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("Beta not found")
	}
	if math.Abs(float64(alpha.Y-beta.Y)) > 1 {
		t.Errorf("AppBarNav wrapped: Alpha y=%.1f Beta y=%.1f", alpha.Y, beta.Y)
	}
	if beta.X <= alpha.X {
		t.Errorf("AppBarNav not horizontal: Alpha x=%.1f Beta x=%.1f", alpha.X, beta.X)
	}
	heading, ok := tt.Find("Heading")
	if !ok {
		t.Fatal("Heading not found")
	}
	act, ok := tt.Find("Act")
	if !ok {
		t.Fatal("Act not found")
	}
	if math.Abs(float64(act.Y-heading.Y)) > 2 {
		t.Errorf("PageHeader actions are below the title: heading y=%.1f action y=%.1f", heading.Y, act.Y)
	}
	solo, ok := tt.Find("Solo")
	if !ok {
		t.Fatal("Solo not found")
	}
	if solo.W > 200 {
		t.Errorf("Button stretched to its column: width %.1f", solo.W)
	}
}

func TestSidebarCollapseAnimates(t *testing.T) {
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		iui.AppShell(iui.ShellOptions{
			Collapsed: collapsed,
			TitleBar: func() {
				iui.AppBar(iui.AppBarOptions{}, func() {
					iui.ButtonQuiet("Toggle", iui.ButtonOptions{
						OnClick: func() { collapsed.Set(!collapsed.Peek()) },
					})
				})
			},
			Sidebar: func() {
				iui.SideNav([]iui.SideNavItem{
					{Key: "overview", Label: "Overview", Active: true},
				}, nil, iui.SideNavOptions{Collapsed: collapsed})
			},
			Content: func() {
				ui.Text("Content").Style(s.FontSize(14))
			},
		})
	}, 700, 400)
	r0, ok := tt.Find("Content")
	if !ok {
		t.Fatal("Content not found")
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(90 * time.Millisecond)
	mid, _ := tt.Find("Content")
	tt.Advance(250 * time.Millisecond)
	end, _ := tt.Find("Content")
	if !(mid.X < r0.X && mid.X > end.X) {
		t.Errorf("sidebar width did not animate: start %.1f, mid %.1f, end %.1f", r0.X, mid.X, end.X)
	}
	if end.X >= r0.X-150 {
		t.Errorf("sidebar did not collapse enough: start %.1f, end %.1f", r0.X, end.X)
	}
}

func TestNoticeEntersWithMotion(t *testing.T) {
	items := ui.NewSignalFunc([]iui.Notice{}, slices.Equal)
	tt := ui.NewTester(func() {
		iui.StatusNotice(items, nil)
	}, 400, 220)
	items.Set([]iui.Notice{{ID: "n1", Message: "Saved", Tone: iui.ToneSuccess}})
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid, ok := tt.Find("Saved")
	if !ok {
		t.Fatal("notice not found")
	}
	tt.Advance(260 * time.Millisecond)
	end, ok := tt.Find("Saved")
	if !ok {
		t.Fatal("notice disappeared")
	}
	if mid.Y <= end.Y {
		t.Errorf("notice did not slide in: mid y=%.2f, end y=%.2f", mid.Y, end.Y)
	}
}

// fieldInkY returns the vertical centre of the caption ink drawn inside the
// field whose input is labeled name. The field is filled with a space so the
// caption rises without the caret or any value glyph adding ink.
func fieldInkY(t *testing.T, tt *ui.Tester, name string) float32 {
	t.Helper()
	in, ok := tt.Find(name)
	if !ok {
		t.Fatalf("field %q not found", name)
	}
	img := tt.Image()
	var sum, weight float32
	for y := int(in.Y); y < int(in.Y+in.H); y++ {
		for x := int(in.X) + 4; x < int(in.X)+4+160 && x < int(in.X+in.W); x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			r, g, b, _ := img.RGBAAt(x, y).RGBA()
			d := float32(r+g+b) / 3
			if d < 200*256 {
				sum += float32(y) * (255 - d/256)
				weight += 255 - d/256
			}
		}
	}
	if weight == 0 {
		t.Fatalf("no caption ink in field %q", name)
	}
	return sum / weight
}

func TestFieldLabelMorphsBetweenStates(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(360), s.Padding(20)).Children(func() {
			iui.TextField(value, iui.FieldOptions{Label: "Display name"})
		})
	}, 400, 140)
	rest := fieldInkY(t, tt, "Display name")
	value.Set(" ")
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	mid := fieldInkY(t, tt, "Display name")
	tt.Advance(250 * time.Millisecond)
	raised := fieldInkY(t, tt, "Display name")
	if raised >= rest-2 {
		t.Fatalf("caption did not rise: rest y=%.2f raised y=%.2f", rest, raised)
	}
	if !(mid < rest-0.5 && mid > raised+0.5) {
		t.Errorf("caption snapped instead of morphing: rest=%.2f mid=%.2f raised=%.2f", rest, mid, raised)
	}
	// Clearing the value lowers the caption on the same curve.
	value.Set("")
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	lowering := fieldInkY(t, tt, "Display name")
	tt.Advance(250 * time.Millisecond)
	lowered := fieldInkY(t, tt, "Display name")
	if !(lowering > raised+0.5 && lowering < lowered-0.5) {
		t.Errorf("caption snapped down: raised=%.2f mid=%.2f lowered=%.2f", raised, lowering, lowered)
	}
}

func TestTabSelectionPillFliesBetweenTabs(t *testing.T) {
	sel := ui.NewSignal("overview")
	tt := ui.NewTester(func() {
		iui.TabBox(sel, []iui.Tab{
			{Key: "overview", Label: "Overview"},
			{Key: "activity", Label: "Activity"},
			{Key: "settings", Label: "Settings"},
		}, iui.TabBoxOptions{Label: "Sections"})
	}, 480, 120)
	start, ok := tt.Find("Tab selection")
	if !ok {
		t.Fatal("selection pill not found")
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	mid, ok := tt.Find("Tab selection")
	if !ok {
		t.Fatal("selection pill vanished mid-flight")
	}
	tt.Advance(600 * time.Millisecond)
	end, ok := tt.Find("Tab selection")
	if !ok {
		t.Fatal("selection pill vanished after the flight")
	}
	if end.X <= start.X+10 {
		t.Errorf("pill did not move: start x=%.1f end x=%.1f", start.X, end.X)
	}
	if !(mid.X > start.X && mid.X < end.X) {
		t.Errorf("pill jumped instead of flying: start=%.1f mid=%.1f end=%.1f", start.X, mid.X, end.X)
	}
	settings, ok := tt.Find("Settings")
	if !ok {
		t.Fatal("Settings tab not found")
	}
	if math.Abs(float64(end.X-settings.X)) > 2 || math.Abs(float64(end.W-settings.W)) > 2 {
		t.Errorf("pill settled at %+v, want Settings tab %+v", end, settings)
	}
}

func TestSegmentedTabsEqualWidthAndClick(t *testing.T) {
	sel := ui.NewSignal("a")
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Padding(12))).Children(func() {
			iui.SegmentedTabs(sel, []iui.Tab{
				{Key: "a", Label: "Transactions"},
				{Key: "b", Label: "My Funds"},
				{Key: "c", Label: "Orders"},
			}, iui.TabBoxOptions{Label: "Wallet"})
		})
	}, 480, 80)
	defer tt.Close()

	ra, ok := tt.Find("Transactions")
	if !ok {
		t.Fatal("Transactions tab not found")
	}
	rb, ok := tt.Find("My Funds")
	if !ok {
		t.Fatal("My Funds tab not found")
	}
	rc, ok := tt.Find("Orders")
	if !ok {
		t.Fatal("Orders tab not found")
	}
	// Three segments should share the full bar width (~146px each inside 456px), not bunch at 88px.
	if ra.W < 130 || math.Abs(float64(ra.W-rb.W)) > 2 || math.Abs(float64(rb.W-rc.W)) > 2 {
		t.Errorf("segments not equal full-width: a=%+v b=%+v c=%+v", ra, rb, rc)
	}
	if err := tt.Click("Orders"); err != nil {
		t.Fatalf("click Orders: %v", err)
	}
	if sel.Peek() != "c" {
		t.Fatalf("selected = %q, want c", sel.Peek())
	}
	if err := tt.Click("Transactions"); err != nil {
		t.Fatalf("click Transactions: %v", err)
	}
	if sel.Peek() != "a" {
		t.Fatalf("selected = %q, want a", sel.Peek())
	}
}

// labelInk counts pixels in a sidebar row's caption area that differ from
// the row's background.
func sidebarLabelInk(t *testing.T, tt *ui.Tester, row ui.Rect) int {
	t.Helper()
	img := tt.Image()
	br, bg, bb, _ := img.RGBAAt(int(row.X+row.W-8), int(row.Y+3)).RGBA()
	// The caption sits after the 16 px icon and its 10 px gap, inset 10 px;
	// only the part of the row that still shows is scanned.
	x0, x1 := int(row.X)+36, min(int(row.X)+160, int(row.X+row.W))
	y0, y1 := int(row.Y)+4, int(row.Y+row.H)-4
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1 && x < img.Bounds().Dx(); x++ {
			if x < 0 || y < 0 || y >= img.Bounds().Dy() {
				continue
			}
			r, g, b, _ := img.RGBAAt(x, y).RGBA()
			if absDiff(int(r), int(br)) > 30*256 || absDiff(int(g), int(bg)) > 30*256 || absDiff(int(b), int(bb)) > 30*256 {
				n++
			}
		}
	}
	return n
}

func absDiff(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func TestSideNavLabelMorphsWithRail(t *testing.T) {
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		iui.AppShell(iui.ShellOptions{
			Collapsed: collapsed,
			Sidebar: func() {
				iui.SideNav([]iui.SideNavItem{
					{Key: "overview", Label: "Overview", Icon: iui.PlugIcon, Active: true},
				}, nil, iui.SideNavOptions{Collapsed: collapsed})
			},
			Content: func() { ui.Text("Content") },
		})
	}, 700, 400)
	row, ok := tt.Find("Overview")
	if !ok {
		t.Fatal("Overview row not found")
	}
	restInk := sidebarLabelInk(t, tt, row)
	collapsed.Set(true)
	tt.Frame()
	tt.Advance(35 * time.Millisecond)
	midRow, _ := tt.Find("Overview")
	midInk := sidebarLabelInk(t, tt, midRow)
	tt.Advance(300 * time.Millisecond)
	endRow, _ := tt.Find("Overview")
	endInk := sidebarLabelInk(t, tt, endRow)
	if !(midRow.W < row.W-10 && midRow.W > endRow.W+10) {
		t.Errorf("row width did not morph: start=%.1f mid=%.1f end=%.1f", row.W, midRow.W, endRow.W)
	}
	if endRow.W > 40 {
		t.Errorf("collapsed row width = %.1f, want an icon rail row", endRow.W)
	}
	if restInk == 0 {
		t.Fatal("caption not drawn at rest")
	}
	if !(midInk > 0 && midInk < restInk) {
		t.Errorf("caption did not fade with the rail: rest=%d mid=%d end=%d", restInk, midInk, endInk)
	}
	if endInk != 0 {
		t.Errorf("caption still drawn in the collapsed rail: %d ink pixels", endInk)
	}
	// Expanding runs the morph back.
	collapsed.Set(false)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	openRow, _ := tt.Find("Overview")
	openInk := sidebarLabelInk(t, tt, openRow)
	if openInk == 0 {
		t.Errorf("caption did not fade back in: open=%d rest=%d", openInk, restInk)
	}
	tt.Advance(300 * time.Millisecond)
	finalRow, _ := tt.Find("Overview")
	if math.Abs(float64(finalRow.W-row.W)) > 1 {
		t.Errorf("row did not return to its expanded width: got %.1f want %.1f", finalRow.W, row.W)
	}
}

func TestEmptyStateAnimatesOnEnter(t *testing.T) {
	show := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(320), s.Height(200)).Children(func() {
			ui.Show(show.Get, func() {
				iui.EmptyState(iui.EmptyStateOptions{
					Title: "Nothing here",
					Body:  "Try again later.",
				})
			})
		})
	}, 320, 200)
	if tt.Animating() {
		t.Fatal("should be at rest before EmptyState appears")
	}
	show.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("EmptyState should animate when entering")
	}
	tt.Advance(300 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("EmptyState enter animation did not settle")
	}
}

func TestExportedMotionPresetsAnimate(t *testing.T) {
	hovered := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Of(
			s.Width(120), s.Height(48),
			s.Background(iui.CardBg),
			s.When(hovered.Get, s.Background(iui.CardBgHover)),
			iui.CardMotion,
		))
	}, 200, 100)
	hovered.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("iui.CardMotion should animate color change")
	}
	tt.Advance(300 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("iui.CardMotion did not settle")
	}
}
