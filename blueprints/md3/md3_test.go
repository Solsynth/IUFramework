package md3_test

import (
	"image"
	"math"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/md3"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

var testIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M11 4h2v16h-2zM4 11h16v2H4z" fill="currentColor"/></svg>`))

func TestTokenHierarchy(t *testing.T) {
	theme := md3.DefaultTheme
	light, dark := theme.Light, theme.Dark
	if got, want := light.Sys.Color.Primary, light.Ref.Primary.Tone(40); got != want {
		t.Errorf("light primary = %+v, want ref primary40 %+v", got, want)
	}
	if got, want := dark.Sys.Color.Primary, dark.Ref.Primary.Tone(80); got != want {
		t.Errorf("dark primary = %+v, want ref primary80 %+v", got, want)
	}
	if got, want := light.Sys.Color.SurfaceContainerHighest, light.Ref.Neutral.Tone(90); got != want {
		t.Errorf("light surfaceContainerHighest = %+v, want neutral90 %+v", got, want)
	}
	if got, want := dark.Sys.Color.SurfaceContainerLowest, dark.Ref.Neutral.Tone(4); got != want {
		t.Errorf("dark surfaceContainerLowest = %+v, want neutral4 %+v", got, want)
	}
	if got := light.Comp.Button.Filled.Container; got != md3.Ref(md3.ColorPrimary) {
		t.Errorf("filled button container = %+v, want ref primary", got)
	}
	if got := light.Comp.Card.Outlined.OutlineColor; got != md3.Ref(md3.ColorOutlineVariant) {
		t.Errorf("outlined card outline = %+v, want outline variant", got)
	}
	if got := light.Sys.Shape.Medium; got != 12 {
		t.Errorf("medium shape = %v, want 12", got)
	}
	if got := light.Sys.Type.DisplayLarge.Size; got != 57 {
		t.Errorf("display large size = %v, want 57", got)
	}
	if got := light.Sys.Type.BodyMedium.Line; got != 20 {
		t.Errorf("body medium line = %v, want 20", got)
	}
	if got := light.Sys.State.DisabledContent; math.Abs(float64(got-0.38)) > 1e-6 {
		t.Errorf("disabled content opacity = %v, want 0.38", got)
	}
}

func TestSeedThemeAndContrast(t *testing.T) {
	theme := md3.NewTheme(s.Hex("#006A6A"))
	if theme.Light.Sys.Color.Primary == md3.DefaultTheme.Light.Sys.Color.Primary {
		t.Error("seed theme kept the baseline primary")
	}
	if theme.Light.Sys.Color.Primary != theme.Light.Ref.Primary.Tone(40) {
		t.Error("seed theme primary is not bound to ref primary40")
	}
	if theme.Light.Sys.Color.Error != theme.Dark.Ref.Error.Tone(40) {
		t.Error("error palette should remain Material's fixed error palette")
	}
	for name, scheme := range map[string]md3.Scheme{"light": theme.Light, "dark": theme.Dark, "baseline-light": md3.DefaultTheme.Light, "baseline-dark": md3.DefaultTheme.Dark} {
		c := scheme.Sys.Color
		checks := []struct {
			name     string
			fg, bg   s.Color
			minRatio float64
		}{
			{"primary/onPrimary", c.OnPrimary, c.Primary, 4.5},
			{"primaryContainer/onPrimaryContainer", c.OnPrimaryContainer, c.PrimaryContainer, 4.5},
			{"secondaryContainer/onSecondaryContainer", c.OnSecondaryContainer, c.SecondaryContainer, 4.5},
			{"surface/onSurface", c.OnSurface, c.Surface, 4.5},
			{"surface/onSurfaceVariant", c.OnSurfaceVariant, c.Surface, 4.5},
			{"surface/outline", c.Outline, c.Surface, 3.0},
		}
		for _, check := range checks {
			if got := md3.ContrastRatio(check.fg, check.bg); got < check.minRatio {
				t.Errorf("%s %s contrast = %.2f, want >= %.1f", name, check.name, got, check.minRatio)
			}
		}
	}
}

func TestUIThemeMapping(t *testing.T) {
	light, dark := md3.UIThemes(md3.DefaultTheme)
	if light.Background != md3.DefaultTheme.Light.Sys.Color.Background {
		t.Error("light ui theme background is not sys background")
	}
	if dark.Background != md3.DefaultTheme.Dark.Sys.Color.Background {
		t.Error("dark ui theme background is not sys background")
	}
	if light.FocusRingWidth != md3.DefaultTheme.Light.Comp.Focus.Width {
		t.Errorf("focus ring width = %v, want %v", light.FocusRingWidth, md3.DefaultTheme.Light.Comp.Focus.Width)
	}
	if !light.DisableAutoDimming || !dark.DisableAutoDimming {
		t.Error("M3 disabled roles were dimmed by the built-in theme")
	}
}

func TestButtons(t *testing.T) {
	clicks := map[string]int{}
	disabledClicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8), s.Align(s.Start),
		)).Children(func() {
			md3.FilledButton("Filled", md3.ButtonOptions{OnClick: func() { clicks["filled"]++ }})
			md3.TonalButton("Tonal", md3.ButtonOptions{OnClick: func() { clicks["tonal"]++ }})
			md3.OutlinedButton("Outlined", md3.ButtonOptions{OnClick: func() { clicks["outlined"]++ }})
			md3.TextButton("Text", md3.ButtonOptions{OnClick: func() { clicks["text"]++ }})
			md3.ElevatedButton("Elevated", md3.ButtonOptions{OnClick: func() { clicks["elevated"]++ }})
			md3.ButtonWithIcon("With icon", testIcon, md3.ButtonOptions{OnClick: func() { clicks["icon"]++ }})
			md3.Button("Disabled", md3.ButtonOptions{Disabled: true, OnClick: func() { disabledClicks++ }})
		})
	}, 360, 440)
	for _, label := range []string{"Filled", "Tonal", "Outlined", "Text", "Elevated", "With icon"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
	}
	if clicks["filled"] != 1 || clicks["tonal"] != 1 || clicks["outlined"] != 1 ||
		clicks["text"] != 1 || clicks["elevated"] != 1 || clicks["icon"] != 1 {
		t.Errorf("click counts = %v", clicks)
	}
	r, ok := tt.Find("Disabled")
	if !ok {
		t.Fatal("disabled button not found")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if disabledClicks != 0 {
		t.Error("disabled button ran OnClick")
	}
}

