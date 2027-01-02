package iui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// AvatarSize is the size tier of a UserAvatar.
type AvatarSize uint8

const (
	AvatarXs AvatarSize = iota
	AvatarSm
	AvatarMd
	AvatarLg
)

// AvatarOptions configures a UserAvatar.
type AvatarOptions struct {
	Size AvatarSize
	// SizePx sets an explicit diameter in DIPs, overriding Size when positive.
	SizePx float32
	Square bool
}

// UserAvatar is a round identity mark: the picture when there is one, else
// the name's initials, else a neutral glyph.
func UserAvatar(name string, image *ui.Bitmap, opts ...AvatarOptions) ui.Element {
	o := AvatarOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	size := float32(28)
	switch o.Size {
	case AvatarXs:
		size = 20
	case AvatarMd:
		size = 36
	case AvatarLg:
		size = 48
	}
	if o.SizePx > 0 {
		size = o.SizePx
	}
	// Solian sizes the fallback text at 0.72 of the avatar's radius.
	fontSize := size * 0.36
	radius := size / 2
	if o.Square {
		radius = RadiusMark
	}
	label := strings.TrimSpace(name)
	if label == "" {
		label = "User"
	}
	box := ui.Box().BaseStyle(s.Of(
		s.Width(size), s.Height(size), s.NoShrink(true),
		s.Radius(radius), s.Overflow(s.Clip),
		s.Background(PrimaryContainer), s.TextColor(PrimaryContainerContent),
		s.Align(s.Center), s.Justify(s.Center),
		s.Font(FontSans), s.FontSize(fontSize),
	)).Role(ui.RoleImage).Label(label)
	box.Children(func() {
		if image != nil {
			ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			return
		}
		if in := initials(name); in != "" {
			ui.Text(in).Style(s.FontWeight(s.Bold), s.LineHeight(1))
			return
		}
		UserIcon.Element(size * 0.55)
	})
	return box
}

// AvatarStatusOptions configures an AvatarWithStatus.
type AvatarStatusOptions struct {
	// Color fills the status indicator; unset shows none.
	Color s.Color
	// Icon, when not empty, draws as a white glyph on a round chip instead of
	// a plain dot.
	Icon Icon
	// Size is the avatar's diameter in DIPs; 0 means 36.
	Size float32
	// BadgeSize is the indicator's diameter in DIPs; 0 means 14 for a dot and
	// 18 with an icon.
	BadgeSize float32
	// Gap is the transparent gap cut between the avatar and the indicator, in
	// DIPs; 0 means 3.
	Gap float32
	// Right and Bottom place the indicator's lower right corner against the
	// avatar's box: 0 sits flush with it, negative values overhang.
	Right, Bottom float32
}

// AvatarWithStatus draws an avatar with a status indicator at its lower right.
// avatar builds the avatar inside the returned box; the avatar's content is cut
// away around the indicator, so the gap between them shows whatever is behind
// the avatar rather than a painted ring.
func AvatarWithStatus(avatar func(), opts AvatarStatusOptions) ui.Element {
	size := opts.Size
	if size <= 0 {
		size = 36
	}
	wrap := ui.Box().Style(s.Of(s.Width(size), s.Height(size), s.NoShrink(true)))
	wrap.Children(func() {
		face := ui.Box().Style(s.Of(
			s.Position(s.Absolute), s.Left(0), s.Top(0),
			s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center),
		))
		face.Children(avatar)
		if !opts.Color.IsSet() {
			return
		}
		badgeSize := opts.BadgeSize
		if badgeSize <= 0 {
			badgeSize = 14
			if !opts.Icon.Empty() {
				badgeSize = 18
			}
		}
		gap := opts.Gap
		if gap <= 0 {
			gap = 3
		}
		cx := size - opts.Right - badgeSize/2
		cy := size - opts.Bottom - badgeSize/2
		radius := badgeSize/2 + gap
		// Fade the cut edge across under a pixel so it stays smooth.
		fade := min(float32(0.75), gap)
		maskInk, maskClear := s.RGB(0, 0, 0), s.RGBA(0, 0, 0, 0)
		face.Mask(
			ui.Mask{Image: ui.LinearGradient{From: maskInk, To: maskInk}, Composite: ui.MaskSubtract},
			ui.Mask{Image: ui.RadialGradient{
				Center: ui.Point{X: cx / size, Y: cy / size},
				Radius: radius,
				Stops: []ui.GradientStop{
					{Color: maskInk, At: 0},
					{Color: maskInk, At: (radius - fade) / radius},
					{Color: maskClear, At: 1},
				},
			}},
		)
		badge := ui.Box().Style(s.Of(
			s.Position(s.Absolute), s.Right(opts.Right), s.Bottom(opts.Bottom),
			s.Width(badgeSize), s.Height(badgeSize), s.Radius(badgeSize/2),
			s.Background(opts.Color), s.Align(s.Center), s.Justify(s.Center),
		))
		if !opts.Icon.Empty() {
			iconSize := badgeSize * 10 / 18
			badge.Children(func() {
				opts.Icon.Element(iconSize).Style(s.Of(
					s.Width(iconSize), s.Height(iconSize), s.TextColor(s.Hex("#ffffff")),
				))
			})
		}
	})
	return wrap
}

