package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui/markdown"
)

// MarkdownTheme is the IslandUI reading surface: 15 px body with open
// leading, underlined-indigo links, quiet code wells and hairlines where they
// encode structure.
var MarkdownTheme = &markdown.Theme{
	FontSize:       15,
	Font:           FontSans,
	CodeFont:       FontMono,
	LineHeight:     1.7,
	CodeLineHeight: 1.6,
	Text:           BaseContent,
	Muted:          Faint,
	Link:           Primary,
	Strong:         BaseContent,
	StrongWeight:   s.Semibold,

	Code:              BaseContent,
	CodeBackground:    Base300.Alpha(0.55),
	CodeSize:          0.86,
	InlineCodeSize:    0.86,
	InlineCodePadding: 0.35,
	InlineCodeMargin:  0.10,

	BlockSpacing: 0.7,
	ItemSpacing:  0.3,
	ListIndent:   1.4,

	QuoteBar:      Line,
	QuoteText:     Dim,
	QuoteBarWidth: 2,
	Rule:          LineSoft,

	CodeBlockBackground: Base200,
	CodeBlockBorder:     Line,
	CodeBlockRadius:     RadiusCard,
	CodeBlockPadding:    0.85,

	TableBorder:      LineSoft,
	TableCellPadding: [2]float32{0.67, 0.40},
	TableMaxColumn:   24,

	Mark:     Warning.Alpha(0.22),
	Checkbox: Primary,
	Headings: [6]markdown.HeadingStyle{
		{Size: 1.35, Weight: s.Bold, Top: 1.4, Bottom: 0.6},
		{Size: 1.20, Weight: s.Bold, Top: 1.4, Bottom: 0.6},
		{Size: 1.05, Weight: s.Bold, Top: 1.4, Bottom: 0.6},
		{Size: 1.00, Weight: s.Bold, Top: 1.4, Bottom: 0.6},
		{Size: 1.00, Weight: s.Bold, Top: 1.4, Bottom: 0.6},
		{Size: 1.00, Weight: s.Bold, Top: 1.4, Bottom: 0.6},
	},
}

// MarkdownContent shows a finished Markdown document with the IslandUI
// reading surface. The caller may pass options to set links, images or code
// hooks; a nil Theme uses MarkdownTheme.
func MarkdownContent(content string, opts ...*markdown.Options) *markdown.ViewElement {
	var o *markdown.Options
	if len(opts) > 0 && opts[0] != nil {
		o = opts[0]
		if o.Theme == nil {
			o.Theme = MarkdownTheme
		}
	} else {
		o = &markdown.Options{Theme: MarkdownTheme}
	}
	return markdown.View(content, o)
}
