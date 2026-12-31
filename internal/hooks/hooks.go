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

	// DisplaysChanged is set by iuf/screen: the displays of the app
	// changed.
	DisplaysChanged func()

	// NetworkChanged is set by iuf/network: the computer's network state
	// changed.
	NetworkChanged func(s platform.NetworkStatus)

	// PowerEvent is set by iuf/power: the backend reported a power or
	// session event, as "suspend" or "lock-screen".
	PowerEvent func(event string)

	// SecretsAppID is set by iuf: the app's identifier, which the secrets'
	// service defaults to.
	SecretsAppID func() string

	// AppInitialized is set by iuf: whether App.Run has initialized the
	// backend.
	AppInitialized func() bool
)
