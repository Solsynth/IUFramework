//go:build !linux || android

package ui

import "src.solsynth.dev/islandui/iuf/internal/text"

// fontUnderline leaves other platforms with decorateAs's own underline
// placement and thickness.
func (p *Painter) fontUnderline(*text.Layout, int) (float32, float32, bool) {
	return 0, 0, false
}
