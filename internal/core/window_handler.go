package core

import (
	"cmp"
	"log"
	"net/url"
	"strings"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func (w *Window) readyToShow() {
	if w.readyShow {
		return
	}
	w.readyShow = true
	fire(&w.onReadyToShow)
}

// windowHandler receives native window events.
type windowHandler struct{ w *Window }

func (h *windowHandler) ShouldClose() bool {
	e := &CloseEvent{Window: h.w, Quitting: App.quitting}
	fire1(&h.w.onClose, e)
	if !e.prevented {
		h.w.closeState()
	}
	return !e.prevented
}

func (h *windowHandler) Closed() {
	w := h.w
	if w.native == nil {
		return
	}
	stopDownloads(w)
	w.cancelDataDrag()
	w.destroyWebViews()
	w.detachContent()
	w.native = nil
	w.destroyed.Store(true)
	w.detachSession()

	windows.Lock()
	for i, x := range windows.list {
		if x == w {
			windows.list = append(windows.list[:i:i], windows.list[i+1:]...)
			break
		}
	}
	if windows.focused == w {
		windows.focused = nil
		scheduleActive()
	}
	children := []*Window{}
	for _, x := range windows.list {
		if x.parent == w {
			children = append(children, x)
		}
	}
	windows.Unlock()

	// Children close with their parent, which reports the last window
	// once they are all gone.
	closingParents++
	for _, c := range children {
		c.destroy()
	}
	closingParents--
	w.mu.Lock()
	cancel := w.pageCancel
	w.mu.Unlock()
	cancel()

	fire(&w.onClosed)
	if closingParents == 0 && len(Windows()) == 0 {
		App.lastWindowClosed()
	}
}

// closingParents counts the windows closing their children (main thread
// only).
var closingParents int

func (h *windowHandler) Focused() {
	backgroundShow = false
	windows.Lock()
	windows.focused = h.w
	windows.Unlock()
	focusCount++
	h.w.focusKnown, h.w.focusedAt = true, focusCount
	scheduleActive()
	fire(&h.w.onFocus)
}

func (h *windowHandler) Blurred() {
	windows.Lock()
	if windows.focused == h.w {
		windows.focused = nil
	}
	windows.Unlock()
	scheduleActive()
	fire(&h.w.onBlur)
}

func (h *windowHandler) MenuItemClicked(id int) {
	if h.w.native != nil {
		menuItemClicked(id, h.w)
	}
}

// ThumbButtonClicked runs the Click of the thumbnail toolbar button at id,
// the position SetThumbBar gave it. The shell only reports clicks of
// buttons that are shown and enabled, and the toolbar's size keeps the
// slice's, so the check is for the cross-layer id alone.
func (h *windowHandler) ThumbButtonClicked(id int) {
	if h.w.native != nil && id >= 0 && id < len(h.w.thumbBar) {
		if b := &h.w.thumbBar[id]; b.Click != nil {
			b.Click(b, h.w)
		}
	}
}

func (h *windowHandler) Resized()           { h.w.stateChanged(); h.w.placeFlyouts(); fire(&h.w.onResize) }
func (h *windowHandler) Moved()             { h.w.stateChanged(); h.w.placeFlyouts(); fire(&h.w.onMove) }
func (h *windowHandler) Minimized()         { h.w.stateChanged(); fire(&h.w.onMinimize) }
func (h *windowHandler) Restored()          { h.w.stateChanged(); fire(&h.w.onRestore) }
func (h *windowHandler) Maximized()         { h.w.stateChanged(); fire(&h.w.onMaximize) }
func (h *windowHandler) Unmaximized()       { h.w.stateChanged(); fire(&h.w.onUnmaximize) }
func (h *windowHandler) EnteredFullScreen() { h.w.stateChanged(); fire(&h.w.onEnterFullScreen) }
func (h *windowHandler) LeftFullScreen()    { h.w.stateChanged(); fire(&h.w.onLeaveFullScreen) }
func (h *windowHandler) TitleBarChanged() {
	h.w.sendTitleBar()
	if c := h.w.conn; c != nil && c.TitleBarChanged != nil {
		c.TitleBarChanged()
	}
}

func (h *windowHandler) Message(msg string) { h.w.handleMessage(msg) }

func (h *windowHandler) WillNavigate(nav platform.Navigation) bool {
	if doc := h.w.html; nav.IsMainFrame && nav.Reload && doc != nil && doc.shown {
		// The reload of a document LoadHTML loaded loads it again.
		postMain(func() {
			if w := h.w; w.html == doc && w.native != nil {
				w.loadHTML(w.native, doc.html, doc.baseURL)
			}
		})
		return false
	}
	if !nav.IsMainFrame || nav.Unasked {
		return true
	}
	if h.w.untrusted && h.w.onWillNavigate.len() == 0 {
		return pageOrigin(nav.URL) == h.w.origin
	}
	e := &NavigateEvent{URL: nav.URL, UserInitiated: nav.UserInitiated}
	fire1(&h.w.onWillNavigate, e)
	return !e.prevented
}

func (h *windowHandler) NavigationStarted(string) {}

// pageOrigin returns the origin of a page at rawURL, as scheme://host,
// that of the page that made it for a blob: URL.
func pageOrigin(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	if strings.EqualFold(u.Scheme, "blob") {
		if u, err = url.Parse(u.Opaque); err != nil {
			return ""
		}
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func (h *windowHandler) NavigationCommitted(url string) {
	if doc := h.w.html; doc != nil {
		switch {
		case doc.shown:
			h.w.html = nil // another document replaced it
		case doc.isAt(url):
			doc.shown = true
		}
	}
	h.w.trusted = h.w.isTrusted(url)
	if h.w.untrusted {
		h.w.origin = pageOrigin(url)
	}
	h.w.outMu.Lock()
	h.w.domReady = false
	h.w.outMu.Unlock()
	h.w.resetPage()
	h.w.contextTarget = nil
	h.w.themeColorPending = true
	fire1(&h.w.onDidNavigate, url)
}

func (h *windowHandler) LoadFinished() {
	h.w.themeColorSettled()
	fire(&h.w.onDidFinishLoad)
	// Pages without the bridge (e.g. images) never report DOM ready.
	h.w.readyToShow()
}

func (h *windowHandler) LoadFailed(url string, code int, desc string) {
	h.w.themeColorSettled()
	loads := h.w.loads
	fire1(&h.w.onDidFailLoad, &LoadError{URL: url, Code: code, Description: desc})
	// A page that failed to load never reports DOM ready, and its load
	// never finishes: a window shown from OnReadyToShow would stay hidden
	// for good. A listener that loaded another page instead, as one of
	// the app's saying what went wrong, leaves the window to that page.
	if h.w.loads == loads {
		h.w.readyToShow()
	}
}

func (h *windowHandler) TitleChanged(title string) {
	if title == "" {
		return
	}
	e := &TitleEvent{Title: title}
	fire1(&h.w.onPageTitleUpdated, e)
	if !e.prevented && h.w.native != nil {
		h.w.title = title
		h.w.applyTitle(h.w.native)
	}
}

func (h *windowHandler) NewWindow(req platform.NewWindowRequest) platform.Window {
	h.w.mu.Lock()
	handler := h.w.openHandler
	h.w.mu.Unlock()
	r := WindowOpenRequest{URL: req.URL, FrameName: req.FrameName, Width: req.Width, Height: req.Height, UserInitiated: req.UserInitiated}
	if handler == nil {
		if h.w.untrusted {
			return nil
		}
		if u, err := url.Parse(req.URL); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
			// Pass only the URL to the goroutine. Capturing Shell here
			// keeps its entire method table in every app.
			go func(url string) { Shell.OpenExternal(url) }(req.URL)
		}
		return nil
	}
	opts := handler(r)
	if opts == nil {
		return nil
	}
	o := *opts
	if o.Width == 0 && req.Width > 0 {
		o.Width, o.Height = req.Width, req.Height
	}
	// The webview loads the URL itself, in the opener's session.
	o.URL = ""
	o.Page.Session = h.w.pageSession()
	bg, err := backgroundOption(o.BackgroundColor)
	if err != nil {
		log.Printf("iuf: window open handler: %v", err)
	}
	tint, err := backgroundOption(o.VibrancyTint)
	if err != nil {
		log.Printf("iuf: window open handler: %v", err)
	}
	child := newWindow(o, bg, tint, req.Native, nil)
	return child.native
}

func (h *windowHandler) ClosedByPage() {
	if h.w.host == nil { // a web view's page does not close its window
		h.w.close()
	}
}

func (h *windowHandler) RenderProcessGone(reason string) { fire1(&h.w.onRenderGone, reason) }

func (h *windowHandler) AudibleChanged(audible bool) {
	if audible == h.w.audible {
		return
	}
	h.w.audible = audible
	fire1(&h.w.onAudibleChanged, audible)
}

// ZoomChanged tells the page and its window of a zoom the user chose, as
// SetZoomFactor does of the app's.
func (h *windowHandler) ZoomChanged() { h.w.zoomChanged() }

func (h *windowHandler) CaptureStateChanged(kind platform.CaptureKind, state platform.CaptureState) {
	k := CaptureKind(kind)
	if !k.valid() || state == h.w.capture[k] {
		return
	}
	h.w.capture[k] = state
	for _, fn := range h.w.onCaptureStateChanged.snapshot() {
		fn(k, CaptureState(state))
	}
}

// filesDropped tells OnFileDrop listeners, and the app's own pages, about
// dropped files.
func (w *Window) filesDropped(paths []string, x, y int) {
	if len(paths) == 0 {
		return
	}
	if n, ok := w.native.(*webViewNative); ok {
		// Where the web view shows in its window, scaled as it shows.
		sx, sy := cmp.Or(n.scaleX, 1), cmp.Or(n.scaleY, 1)
		x, y = int(n.frame.X+float64(x)*sx), int(n.frame.Y+float64(y)*sy)
	}
	fire1(&w.top().onFileDrop, &FileDropEvent{Paths: paths, X: x, Y: y})
	// Local paths are none of other pages' business.
	if w.trusted {
		if msg, err := encodeEvent(fileDropEvent, FileDropEvent{Paths: paths, X: x, Y: y}); err == nil {
			w.enqueue(msg, true)
		}
	}
}
