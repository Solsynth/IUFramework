package iui

import (
	"strings"
	"unicode"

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
	Size   AvatarSize
	Square bool
}

// UserAvatar is a round identity mark: the picture when there is one, else
// the name's initials, else a neutral glyph.
func UserAvatar(name string, image *ui.Bitmap, opts ...AvatarOptions) ui.Element {
	o := AvatarOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	size, fontSize := float32(28), float32(10)
	switch o.Size {
	case AvatarXs:
		size, fontSize = 20, 9
	case AvatarMd:
		size, fontSize = 36, 12
	case AvatarLg:
		size, fontSize = 48, 14
	}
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
		s.Background(Base300.Alpha(0.50)), s.TextColor(Dim),
		s.Align(s.Center), s.Justify(s.Center),
		s.Font(FontSans), s.FontSize(fontSize),
	)).Role(ui.RoleImage).Label(label)
	box.Children(func() {
		if image != nil {
			ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			return
		}
		if in := initials(name, 2); in != "" {
			ui.Text(in).Style(s.FontWeight(s.Semibold))
			return
		}
		ui.Icon(UserIcon).Style(s.Width(size*0.55), s.Height(size*0.55))
	})
	return box
}

func initials(name string, max int) string {
	var b strings.Builder
	n := 0
	inWord := false
	for _, r := range strings.TrimSpace(name) {
		letter := unicode.IsLetter(r) || unicode.IsDigit(r)
		if letter && !inWord {
			b.WriteString(strings.ToUpper(string(r)))
			n++
			if n == max {
				break
			}
		}
		inWord = letter
	}
	return b.String()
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
		ui.Icon(PlugIcon).Style(s.Width(o.Size*0.36), s.Height(o.Size*0.36))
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
