package core

import (
	"context"
	"fmt"
	"image/color"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/surface"
)

// Window is a native window hosting a web page, or the Content of package
// ui. Create windows with NewWindow once the application is ready.
type Window struct {
	id     int
	parent *Window
	// flyout places a window NewFlyout created, at flyoutSize, the size
	// it asked for. Main thread only.
	flyout     *platform.Flyout
	flyoutSize platform.Size
	// panel is WindowOptions.Panel.
	panel bool
	// cornerRadius is WindowOptions.CornerRadius: the content rounds its
	// own corners to it where the system does not (Windows 10, Linux).
	cornerRadius int
	// transparent is WindowOptions.Transparent: the window shows what is
	// behind it, so that the arc of its corners has something to show.
	// frameless is WindowOptions.Frameless.
	transparent, frameless bool
	// active tells that the window is drawn as active (active.go);
	// focusKnown, that it had the keyboard once or showed without it;
	// keepActive, that SetActiveAppearance keeps it active. Main thread
	// only.
	active, focusKnown, keepActive bool
	// focusedAt orders the windows by when they last had the keyboard,
	// from focusCount, 0 for never: raiseApp shows the latest. Main
	// thread only.
	focusedAt uint64
	// fit sizes a window that takes its page's size (FitContent), nil
	// for others. Main thread only.
	fit *fitContent
	// host is the window a web view is in, for the page of a web view
	// (webView); webViews are the pages of a window's web views, guarded
	// by the lock of windows.
	host     *Window
	webView  *WebView
	webViews []*Window
	// focusShown gives the keyboard to the web view of the window that was
	// focused before it showed, if it shows now. WebView.Focus sets it, so
	// that apps without web views don't link it. Main thread only.
	focusShown func()
	// pg is the window's page, which Page returns unless the window shows
	// native UI.
	pg *Page
	// content tells that the window shows WindowOptions.Content, which
	// the window hands to its surface as it attaches it and keeps no
	// reference to: the Content's view, and all it reaches, stays only as
	// long as the window is open (#1281). conn connects it to the native
	// surface (main thread only). devTools tells that PageOptions.DevTools
	// turned the developer tools on: the web inspector, or the inspector
	// of the Content.
	content      bool
	conn         *surface.Conn
	devTools     bool
	invalidating atomic.Bool
	// userScripts are the scripts the window's pages run at document
	// start: the bridge, the preferences and the preload script. Main
	// thread only.
	userScripts []platform.UserScript
	// secret starts every message of the bridge in this window's pages.
	// Only the bridge knows it, so messages posted from elsewhere (an
	// iframe of another origin) are ignored.
	secret string
	// runtimeName is kept for later builds of the page's scripts.
	runtimeName string
	// preload is PageOptions.PreloadScript, which the scripts of the pages
	// loaded later keep (pageScripts), in their iframes too with
	// preloadAllFrames.
	preload          string
	preloadAllFrames bool

	// native is only accessed on the main thread; nil once destroyed.
	native    platform.Window
	destroyed atomic.Bool
	shown     bool
	readyShow bool
	// loads counts the loads the app asked the page for, so that a failed
	// load knows whether its listeners started another. Main thread only.
	loads int
	// showLater tells that NewWindow left showing the window of native UI
	// to the main loop's next turn (settleShow), and framing that its
	// content draws a frame. Main thread only.
	showLater, framing bool
	// background is the BackgroundColor, if any. Main thread only.
	background *background
	// vibrancyTint is VibrancyTint, if any. Main thread only.
	vibrancyTint *background
	// hiddenTitleBar is a TitleBarStyle that hides the title bar: the pages
	// hear the room the window controls take. Main thread only.
	hiddenTitleBar bool
	menu           *Menu
	// thumbBar is what SetThumbBar set last; a button's Click is looked up
	// here by the position the shell reports. Main thread only.
	thumbBar []ThumbButton
	// title is the title the app or the page set; representedFile and
	// documentEdited are the document the window shows. Main thread only.
	title           string
	representedFile string
	documentEdited  bool
	// stateKey is WindowOptions.StateKey; stateTimer captures the state
	// once it settled. Main thread only.
	stateKey   string
	stateTimer *time.Timer
	// devSlot is the place, from 1, of a window without a stateKey in
	// what iuf dev keeps of the windows (restoreDevWindow), 0 for none.
	// Main thread only.
	devSlot int

	// trusted reports whether the current page may call bound methods.
	// Main thread only.
	trusted        bool
	trustedOrigins []string
	// untrusted is PageOptions.Untrusted; origin is the origin of its
	// current page. Main thread only.
	untrusted bool
	origin    string
	// html is the document LoadHTML loaded, while it is the page's or
	// about to be. Main thread only.
	html *htmlDocument

	mu                 sync.Mutex
	openHandler        func(WindowOpenRequest) *WindowOptions
	permissionHandler  func(PermissionRequest) bool
	authHandler        func(AuthRequest) AuthResponse
	certificateHandler func(CertificateError) bool
	clientCertHandler  func(ClientCertificateRequest) ClientCertificateResponse
	pageCtx            context.Context
	pageCancel         context.CancelFunc
	// channels are those of the current page, by the page's id for them.
	channels map[int64]*channel
	// closedEarly holds the channels the current page closed before
	// their calls made them, with the page's token.
	closedEarly map[int64]string
	// sourceStates holds the page-to-Go streams of the current page: its
	// state, which the sources' hook registers. It is opaque so a window
	// without sources names none of their types.
	sourceStates any
	// cancels are the calls of the current page that it may cancel, by
	// the page's id for them, with the page's token.
	cancels map[int64]pageCancel
	// ran holds the ids of the calls of the current page that ran and
	// are over, oldest first: a cancel that comes after their reply left
	// finds them here, and is dropped.
	ran []int64
	// canceledEarly holds the calls the current page canceled before
	// their calls made them, with the page's token.
	canceledEarly map[int64]string

	outMu    sync.Mutex
	outbox   []message
	flushing bool
	// held keeps events until the page's DOM is ready, so events sent right
	// after creating a window or during a navigation are not lost.
	held     []message
	domReady bool
	// pageSink, set for the browser tab of `iuf dev` a Window stands for
	// (devbrowser.go), takes the scripts of messages for the page, which a
	// web view would run.
	pageSink func(js string)

	onClose            listeners[func(*CloseEvent)]
	onClosed           listeners[func()]
	onFocus            listeners[func()]
	onBlur             listeners[func()]
	onShow             listeners[func()]
	onHide             listeners[func()]
	onReadyToShow      listeners[func()]
	onResize           listeners[func()]
	onFileDrop         listeners[func(*FileDropEvent)]
	onWillDownload     listeners[func(*DownloadEvent)]
	onDownloadDone     listeners[func(*Download)]
	onMove             listeners[func()]
	onMaximize         listeners[func()]
	onUnmaximize       listeners[func()]
	onMinimize         listeners[func()]
	onRestore          listeners[func()]
	onEnterFullScreen  listeners[func()]
	onLeaveFullScreen  listeners[func()]
	onPageTitleUpdated listeners[func(*TitleEvent)]
	onWillNavigate     listeners[func(*NavigateEvent)]
	onDidNavigate      listeners[func(string)]
	onDOMReady         listeners[func()]
	onDidFinishLoad    listeners[func()]
	onDidFailLoad      listeners[func(*LoadError)]
	onRenderGone       listeners[func(string)]

	// themeColor is the page's theme color, as its bridge told it, and
	// hasThemeColor whether it has one. themeColorPending is set from a
	// navigation's commit until the new page tells its color, which it
	// does by the time its DOM is ready; a page without the bridge (an
	// image) never does, and has none once it loaded. Main thread only.
	themeColor          platform.Color
	hasThemeColor       bool
	themeColorPending   bool
	onThemeColorChanged listeners[func(color.NRGBA, bool)]

	// audible is what the backend last told of the page's sound
	// (AudibleChanged), so that listeners hear only changes. Main thread
	// only.
	audible          bool
	onAudibleChanged listeners[func(bool)]

	// contextTarget is what the bridge recorded of the page's latest
	// contextmenu event, until a context menu opens; shownContextMenu
	// the menu shown last, whose items' Click is found by their weak IDs
	// once chosen (context_menu.go). Main thread only.
	contextTarget    *contextTarget
	shownContextMenu *Menu
	onContextMenu    listeners[func(*ContextMenuEvent)]
	// consoleHooked tells that the window's pages get the console script,
	// while the page has OnConsoleMessage listeners (console.go). Main
	// thread only.
	consoleHooked    bool
	onConsoleMessage listeners[func(ConsoleMessage)]
	onFileChooser    listeners[func(*FileChooser)]
	inFileChooser    bool // main thread only: inside handleFileChooser
	// capture is what the backend last told of the page's capture of
	// each CaptureKind (CaptureStateChanged), so that listeners hear only
	// changes. Main thread only.
	capture               [CaptureDisplay + 1]platform.CaptureState
	onCaptureStateChanged listeners[func(CaptureKind, CaptureState)]
}

