// Package icons holds Google's Material Symbols (Outlined) icon fonts and
// the codepoints of their glyphs.
//
// The fonts are the static instances at the 24px optical size and 400
// weight: OutlinedFamily has FILL 0 and FilledFamily FILL 1. The generated
// material_gen.go names every icon the fonts recognize, as their ligatures
// name them (two names such as location_on and place may share a glyph),
// with the glyph's codepoint. Draw one as text in either family after
// registering the fonts with ui.RegisterFont:
//
//	outlined, filled := icons.Fonts()
//	if err := ui.RegisterFont(outlined, icons.OutlinedFamily); err != nil {
//		log.Fatal(err)
//	}
//	if err := ui.RegisterFont(filled, icons.FilledFamily); err != nil {
//		log.Fatal(err)
//	}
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

// The font families of the Material Symbols fonts, as ui.RegisterFont
// registers them.
const (
	OutlinedFamily = "Material Symbols Outlined"
	FilledFamily   = "Material Symbols Outlined Filled"
)

//go:embed material/MaterialSymbolsOutlined.ttf
var outlinedFont []byte

//go:embed material/MaterialSymbolsOutlinedFilled.ttf
var filledFont []byte

// Fonts returns the TrueType data of the two Material Symbols fonts, for
// OutlinedFamily (FILL 0) and FilledFamily (FILL 1).
func Fonts() (outlined, filled []byte) { return outlinedFont, filledFont }
