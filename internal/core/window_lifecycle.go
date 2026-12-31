package core

import (
	"path/filepath"
	"runtime"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// ID returns the unique id of the window. The page sees it as
// window.iuf.windowId.
func (w *Window) ID() int { return w.id }

// IsDestroyed reports whether the window has been closed.
func (w *Window) IsDestroyed() bool { return w.destroyed.Load() }

// Parent returns the parent window, or nil.
func (w *Window) Parent() *Window { return w.parent }

// do runs fn with the native window on the main thread, unless the window
// has been destroyed.
func (w *Window) do(fn func(n platform.Window)) {
	onMain(func() {
		w.settleShow()
		if w.native != nil {
			fn(w.native)
		}
	})
}

// get is do for functions returning a value.
func get[T any](w *Window, fn func(n platform.Window) T) T {
	return onMainValue(func() T {
		w.settleShow()
		if w.native == nil {
			var zero T
			return zero
		}
		return fn(w.native)
	})
}

// settleShow shows the window that NewWindow left to show on the main
// loop's next turn, unless Show, ShowInactive or Hide came first: the
// methods acting on the native window show it first, so that they find it
// shown, as NewWindow returned it. Not from the first frame, drawn while
// the window is hidden, whose view may call them (Title): the system may
// draw a frame as the window shows, which would run within that one. Main
// thread only.
func (w *Window) settleShow() {
	if w.showLater && !w.framing {
		w.show()
	}
}

// Close closes the window as if the user clicked its close button, so
// OnClose listeners can cancel it.
func (w *Window) Close() { onMain(func() { w.close() }) }

// close runs on the main thread and reports whether the window was closed.
func (w *Window) close() bool {
	if w.native == nil {
		return true
	}
	e := &CloseEvent{Window: w, Quitting: App.quitting}
	fire1(&w.onClose, e)
	if e.prevented {
		return false
	}
	w.destroy()
	return true
}

// pageSessions are the sessions of the pages that use one other than
// the default session (PageOptions.Session), while they do. Window has no
// field of them: a type a Window's fields reach would keep its exported
// methods in every app, as Window's own (the linker keeps those of the
// types reflection may reach). Main thread only.
var pageSessions map[*Window]*Session

// joinSession records that the page uses s, which attach counted. Main
// thread only.
func (w *Window) joinSession(s *Session) {
	if pageSessions == nil {
		pageSessions = map[*Window]*Session{}
	}
	pageSessions[w] = s
}

// pageSession returns the session of the page, nil for the default one.
// Main thread only.
func (w *Window) pageSession() *Session { return pageSessions[w] }

// detachSession lets the page's session go, whose store an ephemeral
// session drops with its last page. Main thread only.
func (w *Window) detachSession() {
	if s := pageSessions[w]; s != nil {
		delete(pageSessions, w)
		s.detach()
	}
}

// Destroy closes the window without emitting OnClose.
func (w *Window) Destroy() { onMain(w.destroy) }

func (w *Window) destroy() {
	if n := w.native; n != nil {
		w.closeState()
		n.Close()
		// Backends report Closed synchronously, but be defensive.
		(&windowHandler{w}).Closed()
	}
}

// Show shows and focuses the window.
func (w *Window) Show() { onMain(w.show) }

func (w *Window) show() {
	if backgroundShow {
		w.showInactive()
		return
	}
	w.showLater = false
	if w.native == nil {
		return
	}
	visible := w.native.IsVisible()
	if w.fitShow(visible); w.native == nil {
		return // the frame it laid out closed it
	}
	w.native.Show()
	w.shown = true
	w.awaitFocus()
	if !visible {
		fire(&w.onShow)
	}
}

// ShowInactive shows the window without focusing it.
func (w *Window) ShowInactive() { onMain(w.showInactive) }

func (w *Window) showInactive() {
	w.showLater = false
	if w.native == nil {
		return
	}
	visible := w.native.IsVisible()
	if w.fitShow(visible); w.native == nil {
		return // the frame it laid out closed it
	}
	w.native.ShowInactive()
	w.shown = true
	if !w.focusKnown {
		w.focusKnown = true
		scheduleActive()
	}
	if !visible {
		fire(&w.onShow)
	}
}

// backgroundShow tells that an app `iuf dev -background` launched
// (devBackground) has not come to the front yet: its windows show without
// the focus, those NewWindow shows and those the app shows itself, as one
// made Hidden until OnReadyToShow, since Show would bring the app there,
// until one of its windows takes the focus, as the user clicks it, or the
// app becomes the active one. Main thread only.
var backgroundShow = devBackground

// focusWait is how long a window shown to take the keyboard may wait for it
// before it is drawn as one without it (Window.awaitFocus). A var for tests.
var focusWait = time.Second

// fitShow sizes a hidden flyout of native UI that takes its content's
// size to that content before it shows (fitContent.show). Main thread
// only.
func (w *Window) fitShow(visible bool) {
	if f := w.fit; f != nil && f.show != nil && !visible {
		f.show(w)
	}
}

// Hide hides the window. Called right after NewWindow, it keeps a window
// of native UI from showing at all.
func (w *Window) Hide() {
	onMain(func() {
		w.showLater = false
		if w.native == nil || !w.native.IsVisible() {
			return
		}
		w.native.Hide()
		fire(&w.onHide)
	})
}

// IsPanel reports whether the window was created with
// WindowOptions.Panel.
func (w *Window) IsPanel() bool { return w.panel }

// IsVisible reports whether the window is shown: Show or ShowInactive
// (or WindowOptions) showed it and Hide did not hide it since. A
// minimized window is still shown, on every platform, as is one on
// another desktop or covered by other windows. To ask whether it is
// minimized, use IsMinimized; whether any of a window of native UI shows
// on screen, Context.WindowHidden in its view.
func (w *Window) IsVisible() bool { return get(w, platform.Window.IsVisible) }

// Focus focuses the window.
func (w *Window) Focus() { w.do(platform.Window.Focus) }

// Blur removes focus from the window.
func (w *Window) Blur() { w.do(platform.Window.Blur) }

// IsFocused reports whether the window has keyboard focus.
func (w *Window) IsFocused() bool { return get(w, platform.Window.IsFocused) }

// CornerRadius returns the radius, in DIPs, that the window's corners are
// rounded to on screen, for content inset from its edges to round its own
// corners concentric with them: a card inset by d takes CornerRadius less
// d. On macOS it is the window's WindowOptions.CornerRadius, or the one
// the system draws the window with, which depends on the system
// and the title bar (on macOS 26, 26 with TitleBarHiddenInset's toolbar
// and 16 without one); on Windows 11, the 8 of its rounded windows. It is 0 where the corners are square (full screen, a maximized
// window on Windows, Linux, browsers) or the system does not tell it: a
// transparent frameless window on Windows 10 or Linux rounds its content's
// corners itself, at its WindowOptions.CornerRadius, as the system keeps them
// square.
func (w *Window) CornerRadius() float64 { return get(w, platform.Window.CornerRadius) }

// Minimize minimizes the window.
func (w *Window) Minimize() { w.do(platform.Window.Minimize) }

// IsMinimized reports whether the window is minimized.
func (w *Window) IsMinimized() bool { return get(w, platform.Window.IsMinimized) }

// Maximize maximizes the window.
func (w *Window) Maximize() { w.do(platform.Window.Maximize) }

// Unmaximize restores a maximized window.
func (w *Window) Unmaximize() { w.do(platform.Window.Unmaximize) }

// ToggleMaximize maximizes the window or restores it if it is maximized.
func (w *Window) ToggleMaximize() {
	w.do(func(n platform.Window) {
		if n.IsMaximized() {
			n.Unmaximize()
		} else {
			n.Maximize()
		}
	})
}

// IsMaximized reports whether the window is maximized.
func (w *Window) IsMaximized() bool { return get(w, platform.Window.IsMaximized) }

// Restore restores a minimized window.
func (w *Window) Restore() { w.do(platform.Window.Restore) }

// SetFullScreen enters or leaves full screen.
func (w *Window) SetFullScreen(v bool) {
	w.do(func(n platform.Window) { n.SetFullScreen(v) })
}

// ToggleFullScreen enters full screen or leaves it.
func (w *Window) ToggleFullScreen() {
	w.do(func(n platform.Window) { n.SetFullScreen(!n.IsFullScreen()) })
}

// IsFullScreen reports whether the window is in full screen.
func (w *Window) IsFullScreen() bool { return get(w, platform.Window.IsFullScreen) }

// Center moves the window to the center of its screen.
func (w *Window) Center() { w.do(platform.Window.Center) }

// SetTitle sets the native window title.
func (w *Window) SetTitle(title string) {
	w.do(func(n platform.Window) {
		w.title = title
		w.applyTitle(n)
	})
}

// Title returns the window title, without the mark of an edited document
// (see SetDocumentEdited).
func (w *Window) Title() string {
	return get(w, func(platform.Window) string { return w.title })
}

// SetRepresentedFile tells which file the window shows, "" for none. On
// macOS the title bar shows its icon, which the user can drag, and
// Command-clicking the title lists the folders it is in. Other platforms
// show nothing. Documents (NewDocuments) set it for their windows.
func (w *Window) SetRepresentedFile(path string) {
	if path != "" {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}
	w.do(func(n platform.Window) {
		w.representedFile = path
		n.SetRepresentedFile(path)
	})
}

// RepresentedFile returns the path SetRepresentedFile set.
func (w *Window) RepresentedFile() string {
	return onMainValue(func() string { return w.representedFile })
}

// SetDocumentEdited tells whether the window's document has unsaved
// changes: a dot in the close button on macOS, and a "*" before the title
// on Linux and Windows, as Notepad and gedit show it. Documents
// (NewDocuments) set it for their windows.
func (w *Window) SetDocumentEdited(edited bool) {
	w.do(func(n platform.Window) {
		if w.documentEdited == edited {
			return
		}
		w.documentEdited = edited
		n.SetDocumentEdited(edited)
		w.applyTitle(n)
	})
}

// IsDocumentEdited reports what SetDocumentEdited set.
func (w *Window) IsDocumentEdited() bool {
	return onMainValue(func() bool { return w.documentEdited })
}

// applyTitle gives the native window its title, marked when the document
// is edited where the title bar has no other mark. Main thread only.
func (w *Window) applyTitle(n platform.Window) {
	title := w.title
	if w.documentEdited && runtime.GOOS != "darwin" {
		title = "*" + title
	}
	n.SetTitle(title)
}
