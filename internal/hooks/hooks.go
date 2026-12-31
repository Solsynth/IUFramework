// Package hooks connects package iuf with the feature packages built on it
// (iuf/nowplaying, ...): they import iuf for App, Window and the rest of
// the core, so iuf cannot import them. A variable here is set by the side
// that serves it: iuf sets the ones features call, and a feature sets the
// ones iuf calls as the backend's events arrive.
package hooks

import (
	"time"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

var (
	// MediaCommand is set by iuf/nowplaying once the app shows something:
	// it receives the commands of the media keys and the system's media
	// controls from the backend.
	MediaCommand func(cmd platform.MediaCommand, position time.Duration)

	// RaiseApp is set by iuf: it shows the window that had the keyboard
	// last, or activates the app when it has none.
	RaiseApp func()

	// NeedsApp is set by iuf: it panics when main calls what needs the
	// running app before App.Run, naming call.
	NeedsApp func(call string)

	// HotkeyPressed and HotkeyBound are set by iuf/globalshortcut: the
	// backend's code of a shortcut pressed and of the keys the desktop
	// bound to it.
	HotkeyPressed func(id int)
	HotkeyBound   func(id int, keys string)
)
