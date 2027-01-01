package iui_test

import (
	"math"
	"testing"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
)

func channel(v uint8) float64 {
	f := float64(v) / 255
	if f <= 0.04045 {
		return f / 12.92
	}
	return math.Pow((f+0.055)/1.055, 2.4)
}

func luminance(c s.Color) float64 {
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

func contrast(a, b s.Color) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func chroma(c s.Color) float64 {
	r, g, b := channel(c.R), channel(c.G), channel(c.B)
	lr := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	lg := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	lb := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	a := 1.9779984951*lr - 2.4285922050*lg + 0.4505937099*lb
	b2 := 0.0259040371*lr + 0.7827717662*lg - 0.8086757660*lb
	return math.Hypot(a, b2)
}

func TestTonalPaletteRises(t *testing.T) {
	ref := iui.RefFromSeed(s.Hex("#f0b8c8"))
	for name, p := range map[string]iui.TonalPalette{
		"primary": ref.Primary, "secondary": ref.Secondary, "tertiary": ref.Tertiary,
		"neutral": ref.Neutral, "neutralVariant": ref.NeutralVariant, "error": ref.Error,
	} {
		if p.Tone(0) != s.RGB(0, 0, 0) || p.Tone(100) != s.RGB(255, 255, 255) {
			t.Errorf("%s palette endpoints are not black and white", name)
		}
		prev := luminance(p.Tone(0))
		for tone := 1; tone <= 100; tone++ {
			l := luminance(p.Tone(tone))
			if l < prev-0.012 {
				t.Errorf("%s tone %d darker than tone %d", name, tone, tone-1)
			}
			prev = l
		}
	}
}

func TestSchemeToneRoles(t *testing.T) {
	theme := iui.NewTheme(s.Hex("#1db954"))
	ref := theme.Ref
	if got, want := theme.Light.Primary, ref.Primary.Tone(40); got != want {
		t.Errorf("light primary = %v, want primary tone 40", got)
	}
	if got, want := theme.Dark.Primary, ref.Primary.Tone(80); got != want {
		t.Errorf("dark primary = %v, want primary tone 80", got)
	}
	if got, want := theme.Light.PrimaryContainer, ref.Primary.Tone(90); got != want {
		t.Errorf("light primary container = %v, want primary tone 90", got)
	}
	if got, want := theme.Dark.SurfaceContainer, ref.Neutral.Tone(12); got != want {
		t.Errorf("dark surface container = %v, want neutral tone 12", got)
	}
	if theme.Light.Error == theme.Dark.Error || theme.Light.Tertiary == theme.Light.Primary {
		t.Error("error palette or tertiary hue did not separate from primary")
	}
}

func TestSeedThemeContrastAndCalmSurfaces(t *testing.T) {
	for _, seed := range []string{"#f0b8c8", "#1db954", "#ff6b35", "#3a6ea5", "#8e44ad"} {
		theme := iui.NewTheme(s.Hex(seed))
		for name, sc := range map[string]iui.Scheme{"light": theme.Light, "dark": theme.Dark} {
			checks := []struct {
				name     string
				fg, bg   s.Color
				minRatio float64
			}{
				{"onPrimary/primary", sc.OnPrimary, sc.Primary, 4.5},
				{"onPrimaryContainer/primaryContainer", sc.OnPrimaryContainer, sc.PrimaryContainer, 4.5},
				{"onSecondaryContainer/secondaryContainer", sc.OnSecondaryContainer, sc.SecondaryContainer, 4.5},
				{"onTertiary/tertiary", sc.OnTertiary, sc.Tertiary, 4.5},
				{"onError/error", sc.OnError, sc.Error, 4.5},
				{"onSurface/surface", sc.OnSurface, sc.Surface, 7},
				{"onSurfaceVariant/surface", sc.OnSurfaceVariant, sc.Surface, 4.5},
				{"outline/surface", sc.Outline, sc.Surface, 3},
				{"onSurface/surfaceContainer", sc.OnSurface, sc.SurfaceContainer, 7},
				{"onSurfaceVariant/surfaceContainerHigh", sc.OnSurfaceVariant, sc.SurfaceContainerHigh, 4.5},
			}
			for _, c := range checks {
				if got := contrast(c.fg, c.bg); got < c.minRatio {
					t.Errorf("seed %s %s %s contrast = %.2f, want >= %.1f", seed, name, c.name, got, c.minRatio)
				}
			}
			// Surfaces are neutral: only a breath of the seed's hue, while
			// primary carries the colour.
			if got := chroma(sc.SurfaceContainer); seed != "#d8d0d4" && got > 0.02 {
				t.Errorf("seed %s %s surface container chroma = %.3f, want <= 0.02", seed, name, got)
			}
			if got := chroma(sc.Primary); got < 0.07 {
				t.Errorf("seed %s %s primary chroma = %.3f, want >= 0.07", seed, name, got)
			}
		}
		// The bug this replaces: a dark theme with a mid-tone background.
		if got := luminance(theme.Dark.SurfaceContainer); got > 0.04 {
			t.Errorf("seed %s dark surface luminance = %.3f, want <= 0.04", seed, got)
		}
		if got := luminance(theme.Light.SurfaceContainer); got < 0.8 {
			t.Errorf("seed %s light surface luminance = %.3f, want >= 0.8", seed, got)
		}
	}
}

func TestGraySeedIsMonochrome(t *testing.T) {
	theme := iui.NewTheme(s.Hex("#d8d0d4"))
	if chroma(theme.Light.Primary) > 0.005 || chroma(theme.Dark.Primary) > 0.005 {
		t.Error("grey seed should generate a monochrome primary")
	}
	if contrast(theme.Light.Primary, theme.Light.OnPrimary) < 4.5 {
		t.Error("grey seed primary lacks contrast")
	}
}

func TestApplyThemeAndRestore(t *testing.T) {
	stockBase, stockPrimary := iui.Base100, iui.Primary
	theme := iui.NewTheme(s.Hex("#f0b8c8"))
	iui.ApplyTheme(theme)
	t.Cleanup(func() { iui.ApplyTheme(nil) })
	if iui.Primary == stockPrimary {
		t.Error("ApplyTheme did not install the generated primary token")
	}
	if iui.Base100 == stockBase {
		t.Error("ApplyTheme did not install the generated base token")
	}
	light, dark := theme.UIThemes()
	if light.Background != theme.Light.Background {
		t.Error("light ui theme background is not the scheme background")
	}
	if dark.Surface != theme.Dark.SurfaceContainer {
		t.Error("dark ui theme surface is not the scheme surface container")
	}
	if light.Accent != theme.Light.Primary || light.AccentText != theme.Light.OnPrimary {
		t.Error("light ui theme accent is not bound to primary")
	}
	if contrast(light.Text, light.Background) < 7 || contrast(dark.Text, dark.Background) < 7 {
		t.Error("ui theme text lacks contrast against its background")
	}
	if contrast(light.AccentText, light.AccentHover) < 4.5 || contrast(dark.AccentText, dark.AccentHover) < 4.5 {
		t.Error("accent text lacks contrast on accent hover")
	}
	if contrast(light.TextMuted, light.Surface) < 4.5 || contrast(dark.TextMuted, dark.Surface) < 4.5 {
		t.Error("muted text lacks contrast on surfaces")
	}
	iui.ApplyTheme(nil)
	if iui.Base100 != stockBase || iui.Primary != stockPrimary {
		t.Error("ApplyTheme(nil) did not restore the stock tokens")
	}
}
