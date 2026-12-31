package core

// TitleBarStyle selects how the title bar of a framed window looks.
type TitleBarStyle string

// Title bar styles.
const (
	TitleBarDefault TitleBarStyle = "default"
	// TitleBarHidden gives the page the whole window while keeping the
	// window controls, which sit over it (see WindowOptions.TitleBarStyle).
	TitleBarHidden TitleBarStyle = "hidden"
	// TitleBarHiddenInset is TitleBarHidden with the window controls inset
	// further from the edges (macOS; TitleBarHidden elsewhere).
	TitleBarHiddenInset TitleBarStyle = "hiddenInset"
)

// DevTools selects whether the web inspector is available.
type DevTools int

// DevTools modes.
const (
	// DevToolsAuto enables the inspector unless the app was built for
	// production with `iuf build`.
	DevToolsAuto DevTools = iota
	DevToolsEnabled
	DevToolsDisabled
)

// Point is a position in screen coordinates.
type Point struct{ X, Y int }

// Size is a width and height in DIPs.
type Size struct{ Width, Height int }

// Rectangle is a position and size in screen coordinates (DIPs, origin at
// the top-left corner of the primary display).
type Rectangle struct{ X, Y, Width, Height int }

// WindowOptions configures NewWindow. The zero value is a visible,
// resizable 800x600 window centered on screen.
type WindowOptions struct {
	// OwnScene opens the window as a window of the system's own on iPad, beside
	// the app's others, which ios.multipleWindows in iuf.json allows. Elsewhere
	// it's a window as any: on a phone or Android, over the one before.
	OwnScene bool
	// Title of the window. Defaults to the application name. The title
	// follows the page's <title> unless an OnPageTitleUpdated listener
	// prevents it.
	Title string
	// URL is loaded right after the window is created. "/" and other URLs
	// without a scheme are pages of the app's frontend (see LoadURL).
	// Page.SessionState, when set, takes its place.
	URL string

	// Width and Height of the window in DIPs (default 800x600).
	Width, Height int
	// UseContentSize makes Width and Height describe the page area instead
	// of the whole window.
	UseContentSize bool
	// X and Y of the top-left corner. The window is centered when both are
	// zero, unless Position is set.
	X, Y int
	// Position, when set, is where the top-left corner goes, taken as
	// given even at 0, 0: the window is not centered, and X and Y are
	// ignored. Nil keeps the rule of X and Y.
	Position *Point
	// MinWidth, MinHeight, MaxWidth and MaxHeight limit the window's size,
	// or the page area's with UseContentSize; 0 means no limit.
	MinWidth, MinHeight int
	MaxWidth, MaxHeight int
	// FitContent sizes the page area to its page's content, and follows
	// it as it changes, as FlyoutOptions.FitContent sizes a flyout: a
	// panel showing a launcher's results, say. Width and Height are its
	// size until the page tells its own. MinWidth, MinHeight, MaxWidth
	// and MaxHeight bound it, and the work area of its display. It changes
	// only when the content's size does, and only in the dimension that
	// changed, so a size the user gives a resizable window holds until
	// then, and not while the window is maximized or in full screen.
	// Native UI (Content) does not fit.
	FitContent bool

	// Hidden creates the window without showing it. Call Show, typically
	// from OnReadyToShow, to avoid a blank window while the page loads.
	Hidden bool
	// ConsumeActivationClick consumes the click that makes a non-key
	// window key, without sending the press to its content (macOS,
	// Windows). It applies to the page, native UI and embedded WebViews;
	// system window controls keep their own behavior, while custom
	// title-bar drag regions (`--app-region: drag`, `ui.Element.DragWindow`)
	// require the window to be active first. On Windows, a regular
	// WebView2 page (without Content) disables its child control while
	// inactive so the activation click reaches the host window, which
	// also prevents wheel scrolling, hover and file drops on that page
	// until the window is active; native UI and embedded WebViews keep
	// all three while inactive. By default the activation click also
	// reaches the content. Other platforms ignore it.
	ConsumeActivationClick bool
	// Frameless removes the title bar and window chrome. Mark draggable
	// areas with the CSS `--app-region: drag`.
	Frameless bool
	// TitleBarStyle hides the title bar but keeps the window controls, so
	// the page fills the window and draws its own title bar under them:
	// the traffic lights on macOS, and minimize, maximize and close at the
	// top corner on Linux and Windows. On Linux they are GTK's own title
	// buttons, and the desktop's button layout decides which show and on
	// which side, possibly none. Pages keep clear of them with the
	// --iuf-titlebar-* CSS variables and drag the window by their title
	// bar with --app-region: drag, as in a frameless window; native UI
	// with ui.Context.TitleBar and ui.Element.DragWindow.
	TitleBarStyle TitleBarStyle
	// TrafficLightPosition moves the window controls of a window with a
	// hidden title bar (macOS): the top-left corner of the close button
	// goes this far from the top-left corner of the window.
	TrafficLightPosition *Point
	// TitleBarHeight is the height of the title bar that the page of a
	// window with a hidden title bar draws: the window controls fill it on
	// Windows and are centered in it on Linux and macOS, where
	// TrafficLightPosition, if set, wins over it. Zero is 32 on Windows, as
	// Windows 11's own title bars, the height of the desktop's header bars
	// on Linux, and AppKit's own on macOS.
	TitleBarHeight int
	// HideWindowButtons hides the window controls of a window with a hidden
	// title bar (TitleBarStyle), which keeps the rest of it: the shadow,
	// the rounded corners and the resizing edges, the top one included,
	// which a Frameless window lacks on Windows. The page or the view draws
	// its own controls, anywhere, and calls Minimize, Maximize, Unmaximize
	// and Close; the --iuf-titlebar-* CSS variables and
	// ui.Context.TitleBar are then zero.
	HideWindowButtons bool
	// HideTabsWhenPushed hides the bar of tabs on phones while this window,
	// pushed (Window.Push) onto a tab's stack, is on it, with the windows
	// pushed over it, as UIKit's hidesBottomBarWhenPushed. It has no effect
	// on desktops.
	HideTabsWhenPushed bool

	DisableResize   bool
	DisableMove     bool
	DisableMinimize bool
	DisableMaximize bool
	DisableClose    bool
	// DisableFocus keeps the window from taking focus or activating the
	// application when shown or clicked: pointer input still reaches the
	// window, Focus is a no-op, and IsFocused stays false. Because it never
	// takes keyboard focus, it cannot receive text input. Desktop only;
	// flyouts follow FlyoutOptions.Focusable instead.
	DisableFocus      bool
	DisableFullScreen bool
	DisableShadow     bool
	AlwaysOnTop       bool
	FullScreen        bool
	// Maximized creates the window maximized.
	Maximized bool
	// SkipTaskbar hides the window from the taskbar (Linux, Windows).
	SkipTaskbar bool
	// AutoHideMenuBar keeps the window's menu bar out of sight until the
	// user presses Alt or F10, and hides it again once they leave it
	// (Linux, Windows). Its keyboard shortcuts work all along.
	AutoHideMenuBar bool
	// Transparent makes the window background transparent, so a page with a
	// transparent background shows the desktop through.
	Transparent bool
	// BackgroundColor fills the window until the page paints, which avoids
	// a flash of another color while it loads. CSS syntax: "#1e1e1e",
	// "#rgba", "rgb(30 30 30)", or "light-dark(#f5f5f7, #1e1e1e)" for a
	// page that follows the light or dark appearance.
	BackgroundColor string
	// Vibrancy puts a translucent, blurred material behind a transparent
	// page, or behind native UI where it draws no background (macOS and
	// Windows 11 22H2), e.g. VibrancySidebar; ui.Context.Vibrancy tells
	// native UI whether it shows. On Windows, only a window created with a
	// material can show one, and it has no menu bar: Alt and F10 open its
	// menus in a popup.
	Vibrancy Vibrancy
	// VibrancyTint tints the material, in the syntax of BackgroundColor:
	// "#80ff0000", "rgba(255, 0, 0, 0.5)", or "light-dark(...)" to follow
	// the appearance. Only macOS 26's Liquid Glass takes a tint; other
	// materials and platforms ignore it.
	VibrancyTint string
	// CornerRadius rounds a frameless window's corners on macOS, in DIPs:
	// its content and material are cut to them, and its shadow follows
	// them, as a launcher's or a floating panel's. The window need not be
	// Transparent: its BackgroundColor fills its content, inside the
	// corners. On a titled window, macOS draws its corners at this radius
	// in place of the system's, and still widens them near the rounded
	// corners of a display, as it does its own. For that IUF overrides
	// private methods of AppKit's window frame, in classes it defines
	// only when it creates the app's first titled window with a radius:
	// App Review may reject an app for the Mac App Store that uses private
	// API, so such an app should give its titled windows none. A
	// frameless window's corners use public API alone. Windows 11 rounds a
	// frameless window given one with the corners of its own windows,
	// whatever the radius. On Windows 10 and Linux, whose windows keep
	// square corners, a Transparent frameless window's native UI cuts its
	// frames to the radius itself, as does, on Linux, a Transparent one
	// with a hidden title bar (TitleBarHidden, TitleBarHiddenInset), which
	// the window manager does not decorate.
	CornerRadius int
	// Opacity of the window between 0 and 1 (default 1).
	Opacity float64
	// IgnoreMouseEvents creates the window letting the mouse through to
	// what is behind it, as SetIgnoreMouseEvents(true) does: an overlay
	// that marks a part of the screen never takes a click, not even
	// between its creation and that call.
	IgnoreMouseEvents bool
	// ContentProtection creates the window excluded from screenshots and
	// screen recordings, as SetContentProtection(true) does: a recording
	// HUD or selection overlay never flashes into a capture between its
	// creation and that call (macOS, Windows).
	ContentProtection bool
	// Parent makes this window a child window that stays on top of it
	// and closes with it. It can go to any display, and stays where it is
	// as its parent moves. On macOS it is ordered above its parent
	// whenever the parent comes in front, stays above a parent that is
	// AlwaysOnTop, goes with it into full screen, and hides while the
	// parent is minimized or hidden. The Parent may be a flyout, a tray's
	// included: without X and Y, the window is centered over it, in the
	// work area of its display, and stays above it.
	Parent *Window
	// Modal makes a child window modal to its Parent, which takes no
	// input until it closes: a sheet of the parent on macOS, unless the
	// parent is a flyout. A flyout stays open while a window is modal to
	// it, wherever the keyboard goes, and closing the flyout closes the
	// window: a confirmation a tray's flyout asks for, wider than it.
	Modal bool

	// Panel makes the window a panel, as the windows of launchers and
	// quick entry (Spotlight, Raycast) are: it floats above the windows of
	// all apps, on whichever Space or virtual desktop the user is on, over
	// full-screen apps too, and stays out of the taskbar, the Dock and the
	// app switcher. It cannot be minimized, maximized or go full screen. On
	// macOS, showing or focusing it gives it the keyboard without
	// activating the app, so the app the user was in stays active and gets
	// the keyboard back when the panel hides.
	Panel bool

	// Page configures the window's web page.
	Page PageOptions

	// StateKey remembers the window's position, size, and maximized and
	// full screen state under this key, in window-state.json in
	// PathUserData or the store of App.SetWindowStateStore, saved when
	// the window closes and when the app quits. A window created with the
	// same key, for example at the next launch, gets them back as long as
	// it would show on a connected display: they override X, Y, Position,
	// Width, Height, Maximized and FullScreen. With UseContentSize, the
	// size limits are still the page area's.
	// App.ClearWindowStates forgets them.
	StateKey string

	// Content makes the window show a user interface IUF draws itself,
	// on the GPU where it can, instead of a web page: create it with
	// package ui. The window then has no page (Window.Page is nil): URL
	// and Page are ignored.
	//
	// The view first runs once NewWindow returned, so that it can use the
	// window NewWindow returns, kept in a variable:
	//
	//	a.win = iuf.NewWindow(iuf.WindowOptions{Content: ui.View(func() {
	//		ui.Text(a.win.Title())
	//	})})
	//
	// Called on the main thread, as in App.WhenReady or an event handler,
	// NewWindow leaves showing the window to the main loop's next turn, or
	// to the first method that acts on it, such as IsVisible or Maximize,
	// which finds it shown. Called from another goroutine, NewWindow shows
	// the window and returns while the main thread goes on drawing it:
	// guard the variable there, or set it with Window.Update.
	Content Content
}