// LoadError describes a failed page load.
type LoadError struct {
	URL         string
	Code        int
	Description string
}

func (e *LoadError) Error() string {
	return fmt.Sprintf("iuf: failed to load %s: %s (%d)", e.URL, e.Description, e.Code)
}

// WindowOpenRequest describes a window.open() call or a click on a
// target="_blank" link.
type WindowOpenRequest struct {
	URL       string
	FrameName string
	// Width and Height requested through window.open() features; 0 when
	// not specified.
	Width, Height int
	// UserInitiated is true when a user's gesture opened the window: a
	// click on the link, or a click or key press whose handler called
	// window.open(). It is false for a window a script opened on its own,
	// as a pop-up from a timer or at load, which a handler may refuse.
	UserInitiated bool
}

var windows struct {
	sync.Mutex
	nextID  int
	list    []*Window
	focused *Window
}

// focusCount counts the times a window took the keyboard
// (Window.focusedAt). Main thread only.
var focusCount uint64

// NewWindow creates a window. It must be called after the application is
// ready (see Application.WhenReady); when called from another goroutine it
// waits for that.
func NewWindow(opts WindowOptions) *Window {
	// Validate in the caller's goroutine so mistakes point at the call.
	bg, err := backgroundOption(opts.BackgroundColor)
	if err != nil {
		panic(err)
	}
	tint, err := backgroundOption(opts.VibrancyTint)
	if err != nil {
		panic(err)
	}
	return createWindow("NewWindow", opts, bg, tint, nil)
}