// initials returns the text an avatar without a picture shows, following
// Solian's avatarFallbackText: one grapheme for a CJK or emoji name
// ("太阳" → "太", "😀" → "😀"), the first letter of up to two words for a
// multi-word Latin name ("Alice Zhang" → "AZ"), and up to two letters for
// a single Latin word ("Alice" → "AL").
func initials(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	first, rest := firstGrapheme(name)
	if avatarCJKOrEmoji(first) {
		return strings.ToUpper(first)
	}
	if words := strings.Fields(name); len(words) >= 2 {
		second, _ := firstGrapheme(words[1])
		return strings.ToUpper(first + second)
	}
	out := strings.ToUpper(first)
	if rest != "" {
		second, _ := firstGrapheme(rest)
		out += strings.ToUpper(second)
	}
	return out
}

// avatarCJKOrEmoji reports whether the grapheme opens with a CJK character
// or an emoji, which Solian's avatar fallback shows alone rather than
// combining with a second letter.
func avatarCJKOrEmoji(grapheme string) bool {
	r, _ := utf8.DecodeRuneInString(grapheme)
	if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
		return true
	}
	switch {
	case r >= 0x1F000 && r <= 0x1FAFF, // emoji and pictograph blocks
		r >= 0x2600 && r <= 0x27BF, // miscellaneous symbols and dingbats
		r >= 0x2300 && r <= 0x23FF, // watch, hourglass and other technical symbols
		r >= 0x2B00 && r <= 0x2BFF: // stars, arrows and squares
		return true
	case r == 0x00A9, r == 0x00AE, r == 0x203C, r == 0x2049, r == 0x2122,
		r == 0x2139, r == 0x3030, r == 0x303D, r == 0x3297, r == 0x3299:
		return true
	}
	return false
}

// firstGrapheme splits s after its first grapheme cluster, keeping emoji
// ZWJ sequences, skin-tone modifiers, variation selectors, keycaps, flag
// pairs and combining marks whole.
func firstGrapheme(s string) (string, string) {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return "", ""
	}
	i := n
	if isRegionalIndicator(r) {
		if r2, n2 := utf8.DecodeRuneInString(s[i:]); n2 > 0 && isRegionalIndicator(r2) {
			i += n2
		}
		return s[:i], s[i:]
	}
	for i < len(s) {
		r2, n2 := utf8.DecodeRuneInString(s[i:])
		if n2 == 0 {
			break
		}
		switch {
		case isGraphemeExtend(r2):
			i += n2
		case r2 == 0x200D: // zero-width joiner: the next character joins this cluster
			i += n2
			if i < len(s) {
				_, n3 := utf8.DecodeRuneInString(s[i:])
				i += n3
			}
		default:
			return s[:i], s[i:]
		}
	}
	return s[:i], s[i:]
}

func isRegionalIndicator(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }

func isGraphemeExtend(r rune) bool {
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Mc, r) ||
		r == 0xFE0F || r == 0x20E3 ||
		r >= 0x1F3FB && r <= 0x1F3FF || // skin-tone modifiers
		r >= 0xE0020 && r <= 0xE007F // tag characters
}

// MarkShape is the corner shape of an AppMark.
type MarkShape uint8

const (
	MarkChip MarkShape = iota
	MarkSquare
	MarkRound
)

// AppMarkOptions configures an AppMark.
type AppMarkOptions struct {
	Name  string
	Image *ui.Bitmap
	Size  float32
	Shape MarkShape
}

// AppMark is the mark for an app, service, realm or workspace: artwork when
// supplied, then a monogram of its name, then a neutral glyph.
func AppMark(opts ...AppMarkOptions) ui.Element {
	o := AppMarkOptions{Size: 44}
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Size <= 0 {
		o.Size = 44
	}
	bg := Base300.Alpha(0.60)
	radius := float32(RadiusChip)
	textColor := BaseContent
	if o.Shape == MarkSquare {
		radius = RadiusMark
	} else if o.Shape == MarkRound {
		radius = o.Size / 2
	}
	mono := monogram(o.Name)
	if mono == "" {
		textColor = Faint
	}
	el := ui.Box().BaseStyle(s.Of(
		s.Width(o.Size), s.Height(o.Size), s.NoShrink(true),
		s.Radius(radius), s.Overflow(s.Clip),
		s.Background(bg), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(textColor), s.Font(FontSans),
	)).Role(ui.RoleImage).Label(o.Name)
	el.Children(func() {
		if o.Image != nil {
			ui.Image(o.Image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			return
		}
		if mono != "" {
			ui.Text(mono).Style(s.FontSize(o.Size*0.36), s.FontWeight(s.Semibold))
			return
		}
		PlugIcon.Element(o.Size * 0.36)
	})
	return el
}

func monogram(name string) string {
	words := strings.FieldsFunc(strings.TrimSpace(name), func(r rune) bool {
		return unicode.IsSpace(r) || r == '-' || r == '_' || r == '.'
	})
	if len(words) == 0 {
		return ""
	}
	if len(words) >= 2 {
		r1 := []rune(words[0])
		r2 := []rune(words[1])
		if len(r1) > 0 && len(r2) > 0 {
			return strings.ToUpper(string(r1[0]) + string(r2[0]))
		}
	}
	r := []rune(words[0])
	if len(r) > 2 {
		r = r[:2]
	}
	return strings.ToUpper(string(r))
}
