package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// Tone is the semantic state of a note, panel or action.
type Tone uint8

const (
	ToneNeutral Tone = iota
	TonePrimary
	ToneDanger
	ToneSuccess
	ToneWarning
	ToneInfo
)

func (t Tone) color() s.Color {
	switch t {
	case TonePrimary:
		return Primary
	case ToneDanger:
		return Error
	case ToneSuccess:
		return Success
	case ToneWarning:
		return Warning
	case ToneInfo:
		return Info
	default:
		return Dim
	}
}

func (t Tone) onColor() s.Color {
	switch t {
	case TonePrimary:
		return PrimaryContent
	case ToneDanger:
		return ErrorContent
	case ToneSuccess:
		return SuccessContent
	case ToneWarning:
		return WarningContent
	case ToneInfo:
		return InfoContent
	default:
		return BaseContent
	}
}

func (t Tone) tint() s.Color {
	switch t {
	case TonePrimary:
		return PrimarySoft
	case ToneDanger:
		return ErrorTint
	case ToneSuccess:
		return SuccessTint
	case ToneWarning:
		return WarningTint
	case ToneInfo:
		return Info.Alpha(0.12)
	default:
		return Base300.Alpha(0.55)
	}
}

// ButtonKind chooses the visual weight of a button.
type ButtonKind uint8

const (
	KindNeutral ButtonKind = iota
	KindPrimary
	KindDanger
	KindQuiet
	KindGhost
	KindOutline
)

// ButtonSize chooses the control height tier.
type ButtonSize uint8

const (
	SizeMedium ButtonSize = iota
	SizeSmall
	SizeXSmall
)

// ButtonOptions configures a button.
type ButtonOptions struct {
	Kind     ButtonKind
	Size     ButtonSize
	Disabled bool
	Tooltip  string
	OnClick  func()
}

// Button is a tonal rectangle with the IslandUI button look. Its default is
// the neutral tier; use ButtonPrimary for the one main action of a view.
func Button(label string, opts ...ButtonOptions) ui.Element {
	return button(label, nil, firstButtonOptions(opts))
}

// ButtonPrimary is a button filled in the signal color.
func ButtonPrimary(label string, opts ...ButtonOptions) ui.Element {
	o := firstButtonOptions(opts)
	o.Kind = KindPrimary
	return button(label, nil, o)
}

// ButtonDanger is a destructive action button filled in the error tone.
func ButtonDanger(label string, opts ...ButtonOptions) ui.Element {
	o := firstButtonOptions(opts)
	o.Kind = KindDanger
	return button(label, nil, o)
}

// ButtonQuiet is the compact action for row headers and toolbars: no fill
// at rest, a tonal step under the pointer.
func ButtonQuiet(label string, opts ...ButtonOptions) ui.Element {
	o := firstButtonOptions(opts)
	o.Kind = KindQuiet
	return button(label, nil, o)
}

// IconButton is an icon-only action. label is both its accessible name and
// its hover tooltip.
func IconButton(label string, icon *ui.SVG, opts ...ButtonOptions) ui.Element {
	return button(label, icon, firstButtonOptions(opts))
}

func firstButtonOptions(opts []ButtonOptions) ButtonOptions {
	if len(opts) > 0 {
		return opts[0]
	}
	return ButtonOptions{}
}

func button(label string, icon *ui.SVG, o ButtonOptions) ui.Element {
	el := ui.ButtonBase().BaseStyle(buttonStyle(o)).Label(label)
	if o.Disabled {
		el.Disabled(true)
	}
	if o.OnClick != nil {
		el.OnClick(o.OnClick)
	}
	if icon != nil {
		// An icon button's label is its accessible name and tooltip, not
		// visible text.
		text := o.Tooltip
		if text == "" {
			text = label
		}
		if text != "" {
			el.Tooltip(text)
		}
		el.Children(func() {
			ui.Icon(icon).Style(s.Width(iconSize(o.Size)), s.Height(iconSize(o.Size)))
		})
	} else {
		if o.Tooltip != "" {
			el.Tooltip(o.Tooltip)
		}
		if label != "" {
			el.Children(func() { ui.Text(label) })
		}
	}
	return el
}

func iconSize(size ButtonSize) float32 {
	if size == SizeXSmall {
		return 14
	}
	return 16
}

