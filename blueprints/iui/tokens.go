// Package iui is the Island UI blueprint for IUF's native UI.
//
// It provides the styled components of the Solar Network console design
// system (see the IslandUI guidelines) built only on ui's headless elements
// and bases: components here never call ui's styled widgets. Frame and
// TitleBar build the Solian window frame and its icon rail or bottom
// navigation; FadeEdges, ScrollView, HScroll and RefreshableView give scroll
// containers the IslandUI edge fades, hover chevrons, pull-to-refresh and
// scroll-edge reveal. Icons come from
// Google's Material Symbols (icons/material/LICENSE).
//
// Colours are style.LightDark pairs, so every component follows the window's
// light or dark appearance without bindings. Apply LightTheme or DarkTheme
// to a window with Context.SetThemes when the built-in bases' focus rings,
// selections and scrollbars should follow the same palette:
//
//	c := ui.Current()
//	c.SetThemes(iui.LightTheme(), iui.DarkTheme())
package iui

import s "src.solsynth.dev/islandui/iuf/style"

// Colour tokens, from the IslandUI theme (console dark and console-light).
var (
	// Surfaces and text.
	Base100     = s.LightDark(s.Hex("#faf7f9"), s.Hex("#171618"))
	Base200     = s.LightDark(s.Hex("#f6f2f6"), s.Hex("#1d1d20"))
	Base300     = s.LightDark(s.Hex("#e4e1e5"), s.Hex("#2e2e31"))
	BaseContent = s.LightDark(s.Hex("#1f1f22"), s.Hex("#edeaee"))
	Dim         = s.LightDark(s.Hex("#4b4b4f"), s.Hex("#c8c5ca"))
	Faint       = s.LightDark(s.Hex("#636367"), s.Hex("#97959b"))
	Line        = s.LightDark(s.Hex("#d3d1d5"), s.Hex("#4b4b4f"))
	LineSoft    = s.LightDark(s.Hex("#e9e6ea"), s.Hex("#2a2a2d"))

	// Signal, semantic and privilege colours.
	Primary        = s.LightDark(s.Hex("#515b92"), s.Hex("#bac3ff"))
	PrimaryContent = s.LightDark(s.Hex("#ffffff"), s.Hex("#222c61"))
	// PrimaryContainer is the tonal primary fill, as Material's role of the
	// same name for the indigo seed Solian uses: its fallback avatars and
	// other soft primary marks sit on it.
	PrimaryContainer          = s.LightDark(s.Hex("#dee0ff"), s.Hex("#394379"))
	PrimaryContainerContent   = s.LightDark(s.Hex("#394379"), s.Hex("#dee0ff"))
	Secondary                 = s.LightDark(s.Hex("#5b5d72"), s.Hex("#c3c5dd"))
	SecondaryContent          = s.LightDark(s.Hex("#ffffff"), s.Hex("#2d2f42"))
	SecondaryContainer        = s.LightDark(s.Hex("#dfe1f9"), s.Hex("#404257"))
	SecondaryContainerContent = s.LightDark(s.Hex("#181a2c"), s.Hex("#dfe1f9"))
	Accent                    = s.LightDark(s.Hex("#6d5966"), s.Hex("#d9bfcf"))
	AccentContent             = s.LightDark(s.Hex("#ffffff"), s.Hex("#3a2b35"))
	Neutral                   = s.LightDark(s.Hex("#e4e1e5"), s.Hex("#242326"))
	NeutralContent            = s.LightDark(s.Hex("#2a2a2d"), s.Hex("#c8c5ca"))
	Info                      = s.LightDark(s.Hex("#2d5f79"), s.Hex("#a1cce8"))
	InfoContent               = s.LightDark(s.Hex("#ffffff"), s.Hex("#171618"))
	Success                   = s.LightDark(s.Hex("#315936"), s.Hex("#a8d1a8"))
	SuccessContent            = s.LightDark(s.Hex("#ffffff"), s.Hex("#171618"))
	Warning                   = s.LightDark(s.Hex("#6f4800"), s.Hex("#fdba55"))
	WarningContent            = s.LightDark(s.Hex("#ffffff"), s.Hex("#171618"))
	Error                     = s.LightDark(s.Hex("#9f352d"), s.Hex("#ffb4ab"))
	ErrorContent              = s.LightDark(s.Hex("#ffffff"), s.Hex("#171618"))

	// Field and card tones. FieldFill steps a tone below CardBg in both
	// themes so a field reads on a card; in light it must clear CardBg's
	// #efebf0, not match it.
	FieldFill      = s.LightDark(s.Hex("#e4dfe7"), s.Hex("#232326"))
	FieldFillHover = s.LightDark(s.Hex("#ded8e2"), s.Hex("#28282c"))
	FieldFillFocus = s.LightDark(s.Hex("#d8d1dd"), s.Hex("#2d2d32"))
	FieldLine      = s.LightDark(s.Hex("#cbc5cc"), s.Hex("#3c3c40"))
	Raised         = s.LightDark(s.Hex("#efebf0"), s.Hex("#232326"))
	RaisedHover    = s.LightDark(s.Hex("#e9e4eb"), s.Hex("#2a2a2e"))
	Tint           = s.LightDark(s.Hex("#e8e9f5"), s.Hex("#262833"))

	// Window frame and feed tones, from the Solian desktop frame: the shell
	// (title bar and navigation) is one step lighter than the page, and feed
	// cards step up from the page in turn.
	FrameBg           = s.LightDark(s.Hex("#f6f2f6"), s.Hex("#262528"))
	ChatCanvasBg      = s.LightDark(s.Hex("#ffffff"), s.Hex("#111114"))
	ChatBubbleBg      = s.LightDark(s.Hex("#efebf2"), s.Hex("#27272c"))
	ChatBubbleOwnBg   = PrimaryContainer.Alpha(0.72)
	ChatBubbleOwnInk  = PrimaryContainerContent
	ChatBubbleFlashBg = Primary.Alpha(0.38)
	ChatQuoteWash     = BaseContent.Alpha(0.05)
	CardBg            = s.LightDark(s.Hex("#efebf0"), s.Hex("#1b1b1e"))
	CardBgHover       = s.LightDark(s.Hex("#e9e4eb"), s.Hex("#232327"))
	PillBg            = s.LightDark(s.Hex("#e9e6ea"), s.Hex("#343437"))
	RailActiveBg      = s.LightDark(s.Hex("#e8e9f5"), s.Hex("#444658"))
	RailActiveInk     = s.LightDark(s.Hex("#515b92"), s.Hex("#e0e1f9"))
	RailActiveGlyph   = s.LightDark(s.Hex("#ffffff"), s.Hex("#262528"))
	RailInk           = s.LightDark(s.Hex("#636367"), s.Hex("#a6a3a9"))
	FabBg             = s.LightDark(s.Hex("#515b92"), s.Hex("#394379"))
	FabInk            = s.LightDark(s.Hex("#ffffff"), s.Hex("#dee0ff"))
	EventBg           = s.LightDark(s.Hex("#efe4ea"), s.Hex("#4f354a"))
	EventInk          = s.LightDark(s.Hex("#5d3a52"), s.Hex("#ffd8f1"))
	Online            = s.LightDark(s.Hex("#3f9a4f"), s.Hex("#5ecf6e"))

	// Media viewer chrome, from Solian's MediaChromeTokens: a near-black
	// stage, translucent dark controls and light ink, in both themes.
	MediaStageBg      = s.Hex("#09090b")
	MediaChromeBg     = s.RGBA(20, 20, 24, 0.74)
	MediaChromeSelect = s.RGBA(255, 255, 255, 0.21)
	MediaChromeLine   = s.RGBA(255, 255, 255, 0.12)
	MediaChromeFg     = s.Hex("#f8f8fa")
	MediaChromeMuted  = s.RGBA(248, 248, 250, 0.72)
)

