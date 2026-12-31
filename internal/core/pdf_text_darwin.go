//go:build darwin && !ios

package core

import "src.solsynth.dev/islandui/iuf/internal/darwin"

// fixPrintedPDF gives the text of a PDF that WebKit printed the characters
// it names radicals for (pdf_text.go).
func fixPrintedPDF(pdf []byte) []byte { return fixPDFText(pdf, darwin.RadicalIdeographs) }
