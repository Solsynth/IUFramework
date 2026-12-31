// Package md3 is the Material Design 3 blueprint for IUF's native UI.
//
// It models Google's three tiers of design tokens:
//
//	Ref  (md.ref.*)   raw tonal palettes, tones 0 to 100
//	Sys  (md.sys.*)   semantic color roles, type scale, shapes, state and motion
//	Comp (md.comp.*)  component-level bindings to Sys tokens
//
// Components below use only Comp tokens, resolved through a Theme; none of
// them hardcodes a color, radius, type style or padding. A Theme carries a
// Light and a Dark Scheme so every component follows the window's appearance,
// and NewTheme derives new Ref palettes from a seed color.
//
// Components are built on ui's headless elements and bases. Apply
// LightUITheme and DarkUITheme to a window with Context.SetThemes so built-in
// bases (focus rings, selections, scrollbars) use the same Material roles:
//
//	c := ui.Current()
//	c.SetThemes(md3.LightUITheme(), md3.DarkUITheme())
package md3

import (
	"math"
	"sort"
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
)

const (
	// FontFamily is the Material 3 type family stack.
	FontFamily = "Roboto Flex, Roboto, Noto Sans, sans-serif"
	// MinTouchTarget is the Material 3 minimum interactive target, 48dp.
	MinTouchTarget float32 = 48
	// BaselineSeed is Material Design 3's baseline seed color.
	BaselineSeedHex = "#6750A4"
)

// BaselineSeed is the default Material 3 seed color.
var BaselineSeed = s.Hex(BaselineSeedHex)

// TonalPalette is one Material reference palette: tones 0 to 100. The
// baseline palettes keep the official M3 hex stops at tones 0, 10, 20, 30,
// 40, 50, 60, 70, 80, 90, 95, 99 and 100, interpolating the tones between
// them; palettes made from a seed generate every tone in Oklch.
type TonalPalette struct {
	tones [101]s.Color
}

// Tone returns the color at tone t, clamped to 0..100.
func (p TonalPalette) Tone(t int) s.Color {
	if t < 0 {
		t = 0
	} else if t > 100 {
		t = 100
	}
	return p.tones[t]
}

