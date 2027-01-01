package iui

import (
	"math"
	"sort"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// The IslandUI colours above are the stock console palette. NewTheme derives
// a theme from a seed colour the way Flutter's ColorScheme.fromSeed does:
// Material 3's tonal palette system builds six tone ramps (0..100) from the
// seed's hue, and the light and dark schemes assign semantic roles from those
// ramps. Surfaces stay neutral with a breath of the seed's hue, while primary,
// secondary and tertiary carry the colour. ApplyTheme installs the tokens and
// the window shows the matching ui.Theme pair from Theme.UIThemes.
//
//	c := ui.Current()
//	theme := iui.NewTheme(seed)
//	iui.ApplyTheme(theme)
//	c.SetThemes(theme.UIThemes())

// TonalPalette is one Material 3 reference palette: a ramp of tones 0
// (black) to 100 (white), generated in Oklch so tone follows perceived
// lightness and chroma tapers toward the ends of the ramp.
type TonalPalette struct {
	tones [101]s.Color
}

// Tone returns the colour at tone t, clamped to 0..100.
func (p TonalPalette) Tone(t int) s.Color {
	if t < 0 {
		t = 0
	} else if t > 100 {
		t = 100
	}
	return p.tones[t]
}

func oklchPalette(hue, chroma float32) TonalPalette {
	var p TonalPalette
	for tone := range 101 {
		switch tone {
		case 0:
			p.tones[tone] = s.RGB(0, 0, 0)
			continue
		case 100:
			p.tones[tone] = s.RGB(255, 255, 255)
			continue
		}
		l := toneLightness(tone)
		// Keep chroma through the midtones and taper it toward the very
		// dark and light ends so every tone stays inside sRGB.
		falloff := float32(1 - math.Pow(math.Abs(float64(2*float32(tone)/100-1)), 2.4)*0.72)
		p.tones[tone] = s.Oklch(l, chroma*falloff, hue).SRGB()
	}
	return p
}

// toneLightness maps Material 3's tone (CIELAB L*, 0..100) to Oklch
// lightness, which is the cube root of relative luminance: tone 10 is a
// dark grey (#1a1819), not near black.
func toneLightness(tone int) float32 {
	t := float64(tone)
	var y float64
	if t > 8 {
		y = math.Pow((t+16)/116, 3)
	} else {
		y = t / 903.3
	}
	return float32(math.Cbrt(y))
}

// RefPalette is the Material 3 reference tier for a seed: the six tonal
// palettes every colour role is drawn from.
type RefPalette struct {
	Primary, Secondary, Tertiary TonalPalette
	Neutral, NeutralVariant      TonalPalette
	Error                        TonalPalette
}

// materialError is Material 3's fixed error palette.
func materialError() TonalPalette {
	return paletteFromStops(map[int]s.Color{
		0:   s.Hex("#000000"),
		10:  s.Hex("#410e0b"),
		20:  s.Hex("#601410"),
		30:  s.Hex("#8c1d18"),
		40:  s.Hex("#b3261e"),
		50:  s.Hex("#dc362e"),
		60:  s.Hex("#e46962"),
		70:  s.Hex("#ec928e"),
		80:  s.Hex("#f2b8b5"),
		90:  s.Hex("#f9dedc"),
		95:  s.Hex("#fceeee"),
		99:  s.Hex("#fffbf9"),
		100: s.Hex("#ffffff"),
	})
}

// paletteFromStops interpolates a palette from Material's published stops.
func paletteFromStops(stops map[int]s.Color) TonalPalette {
	keys := make([]int, 0, len(stops))
	for k := range stops {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	var p TonalPalette
	for tone := range 101 {
		lo, hi := keys[0], keys[len(keys)-1]
		for i := range len(keys) - 1 {
			if keys[i] <= tone && tone <= keys[i+1] {
				lo, hi = keys[i], keys[i+1]
				break
			}
		}
		switch {
		case lo == hi || tone == lo:
			p.tones[tone] = stops[lo]
		case tone == hi:
			p.tones[tone] = stops[hi]
		default:
			t := float32(tone-lo) / float32(hi-lo)
			p.tones[tone] = stops[lo].Mix(stops[hi], t)
		}
	}
	return p
}

// RefFromSeed derives the Material 3 tonal palettes from a seed colour. The
// chroma budgets are Flutter's default "tonal spot" scheme: the seed supplies
// the hue, primary carries 0.13 Oklch chroma, secondary 0.05, tertiary 0.085
// at a hue 60 degrees around the wheel, and the neutral ramps keep only a
// tint (0.006 and 0.02) so surfaces stay quiet. A grey seed yields a
// monochrome scheme; error stays Material's fixed palette.
func RefFromSeed(seed s.Color) RefPalette {
	if !seed.IsSet() {
		seed = s.Hex("#515b92")
	}
	hue, seedChroma := seedHueChroma(seed)
	mono := seedChroma < 0.02
	primaryChroma, secondaryChroma, tertiaryChroma := float32(0.13), float32(0.05), float32(0.085)
	neutralChroma, neutralVariantChroma := float32(0.006), float32(0.02)
	if mono {
		primaryChroma, secondaryChroma, tertiaryChroma = 0, 0, 0
		neutralChroma, neutralVariantChroma = 0, 0
	}
	return RefPalette{
		Primary:        oklchPalette(hue, primaryChroma),
		Secondary:      oklchPalette(hue, secondaryChroma),
		Tertiary:       oklchPalette(hue+60, tertiaryChroma),
		Neutral:        oklchPalette(hue, neutralChroma),
		NeutralVariant: oklchPalette(hue, neutralVariantChroma),
		Error:          materialError(),
	}
}

// seedHueChroma returns the Oklch hue (degrees) and chroma of a colour.
func seedHueChroma(c s.Color) (hue, chroma float32) {
	l := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.04045 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	r, g, b := l(c.R), l(c.G), l(c.B)
	lr := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	lg := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	lb := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	a := 1.9779984951*lr - 2.4285922050*lg + 0.4505937099*lb
	b2 := 0.0259040371*lr + 0.7827717662*lg - 0.8086757660*lb
	chroma = float32(math.Hypot(a, b2))
	deg := math.Atan2(b2, a) * 180 / math.Pi
	if deg < 0 {
		deg += 360
	}
	return float32(deg), chroma
}

// Scheme is one appearance's Material 3 colour roles.
type Scheme struct {
	Primary, OnPrimary                       s.Color
	PrimaryContainer, OnPrimaryContainer     s.Color
	Secondary, OnSecondary                   s.Color
	SecondaryContainer, OnSecondaryContainer s.Color
	Tertiary, OnTertiary                     s.Color
	TertiaryContainer, OnTertiaryContainer   s.Color
	Error, OnError                           s.Color
	ErrorContainer, OnErrorContainer         s.Color

	Background, OnBackground s.Color
	Surface, OnSurface       s.Color
	SurfaceVariant           s.Color
	OnSurfaceVariant         s.Color
	SurfaceContainerLowest   s.Color
	SurfaceContainerLow      s.Color
	SurfaceContainer         s.Color
	SurfaceContainerHigh     s.Color
	SurfaceContainerHighest  s.Color
	InverseSurface           s.Color
	InverseOnSurface         s.Color
	InversePrimary           s.Color
	Outline                  s.Color
	OutlineVariant           s.Color
	Scrim                    s.Color
}

// LightScheme assigns the Material 3 light colour roles from a palette.
func LightScheme(ref RefPalette) Scheme {
	return scheme(ref, false)
}

// DarkScheme assigns the Material 3 dark colour roles from a palette.
func DarkScheme(ref RefPalette) Scheme {
	return scheme(ref, true)
}

func scheme(ref RefPalette, dark bool) Scheme {
	p, sec, ter, n, nv, errPal := ref.Primary, ref.Secondary, ref.Tertiary, ref.Neutral, ref.NeutralVariant, ref.Error
	if dark {
		return Scheme{
			Primary: p.Tone(80), OnPrimary: p.Tone(20),
			PrimaryContainer: p.Tone(30), OnPrimaryContainer: p.Tone(90),
			Secondary: sec.Tone(80), OnSecondary: sec.Tone(20),
			SecondaryContainer: sec.Tone(30), OnSecondaryContainer: sec.Tone(90),
			Tertiary: ter.Tone(80), OnTertiary: ter.Tone(20),
			TertiaryContainer: ter.Tone(30), OnTertiaryContainer: ter.Tone(90),
			Error: errPal.Tone(80), OnError: errPal.Tone(20),
			ErrorContainer: errPal.Tone(30), OnErrorContainer: errPal.Tone(90),
			Background: n.Tone(6), OnBackground: n.Tone(90),
			Surface: n.Tone(6), OnSurface: n.Tone(90),
			SurfaceVariant: nv.Tone(30), OnSurfaceVariant: nv.Tone(80),
			SurfaceContainerLowest: n.Tone(4), SurfaceContainerLow: n.Tone(10),
			SurfaceContainer: n.Tone(12), SurfaceContainerHigh: n.Tone(17),
			SurfaceContainerHighest: n.Tone(22),
			InverseSurface:          n.Tone(90), InverseOnSurface: n.Tone(20),
			InversePrimary: p.Tone(40),
			Outline:        nv.Tone(60), OutlineVariant: nv.Tone(30),
			Scrim: n.Tone(0),
		}
	}
	return Scheme{
		Primary: p.Tone(40), OnPrimary: p.Tone(100),
		PrimaryContainer: p.Tone(90), OnPrimaryContainer: p.Tone(10),
		Secondary: sec.Tone(40), OnSecondary: sec.Tone(100),
		SecondaryContainer: sec.Tone(90), OnSecondaryContainer: sec.Tone(10),
		Tertiary: ter.Tone(40), OnTertiary: ter.Tone(100),
		TertiaryContainer: ter.Tone(90), OnTertiaryContainer: ter.Tone(10),
		Error: errPal.Tone(40), OnError: errPal.Tone(100),
		ErrorContainer: errPal.Tone(90), OnErrorContainer: errPal.Tone(10),
		Background: n.Tone(98), OnBackground: n.Tone(10),
		Surface: n.Tone(98), OnSurface: n.Tone(10),
		SurfaceVariant: nv.Tone(90), OnSurfaceVariant: nv.Tone(30),
		SurfaceContainerLowest: n.Tone(100), SurfaceContainerLow: n.Tone(96),
		SurfaceContainer: n.Tone(94), SurfaceContainerHigh: n.Tone(92),
		SurfaceContainerHighest: n.Tone(90),
		InverseSurface:          n.Tone(20), InverseOnSurface: n.Tone(95),
		InversePrimary: p.Tone(80),
		Outline:        nv.Tone(50), OutlineVariant: nv.Tone(80),
		Scrim: n.Tone(0),
	}
}

// Theme is an IslandUI theme generated from a seed: the reference palettes,
// the light and dark Material 3 schemes, and the IslandUI tokens derived
// from them.
type Theme struct {
	Ref         RefPalette
	Light, Dark Scheme
}

// NewTheme derives an IslandUI theme from a seed colour with the Material 3
// tonal palette system (see RefFromSeed). A neutral seed yields a
// monochrome theme.
func NewTheme(seed s.Color) *Theme {
	ref := RefFromSeed(seed)
	return &Theme{Ref: ref, Light: LightScheme(ref), Dark: DarkScheme(ref)}
}

// tokens is the set of colour tokens of the IslandUI blueprint.
type tokenSet struct {
	base100, base200, base300, baseContent, dim, faint, line, lineSoft s.Color
	primary, primaryContent, primaryContainer, primaryContainerContent s.Color
	secondary, secondaryContent                                        s.Color
	secondaryContainer, secondaryContainerContent                      s.Color
	accent, accentContent                                              s.Color
	neutral, neutralContent                                            s.Color
	info, infoContent, success, successContent                         s.Color
	warning, warningContent, err, errContent                           s.Color
	fieldFill, fieldFillHover, fieldFillFocus, fieldLine               s.Color
	raised, raisedHover, tint, frameBg                                 s.Color
	chatCanvasBg, chatBubbleBg, chatBubbleOwnBg, chatBubbleOwnInk      s.Color
	chatQuoteWash                                                      s.Color
	cardBg, cardBgHover, pillBg                                        s.Color
	railActiveBg, railActiveInk, railActiveGlyph, railInk              s.Color
	fabBg, fabInk, eventBg, eventInk                                   s.Color
	online                                                             s.Color
}

var stockTokens tokenSet

func init() {
	stockTokens = tokenSet{
		base100: Base100, base200: Base200, base300: Base300,
		baseContent: BaseContent, dim: Dim, faint: Faint,
		line: Line, lineSoft: LineSoft,
		primary: Primary, primaryContent: PrimaryContent,
		primaryContainer: PrimaryContainer, primaryContainerContent: PrimaryContainerContent,
		secondary: Secondary, secondaryContent: SecondaryContent,
		secondaryContainer: SecondaryContainer, secondaryContainerContent: SecondaryContainerContent,
		accent: Accent, accentContent: AccentContent,
		neutral: Neutral, neutralContent: NeutralContent,
		info: Info, infoContent: InfoContent,
		success: Success, successContent: SuccessContent,
		warning: Warning, warningContent: WarningContent,
		err: Error, errContent: ErrorContent,
		fieldFill: FieldFill, fieldFillHover: FieldFillHover,
		fieldFillFocus: FieldFillFocus, fieldLine: FieldLine,
		raised: Raised, raisedHover: RaisedHover, tint: Tint, frameBg: FrameBg,
		chatCanvasBg: ChatCanvasBg, chatBubbleBg: ChatBubbleBg,
		chatBubbleOwnBg: ChatBubbleOwnBg, chatBubbleOwnInk: ChatBubbleOwnInk,
		chatQuoteWash: ChatQuoteWash,
		cardBg:        CardBg, cardBgHover: CardBgHover, pillBg: PillBg,
		railActiveBg: RailActiveBg, railActiveInk: RailActiveInk,
		railActiveGlyph: RailActiveGlyph, railInk: RailInk,
		fabBg: FabBg, fabInk: FabInk,
		eventBg: EventBg, eventInk: EventInk, online: Online,
	}
}

// tokens maps the generated schemes onto the blueprint's colour tokens: M3
// surface roles become the neutral Base/Field/Card/Rail fills, primary and
// tertiary carry the accent, and the error palette replaces Error.
func (t *Theme) tokens() tokenSet {
	l, d := t.Light, t.Dark
	pair := func(light, dark s.Color) s.Color { return s.LightDark(light, dark) }
	// Semantic success, warning and info stay fixed so they read the same in
	// any seed's theme; error follows the generated error palette.
	return tokenSet{
		base100:     pair(l.Background, d.Background),
		base200:     pair(l.SurfaceContainerLow, d.SurfaceContainerLow),
		base300:     pair(l.SurfaceContainerHighest, d.SurfaceContainerHighest),
		baseContent: pair(l.OnSurface, d.OnSurface),
		dim:         pair(l.OnSurfaceVariant, d.OnSurfaceVariant),
		faint:       pair(t.Ref.NeutralVariant.Tone(40), t.Ref.NeutralVariant.Tone(70)),
		line:        pair(l.OutlineVariant, d.OutlineVariant),
		lineSoft:    pair(t.Ref.NeutralVariant.Tone(90), t.Ref.NeutralVariant.Tone(22)),

		primary: pair(l.Primary, d.Primary), primaryContent: pair(l.OnPrimary, d.OnPrimary),
		primaryContainer:          pair(l.PrimaryContainer, d.PrimaryContainer),
		primaryContainerContent:   pair(l.OnPrimaryContainer, d.OnPrimaryContainer),
		secondary:                 pair(l.Secondary, d.Secondary),
		secondaryContent:          pair(l.OnSecondary, d.OnSecondary),
		secondaryContainer:        pair(l.SecondaryContainer, d.SecondaryContainer),
		secondaryContainerContent: pair(l.OnSecondaryContainer, d.OnSecondaryContainer),
		accent:                    pair(l.Tertiary, d.Tertiary),
		accentContent:             pair(l.OnTertiary, d.OnTertiary),
		neutral:                   pair(l.SurfaceContainerHighest, d.SurfaceContainerHighest),
		neutralContent:            pair(t.Ref.Neutral.Tone(20), t.Ref.Neutral.Tone(85)),
		info:                      stockTokens.info, infoContent: stockTokens.infoContent,
		success: stockTokens.success, successContent: stockTokens.successContent,
		warning: stockTokens.warning, warningContent: stockTokens.warningContent,
		err: pair(l.Error, d.Error), errContent: pair(l.OnError, d.OnError),

		fieldFill:      pair(t.Ref.Neutral.Tone(91), d.SurfaceContainerHigh),
		fieldFillHover: pair(t.Ref.Neutral.Tone(88), t.Ref.Neutral.Tone(20)),
		fieldFillFocus: pair(t.Ref.Neutral.Tone(85), d.SurfaceContainerHighest),
		fieldLine:      pair(l.OutlineVariant, d.OutlineVariant),
		raised:         pair(l.SurfaceContainer, t.Ref.Neutral.Tone(16)),
		raisedHover:    pair(l.SurfaceContainerHigh, t.Ref.Neutral.Tone(20)),
		tint:           pair(l.PrimaryContainer, d.PrimaryContainer),
		frameBg:        pair(l.SurfaceContainerLow, d.SurfaceContainer),

		chatCanvasBg:     pair(t.Ref.Neutral.Tone(100), t.Ref.Neutral.Tone(4)),
		chatBubbleBg:     pair(t.Ref.Neutral.Tone(94), t.Ref.Neutral.Tone(17)),
		chatBubbleOwnBg:  pair(l.PrimaryContainer, d.PrimaryContainer),
		chatBubbleOwnInk: pair(l.OnPrimaryContainer, d.OnPrimaryContainer),
		chatQuoteWash:    pair(l.OnSurface.Alpha(0.05), d.OnSurface.Alpha(0.05)),
		cardBg:           pair(t.Ref.Neutral.Tone(94), d.SurfaceContainer),
		cardBgHover:      pair(l.SurfaceContainerHigh, d.SurfaceContainerHigh),
		pillBg:           pair(t.Ref.Neutral.Tone(92), d.SurfaceContainerHighest),
		railActiveBg:     pair(l.PrimaryContainer, d.PrimaryContainer),
		railActiveInk:    pair(l.Primary, d.Primary),
		railActiveGlyph:  pair(l.OnPrimary, d.OnPrimary),
		railInk:          pair(t.Ref.NeutralVariant.Tone(40), t.Ref.NeutralVariant.Tone(70)),
		fabBg:            pair(l.Primary, d.Primary),
		fabInk:           pair(l.OnPrimary, d.OnPrimary),
		eventBg:          pair(l.TertiaryContainer, d.TertiaryContainer),
		eventInk:         pair(l.OnTertiaryContainer, d.OnTertiaryContainer),
		online:           stockTokens.online,
	}
}

// ApplyTheme installs t's colour tokens as the blueprint's package tokens
// and rebuilds the styles built from them. Components created afterwards
// take the new colours; pass nil to restore the stock console palette.
// A window's ui.Theme pair comes from Theme.UIThemes.
func ApplyTheme(t *Theme) {
	tok := stockTokens
	if t != nil {
		tok = t.tokens()
	}
	Base100, Base200, Base300 = tok.base100, tok.base200, tok.base300
	BaseContent, Dim, Faint = tok.baseContent, tok.dim, tok.faint
	Line, LineSoft = tok.line, tok.lineSoft
	Primary, PrimaryContent = tok.primary, tok.primaryContent
	PrimaryContainer, PrimaryContainerContent = tok.primaryContainer, tok.primaryContainerContent
	Secondary, SecondaryContent = tok.secondary, tok.secondaryContent
	SecondaryContainer, SecondaryContainerContent = tok.secondaryContainer, tok.secondaryContainerContent
	Accent, AccentContent = tok.accent, tok.accentContent
	Neutral, NeutralContent = tok.neutral, tok.neutralContent
	Info, InfoContent = tok.info, tok.infoContent
	Success, SuccessContent = tok.success, tok.successContent
	Warning, WarningContent = tok.warning, tok.warningContent
	Error, ErrorContent = tok.err, tok.errContent
	FieldFill, FieldFillHover, FieldFillFocus, FieldLine = tok.fieldFill, tok.fieldFillHover, tok.fieldFillFocus, tok.fieldLine
	Raised, RaisedHover, Tint, FrameBg = tok.raised, tok.raisedHover, tok.tint, tok.frameBg
	ChatCanvasBg, ChatBubbleBg = tok.chatCanvasBg, tok.chatBubbleBg
	ChatBubbleOwnBg, ChatBubbleOwnInk = tok.chatBubbleOwnBg, tok.chatBubbleOwnInk
	ChatQuoteWash = tok.chatQuoteWash
	CardBg, CardBgHover, PillBg = tok.cardBg, tok.cardBgHover, tok.pillBg
	RailActiveBg, RailActiveInk = tok.railActiveBg, tok.railActiveInk
	RailActiveGlyph, RailInk = tok.railActiveGlyph, tok.railInk
	FabBg, FabInk = tok.fabBg, tok.fabInk
	EventBg, EventInk, Online = tok.eventBg, tok.eventInk, tok.online
	Rebuild()
}

// UIThemes returns the window ui.Theme pair matching t: the M3 roles mapped
// to the window's palette, with the IslandUI metrics of LightTheme and
// DarkTheme.
func (t *Theme) UIThemes() (light, dark *ui.Theme) {
	light = t.uiTheme(false)
	dark = t.uiTheme(true)
	return light, dark
}

func (t *Theme) uiTheme(dark bool) *ui.Theme {
	var theme *ui.Theme
	c := t.Light
	primary, hover, pressed := t.Ref.Primary.Tone(40), t.Ref.Primary.Tone(30), t.Ref.Primary.Tone(20)
	if dark {
		theme = DarkTheme()
		c = t.Dark
		primary, hover, pressed = t.Ref.Primary.Tone(80), t.Ref.Primary.Tone(90), t.Ref.Primary.Tone(70)
	} else {
		theme = LightTheme()
	}
	theme.Background = c.Background
	theme.Surface = c.SurfaceContainer
	theme.SurfaceHover = c.SurfaceContainerHigh
	theme.SurfacePressed = c.SurfaceContainerHighest
	theme.Border = c.OutlineVariant
	theme.BorderStrong = c.Outline
	theme.Text = c.OnSurface
	theme.TextMuted = c.OnSurfaceVariant
	theme.Accent = primary
	theme.AccentHover = hover
	theme.AccentPressed = pressed
	theme.AccentText = c.OnPrimary
	theme.InactiveAccent = c.Outline
	theme.Danger = c.Error
	theme.Selection = c.Primary.Alpha(0.30)
	theme.Focus = c.Primary
	theme.Scrollbar = c.OnSurfaceVariant.Alpha(0.35)
	theme.Inverse = c.InverseSurface
	theme.InverseText = c.InverseOnSurface
	theme.MenuHighlight = c.SurfaceContainerHigh
	theme.MenuHighlightText = c.OnSurface
	return theme
}