// createWindow creates a window, or a flyout, once the application is
// ready.
func createWindow(caller string, opts WindowOptions, bg, tint *background, flyout *flyoutOptions) *Window {
	main := isMainThread()
	if !main {
		App.waitReady()
	} else if !App.IsReady() {
		panic("iuf: " + caller + " called before the application is ready; create windows in App.WhenReady")
	}
	var w *Window
	onMain(func() {
		w = newWindow(opts, bg, tint, 0, flyout)
		if !main {
			// Called from another goroutine, NewWindow returns while the
			// main thread goes on drawing: the window of native UI shows
			// before it does, as one of a page.
			w.settleShow()
		}
	})
	if w == nil {
		// The event loop has already stopped.
		w = &Window{}
		w.pg = &Page{w}
		w.destroyed.Store(true)
	}
	return w
}

func backgroundOption(s string) (*background, error) {
	if s == "" {
		return nil, nil
	}
	bg, err := parseBackground(s)
	if err != nil {
		return nil, err
	}
	return &bg, nil
}

// backgroundColor returns the window's background for the current
// appearance, or nil. Main thread only.
func (w *Window) backgroundColor() *platform.Color {
	if w.background == nil {
		return nil
	}
	c := w.background.light
	if w.background.dark != c && backend().Theme().IsDark() {
		c = w.background.dark
	}
	return &c
}

