package core

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// LoadURL navigates the page to url. A URL without a scheme, such as "/" or
// "/settings?tab=1", is a page of the app's frontend: the dev server at
// devUrl during `iuf dev`, the frontend built into the app otherwise (see
// SetFrontend). Besides http(s) URLs, schemes registered with
// protocol.Handle (package protocol) can be used.
func (p *Page) LoadURL(rawURL string) error {
	if p.w.content {
		return errNoPage
	}
	resolved, err := resolveURL(rawURL)
	if err != nil {
		return err
	}
	p.w.page(func(n platform.Window) {
		p.w.html = nil
		p.w.loads++
		n.LoadURL(resolved)
	})
	return nil
}

// LoadFile loads a local HTML file. Relative paths are resolved against the
// working directory, then against the directory of the executable (and the
// Resources directory of a macOS app bundle).
func (p *Page) LoadFile(path string) error {
	if p.w.content {
		return errNoPage
	}
	abs, err := resolveFile(path)
	if err != nil {
		return err
	}
	p.w.page(func(n platform.Window) {
		p.w.html = nil
		p.w.loads++
		n.LoadFile(abs, filepath.Dir(abs))
	})
	return nil
}

func resolveFile(path string) (string, error) {
	if filepath.IsAbs(path) {
		if _, err := os.Stat(path); err != nil {
			return "", err
		}
		return path, nil
	}
	candidates := []string{}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, path))
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, filepath.Join(dir, path), filepath.Join(dir, "..", "Resources", path))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("iuf: file %q not found", path)
}

