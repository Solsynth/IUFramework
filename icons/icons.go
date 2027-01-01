// Package icons holds Google's Material Symbols icon fonts and the
// codepoints of their glyphs.
//
// Material Symbols comes in three shapes—Outlined, Rounded and Sharp—and
// two fills, FILL 0 and FILL 1. The six fonts are the static instances at
// the 24px optical size and 400 weight. The generated material_gen.go names
// every icon the fonts recognize, as their ligatures name them (two names
// such as location_on and place may share a glyph), with the glyph's
// codepoint, the same in every shape and fill. Register the fonts and draw
// an icon as text in its family:
//
//	if err := icons.Register(ui.RegisterFont); err != nil {
//		log.Fatal(err)
//	}
//	// Draw icons.MaterialStar in ui's text with
//	// s.Font(icons.Rounded.Family(true)).
//
// The blueprints/iui package registers them for its Icon, and production
// builds of iuf build shake the fonts down to the glyphs the app uses.
//
// Source: https://fonts.google.com/icons (Apache License 2.0, see
// material/LICENSE). go generate regenerates material_gen.go from the
// fonts.
package icons

import _ "embed"

//go:generate go run ./internal/gen

// Shape is a Material Symbols shape: the family of its glyph outlines.
type Shape uint8

// Material Symbols' three shapes.
const (
	Outlined Shape = iota
	Rounded
	Sharp
)

var shapes = [...]Shape{Outlined, Rounded, Sharp}

// Family returns the font family of s's font, filled or not, as
// ui.RegisterFont registers it.
func (s Shape) Family(filled bool) string {
	switch s {
	case Rounded:
		if filled {
			return "Material Symbols Rounded Filled"
		}
		return "Material Symbols Rounded"
	case Sharp:
		if filled {
			return "Material Symbols Sharp Filled"
		}
		return "Material Symbols Sharp"
	default:
		if filled {
			return "Material Symbols Outlined Filled"
		}
		return "Material Symbols Outlined"
	}
}

// Register registers the six fonts of Material Symbols through register, as
// ui.RegisterFont does, and returns the first error.
func Register(register func(data []byte, family string) error) error {
	for _, s := range shapes {
		for _, filled := range [...]bool{false, true} {
			if err := register(Font(s, filled), s.Family(filled)); err != nil {
				return err
			}
		}
	}
	return nil
}

// Font returns the TrueType data of s's font, filled or not.
func Font(s Shape, filled bool) []byte {
	switch s {
	case Rounded:
		if filled {
			return roundedFilledFont
		}
		return roundedFont
	case Sharp:
		if filled {
			return sharpFilledFont
		}
		return sharpFont
	default:
		if filled {
			return outlinedFilledFont
		}
		return outlinedFont
	}
}

//go:embed material/MaterialSymbolsOutlined.ttf
var outlinedFont []byte

//go:embed material/MaterialSymbolsOutlinedFilled.ttf
var outlinedFilledFont []byte

//go:embed material/MaterialSymbolsRounded.ttf
var roundedFont []byte

//go:embed material/MaterialSymbolsRoundedFilled.ttf
var roundedFilledFont []byte

//go:embed material/MaterialSymbolsSharp.ttf
var sharpFont []byte

//go:embed material/MaterialSymbolsSharpFilled.ttf
var sharpFilledFont []byte