// Corner radii, from Solian's radius scale.
const (
	RadiusMark     float32 = 8
	RadiusChip     float32 = 12
	RadiusInput    float32 = 16
	RadiusControl  float32 = 16
	RadiusCard     float32 = 20
	RadiusSheet    float32 = 28
	RadiusCapsule  float32 = 999
	SpaceUnit      float32 = 4
	SpacePage      float32 = 20
	SpacePageWide  float32 = 32
	SpaceSection   float32 = 24
	SpaceCard      float32 = 20
	SpaceField     float32 = 12
	FontBodySize   float32 = 13.5
	FontVoiceSize  float32 = 14
	FontLabelSize  float32 = 11
	FontTitleSize  float32 = 24
	FontMachine    float32 = 11.5
	FocusRingWidth float32 = 2
	// CaretWidth is how wide the caret of IUI text fields is, in DIPs.
	CaretWidth float32 = 2

	// Frame geometry: the title bar's height, the icon rail's width next to
	// it, the radius where the page panel meets the frame, and the height
	// of a split pill header band: the 12 DIP top gutter, the 48 DIP
	// capsules and their 4 DIP foot, above the scrolling content.
	TitleBarHeight float32 = 32
	RailWidth      float32 = 80
	PageRadius     float32 = 16
	HeaderHeight   float32 = 64
)