// isTrusted reports whether a page at rawURL may call bound methods.
func (w *Window) isTrusted(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || w.untrusted {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	switch {
	case scheme == "about" || scheme == "file" || scheme == frontendScheme:
		return true
	case isHandled(scheme):
		return true
	}
	origin := scheme + "://" + strings.ToLower(u.Host)
	if isDevOrigin(origin) {
		return true
	}
	for _, o := range w.trustedOrigins {
		if o == "*" || strings.EqualFold(strings.TrimSuffix(o, "/"), origin) {
			return true
		}
	}
	if IsDev() && (scheme == "http" || scheme == "https") {
		switch u.Hostname() {
		case "localhost", "127.0.0.1", "::1":
			return true
		}
	}
	return false
}

// LoadHTML loads an HTML string. Relative URLs in it resolve against
// baseURL, which may be empty, and the page is at baseURL, or about:blank.
// Reloading the page, with Reload or from the page, loads html again.
func (p *Page) LoadHTML(html, baseURL string) {
	p.w.page(func(n platform.Window) { p.w.loadHTML(n, html, baseURL) })
}

// htmlDocument is a document LoadHTML loaded.
type htmlDocument struct {
	html, baseURL string
	// shown is set once the page committed it.
	shown bool
}

// loadHTML loads html into the page and remembers it for its reloads: web
// views reload the page's URL instead, the base URL or a blank page. Main
// thread only.
func (w *Window) loadHTML(n platform.Window, html, baseURL string) {
	w.html = &htmlDocument{html: html, baseURL: baseURL}
	w.loads++
	n.LoadHTML(html, baseURL)
}

// isAt reports whether url, which the page committed, is the document's,
// fragments aside.
func (d *htmlDocument) isAt(url string) bool {
	base := d.baseURL
	if base == "" {
		base = "about:blank"
	}
	trim := func(u string) string {
		u, _, _ = strings.Cut(u, "#")
		return strings.TrimSuffix(u, "/")
	}
	return trim(url) == trim(base)
}

// Reload reloads the page.
func (p *Page) Reload() { p.w.page(func(n platform.Window) { p.w.loads++; n.Reload(false) }) }

// ReloadIgnoringCache reloads the page bypassing the cache.
func (p *Page) ReloadIgnoringCache() {
	p.w.page(func(n platform.Window) { p.w.loads++; n.Reload(true) })
}

// Stop stops loading the page.
func (p *Page) Stop() { p.w.page(platform.Window.StopLoading) }

// GoBack navigates back in history.
func (p *Page) GoBack() { p.w.page(platform.Window.GoBack) }

// GoForward navigates forward in history.
func (p *Page) GoForward() { p.w.page(platform.Window.GoForward) }

// CanGoBack reports whether there is a previous page in history.
func (p *Page) CanGoBack() bool { return pageGet(p.w, platform.Window.CanGoBack) }

// CanGoForward reports whether there is a next page in history.
func (p *Page) CanGoForward() bool { return pageGet(p.w, platform.Window.CanGoForward) }

// URL returns the URL of the current page.
func (p *Page) URL() string { return pageGet(p.w, platform.Window.URL) }

// IsLoading reports whether the page is still loading.
func (p *Page) IsLoading() bool { return pageGet(p.w, platform.Window.IsLoading) }

// SetZoomFactor zooms the page; 1 is 100%.
func (p *Page) SetZoomFactor(f float64) {
	if f <= 0 {
		return
	}
	p.w.page(func(n platform.Window) {
		n.SetZoom(f)
		p.w.zoomChanged()
	})
}

// ZoomFactor returns the page zoom; 1 is 100%.
func (p *Page) ZoomFactor() float64 { return pageGet(p.w, platform.Window.Zoom) }

// SetUserAgent overrides the user agent for subsequent requests.
func (p *Page) SetUserAgent(ua string) { p.w.page(func(n platform.Window) { n.SetUserAgent(ua) }) }

// UserAgent returns the user agent of the page.
func (p *Page) UserAgent() string { return pageGet(p.w, platform.Window.UserAgent) }

// NativeHandle returns the native web view showing the page: WKWebView*
// on macOS, WebKitWebView* on Linux and ICoreWebView2* on Windows; 0 for
// a window showing native UI, after the window closed, on phones and in
// browsers. It reaches what IUF doesn't wrap, as WebView2's
// CallDevToolsProtocolMethod. The object stays IUF's: use it on the main
// thread (RunOnMain), don't release it, and don't keep it past the
// window's close.
func (p *Page) NativeHandle() uintptr {
	if runtime.GOOS == "ios" || runtime.GOOS == "android" {
		return 0 // the host's web view, which Go code can't reach
	}
	return pageGet(p.w, platform.Window.WebViewHandle)
}

// ProcessID returns the ID of the operating system's process that runs
// the page, 0 when it is unknown: before the web view started one, after
// the window closed, for a window showing native UI, and on Linux. Which
// process it is depends on the platform:
//
//   - macOS: the page's web content process (WebKit's
//     com.apple.WebKit.WebContent), from WebKit's private
//     -[WKWebView _webProcessIdentifier]; 0 when WebKit doesn't answer it.
//     WebKit may give a page another process as it navigates to another
//     site or after its process crashed, so ask again rather than keep it.
//   - Windows: WebView2's browser process (msedgewebview2.exe), the
//     parent of the page's renderer and other processes, which the app's
//     web views share (ICoreWebView2::get_BrowserProcessId).
//   - Linux: always 0, WebKitGTK has no API for the web process of a page.
func (p *Page) ProcessID() int { return pageGet(p.w, platform.Window.ProcessID) }

// GPUProcessID returns the ID of the operating system's process that does
// the page's graphics and media, which on macOS is where its sound comes
// out (to capture it with a Core Audio process tap, for instance), 0 when
// it is unknown: before the web view started one, after the window
// closed, for a window showing native UI, and on Linux and in browsers.
// Which process it is depends on the platform:
//
//   - macOS: WebKit's GPU process (com.apple.WebKit.GPU), which plays the
//     page's audio and video, from WebKit's private
//     -[WKWebView _gpuProcessIdentifier]; 0 when WebKit doesn't answer it
//     or hasn't started the process yet, which it does once a page first
//     needs it, to play media or draw with the GPU.
//   - Windows: WebView2's GPU process (msedgewebview2.exe
//     --type=gpu-process), a child of ProcessID's browser process, from
//     ICoreWebView2Environment8's GetProcessInfos; 0 on runtimes without
//     it. Sound on Windows comes out of WebView2's audio service, a
//     utility process, not this one: capture the tree of ProcessID's
//     process for it.
//   - Linux: always 0, WebKitGTK has no API for its GPU process.
//
// The app's web views may share the process. It gets a new ID each time
// the app runs and whenever the web view starts it again, after it
// crashed or exited, so ask again rather than keep it.
func (p *Page) GPUProcessID() int { return pageGet(p.w, platform.Window.GPUProcessID) }

// OpenDevTools opens the web inspector (unless disabled with
// PageOptions.DevTools).
func (p *Page) OpenDevTools() { p.w.page(platform.Window.OpenDevTools) }

// CloseDevTools closes the web inspector.
func (p *Page) CloseDevTools() { p.w.page(platform.Window.CloseDevTools) }

// IsDevToolsOpened reports whether the web inspector is open.
func (p *Page) IsDevToolsOpened() bool { return pageGet(p.w, platform.Window.IsDevToolsOpened) }

// ToggleDevTools opens or closes the web inspector.
func (p *Page) ToggleDevTools() {
	p.w.page(func(n platform.Window) {
		if n.IsDevToolsOpened() {
			n.CloseDevTools()
		} else {
			n.OpenDevTools()
		}
	})
}

// Print opens the print dialog for the page.
func (p *Page) Print() { p.w.page(platform.Window.Print) }

// CapturePage returns a PNG screenshot of the visible page. For a window
// showing Content it renders the content as it is. It returns an error if
// the window closes before the screenshot is ready.
func (w *Window) CapturePage() ([]byte, error) {
	if w.content {
		return w.captureContent()
	}
	type result struct {
		png []byte
		err error
	}
	// Closing and a late native reply may both answer before await resumes.
	ch := make(chan result, 2)
	ran := false
	var off func()
	w.do(func(n platform.Window) {
		ran = true
		if nativeCalls.stopped {
			deliver(ch, result{err: errLoopStopped})
			return
		}
		off = w.onClosed.add(func() { deliver(ch, result{err: errDestroyed}) }, false)
		n.CapturePage(func(png []byte, err error) { deliver(ch, result{png, err}) })
	})
	if !ran {
		return nil, errDestroyed
	}
	r := await(ch)
	if off != nil {
		off()
	}
	return r.png, r.err
}