// WindowState is what WindowOptions.StateKey remembers of a window: its
// bounds in the normal state, which it gets back when it leaves the
// maximized or full screen state, and that state.
type WindowState struct {
	X          int  `json:"x"`
	Y          int  `json:"y"`
	Width      int  `json:"width"`
	Height     int  `json:"height"`
	Maximized  bool `json:"maximized,omitempty"`
	FullScreen bool `json:"fullScreen,omitempty"`
	// PixelX, PixelY, PixelWidth and PixelHeight are the normal bounds in
	// the screen's pixels, which Windows keeps: where displays have
	// different scales, X and Y change with the scales, and earlier
	// versions' cannot tell the displays apart. Without them, a window is
	// centered there when the displays have different scales.
	PixelX      int `json:"pixelX,omitzero"`
	PixelY      int `json:"pixelY,omitzero"`
	PixelWidth  int `json:"pixelWidth,omitzero"`
	PixelHeight int `json:"pixelHeight,omitzero"`
}

// WindowStateStore keeps the states of the windows with a
// WindowOptions.StateKey, by key, for App.SetWindowStateStore. IUF calls
// it on the main thread, so it should return quickly. It keeps every
// field of a state, as JSON does: on Windows, a window whose state lost
// its pixels (WindowState.PixelX) is centered when the displays have
// different scales.
//
// In a quit, the states are saved after the OnBeforeQuit listeners have
// run, as each window closes, and once more after the event loop has
// stopped, right before the OnQuit listeners run: states that the app
// removes from the store itself in OnBeforeQuit are written again.
// App.ClearWindowStates drops them for good instead, from any of those
// listeners or at any other time, through SaveWindowStates with no
// states.
type WindowStateStore interface {
	// LoadWindowStates returns the saved states. It is called once, when
	// the first window with a StateKey is created. Without states (nil, or
	// an error) windows get their options.
	LoadWindowStates() (map[string]WindowState, error)
	// SaveWindowStates replaces the saved states with states, which the
	// store may keep. It is called when a window with a StateKey closes
	// and when the app quits, if a state changed, and with an empty map
	// by App.ClearWindowStates. After an error the next call saves the
	// states again.
	SaveWindowStates(states map[string]WindowState) error
}

// SetWindowStateStore keeps the states of windows (WindowOptions.StateKey)
// in s, such as the app's own database, instead of window-state.json in
// PathUserData. nil restores the file. Call it before the first window
// with a StateKey is created, usually before Run. Browsers keep no window
// state, and never call s.
func (a *Application) SetWindowStateStore(s WindowStateStore) {
	a.mu.Lock()
	a.stateStore = s
	a.mu.Unlock()
}

// ClearWindowStates forgets the states of the windows
// (WindowOptions.StateKey), as an app's "Reset settings" does: it saves
// no states to the store (window-state.json, or the store of
// SetWindowStateStore, with an empty map), and the windows save theirs no
// more for the rest of the run. The windows open keep their bounds; those
// created afterwards, as those of the next launch, get their options.
// It may be called at any time, from any goroutine, from the OnBeforeQuit,
// OnWillQuit and OnQuit listeners too, which run before the quit's last
// save, and before Run. It returns the store's error; the next save, when
// a window closes or the app quits, tries again.
func (a *Application) ClearWindowStates() error { return onMainValue(clearWindowStates) }
