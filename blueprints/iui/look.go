package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
)

// Rebuild recomputes the package-level styles that are built from the color
// tokens and fonts. Components make their styles when called; these are the
// values kept in package variables, so an app that replaces the token values
// (Base100, Primary, FontSans, …) calls Rebuild once afterwards to bring them
// in step.
func Rebuild() {
	EyebrowStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontLabelSize), s.FontWeight(s.Semibold),
		s.LetterSpacing(0.14), s.TextColor(Faint), s.NoWrap(true),
	)
	FieldLabelStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontLabelSize), s.FontWeight(s.Semibold),
		s.LetterSpacing(0.14), s.TextColor(Faint),
	)
	VoiceStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontVoiceSize), s.LineHeight(1.6), s.TextColor(Dim),
	)
	TitleStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontTitleSize), s.FontWeight(s.Bold),
		s.LetterSpacing(-0.24), s.LineHeight(1.15), s.TextColor(BaseContent),
	)
	MonoStyle = s.Of(
		s.Font(FontMono), s.FontSize(FontMachine), s.LetterSpacing(-0.115), s.TextColor(Faint),
	)
	BodyStyle = s.Of(
		s.Font(FontSans), s.FontSize(FontBodySize), s.LineHeight(1.55), s.TextColor(BaseContent),
	)

	PlateStyle = s.Of(s.Radius(RadiusCard), s.Background(Raised))
	WellStyle = s.Of(s.Radius(RadiusCard), s.Background(Base200))
	TintStyle = s.Of(s.Radius(RadiusCard), s.Background(Tint))
	SheetStyle = s.Of(s.Radius(RadiusSheet), s.Overflow(s.Clip))
	HairlineStyle = s.Of(s.BorderWidth(1), s.BorderColor(Line))

	PrimarySoft = Primary.Alpha(0.12)
	ErrorSoft = Error.Alpha(0.08)
	ErrorTint = Error.Alpha(0.12)
	SuccessTint = Success.Alpha(0.12)
	WarningTint = Warning.Alpha(0.12)
	NeutralTint = Base300.Alpha(0.60)
	Base200Soft = Base200.Alpha(0.55)
	Base300Soft = Base300.Alpha(0.70)

	ChipStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6),
		s.Width(s.Fit),
		s.Radius(RadiusCapsule), s.Background(Base200.Alpha(0.70)), s.Padding(4, 10),
		s.Font(FontSans), s.FontSize(FontLabelSize), s.TextColor(Dim), s.NoShrink(true),
		s.Hover(s.Background(Base300), s.TextColor(BaseContent)),
		buttonMotion,
	)
	navTabStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.NoShrink(true),
		s.Padding(6, 10), s.Radius(RadiusControl),
		s.Font(FontSans), s.FontSize(FontLabelSize), s.FontWeight(s.Medium),
		s.LetterSpacing(0.22), s.LineHeight(1.3), s.NoWrap(true),
		s.Background(s.Transparent), s.TextColor(Faint),
		s.Hover(s.Background(Base200.Alpha(0.70)), s.TextColor(Dim)),
		buttonMotion,
	)
	navTabActiveStyle = s.Of(
		s.Background(Base300.Alpha(0.80)), s.TextColor(BaseContent),
	)
	menuRowStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		s.Padding(6, 10), s.Radius(RadiusControl),
		s.Font(FontSans), s.FontSize(12), s.TextColor(Dim),
		s.Background(s.Transparent),
		s.Hover(s.Background(Base300), s.TextColor(BaseContent)),
		s.Focused(s.Background(Base300), s.TextColor(BaseContent)),
		s.Checked(s.TextColor(BaseContent), s.FontWeight(s.Semibold)),
		buttonMotion,
	)
	PillStyle = s.Of(
		s.Radius(RadiusCapsule), s.Background(FrameBg),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Spread: -6, Color: s.RGBA(0, 0, 0, 0.35)}),
	)
}