// vibrancyTintColor returns the window's material tint for the current
// appearance, or nil. Main thread only.
func (w *Window) vibrancyTintColor() *platform.Color {
	if w.vibrancyTint == nil {
		return nil
	}
	c := w.vibrancyTint.light
	if w.vibrancyTint.dark != c && backend().Theme().IsDark() {
		c = w.vibrancyTint.dark
	}
	return &c
}

// updateBackgrounds gives windows with a light and a dark background the
// one of the current appearance. Main thread only.
func updateBackgrounds() {
	for _, w := range pageWindows() {
		if bg := w.background; w.native != nil && bg != nil && bg.light != bg.dark {
			w.native.SetBackgroundColor(*w.backgroundColor())
		}
		if tint := w.vibrancyTint; w.native != nil && tint != nil && tint.light != tint.dark {
			w.native.SetVibrancyTint(w.vibrancyTintColor())
		}
	}
}

func newWindow(opts WindowOptions, bg, tint *background, native uintptr, flyout *flyoutOptions) *Window {
	windows.Lock()
	windows.nextID++
	id := windows.nextID
	windows.Unlock()

	w := &Window{id: id, parent: opts.Parent, trustedOrigins: opts.Page.TrustedOrigins, untrusted: opts.Page.Untrusted, secret: randomText(), stateKey: opts.StateKey, background: bg, vibrancyTint: tint, content: opts.Content != nil, panel: opts.Panel && flyout == nil, active: true, cornerRadius: opts.CornerRadius, transparent: opts.Transparent, frameless: opts.Frameless}
	w.pg = &Page{w}
	if flyout != nil {
		w.fit = flyout.fit
	} else if opts.Content == nil && opts.FitContent {
		w.fit = &fitContent{
			min: platform.Size{Width: opts.MinWidth, Height: opts.MinHeight},
			max: platform.Size{Width: opts.MaxWidth, Height: opts.MaxHeight},
		}
	}
	w.hiddenTitleBar = !opts.Frameless && (opts.TitleBarStyle == TitleBarHidden || opts.TitleBarStyle == TitleBarHiddenInset)
	w.resetPage()
	popts := w.platformOptions(&opts)
	popts.BackgroundColor = w.backgroundColor()
	popts.Surface = opts.Content != nil
	popts.OwnScene = opts.OwnScene
	if opts.Transparent {
		// Backends keep transparent windows clear; so do theme changes.
		w.background = nil
	}
	popts.Native = native
	if flyout != nil {
		w.flyout = flyout.flyout
		if t := flyout.tray; t != nil {
			if t.native == nil {
				panic("iuf: NewFlyout: the tray was destroyed")
			}
			w.flyout.Tray = t.native
		}
		w.flyoutSize = platform.Size{Width: popts.Width, Height: popts.Height}
		popts.Flyout = w.flyout
		popts.Focusable = w.flyout.Focusable
		popts.Center = false
	}
	w.devTools = popts.DevTools
	if w.stateKey != "" {
		restoreWindowState(w.stateKey, popts)
	} else {
		w.restoreDevWindow(popts, native)
	}
	w.title = popts.Title
	if s := opts.Page.Session; s != nil && opts.Content == nil {
		store, err := s.attach()
		if err != nil {
			panic(fmt.Sprintf("iuf: cannot create window: %v", err))
		}
		w.joinSession(s)
		popts.DataStore = store
	}
	nw, err := backend().NewWindow(popts, &windowHandler{w})
	if err != nil {
		w.detachSession()
		panic(fmt.Sprintf("iuf: cannot create window: %v", err))
	}
	w.native = nw
	if opts.IgnoreMouseEvents {
		// Before the window shows, and on the turn that made it: no click
		// reaches it in between.
		nw.SetIgnoreMouseEvents(true)
	}
	if opts.ContentProtection {
		// Before the window shows, so it never appears in a capture frame.
		nw.SetContentProtection(true)
	}
	if w.stateKey != "" || w.devSlot > 0 {
		w.initState(popts)
	}
	if w.content {
		w.attachContent(opts.Content)
	} else {
		startContentRules(nw, opts.Page.ContentRules)
	}

	windows.Lock()
	windows.list = append(windows.list, w)
	windows.Unlock()

	fire1(&App.onWindowCreated, w)
	if !w.content {
		w.loadPage(opts.Page.SessionState, opts.URL)
	}
	switch {
	case opts.Hidden:
	case w.content:
		// The window of native UI shows, and its view runs for the first
		// frame, once NewWindow returned on the main thread, so that the
		// view can use what NewWindow returns (#1053): shown now, the
		// window would draw its first frame at once on some systems, as
		// AppKit may display a window it orders in and Windows a window
		// maximized as it shows. The frame the content asked for draws on
		// that turn as well, while the window is still hidden, as a
		// window made Hidden draws its first, or as it shows.
		w.showLater = true
		postMain(w.settleShow)
	default:
		w.Show()
	}
	return w
}