func TestButtonRipple(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(40), s.Align(s.Start),
		)).Children(func() {
			md3.FilledButton("Ripple", md3.ButtonOptions{})
		})
	}, 320, 180)
	r, ok := tt.Find("Ripple")
	if !ok {
		t.Fatal("button not found")
	}
	center := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	sample := ui.Point{X: r.X + 12, Y: center.Y}
	tt.MoveTo(center)
	base := pixelAt(tt.Image(), sample)
	tt.PressButton(center, 0, 1)
	tt.Advance(120 * time.Millisecond)
	during := pixelAt(tt.Image(), sample)
	duringDiff := absDiff(base[0], during[0]) + absDiff(base[1], during[1]) + absDiff(base[2], during[2])
	if duringDiff < 6 {
		t.Errorf("ripple did not paint inside the button: before %v, during %v", base, during)
	}
	tt.ReleaseButton(center, 0)
	tt.Advance(220 * time.Millisecond)
	after := pixelAt(tt.Image(), sample)
	afterDiff := absDiff(base[0], after[0]) + absDiff(base[1], after[1]) + absDiff(base[2], after[2])
	if afterDiff >= duringDiff {
		t.Errorf("ripple did not fade after release: before %v, during %v, after %v", base, during, after)
	}
}

func pixelAt(img *image.RGBA, p ui.Point) [3]int {
	r, g, b, _ := img.At(int(p.X), int(p.Y)).RGBA()
	return [3]int{int(r >> 8), int(g >> 8), int(b >> 8)}
}

func absDiff(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func TestIconButtonTouchTarget(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		)).Children(func() {
			md3.IconButton("Add", testIcon, md3.IconButtonOptions{OnClick: func() { clicks++ }})
		})
	}, 200, 120)
	r, ok := tt.Find("Add")
	if !ok {
		t.Fatal("icon button not found")
	}
	if math.Abs(float64(r.W-40)) > 1 || math.Abs(float64(r.H-40)) > 1 {
		t.Errorf("visual icon button = %.1fx%.1f, want 40x40", r.W, r.H)
	}
	// Two DIPs outside the visual 40dp container, inside the 48dp target.
	tt.ClickAt(ui.Point{X: r.X - 2, Y: r.Y + r.H/2})
	if clicks != 1 {
		t.Errorf("clicks outside visual container but inside 48dp target = %d, want 1", clicks)
	}
	tt.ClickAt(ui.Point{X: r.X - 10, Y: r.Y + r.H/2})
	if clicks != 1 {
		t.Errorf("click outside the 48dp target reached the button: %d", clicks)
	}
}

func TestIconButtonVariants(t *testing.T) {
	clicks := map[string]int{}
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Of(
			s.Width(s.Fill), s.Padding(16), s.Gap(8), s.Align(s.Center),
		)).Children(func() {
			md3.IconButton("Standard", testIcon, md3.IconButtonOptions{OnClick: func() { clicks["standard"]++ }})
			md3.FilledIconButton("Filled", testIcon, md3.IconButtonOptions{OnClick: func() { clicks["filled"]++ }})
			md3.TonalIconButton("Tonal", testIcon, md3.IconButtonOptions{OnClick: func() { clicks["tonal"]++ }})
			md3.OutlinedIconButton("Outlined", testIcon, md3.IconButtonOptions{OnClick: func() { clicks["outlined"]++ }})
			md3.OutlinedIconButton("Disabled", testIcon, md3.IconButtonOptions{Disabled: true, OnClick: func() { clicks["disabled"]++ }})
		})
	}, 420, 120)
	for _, label := range []string{"Standard", "Filled", "Tonal", "Outlined"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
	}
	if clicks["standard"] != 1 || clicks["filled"] != 1 || clicks["tonal"] != 1 || clicks["outlined"] != 1 {
		t.Errorf("icon button clicks = %v", clicks)
	}
	r, ok := tt.Find("Disabled")
	if !ok {
		t.Fatal("disabled icon button not found")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if clicks["disabled"] != 0 {
		t.Error("disabled icon button ran OnClick")
	}
}

