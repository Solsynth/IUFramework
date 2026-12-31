package core

import (
	"src.solsynth.dev/islandui/iuf/internal/eventlist"
)

// Preventable is embedded in events whose default action listeners can
// cancel.
type Preventable struct {
	prevented bool
}

// PreventDefault cancels the default action of the event.
func (p *Preventable) PreventDefault() { p.prevented = true }

// DefaultPrevented reports whether PreventDefault was called.
func (p *Preventable) DefaultPrevented() bool { return p.prevented }

// CloseEvent is passed to Window.OnClose listeners. Preventing it keeps the
// window open.
type CloseEvent struct {
	Preventable
	Window *Window
	// Quitting is true when the application is quitting, which closes its
	// windows: App.Quit, Cmd+Q, a quit the system asks for, or the OS
	// ending the session. It is false when the user or Window.Close closes
	// the window alone, the last window included, whose closing quits the
	// app only after it. An app that hides its window instead of closing
	// it prevents the close only when Quitting is false: a window kept
	// open cancels the quit.
	Quitting bool
}

// QuitEvent is passed to Application.OnBeforeQuit and OnWillQuit listeners.
// Preventing it cancels the quit, unless SessionEnding is set.
type QuitEvent struct {
	Preventable
	// SessionEnding is true when the OS ends the session (logout, restart,
	// shutdown) on Windows and macOS, or an installer closes the app on
	// Windows: the quit cannot be canceled, and the process may end once
	// the quit listeners return, so they must do their work synchronously
	// (see Application.OnBeforeQuit).
	SessionEnding bool
}

// NavigateEvent is passed to Page.OnWillNavigate listeners. Preventing it
// cancels the navigation.
type NavigateEvent struct {
	Preventable
	URL string
	// UserInitiated is true when the navigation was triggered by a user
	// gesture such as clicking a link, or a click whose handler sets
	// location.href. It is false for a page's script navigating on its
	// own, as from a timer.
	UserInitiated bool
}

// TitleEvent is passed to Page.OnPageTitleUpdated listeners. Preventing
// it keeps the native window title unchanged.
type TitleEvent struct {
	Preventable
	Title string
}

// FileDropEvent is passed to Window.OnFileDrop listeners, and to the
// page's onFileDrop listeners.
type FileDropEvent struct {
	// Paths of the dropped files and directories.
	Paths []string `json:"paths"`
	// X and Y are where the files were dropped, in CSS pixels from the
	// top-left corner of the page's viewport, like a DOM event's clientX
	// and clientY.
	X int `json:"x"`
	Y int `json:"y"`
}

// fileDropEvent is the name of the page event of dropped files. Names
// starting with "iuf:" are IUF's own.
const fileDropEvent = "iuf:file-drop"

// listeners is a goroutine safe list of event listeners of type F.
type listeners[F any] struct{ eventlist.List[F] }

// add registers fn and returns a function that removes it again.
func (l *listeners[F]) add(fn F, once bool) func() { return l.List.Add(fn, once) }

func (l *listeners[F]) remove(id uint64) { l.List.Remove(id) }

// snapshot returns the current listeners, dropping once-listeners from the
// list, so they can be called without holding the lock.
func (l *listeners[F]) snapshot() []F { return l.List.Snapshot() }

func (l *listeners[F]) len() int { return l.List.Len() }

func (l *listeners[F]) clear() { l.List.Clear() }

// fire calls listeners of an event without arguments.
func fire(l *listeners[func()]) { eventlist.Fire(&l.List) }

// fire1 calls listeners of an event with one argument.
func fire1[A any](l *listeners[func(A)], a A) { eventlist.Fire1(&l.List, a) }