func (w *Window) platformOptions(o *WindowOptions) *platform.WindowOptions {
	po := o.Page
	x, y, center := o.X, o.Y, o.X == 0 && o.Y == 0
	if o.Position != nil {
		x, y, center = o.Position.X, o.Position.Y, false
	}
	p := &platform.WindowOptions{
		Title:              o.Title,
		X:                  x,
		Y:                  y,
		Width:              or(o.Width, 800),
		Height:             or(o.Height, 600),
		Center:             center,
		UseContentSize:     o.UseContentSize,
		ContentLimits:      o.UseContentSize,
		MinSize:            platform.Size{Width: o.MinWidth, Height: o.MinHeight},
		MaxSize:            platform.Size{Width: o.MaxWidth, Height: o.MaxHeight},
		Resizable:          !o.DisableResize,
		Movable:            !o.DisableMove,
		Minimizable:        !o.DisableMinimize,
		Maximizable:        !o.DisableMaximize,
		Closable:           !o.DisableClose,
		Focusable:          !o.DisableFocus,
		Fullscreenable:     !o.DisableFullScreen,
		AlwaysOnTop:        o.AlwaysOnTop,
		FullScreen:         o.FullScreen,
		Maximized:          o.Maximized,
		SkipTaskbar:        o.SkipTaskbar,
		AutoHideMenu:       o.AutoHideMenuBar,
		HasShadow:          !o.DisableShadow,
		Frameless:          o.Frameless,
		Transparent:        o.Transparent,
		TitleBarStyle:      string(o.TitleBarStyle),
		TitleBarHeight:     max(o.TitleBarHeight, 0),
		HideWindowButtons:  o.HideWindowButtons,
		HideTabsWhenPushed: o.HideTabsWhenPushed,
		Vibrancy:           string(o.Vibrancy),
		VibrancyTint:       w.vibrancyTintColor(),
		CornerRadius:       max(o.CornerRadius, 0),
		Opacity:            o.Opacity,
		Modal:              o.Modal,
		UserAgent:          po.UserAgent,
		UserAgentSuffix:    strings.TrimSpace(po.UserAgentSuffix),
		Zoom:               po.ZoomFactor,
		// Tab reaches every control, as desktop apps do, unless the app
		// asked for Safari's behavior.
		TabFocusesLinks:        !po.SafariTabFocus,
		NoBackgroundThrottling: po.BackgroundThrottling == ThrottlingOff,
		Autoplay:               po.Autoplay == AutoplayAllow,
		HighRefreshRate:        po.HighRefreshRate,
		SwipeNavigation:        po.SwipeNavigation,
		PinchZoom:              po.PinchZoom,
		ZoomControl:            po.ZoomControl,
		Schemes:                appSchemes(),
		Panel:                  o.Panel,
		PictureInPicture:       po.PictureInPicture,
		ConsumeActivationClick: o.ConsumeActivationClick,
	}
	if o.Panel {
		p.Minimizable, p.Maximizable, p.Fullscreenable = false, false, false
		p.AlwaysOnTop, p.SkipTaskbar = true, true
	}
	if p.Title == "" {
		p.Title = App.Name()
	}
	if p.Opacity <= 0 || p.Opacity > 1 {
		p.Opacity = 1
	}
	if p.Zoom <= 0 {
		p.Zoom = 1
	}
	switch po.DevTools {
	case DevToolsEnabled:
		p.DevTools = true
	case DevToolsAuto:
		p.DevTools = IsDev()
	}
	if o.TrafficLightPosition != nil {
		p.TrafficLightPosition = &platform.Point{X: o.TrafficLightPosition.X, Y: o.TrafficLightPosition.Y}
	}
	if o.Parent != nil && o.Parent.native != nil {
		p.Parent = o.Parent.native
		if o.Parent.flyout != nil && p.Center {
			p.Center = false
			p.X, p.Y = overFlyout(o.Parent.native.Bounds(), platform.Size{Width: p.Width, Height: p.Height})
		}
	}
	w.runtimeName = po.RuntimeName
	w.preload, w.preloadAllFrames = po.PreloadScript, po.PreloadAllFrames
	if w.fit != nil {
		w.fit.zoom = p.Zoom
	}
	p.UserScripts = w.pageScripts()
	// Kept to replace the preferences' and the locale's (sendPreferences,
	// pagesLocaleChanged).
	w.userScripts = p.UserScripts
	return p
}