// buttonStyle is the base look of a button of kind k and size z.
func buttonStyle(o ButtonOptions) s.Attr {
	fontSize := float32(13)
	padY, padX, minH := float32(10), float32(18), float32(44)
	switch o.Size {
	case SizeSmall:
		fontSize, padY, padX, minH = 12.5, 8, 14, 40
	case SizeXSmall:
		fontSize, padY, padX, minH = 12, 5, 10, 32
	}
	if o.Kind == KindQuiet || o.Kind == KindGhost {
		padX = 8
		if o.Size == SizeMedium {
			padX = 10
		}
	}
	look := s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
		s.Width(s.Fit), s.NoShrink(true),
		s.MinHeight(minH), s.Padding(padY, padX), s.Radius(RadiusCapsule),
		s.Font(FontSans), s.FontSize(fontSize), s.FontWeight(s.Semibold), s.LineHeight(1.3),
		s.BorderWidth(0), s.Background(s.Transparent), s.TextColor(Dim),
		s.Hover(s.Background(Base300), s.TextColor(BaseContent)),
		s.Pressed(s.Background(Base300), s.Y(1)),
		s.Disabled(s.Opacity(0.5)),
		buttonMotion,
	)
	switch o.Kind {
	case KindPrimary:
		look = s.Of(look,
			s.Background(Primary), s.TextColor(PrimaryContent),
			s.Hover(s.Background(Primary.Alpha(0.86)), s.TextColor(PrimaryContent)),
			s.Pressed(s.Background(Primary.Alpha(0.74)), s.Y(1)),
		)
	case KindDanger:
		look = s.Of(look,
			s.Background(Error), s.TextColor(ErrorContent),
			s.Hover(s.Background(Error.Alpha(0.86)), s.TextColor(ErrorContent)),
			s.Pressed(s.Background(Error.Alpha(0.74)), s.Y(1)),
		)
	case KindNeutral:
		look = s.Of(look,
			s.Background(Base200), s.TextColor(BaseContent),
			s.Hover(s.Background(Base300), s.TextColor(BaseContent)),
			s.Pressed(s.Background(Base300), s.Y(1)),
		)
	case KindOutline:
		look = s.Of(look,
			s.Background(Base200.Alpha(0.78)), s.TextColor(Dim),
			s.Hover(s.Background(Base300), s.TextColor(BaseContent)),
			s.Pressed(s.Background(Base300), s.Y(1)),
		)
	case KindQuiet, KindGhost:
		look = s.Of(look,
			s.Background(s.Transparent), s.TextColor(Dim),
			s.Hover(s.Background(Base300.Alpha(0.70)), s.TextColor(BaseContent)),
			s.Pressed(s.Background(Base300.Alpha(0.85)), s.TextColor(BaseContent), s.Y(1)),
		)
	}
	return look
}

// IslandUI's easing curves, as CSS's cubic-bezier values.
var (
	EaseOut   = ui.CubicBezier(0.33, 1, 0.68, 1)
	EaseIn    = ui.CubicBezier(0.32, 0, 0.67, 0)
	EaseInOut = ui.CubicBezier(0.65, 0, 0.35, 1)
	EaseBack  = ui.CubicBezier(0.34, 1.56, 0.64, 1)
)

// Duration tokens, matching IslandUI's --duration-fast/base/slow.
const (
	DurationFast = 120 * time.Millisecond
	DurationBase = 180 * time.Millisecond
	DurationSlow = 260 * time.Millisecond
)

// motion is the default 180 ms ease-out transition of the console.
var buttonMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
	Colors:    true,
	Pose:      true,
})

// noteMotion is the inline note reveal: fade and slide in over 160 ms.
var noteMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 160 * time.Millisecond, Ease: EaseOut},
	Opacity:      true,
	Pose:         true,
	ExitDuration: DurationFast,
	ExitEase:     EaseIn,
})

// dialogMotion is the confirmation dialog: a short scale and lift with an
// easeOutBack arrival and a faster ease-in exit.
var dialogMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: EaseBack},
	Opacity:      true,
	Pose:         true,
	ExitDuration: 140 * time.Millisecond,
	ExitEase:     EaseIn,
})

// noticeMotion is the status stack's enter and leave: a short slide and fade.
var noticeMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	ExitDuration: 150 * time.Millisecond,
	ExitEase:     EaseIn,
})

// ChipStyle is the one inline token: a tag, a category or an action filter.
var ChipStyle = s.Of(
	s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6),
	s.Width(s.Fit),
	s.Radius(RadiusCapsule), s.Background(Base200.Alpha(0.70)), s.Padding(4, 10),
	s.Font(FontSans), s.FontSize(FontLabelSize), s.TextColor(Dim), s.NoShrink(true),
	s.Hover(s.Background(Base300), s.TextColor(BaseContent)),
	buttonMotion,
)

// Chip is a compact inline tag or label.
func Chip(label string) ui.Element {
	return ui.Box().BaseStyle(ChipStyle).Children(func() { ui.Text(label) })
}

// NoteStyle is the look of an inline status note: a tinted block carrying a
// semantic tone, without a rule beside it.
func NoteStyle(t Tone) s.Attr {
	return s.Of(
		s.Radius(RadiusChip), s.Padding(10, 14),
		s.Background(t.tint()), s.TextColor(t.color()),
		s.Font(FontSans), s.FontSize(12), s.LineHeight(1.6),
		noteMotion, s.Enter(s.Opacity(0), s.Y(-3)), s.Exit(s.Opacity(0), s.Y(-3)),
	)
}

// Note is an inline message with a semantic tone.
func Note(t Tone, text string) ui.Element {
	return ui.Box().BaseStyle(NoteStyle(t)).Children(func() { ui.Text(text) })
}

// IconTileStyle is the tinted glyph tile: one shape for a section icon, a
// list entry or an empty state.
func IconTileStyle(t Tone) s.Attr {
	return s.Of(
		s.Width(36), s.Height(36), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
		s.Radius(RadiusChip), s.Background(t.tint()), s.TextColor(t.color()),
	)
}

// IconTile is a tinted square holding a glyph.
func IconTile(icon *ui.SVG, t Tone) ui.Element {
	if icon == nil {
		icon = PlugIcon
	}
	el := ui.Box().BaseStyle(IconTileStyle(t))
	el.Children(func() { ui.Icon(icon).Style(s.Width(16), s.Height(16)) })
	return el
}
