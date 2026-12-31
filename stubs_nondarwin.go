//go:build !(darwin && !ios)

package iuf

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

// defaultWatchMaxEntries is how many files and directories a watch keeps a
// snapshot of when FileWatchOptions.MaxEntries is zero. Elsewhere a backend
// can take a handle for every entry (inotify's watch descriptors), so the
// limit keeps a watch from exhausting them.
const defaultWatchMaxEntries = 8192