// overFlyout returns where a window of size goes over a flyout at
// bounds: centered on it, and moved into the work area of its display,
// which a dialog wider than a flyout at the edge of the screen, as a
// tray's, would cross.
func overFlyout(bounds platform.Rect, size platform.Size) (x, y int) {
	r := platform.Rect{X: bounds.X + (bounds.Width-size.Width)/2, Y: bounds.Y + (bounds.Height-size.Height)/2, Width: size.Width, Height: size.Height}
	if wa := platform.WorkAreaFor(bounds, backend().Screen().Displays()); wa.Width > 0 && wa.Height > 0 {
		r.X = max(min(r.X, wa.X+wa.Width-r.Width), wa.X)
		r.Y = max(min(r.Y, wa.Y+wa.Height-r.Height), wa.Y)
	}
	return r.X, r.Y
}

func jsPlatform() string {
	if runtime.GOOS == "windows" {
		return "win32"
	}
	return runtime.GOOS
}

func or[T comparable](v, fallback T) T {
	var zero T
	if v == zero {
		return fallback
	}
	return v
}

// Windows returns all open windows in creation order.
func Windows() []*Window {
	windows.Lock()
	defer windows.Unlock()
	return append([]*Window(nil), windows.list...)
}

// FocusedWindow returns the focused window of this application, or nil.
func FocusedWindow() *Window {
	windows.Lock()
	defer windows.Unlock()
	return windows.focused
}

// CurrentWindow returns the window whose native UI (WindowOptions.Content)
// is running: the window whose view is being made, or whose event handler,
// effect, timer, posted function or frame runs, as ui.Current finds its
// context; a flyout's own window in a flyout. It is how a view, or a
// component deep in one, finds the window it is in, to parent a dialog to
// it or close it, whether or not the window is focused:
//
//	ui.Button("Close").OnClick(func() { iuf.CurrentWindow().Close() })
//
// Outside those, as on another goroutine or in a web page's bound methods,
// it returns nil: a goroutine takes the window before it starts.
func CurrentWindow() *Window {
	if !isMainThread() {
		return nil
	}
	current := surface.Current
	if current == nil {
		return nil
	}
	if conn := current(); conn != nil {
		w, _ := conn.Window.(*Window)
		return w
	}
	return nil
}

// WindowByID returns the window with the given id, or nil.
func WindowByID(id int) *Window {
	windows.Lock()
	defer windows.Unlock()
	for _, w := range windows.list {
		if w.id == id {
			return w
		}
	}
	return nil
}
