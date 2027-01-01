package terminal

import (
	"regexp"
	"testing"

	"src.solsynth.dev/islandui/iuf/plugins/terminal/internal/vt"
	s "src.solsynth.dev/islandui/iuf/style"
)

func cellsOf(s string) []vt.Cell {
	cells := make([]vt.Cell, 0, len([]rune(s)))
	for _, r := range s {
		wide := vt.Narrow
		if r > 0x2E80 {
			wide = vt.WideChar
		}
		cells = append(cells, vt.Cell{Codepoint: r, Wide: wide})
		if wide == vt.WideChar {
			cells = append(cells, vt.Cell{Wide: vt.SpacerTail})
		}
	}
	return cells
}

func TestHighlightSpans(t *testing.T) {
	rules := []HighlightRule{
		{Pattern: regexp.MustCompile(`(?i)error`), Color: s.Hex("#ff525244")},
		{Pattern: regexp.MustCompile(`10\.0\.0\.\d+`), Color: s.Hex("#e040fb44")},
	}
	cells := cellsOf("ERROR at 10.0.0.7")
	spans := highlightSpans(rules, cells, 32)
	if len(spans) != 2 {
		t.Fatalf("spans = %+v, want 2", spans)
	}
	if spans[0].x0 != 0 || spans[0].x1 != 5 {
		t.Fatalf("error span = %+v, want cols 0..5", spans[0])
	}
	if spans[1].x0 != 9 || spans[1].x1 != 17 {
		t.Fatalf("ip span = %+v, want cols 9..17", spans[1])
	}
	if span := highlightSpans(nil, cells, 32); span != nil {
		t.Fatalf("no rules = %+v", span)
	}
}

func TestHighlightSpansWideCells(t *testing.T) {
	// Wide characters occupy two columns; a match after them starts at the
	// right cell column.
	rules := []HighlightRule{{Pattern: regexp.MustCompile(`ok`), Color: s.Hex("#25c26e44")}}
	cells := cellsOf("世界ok")
	spans := highlightSpans(rules, cells, 8)
	if len(spans) != 1 {
		t.Fatalf("spans = %+v", spans)
	}
	if spans[0].x0 != 4 || spans[0].x1 != 6 {
		t.Fatalf("span = %+v, want cols 4..6", spans[0])
	}
}

func TestHighlightSpansRespectColumns(t *testing.T) {
	rules := []HighlightRule{{Pattern: regexp.MustCompile(`b`), Color: s.Hex("#ff000044")}}
	cells := cellsOf("abcdef")
	spans := highlightSpans(rules, cells, 3)
	if len(spans) != 1 || spans[0].x0 != 1 || spans[0].x1 != 2 {
		t.Fatalf("spans = %+v", spans)
	}
	// A match beyond the visible columns is not highlighted.
	spans = highlightSpans([]HighlightRule{{Pattern: regexp.MustCompile(`f`)}}, cells, 3)
	if len(spans) != 0 {
		t.Fatalf("spans beyond visible columns = %+v", spans)
	}
}
