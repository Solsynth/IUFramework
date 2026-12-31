package core

// OnClose is called when the window is about to close. Call
// e.PreventDefault to keep it open, except when the OS ends the session
// (see Application.OnBeforeQuit): the window closes then all the same.
func (w *Window) OnClose(fn func(e *CloseEvent)) (off func()) { return w.onClose.add(fn, false) }

// OnClosed is called after the window has been closed.
func (w *Window) OnClosed(fn func()) (off func()) { return w.onClosed.add(fn, false) }

// OnFocus is called when the window gains focus.
func (w *Window) OnFocus(fn func()) (off func()) { return w.onFocus.add(fn, false) }

// OnBlur is called when the window loses focus.
func (w *Window) OnBlur(fn func()) (off func()) { return w.onBlur.add(fn, false) }

// OnShow is called when the window is shown.
func (w *Window) OnShow(fn func()) (off func()) { return w.onShow.add(fn, false) }

// OnHide is called when the window is hidden.
func (w *Window) OnHide(fn func()) (off func()) { return w.onHide.add(fn, false) }

// OnReadyToShow is called once, when the first page is ready to be
// displayed. Create the window with Hidden and call Show here to avoid a
// visual flash. A page that failed to load makes the window ready too,
// unless an OnDidFailLoad listener loaded another, which the window then
// waits for. A window showing Content is ready once it drew its first
// frame, which a hidden window draws while hidden.
func (w *Window) OnReadyToShow(fn func()) (off func()) { return w.onReadyToShow.add(fn, false) }

// OnResize is called after the window was resized.
func (w *Window) OnResize(fn func()) (off func()) { return w.onResize.add(fn, false) }

// OnFileDrop is called when files, for example from Finder or Explorer, are
// dropped on the page, with their paths. The app's own pages also get them,
// through onFileDrop of iuf-runtime. In a window showing native UI, it
// gets the files no element takes (ui.Element.DroppedFiles), with X and Y
// in DIPs.
//
// The page's own drag and drop keeps working: drop events still reach it
// with the File objects, and drags that start in the page are left alone.
// Only where the page does not handle dragged files are they accepted, so
// that dropping them there reaches OnFileDrop instead of replacing the page
// with the file.
func (w *Window) OnFileDrop(fn func(e *FileDropEvent)) (off func()) {
	return w.onFileDrop.add(fn, false)
}

// OnMove is called after the window was moved.
func (w *Window) OnMove(fn func()) (off func()) { return w.onMove.add(fn, false) }

// OnMaximize is called when the window is maximized.
func (w *Window) OnMaximize(fn func()) (off func()) { return w.onMaximize.add(fn, false) }

// OnUnmaximize is called when the window leaves the maximized state.
func (w *Window) OnUnmaximize(fn func()) (off func()) { return w.onUnmaximize.add(fn, false) }

// OnMinimize is called when the window is minimized.
func (w *Window) OnMinimize(fn func()) (off func()) { return w.onMinimize.add(fn, false) }

// OnRestore is called when the window is restored from minimized.
func (w *Window) OnRestore(fn func()) (off func()) { return w.onRestore.add(fn, false) }

// OnEnterFullScreen is called when the window entered full screen.
func (w *Window) OnEnterFullScreen(fn func()) (off func()) {
	return w.onEnterFullScreen.add(fn, false)
}

// OnLeaveFullScreen is called when the window left full screen.
func (w *Window) OnLeaveFullScreen(fn func()) (off func()) {
	return w.onLeaveFullScreen.add(fn, false)
}

// OnPageTitleUpdated is called when the page's <title> changes. Preventing
// the event keeps the native window title.
func (p *Page) OnPageTitleUpdated(fn func(e *TitleEvent)) (off func()) {
	return p.w.onPageTitleUpdated.add(fn, false)
}

// OnWillNavigate is called before the page navigates to another URL, for
// example after a link click. Preventing the event cancels the navigation.
// It is not called for LoadURL and friends.
func (p *Page) OnWillNavigate(fn func(e *NavigateEvent)) (off func()) {
	return p.w.onWillNavigate.add(fn, false)
}

// OnDidNavigate is called when a navigation committed and a new page
// started.
func (p *Page) OnDidNavigate(fn func(url string)) (off func()) {
	return p.w.onDidNavigate.add(fn, false)
}

// OnDOMReady is called when the page's DOM is ready (DOMContentLoaded).
func (p *Page) OnDOMReady(fn func()) (off func()) { return p.w.onDOMReady.add(fn, false) }

// OnDidFinishLoad is called when the page finished loading.
func (p *Page) OnDidFinishLoad(fn func()) (off func()) { return p.w.onDidFinishLoad.add(fn, false) }

// OnDidFailLoad is called when the page failed to load.
func (p *Page) OnDidFailLoad(fn func(err *LoadError)) (off func()) {
	return p.w.onDidFailLoad.add(fn, false)
}

// OnRenderProcessGone is called when the web content process crashed or
// was killed. Call Reload to recover. On Windows, the reason
// "browser-exited" is the end of WebView2's browser process, which the
// app's pages share: each of them reports it, and Reload or LoadURL gives
// the page a new web view, without its back and forward history.
func (p *Page) OnRenderProcessGone(fn func(reason string)) (off func()) {
	return p.w.onRenderGone.add(fn, false)
}