// Fonts and type roles. FontSans and FontMono are variables so an app can
// supply its own families before calling Rebuild.
var (
	FontSans = "Nunito, Noto Sans SC, sans-serif"
	FontMono = "IBM Plex Mono, monospace"
)

// Type roles from the IslandUI guideline.
var (
	// EyebrowStyle is a small uppercase section label: 11 px, semibold,
	// tracked, faint.
	EyebrowStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontLabelSize), s.FontWeight(s.Semibold),
		s.LetterSpacing(0.14), s.TextColor(Faint), s.NoWrap(true),
	)
	// FieldLabelStyle is a caption above a group of fields.
	FieldLabelStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontLabelSize), s.FontWeight(s.Semibold),
		s.LetterSpacing(0.14), s.TextColor(Faint),
	)
	// VoiceStyle is human explanation: 14 px, relaxed leading, dim.
	VoiceStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontVoiceSize), s.LineHeight(1.6), s.TextColor(Dim),
	)
	// TitleStyle is the page title: bold, tight tracking.
	TitleStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontTitleSize), s.FontWeight(s.Bold),
		s.LetterSpacing(-0.24), s.LineHeight(1.15), s.TextColor(BaseContent),
	)
	// MonoStyle is reserved for machine strings checked character by character.
	MonoStyle = s.Of(
		s.Font(FontMono), s.FontSize(FontMachine), s.LetterSpacing(-0.115), s.TextColor(Faint),
	)
	// BodyStyle is the body text role.
	BodyStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontBodySize), s.LineHeight(1.55), s.TextColor(BaseContent),
	)
)

// Surface styles.
var (
	// PlateStyle is a raised group surface: card radius, raised stock, no border.
	PlateStyle = s.Of(s.Radius(RadiusCard), s.Background(Raised))
	// WellStyle is a block nested inside a plate.
	WellStyle = s.Of(s.Radius(RadiusCard), s.Background(Base200))
	// TintStyle is the one brand-tinted surface, for something asking to be noticed.
	TintStyle = s.Of(s.Radius(RadiusCard), s.Background(Tint))
	// SheetStyle is the sheet corner for dialogs and overflow-hidden panels.
	SheetStyle = s.Of(s.Radius(RadiusSheet), s.Overflow(s.Clip))
	// HairlineStyle is kept for compatibility and draws no border.
	HairlineStyle = s.Of()
)

// Alpha tints used for tonal fills. They compose with LightDark pairs.
var (
	PrimarySoft = Primary.Alpha(0.12)
	ErrorSoft   = Error.Alpha(0.08)
	ErrorTint   = Error.Alpha(0.12)
	SuccessTint = Success.Alpha(0.12)
	WarningTint = Warning.Alpha(0.12)
	NeutralTint = Base300.Alpha(0.60)
	Base200Soft = Base200.Alpha(0.55)
	Base300Soft = Base300.Alpha(0.70)
)
