package terminal

import (
	"regexp"
	"sort"
	"strings"

	"src.solsynth.dev/islandui/iuf/plugins/terminal/internal/vt"
	s "src.solsynth.dev/islandui/iuf/style"
)

// HighlightRule tints the cells of rows whose text matches Pattern, as a
// terminal app highlights errors, warnings, IP addresses or links without
// changing the text or the program's own colors. Color should be translucent
// so the text stays readable. Matching ignores nothing: Pattern sees the row
// as it shows, spaces included.
type HighlightRule struct {
	Pattern *regexp.Regexp
	Color   s.Color
}

// SetHighlights replaces the highlight rules and rebuilds the rows. Passing
// no rules turns highlighting off.
func (t *Terminal) SetHighlights(rules []HighlightRule) {
	t.mu.Lock()
	t.opts.Highlights = append([]HighlightRule(nil), rules...)
	t.highlightGen++
	t.mu.Unlock()
	t.redraw()
}

// rowRunes joins a row's cells into the text a highlight pattern sees,
// pairing each rune with the cell columns it covers.
func rowRunes(cells []vt.Cell, cols int) (string, []highlightRune) {
	var b strings.Builder
	runs := make([]highlightRune, 0, min(len(cells), cols))
	for x := 0; x < len(cells) && x < cols; x++ {
		c := cells[x]
		if c.Wide == vt.SpacerTail || c.Wide == vt.SpacerHead {
			continue
		}
		width := 1
		if c.Wide == vt.WideChar {
			width = 2
		}
		cp := c.Codepoint
		if cp == 0 || cp == placeholder {
			cp = ' '
		}
		start := b.Len()
		b.WriteRune(cp)
		runs = append(runs, highlightRune{start: start, end: b.Len(), x0: x, x1: x + width})
	}
	return b.String(), runs
}

type highlightRune struct {
	start, end int // byte offsets in the row text
	x0, x1     int // cell columns covered
}

// highlightSpans computes the highlight spans for one row.
func highlightSpans(rules []HighlightRule, cells []vt.Cell, cols int) []bgSpan {
	if len(rules) == 0 {
		return nil
	}
	text, runs := rowRunes(cells, cols)
	if len(runs) == 0 {
		return nil
	}
	var spans []bgSpan
	for _, rule := range rules {
		if rule.Pattern == nil {
			continue
		}
		for _, match := range rule.Pattern.FindAllStringIndex(text, -1) {
			if match[0] == match[1] {
				continue
			}
			a, b := match[0], match[1]
			// Find the first rune the match covers and the last.
			first := sort.Search(len(runs), func(i int) bool { return runs[i].end > a })
			last := sort.Search(len(runs), func(i int) bool { return runs[i].start >= b }) - 1
			if first >= len(runs) || last < first {
				continue
			}
			spans = append(spans, bgSpan{x0: runs[first].x0, x1: runs[last].x1, c: rule.Color})
		}
	}
	return spans
}
