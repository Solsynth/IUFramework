//go:build !(darwin && !ios)

package core

import (
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// linkNotificationActions links a backend's code of notifications'
// actions, which NewNotification and App.OnNotificationAction call, where
// it is not linked into every app: macOS's alone.
func linkNotificationActions() {}

func enableNotificationSenders() {}

func notificationSendersSupported(platform.Backend) bool { return false }

// fixPrintedPDF returns pdf: the radicals in the text of printed PDFs are a
// quirk of CoreGraphics (pdf_text.go).
func fixPrintedPDF(pdf []byte) []byte { return pdf }

func linkTrayFileDrop() {}