func TestCustomThemeComponents(t *testing.T) {
	theme := md3.NewTheme(s.Hex("#006A6A"))
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12),
		)).Children(func() {
			md3.FilledButton("Seed action", md3.ButtonOptions{Theme: theme, OnClick: func() { clicks++ }})
			md3.OutlinedCard(func() {
				md3.OutlinedTextField(ui.NewSignal(""), md3.TextFieldOptions{
					Label: "Seed field", Supporting: "Themed from seed", Theme: theme,
				})
			}, md3.CardOptions{Theme: theme})
		})
	}, 360, 260)
	if err := tt.Click("Seed action"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Errorf("custom theme button clicks = %d, want 1", clicks)
	}
	if err := tt.Focus("Seed field"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Themed from seed") {
		t.Fatalf("texts = %q", tt.Texts())
	}
}

func TestCards(t *testing.T) {
	clicks := map[string]int{}
	disabledClicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12),
		)).Children(func() {
			md3.ElevatedCard(func() { ui.Text("Elevated card") }, md3.CardOptions{OnClick: func() { clicks["elevated"]++ }})
			md3.FilledCard(func() { ui.Text("Filled card") }, md3.CardOptions{OnClick: func() { clicks["filled"]++ }})
			md3.OutlinedCard(func() { ui.Text("Outlined card") }, md3.CardOptions{OnClick: func() { clicks["outlined"]++ }})
			md3.Card(func() { ui.Text("Static card") })
			md3.Card(func() { ui.Text("Disabled card") }, md3.CardOptions{Disabled: true, OnClick: func() { disabledClicks++ }})
		})
	}, 360, 520)
	for _, label := range []string{"Elevated card", "Filled card", "Outlined card"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
	}
	if clicks["elevated"] != 1 || clicks["filled"] != 1 || clicks["outlined"] != 1 {
		t.Errorf("card clicks = %v", clicks)
	}
	r, ok := tt.Find("Disabled card")
	if !ok {
		t.Fatal("disabled card not found")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if disabledClicks != 0 {
		t.Error("disabled card ran OnClick")
	}
}

func TestTextFields(t *testing.T) {
	name := ui.NewSignal("")
	notes := ui.NewSignal("")
	prefilled := ui.NewSignal("already set")
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(16),
		)).Children(func() {
			md3.FilledTextField(name, md3.TextFieldOptions{
				Label: "Pool name", Placeholder: "my-pool", Supporting: "3 to 32 characters",
				LeadingIcon: testIcon, TrailingIcon: testIcon,
			})
			md3.OutlinedTextArea(notes, md3.TextFieldOptions{
				Label: "Notes", Placeholder: "Describe the pool", Supporting: "Markdown supported",
				Rows: 3,
			})
			md3.OutlinedTextField(prefilled, md3.TextFieldOptions{Label: "Owner"})
			md3.FilledTextField(ui.NewSignal(""), md3.TextFieldOptions{
				Label: "Invalid field", Supporting: "Required", Invalid: true,
			})
			md3.FilledTextField(ui.NewSignal(""), md3.TextFieldOptions{
				Label: "Disabled field", Disabled: true,
			})
		})
	}, 380, 620)
	if !tt.HasText("3 to 32 characters") || !tt.HasText("Markdown supported") ||
		!tt.HasText("Required") || !tt.HasText("Owner") || !tt.HasText("already set") {
		t.Fatalf("texts = %q", tt.Texts())
	}
	if err := tt.Focus("Pool name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("alpha")
	if got := name.Peek(); got != "alpha" {
		t.Errorf("filled field value = %q, want alpha", got)
	}
	if err := tt.Focus("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Type("line one")
	if got := notes.Peek(); got != "line one" {
		t.Errorf("outlined text area value = %q, want line one", got)
	}
	if err := tt.Focus("Owner"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ada")
	if got := prefilled.Peek(); got != "already setAda" {
		t.Errorf("prefilled field value = %q, want already setAda", got)
	}
}

func TestPlaceholderOnlyField(t *testing.T) {
	q := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Padding(16))).Children(func() {
			md3.FilledTextField(q, md3.TextFieldOptions{Placeholder: "Search"})
		})
	}, 300, 120)
	if err := tt.Focus("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Type("pools")
	if got := q.Peek(); got != "pools" {
		t.Errorf("value = %q, want pools", got)
	}
}