func newPalette(stops map[int]s.Color) TonalPalette {
	keys := make([]int, 0, len(stops))
	for k := range stops {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	if _, ok := stops[0]; !ok {
		keys = append([]int{0}, keys...)
		stops[0] = s.RGB(0, 0, 0)
	}
	if _, ok := stops[100]; !ok {
		keys = append(keys, 100)
		stops[100] = s.RGB(255, 255, 255)
	}
	var p TonalPalette
	for tone := 0; tone <= 100; tone++ {
		lo, hi := keys[0], keys[len(keys)-1]
		for i := 0; i < len(keys)-1; i++ {
			if keys[i] <= tone && tone <= keys[i+1] {
				lo, hi = keys[i], keys[i+1]
				break
			}
		}
		if lo == hi || tone == lo {
			p.tones[tone] = stops[lo]
			continue
		}
		if tone == hi {
			p.tones[tone] = stops[hi]
			continue
		}
		t := float32(tone-lo) / float32(hi-lo)
		p.tones[tone] = stops[lo].Mix(stops[hi], t)
	}
	return p
}

// RefPalette is the M3 reference tier (md.ref.palette.*).
type RefPalette struct {
	Primary        TonalPalette
	Secondary      TonalPalette
	Tertiary       TonalPalette
	Neutral        TonalPalette
	NeutralVariant TonalPalette
	Error          TonalPalette
}

func baselineError() TonalPalette {
	return newPalette(map[int]s.Color{
		0:   s.Hex("#000000"),
		10:  s.Hex("#410E0B"),
		20:  s.Hex("#601410"),
		30:  s.Hex("#8C1D18"),
		40:  s.Hex("#B3261E"),
		50:  s.Hex("#DC362E"),
		60:  s.Hex("#E46962"),
		70:  s.Hex("#EC928E"),
		80:  s.Hex("#F2B8B5"),
		90:  s.Hex("#F9DEDC"),
		95:  s.Hex("#FCEEEE"),
		99:  s.Hex("#FFFBF9"),
		100: s.Hex("#FFFFFF"),
	})
}

// BaselineRef returns Material Design 3's baseline reference palettes, the
// official stops generated from the #6750A4 seed.
func BaselineRef() RefPalette {
	return RefPalette{
		Primary: newPalette(map[int]s.Color{
			0:   s.Hex("#000000"),
			10:  s.Hex("#21005D"),
			20:  s.Hex("#381E72"),
			30:  s.Hex("#4F378B"),
			40:  s.Hex("#6750A4"),
			50:  s.Hex("#7F67BE"),
			60:  s.Hex("#9A82DB"),
			70:  s.Hex("#B69DF8"),
			80:  s.Hex("#D0BCFF"),
			90:  s.Hex("#EADDFF"),
			95:  s.Hex("#F6EDFF"),
			99:  s.Hex("#FFFBFE"),
			100: s.Hex("#FFFFFF"),
		}),
		Secondary: newPalette(map[int]s.Color{
			0:   s.Hex("#000000"),
			10:  s.Hex("#1D192B"),
			20:  s.Hex("#332D41"),
			30:  s.Hex("#4A4458"),
			40:  s.Hex("#625B71"),
			50:  s.Hex("#7A7289"),
			60:  s.Hex("#958DA5"),
			70:  s.Hex("#B0A7C0"),
			80:  s.Hex("#CCC2DC"),
			90:  s.Hex("#E8DEF8"),
			95:  s.Hex("#F6EDFF"),
			99:  s.Hex("#FFFBFE"),
			100: s.Hex("#FFFFFF"),
		}),
		Tertiary: newPalette(map[int]s.Color{
			0:   s.Hex("#000000"),
			10:  s.Hex("#31111D"),
			20:  s.Hex("#492532"),
			30:  s.Hex("#633B48"),
			40:  s.Hex("#7D5260"),
			50:  s.Hex("#986977"),
			60:  s.Hex("#B58392"),
			70:  s.Hex("#D29DAC"),
			80:  s.Hex("#EFB8C8"),
			90:  s.Hex("#FFD8E4"),
			95:  s.Hex("#FFECF1"),
			99:  s.Hex("#FFFBFA"),
			100: s.Hex("#FFFFFF"),
		}),
		Neutral: newPalette(map[int]s.Color{
			0:   s.Hex("#000000"),
			10:  s.Hex("#1D1B20"),
			20:  s.Hex("#322F35"),
			30:  s.Hex("#48464C"),
			40:  s.Hex("#605D64"),
			50:  s.Hex("#79767D"),
			60:  s.Hex("#938F96"),
			70:  s.Hex("#AEA9B1"),
			80:  s.Hex("#CAC5CD"),
			90:  s.Hex("#E6E0E9"),
			95:  s.Hex("#F5EFF7"),
			99:  s.Hex("#FFFBFE"),
			100: s.Hex("#FFFFFF"),
		}),
		NeutralVariant: newPalette(map[int]s.Color{
			0:   s.Hex("#000000"),
			10:  s.Hex("#1D1A22"),
			20:  s.Hex("#322F37"),
			30:  s.Hex("#49454F"),
			40:  s.Hex("#605D66"),
			50:  s.Hex("#79747E"),
			60:  s.Hex("#938F99"),
			70:  s.Hex("#AEA9B4"),
			80:  s.Hex("#CAC4D0"),
			90:  s.Hex("#E7E0EC"),
			95:  s.Hex("#F5EEFA"),
			99:  s.Hex("#FFFBFE"),
			100: s.Hex("#FFFFFF"),
		}),
		Error: baselineError(),
	}
}

// RefFromSeed derives the five M3 tonal palettes from a seed color. Tones
// are generated in Oklch, a perceptual space close to HCT for hue and tone;
// error stays the fixed Material error palette. The tone spacing follows the
// official ref tokens: 0, 10, ..., 100, with every intermediate tone
// available through TonalPalette.Tone.
func RefFromSeed(seed s.Color) RefPalette {
	if !seed.IsSet() {
		seed = BaselineSeed
	}
	_, seedChroma, hue := rgbToOklch(seed)
	seedChroma = min(max(seedChroma, 0), 0.22)
	primaryChroma := seedChroma
	secondaryChroma := seedChroma * 0.42
	tertiaryChroma := seedChroma * 0.62
	neutralChroma := min(seedChroma*0.08, 0.018)
	neutralVariantChroma := min(seedChroma*0.16+0.006, 0.032)
	return RefPalette{
		Primary:        oklchPalette(hue, primaryChroma),
		Secondary:      oklchPalette(hue, secondaryChroma),
		Tertiary:       oklchPalette(hue+60, tertiaryChroma),
		Neutral:        oklchPalette(hue, neutralChroma),
		NeutralVariant: oklchPalette(hue, neutralVariantChroma),
		Error:          baselineError(),
	}
}

func oklchPalette(hue, chroma float32) TonalPalette {
	var p TonalPalette
	for tone := 0; tone <= 100; tone++ {
		switch tone {
		case 0:
			p.tones[tone] = s.RGB(0, 0, 0)
			continue
		case 100:
			p.tones[tone] = s.RGB(255, 255, 255)
			continue
		}
		l := float32(tone) / 100
		// Material keeps chroma through the midtones and tapers it toward
		// the very dark and light ends so every tone stays displayable.
		falloff := float32(1 - math.Pow(math.Abs(float64(2*l-1)), 2.4)*0.72)
		p.tones[tone] = s.Oklch(l, chroma*falloff, hue).SRGB()
	}
	return p
}

func rgbToOklch(c s.Color) (l, chroma, hue float32) {
	r := linearChannel(float64(c.R) / 255)
	g := linearChannel(float64(c.G) / 255)
	b := linearChannel(float64(c.B) / 255)
	lr := 0.4122214708*r + 0.5363325363*g + 0.0514459929*b
	lg := 0.2119034982*r + 0.6806995451*g + 0.1073969566*b
	lb := 0.0883024619*r + 0.2817188376*g + 0.6299787005*b
	lr, lg, lb = math.Cbrt(lr), math.Cbrt(lg), math.Cbrt(lb)
	L := 0.2104542553*lr + 0.7936177850*lg - 0.0040720468*lb
	a := 1.9779984951*lr - 2.4285922050*lg + 0.4505937099*lb
	b2 := 0.0259040371*lr + 0.7827717662*lg - 0.8086757660*lb
	chroma = float32(math.Hypot(a, b2))
	hue = float32(math.Atan2(b2, a) * 180 / math.Pi)
	if hue < 0 {
		hue += 360
	}
	return float32(L), chroma, hue
}

func linearChannel(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

// RelativeLuminance returns WCAG 2.2 relative luminance for a concrete
// color (not a LightDark or Palette token).
func RelativeLuminance(c s.Color) float64 {
	r := linearChannel(float64(c.R) / 255)
	g := linearChannel(float64(c.G) / 255)
	b := linearChannel(float64(c.B) / 255)
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// ContrastRatio returns the WCAG 2.2 contrast ratio of two concrete colors,
// from 1 to 21.
func ContrastRatio(a, b s.Color) float64 {
	la, lb := RelativeLuminance(a), RelativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// ColorRole names a semantic color in the sys tier. Comp tokens hold a
// ColorRef pointing at one of these roles; they never hold a raw color.
type ColorRole uint8

const (
	ColorTransparent ColorRole = iota
	ColorPrimary
	ColorOnPrimary
	ColorPrimaryContainer
	ColorOnPrimaryContainer
	ColorSecondary
	ColorOnSecondary
	ColorSecondaryContainer
	ColorOnSecondaryContainer
	ColorTertiary
	ColorOnTertiary
	ColorTertiaryContainer
	ColorOnTertiaryContainer
	ColorError
	ColorOnError
	ColorErrorContainer
	ColorOnErrorContainer
	ColorBackground
	ColorOnBackground
	ColorSurface
	ColorOnSurface
	ColorSurfaceVariant
	ColorOnSurfaceVariant
	ColorSurfaceDim
	ColorSurfaceBright
	ColorSurfaceContainerLowest
	ColorSurfaceContainerLow
	ColorSurfaceContainer
	ColorSurfaceContainerHigh
	ColorSurfaceContainerHighest
	ColorInverseSurface
	ColorInverseOnSurface
	ColorInversePrimary
	ColorOutline
	ColorOutlineVariant
	ColorScrim
	ColorShadow
	ColorSurfaceTint
	ColorPrimaryFixed
	ColorPrimaryFixedDim
	ColorOnPrimaryFixed
	ColorOnPrimaryFixedVariant
	ColorSecondaryFixed
	ColorSecondaryFixedDim
	ColorOnSecondaryFixed
	ColorOnSecondaryFixedVariant
	ColorTertiaryFixed
	ColorTertiaryFixedDim
	ColorOnTertiaryFixed
	ColorOnTertiaryFixedVariant
)

// ColorRef binds a component token to a sys color role and an alpha.
// Ref(role) is opaque; RefAlpha(role, opacity) is translucent.
type ColorRef struct {
	Role  ColorRole
	Alpha float32
}

// Ref returns an opaque reference to a sys color role.
func Ref(role ColorRole) ColorRef { return ColorRef{Role: role, Alpha: 1} }

// RefAlpha returns a reference to a sys color role faded to alpha (0..1).
func RefAlpha(role ColorRole, alpha float32) ColorRef { return ColorRef{Role: role, Alpha: alpha} }

// SysColor is the sys color tier: md.sys.color.*.
type SysColor struct {
	Primary, OnPrimary                        s.Color
	PrimaryContainer, OnPrimaryContainer      s.Color
	Secondary, OnSecondary                    s.Color
	SecondaryContainer, OnSecondaryContainer  s.Color
	Tertiary, OnTertiary                      s.Color
	TertiaryContainer, OnTertiaryContainer    s.Color
	Error, OnError                            s.Color
	ErrorContainer, OnErrorContainer          s.Color
	Background, OnBackground                  s.Color
	Surface, OnSurface                        s.Color
	SurfaceVariant, OnSurfaceVariant          s.Color
	SurfaceDim, SurfaceBright                 s.Color
	SurfaceContainerLowest                    s.Color
	SurfaceContainerLow                       s.Color
	SurfaceContainer                          s.Color
	SurfaceContainerHigh                      s.Color
	SurfaceContainerHighest                   s.Color
	InverseSurface, InverseOnSurface          s.Color
	InversePrimary                            s.Color
	Outline, OutlineVariant                   s.Color
	Scrim, Shadow, SurfaceTint                s.Color
	PrimaryFixed, PrimaryFixedDim             s.Color
	OnPrimaryFixed, OnPrimaryFixedVariant     s.Color
	SecondaryFixed, SecondaryFixedDim         s.Color
	OnSecondaryFixed, OnSecondaryFixedVariant s.Color
	TertiaryFixed, TertiaryFixedDim           s.Color
	OnTertiaryFixed, OnTertiaryFixedVariant   s.Color
}

// Role returns the color bound to a semantic role, or Transparent.
func (c SysColor) Role(role ColorRole) s.Color {
	switch role {
	case ColorPrimary:
		return c.Primary
	case ColorOnPrimary:
		return c.OnPrimary
	case ColorPrimaryContainer:
		return c.PrimaryContainer
	case ColorOnPrimaryContainer:
		return c.OnPrimaryContainer
	case ColorSecondary:
		return c.Secondary
	case ColorOnSecondary:
		return c.OnSecondary
	case ColorSecondaryContainer:
		return c.SecondaryContainer
	case ColorOnSecondaryContainer:
		return c.OnSecondaryContainer
	case ColorTertiary:
		return c.Tertiary
	case ColorOnTertiary:
		return c.OnTertiary
	case ColorTertiaryContainer:
		return c.TertiaryContainer
	case ColorOnTertiaryContainer:
		return c.OnTertiaryContainer
	case ColorError:
		return c.Error
	case ColorOnError:
		return c.OnError
	case ColorErrorContainer:
		return c.ErrorContainer
	case ColorOnErrorContainer:
		return c.OnErrorContainer
	case ColorBackground:
		return c.Background
	case ColorOnBackground:
		return c.OnBackground
	case ColorSurface:
		return c.Surface
	case ColorOnSurface:
		return c.OnSurface
	case ColorSurfaceVariant:
		return c.SurfaceVariant
	case ColorOnSurfaceVariant:
		return c.OnSurfaceVariant
	case ColorSurfaceDim:
		return c.SurfaceDim
	case ColorSurfaceBright:
		return c.SurfaceBright
	case ColorSurfaceContainerLowest:
		return c.SurfaceContainerLowest
	case ColorSurfaceContainerLow:
		return c.SurfaceContainerLow
	case ColorSurfaceContainer:
		return c.SurfaceContainer
	case ColorSurfaceContainerHigh:
		return c.SurfaceContainerHigh
	case ColorSurfaceContainerHighest:
		return c.SurfaceContainerHighest
	case ColorInverseSurface:
		return c.InverseSurface
	case ColorInverseOnSurface:
		return c.InverseOnSurface
	case ColorInversePrimary:
		return c.InversePrimary
	case ColorOutline:
		return c.Outline
	case ColorOutlineVariant:
		return c.OutlineVariant
	case ColorScrim:
		return c.Scrim
	case ColorShadow:
		return c.Shadow
	case ColorSurfaceTint:
		return c.SurfaceTint
	case ColorPrimaryFixed:
		return c.PrimaryFixed
	case ColorPrimaryFixedDim:
		return c.PrimaryFixedDim
	case ColorOnPrimaryFixed:
		return c.OnPrimaryFixed
	case ColorOnPrimaryFixedVariant:
		return c.OnPrimaryFixedVariant
	case ColorSecondaryFixed:
		return c.SecondaryFixed
	case ColorSecondaryFixedDim:
		return c.SecondaryFixedDim
	case ColorOnSecondaryFixed:
		return c.OnSecondaryFixed
	case ColorOnSecondaryFixedVariant:
		return c.OnSecondaryFixedVariant
	case ColorTertiaryFixed:
		return c.TertiaryFixed
	case ColorTertiaryFixedDim:
		return c.TertiaryFixedDim
	case ColorOnTertiaryFixed:
		return c.OnTertiaryFixed
	case ColorOnTertiaryFixedVariant:
		return c.OnTertiaryFixedVariant
	default:
		return s.Transparent
	}
}

// TypeRole names one of the 15 M3 typescale roles.
type TypeRole uint8

const (
	TypeDisplayLarge TypeRole = iota
	TypeDisplayMedium
	TypeDisplaySmall
	TypeHeadlineLarge
	TypeHeadlineMedium
	TypeHeadlineSmall
	TypeTitleLarge
	TypeTitleMedium
	TypeTitleSmall
	TypeBodyLarge
	TypeBodyMedium
	TypeBodySmall
	TypeLabelLarge
	TypeLabelMedium
	TypeLabelSmall
)

// TextStyle is one md.sys.typescale.* role: size and line height in DIPs,
// weight, and letter spacing in DIPs.
type TextStyle struct {
	Size     float32
	Line     float32
	Weight   s.Weight
	Tracking float32
}

// Attr returns the style attributes of a typescale role.
func (t TextStyle) Attr() s.Attr {
	return s.Of(
		s.Font(FontFamily), s.FontSize(t.Size), s.FixedLineHeight(t.Line),
		s.FontWeight(t.Weight), s.LetterSpacing(t.Tracking),
	)
}

// SysTypescale is the M3 typescale tier: md.sys.typescale.*.
type SysTypescale struct {
	DisplayLarge, DisplayMedium, DisplaySmall    TextStyle
	HeadlineLarge, HeadlineMedium, HeadlineSmall TextStyle
	TitleLarge, TitleMedium, TitleSmall          TextStyle
	BodyLarge, BodyMedium, BodySmall             TextStyle
	LabelLarge, LabelMedium, LabelSmall          TextStyle
}

// Style returns the TextStyle of a type role.
func (ts SysTypescale) Style(role TypeRole) TextStyle {
	switch role {
	case TypeDisplayLarge:
		return ts.DisplayLarge
	case TypeDisplayMedium:
		return ts.DisplayMedium
	case TypeDisplaySmall:
		return ts.DisplaySmall
	case TypeHeadlineLarge:
		return ts.HeadlineLarge
	case TypeHeadlineMedium:
		return ts.HeadlineMedium
	case TypeHeadlineSmall:
		return ts.HeadlineSmall
	case TypeTitleLarge:
		return ts.TitleLarge
	case TypeTitleMedium:
		return ts.TitleMedium
	case TypeTitleSmall:
		return ts.TitleSmall
	case TypeBodyLarge:
		return ts.BodyLarge
	case TypeBodyMedium:
		return ts.BodyMedium
	case TypeBodySmall:
		return ts.BodySmall
	case TypeLabelLarge:
		return ts.LabelLarge
	case TypeLabelMedium:
		return ts.LabelMedium
	default:
		return ts.LabelSmall
	}
}

// DefaultTypescale returns the official M3 baseline typescale.
func DefaultTypescale() SysTypescale {
	return SysTypescale{
		DisplayLarge:  TextStyle{57, 64, s.Regular, -0.25},
		DisplayMedium: TextStyle{45, 52, s.Regular, 0},
		DisplaySmall:  TextStyle{36, 44, s.Regular, 0},

		HeadlineLarge:  TextStyle{32, 40, s.Regular, 0},
		HeadlineMedium: TextStyle{28, 36, s.Regular, 0},
		HeadlineSmall:  TextStyle{24, 32, s.Regular, 0},

		TitleLarge:  TextStyle{22, 28, s.Regular, 0},
		TitleMedium: TextStyle{16, 24, s.Medium, 0.15},
		TitleSmall:  TextStyle{14, 20, s.Medium, 0.1},

		BodyLarge:  TextStyle{16, 24, s.Regular, 0.5},
		BodyMedium: TextStyle{14, 20, s.Regular, 0.25},
		BodySmall:  TextStyle{12, 16, s.Regular, 0.4},

		LabelLarge:  TextStyle{14, 20, s.Medium, 0.1},
		LabelMedium: TextStyle{12, 16, s.Medium, 0.5},
		LabelSmall:  TextStyle{11, 16, s.Medium, 0.5},
	}
}

// CornerShape names an md.sys.shape.corner.* token.
type CornerShape uint8

const (
	CornerNone CornerShape = iota
	CornerExtraSmall
	CornerSmall
	CornerMedium
	CornerLarge
	CornerExtraLarge
	CornerFull
)

// SysShape is the M3 shape tier: md.sys.shape.corner.*, in DIPs.
type SysShape struct {
	None, ExtraSmall, Small, Medium, Large, ExtraLarge, Full float32
}

// Radius returns the corner radius of a shape token.
func (sh SysShape) Radius(shape CornerShape) float32 {
	switch shape {
	case CornerExtraSmall:
		return sh.ExtraSmall
	case CornerSmall:
		return sh.Small
	case CornerMedium:
		return sh.Medium
	case CornerLarge:
		return sh.Large
	case CornerExtraLarge:
		return sh.ExtraLarge
	case CornerFull:
		return sh.Full
	default:
		return sh.None
	}
}

// DefaultShape returns the official M3 corner scale.
func DefaultShape() SysShape {
	return SysShape{None: 0, ExtraSmall: 4, Small: 8, Medium: 12, Large: 16, ExtraLarge: 28, Full: 999}
}

// SysState is the M3 state layer opacity tier.
type SysState struct {
	Hover, Focus, Pressed, Dragged float32
	DisabledContainer              float32
	DisabledContent                float32
}

// DefaultState returns the official M3 state-layer opacities.
func DefaultState() SysState {
	return SysState{
		Hover: 0.08, Focus: 0.10, Pressed: 0.10, Dragged: 0.16,
		DisabledContainer: 0.12, DisabledContent: 0.38,
	}
}

// SysMotion holds the M3 motion durations used by components.
type SysMotion struct {
	Short2  time.Duration
	Short4  time.Duration
	Medium2 time.Duration
}

// DefaultMotion returns the M3 motion durations used by this blueprint.
func DefaultMotion() SysMotion {
	return SysMotion{
		Short2:  100 * time.Millisecond,
		Short4:  200 * time.Millisecond,
		Medium2: 300 * time.Millisecond,
	}
}

// SysTokens is the M3 system tier: md.sys.*.
type SysTokens struct {
	Color  SysColor
	Type   SysTypescale
	Shape  SysShape
	State  SysState
	Motion SysMotion
}

func lightSys(ref RefPalette) SysTokens {
	primary, secondary, tertiary := ref.Primary, ref.Secondary, ref.Tertiary
	neutral, nv := ref.Neutral, ref.NeutralVariant
	errPal := ref.Error
	return SysTokens{
		Color: SysColor{
			Primary: primary.Tone(40), OnPrimary: primary.Tone(100),
			PrimaryContainer: primary.Tone(90), OnPrimaryContainer: primary.Tone(10),
			Secondary: secondary.Tone(40), OnSecondary: secondary.Tone(100),
			SecondaryContainer: secondary.Tone(90), OnSecondaryContainer: secondary.Tone(10),
			Tertiary: tertiary.Tone(40), OnTertiary: tertiary.Tone(100),
			TertiaryContainer: tertiary.Tone(90), OnTertiaryContainer: tertiary.Tone(10),
			Error: errPal.Tone(40), OnError: errPal.Tone(100),
			ErrorContainer: errPal.Tone(90), OnErrorContainer: errPal.Tone(10),
			Background: neutral.Tone(98), OnBackground: neutral.Tone(10),
			Surface: neutral.Tone(98), OnSurface: neutral.Tone(10),
			SurfaceVariant: nv.Tone(90), OnSurfaceVariant: nv.Tone(30),
			SurfaceDim: neutral.Tone(87), SurfaceBright: neutral.Tone(98),
			SurfaceContainerLowest:  neutral.Tone(100),
			SurfaceContainerLow:     neutral.Tone(96),
			SurfaceContainer:        neutral.Tone(94),
			SurfaceContainerHigh:    neutral.Tone(92),
			SurfaceContainerHighest: neutral.Tone(90),
			InverseSurface:          neutral.Tone(20), InverseOnSurface: neutral.Tone(95),
			InversePrimary: primary.Tone(80),
			Outline:        nv.Tone(50), OutlineVariant: nv.Tone(80),
			Scrim: neutral.Tone(0), Shadow: neutral.Tone(0), SurfaceTint: primary.Tone(40),
			PrimaryFixed: primary.Tone(90), PrimaryFixedDim: primary.Tone(80),
			OnPrimaryFixed: primary.Tone(10), OnPrimaryFixedVariant: primary.Tone(30),
			SecondaryFixed: secondary.Tone(90), SecondaryFixedDim: secondary.Tone(80),
			OnSecondaryFixed: secondary.Tone(10), OnSecondaryFixedVariant: secondary.Tone(30),
			TertiaryFixed: tertiary.Tone(90), TertiaryFixedDim: tertiary.Tone(80),
			OnTertiaryFixed: tertiary.Tone(10), OnTertiaryFixedVariant: tertiary.Tone(30),
		},
		Type: DefaultTypescale(), Shape: DefaultShape(), State: DefaultState(), Motion: DefaultMotion(),
	}
}

func darkSys(ref RefPalette) SysTokens {
	primary, secondary, tertiary := ref.Primary, ref.Secondary, ref.Tertiary
	neutral, nv := ref.Neutral, ref.NeutralVariant
	errPal := ref.Error
	return SysTokens{
		Color: SysColor{
			Primary: primary.Tone(80), OnPrimary: primary.Tone(20),
			PrimaryContainer: primary.Tone(30), OnPrimaryContainer: primary.Tone(90),
			Secondary: secondary.Tone(80), OnSecondary: secondary.Tone(20),
			SecondaryContainer: secondary.Tone(30), OnSecondaryContainer: secondary.Tone(90),
			Tertiary: tertiary.Tone(80), OnTertiary: tertiary.Tone(20),
			TertiaryContainer: tertiary.Tone(30), OnTertiaryContainer: tertiary.Tone(90),
			Error: errPal.Tone(80), OnError: errPal.Tone(20),
			ErrorContainer: errPal.Tone(30), OnErrorContainer: errPal.Tone(90),
			Background: neutral.Tone(6), OnBackground: neutral.Tone(90),
			Surface: neutral.Tone(6), OnSurface: neutral.Tone(90),
			SurfaceVariant: nv.Tone(30), OnSurfaceVariant: nv.Tone(80),
			SurfaceDim: neutral.Tone(6), SurfaceBright: neutral.Tone(24),
			SurfaceContainerLowest:  neutral.Tone(4),
			SurfaceContainerLow:     neutral.Tone(10),
			SurfaceContainer:        neutral.Tone(12),
			SurfaceContainerHigh:    neutral.Tone(17),
			SurfaceContainerHighest: neutral.Tone(22),
			InverseSurface:          neutral.Tone(90), InverseOnSurface: neutral.Tone(20),
			InversePrimary: primary.Tone(40),
			Outline:        nv.Tone(60), OutlineVariant: nv.Tone(30),
			Scrim: neutral.Tone(0), Shadow: neutral.Tone(0), SurfaceTint: primary.Tone(80),
			PrimaryFixed: primary.Tone(90), PrimaryFixedDim: primary.Tone(80),
			OnPrimaryFixed: primary.Tone(10), OnPrimaryFixedVariant: primary.Tone(30),
			SecondaryFixed: secondary.Tone(90), SecondaryFixedDim: secondary.Tone(80),
			OnSecondaryFixed: secondary.Tone(10), OnSecondaryFixedVariant: secondary.Tone(30),
			TertiaryFixed: tertiary.Tone(90), TertiaryFixedDim: tertiary.Tone(80),
			OnTertiaryFixed: tertiary.Tone(10), OnTertiaryFixedVariant: tertiary.Tone(30),
		},
		Type: DefaultTypescale(), Shape: DefaultShape(), State: DefaultState(), Motion: DefaultMotion(),
	}
}

// Button comp tokens.
type ButtonVariantTokens struct {
	Container         ColorRef
	Content           ColorRef
	Label             TypeRole
	Shape             CornerShape
	Height            float32
	PaddingHorizontal float32
	WithIconPadding   float32
	IconSize          float32
	IconGap           float32
	OutlineWidth      float32
	OutlineColor      ColorRef
	StateLayer        ColorRef
	DisabledContainer ColorRef
	DisabledContent   ColorRef
	DisabledOutline   ColorRef
	Elevation         int
	HoverElevation    int
	PressedElevation  int
}

// ButtonCompTokens binds all five M3 button variants to sys tokens.
type ButtonCompTokens struct {
	Filled, Tonal, Outlined, Text, Elevated ButtonVariantTokens
}

// IconButtonVariantTokens binds one icon button variant.
type IconButtonVariantTokens struct {
	Container         ColorRef
	Content           ColorRef
	Shape             CornerShape
	Size              float32
	IconSize          float32
	OutlineWidth      float32
	OutlineColor      ColorRef
	StateLayer        ColorRef
	DisabledContainer ColorRef
	DisabledContent   ColorRef
	DisabledOutline   ColorRef
}

// IconButtonCompTokens binds the four M3 icon button variants.
type IconButtonCompTokens struct {
	Standard, Filled, Tonal, Outlined IconButtonVariantTokens
}

// CardVariantTokens binds one M3 card variant.
type CardVariantTokens struct {
	Container         ColorRef
	Content           ColorRef
	Shape             CornerShape
	Padding           float32
	Elevation         int
	HoverElevation    int
	PressedElevation  int
	OutlineWidth      float32
	OutlineColor      ColorRef
	StateLayer        ColorRef
	DisabledContainer ColorRef
	DisabledContent   ColorRef
	DisabledOutline   ColorRef
}

// CardCompTokens binds elevated, filled and outlined cards.
type CardCompTokens struct {
	Elevated, Filled, Outlined CardVariantTokens
}

// TextFieldVariantTokens binds one M3 text field variant.
type TextFieldVariantTokens struct {
	Container              ColorRef
	Content                ColorRef
	Label                  ColorRef
	Placeholder            ColorRef
	Supporting             ColorRef
	Leading                ColorRef
	Trailing               ColorRef
	Caret                  ColorRef
	Selection              ColorRef
	StateLayer             ColorRef
	Outline                ColorRef
	Error                  ColorRef
	DisabledContainer      ColorRef
	DisabledContent        ColorRef
	DisabledLabel          ColorRef
	DisabledOutline        ColorRef
	Shape                  CornerShape
	Height                 float32
	PaddingHorizontal      float32
	PaddingTop             float32
	PaddingBottom          float32
	MultilinePaddingTop    float32
	MultilinePaddingBottom float32
	SupportingGap          float32
	OutlineWidth           float32
	FocusOutlineWidth      float32
	IconSize               float32
	IconInset              float32
	IconGap                float32
	FloatingLabelTop       float32
	MultilineIconTop       float32
	LabelPaddingHorizontal float32
	DefaultRows            int
	InputType              TypeRole
	LabelType              TypeRole
	FloatLabelType         TypeRole
	SupportingType         TypeRole
}

// TextFieldCompTokens binds the filled and outlined text fields.
type TextFieldCompTokens struct {
	Filled, Outlined TextFieldVariantTokens
}

// FocusCompTokens binds the M3 focus indicator.
type FocusCompTokens struct {
	Indicator ColorRef
	Width     float32
	Offset    float32
}

// CompTokens is the M3 component tier: md.comp.*.
type CompTokens struct {
	Button      ButtonCompTokens
	IconButton  IconButtonCompTokens
	Card        CardCompTokens
	TextField   TextFieldCompTokens
	Focus       FocusCompTokens
	TouchTarget float32
}

// DefaultCompTokens returns the baseline M3 component bindings: 40dp
// buttons with 24dp horizontal padding (16dp with an icon, 12dp for text
// buttons), a 48dp minimum touch target, and 56dp text fields. Material 3
// Expressive's smaller containers and tighter padding are a matter of
// editing these Comp tokens; the rest of the hierarchy stays unchanged.
func DefaultCompTokens() CompTokens {
	full, medium, xsmall := CornerFull, CornerMedium, CornerExtraSmall
	transparent := Ref(ColorTransparent)
	disabledContainer := RefAlpha(ColorOnSurface, 0.12)
	disabledOutline := RefAlpha(ColorOnSurface, 0.12)
	disabledContent := RefAlpha(ColorOnSurface, 0.38)

	button := func(container, content, state, outline ColorRef, outlineWidth float32, shape CornerShape, pad, iconPad float32, elevation int) ButtonVariantTokens {
		return ButtonVariantTokens{
			Container: container, Content: content, Label: TypeLabelLarge, Shape: shape,
			Height: 40, PaddingHorizontal: pad, WithIconPadding: iconPad,
			IconSize: 18, IconGap: 8,
			OutlineWidth: outlineWidth, OutlineColor: outline,
			StateLayer: state, DisabledContainer: disabledContainer, DisabledContent: disabledContent,
			DisabledOutline: disabledOutline, Elevation: elevation, HoverElevation: elevation, PressedElevation: elevation,
		}
	}
	filled := button(Ref(ColorPrimary), Ref(ColorOnPrimary), Ref(ColorOnPrimary), transparent, 0, full, 24, 16, 0)
	tonal := button(Ref(ColorSecondaryContainer), Ref(ColorOnSecondaryContainer), Ref(ColorOnSecondaryContainer), transparent, 0, full, 24, 16, 0)
	outlined := button(transparent, Ref(ColorPrimary), Ref(ColorPrimary), Ref(ColorOutline), 1, full, 24, 16, 0)
	outlined.DisabledContainer = transparent
	text := button(transparent, Ref(ColorPrimary), Ref(ColorPrimary), transparent, 0, full, 12, 12, 0)
	text.DisabledContainer = transparent
	elevated := button(Ref(ColorSurfaceContainerLow), Ref(ColorPrimary), Ref(ColorPrimary), transparent, 0, full, 24, 16, 1)
	elevated.HoverElevation, elevated.PressedElevation = 2, 1

	icon := func(container, content, state, outline ColorRef, outlineWidth float32) IconButtonVariantTokens {
		return IconButtonVariantTokens{
			Container: container, Content: content, Shape: full,
			Size: 40, IconSize: 24,
			OutlineWidth: outlineWidth, OutlineColor: outline,
			StateLayer: state, DisabledContainer: disabledContainer,
			DisabledContent: disabledContent, DisabledOutline: disabledOutline,
		}
	}
	iconO := icon(transparent, Ref(ColorOnSurfaceVariant), Ref(ColorOnSurfaceVariant), Ref(ColorOutline), 1)
	iconO.DisabledContainer = transparent
	card := func(container, content, state ColorRef, elevation int, outline ColorRef, outlineWidth float32) CardVariantTokens {
		return CardVariantTokens{
			Container: container, Content: content, Shape: medium, Padding: 16,
			Elevation: elevation, HoverElevation: elevation, PressedElevation: elevation,
			OutlineWidth: outlineWidth, OutlineColor: outline,
			StateLayer: state, DisabledContainer: disabledContainer, DisabledContent: disabledContent,
			DisabledOutline: disabledOutline,
		}
	}
	elevatedCard := card(Ref(ColorSurfaceContainerLow), Ref(ColorOnSurface), Ref(ColorOnSurface), 1, transparent, 0)
	elevatedCard.HoverElevation = 2
	elevatedCard.PressedElevation = 1
	filledCard := card(Ref(ColorSurfaceContainerHighest), Ref(ColorOnSurface), Ref(ColorOnSurface), 0, transparent, 0)
	outlinedCard := card(Ref(ColorSurface), Ref(ColorOnSurface), Ref(ColorOnSurface), 0, Ref(ColorOutlineVariant), 1)

	field := func(container, content, label, supporting, state, outline, disabledContainer, disabledOutline ColorRef, outlineWidth float32, shape CornerShape) TextFieldVariantTokens {
		return TextFieldVariantTokens{
			Container: container, Content: content, Label: label, Placeholder: Ref(ColorOnSurfaceVariant),
			Supporting: supporting, Leading: Ref(ColorOnSurfaceVariant), Trailing: Ref(ColorOnSurfaceVariant),
			Caret: Ref(ColorPrimary), Selection: RefAlpha(ColorPrimary, 0.30), StateLayer: state,
			Outline: outline, Error: Ref(ColorError),
			DisabledContainer: disabledContainer, DisabledContent: disabledContent,
			DisabledLabel: disabledContent, DisabledOutline: disabledOutline,
			Shape: shape, Height: 56, PaddingHorizontal: 16,
			PaddingTop: 24, PaddingBottom: 8,
			MultilinePaddingTop: 24, MultilinePaddingBottom: 16,
			SupportingGap: 4, OutlineWidth: outlineWidth, FocusOutlineWidth: 2,
			IconSize: 24, IconInset: 12, IconGap: 8,
			FloatingLabelTop: 8, MultilineIconTop: 16, LabelPaddingHorizontal: 4, DefaultRows: 3,
			InputType: TypeBodyLarge, LabelType: TypeBodyLarge,
			FloatLabelType: TypeBodySmall, SupportingType: TypeBodySmall,
		}
	}
	filledField := field(
		Ref(ColorSurfaceContainerHighest), Ref(ColorOnSurface), Ref(ColorOnSurfaceVariant),
		Ref(ColorOnSurfaceVariant), Ref(ColorOnSurface), Ref(ColorOnSurfaceVariant),
		RefAlpha(ColorOnSurface, 0.04), RefAlpha(ColorOnSurface, 0.38), 1, xsmall,
	)
	outlinedField := field(
		transparent, Ref(ColorOnSurface), Ref(ColorOnSurfaceVariant),
		Ref(ColorOnSurfaceVariant), Ref(ColorOnSurface), Ref(ColorOutline), transparent,
		disabledOutline, 1, xsmall,
	)
	outlinedField.PaddingTop, outlinedField.PaddingBottom = 16, 16
	outlinedField.MultilinePaddingTop, outlinedField.MultilinePaddingBottom = 16, 16
	return CompTokens{
		Button: ButtonCompTokens{Filled: filled, Tonal: tonal, Outlined: outlined, Text: text, Elevated: elevated},
		IconButton: IconButtonCompTokens{
			Standard: icon(transparent, Ref(ColorOnSurfaceVariant), Ref(ColorOnSurfaceVariant), transparent, 0),
			Filled:   icon(Ref(ColorPrimary), Ref(ColorOnPrimary), Ref(ColorOnPrimary), transparent, 0),
			Tonal:    icon(Ref(ColorSecondaryContainer), Ref(ColorOnSecondaryContainer), Ref(ColorOnSecondaryContainer), transparent, 0),
			Outlined: iconO,
		},
		Card:        CardCompTokens{Elevated: elevatedCard, Filled: filledCard, Outlined: outlinedCard},
		TextField:   TextFieldCompTokens{Filled: filledField, Outlined: outlinedField},
		Focus:       FocusCompTokens{Indicator: Ref(ColorSecondary), Width: 3, Offset: 2},
		TouchTarget: MinTouchTarget,
	}
}

// Scheme is one appearance (light or dark) with all three token tiers.
type Scheme struct {
	Ref  RefPalette
	Sys  SysTokens
	Comp CompTokens
}

// NewLightScheme builds a light Scheme from a reference palette.
func NewLightScheme(ref RefPalette) Scheme {
	return Scheme{Ref: ref, Sys: lightSys(ref), Comp: DefaultCompTokens()}
}

// NewDarkScheme builds a dark Scheme from a reference palette.
func NewDarkScheme(ref RefPalette) Scheme {
	return Scheme{Ref: ref, Sys: darkSys(ref), Comp: DefaultCompTokens()}
}

// Theme carries a light and a dark Scheme; every component takes its token
// bindings from one Theme.
type Theme struct {
	Light Scheme
	Dark  Scheme
}

// DefaultTheme is the Material 3 baseline theme (#6750A4).
var DefaultTheme = NewThemeFromRef(BaselineRef())

// NewTheme derives a dynamic theme from a seed color.
func NewTheme(seed s.Color) *Theme { return NewThemeFromRef(RefFromSeed(seed)) }

// NewThemeFromRef builds a theme from reference palettes.
func NewThemeFromRef(ref RefPalette) *Theme {
	return &Theme{Light: NewLightScheme(ref), Dark: NewDarkScheme(ref)}
}

// Color resolves a sys color role to a LightDark pair following the
// window's light or dark appearance.
func (t *Theme) Color(role ColorRole) s.Color {
	if role == ColorTransparent {
		return s.Transparent
	}
	return s.LightDark(t.Light.Sys.Color.Role(role), t.Dark.Sys.Color.Role(role))
}

// Ref resolves a comp ColorRef to a LightDark color with its alpha.
func (t *Theme) Ref(ref ColorRef) s.Color {
	c := t.Color(ref.Role)
	if ref.Role == ColorTransparent {
		return s.Transparent
	}
	if ref.Alpha > 0 && ref.Alpha < 1 {
		c = c.Alpha(ref.Alpha)
	}
	return c
}

// Shape returns the corner radius of a sys shape token.
func (t *Theme) Shape(shape CornerShape) float32 { return t.Light.Sys.Shape.Radius(shape) }

// Text returns the typescale role.
func (t *Theme) Text(role TypeRole) TextStyle { return t.Light.Sys.Type.Style(role) }

// State returns the state-layer opacity tier.
func (t *Theme) State() SysState { return t.Light.Sys.State }

// Motion returns the M3 motion durations.
func (t *Theme) Motion() SysMotion { return t.Light.Sys.Motion }

func themeOf(t *Theme) *Theme {
	if t == nil {
		return DefaultTheme
	}
	return t
}
