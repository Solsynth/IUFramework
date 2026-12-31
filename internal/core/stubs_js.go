//go:build js

package core

import (
	"context"
	"errors"
	"math/rand/v2"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func systemFileManager() platform.FileManager { return nil }

// Channel streams values of type T from a bound method to the page that
// called it. Browsers show no web pages (see ipc_js.go): Send fails.
type Channel[T any] struct{}

// ErrChannelClosed is returned by Channel.Send once the channel is closed.
var ErrChannelClosed = errors.New("iuf: channel closed")

// Send sends v to the page: there is none, and it fails.
func (ch *Channel[T]) Send(v T) error { return ErrChannelClosed }

// Close closes the channel.
func (ch *Channel[T]) Close() {}

// channel is the stream of one call's argument, of which there are none.
type channel struct{}

// Browsers keep the app's language in localStorage (the backend's
// SaveLocale): there is no file.

func readLocaleFile() string { return "" }

func writeLocaleFile(string) {}

// CallInfo describes a call to a bound method, for Middleware.
type CallInfo struct {
	// Method is the call's "Service.Method" name.
	Method string
	// Args are the call's decoded arguments, without the leading
	// context.Context a method may take.
	Args []any
}

// Middleware wraps calls to bound methods. In browsers, where Bind does
// nothing, it is never run.
type Middleware func(ctx context.Context, call CallInfo, next func(context.Context) (any, error)) (any, error)

// Intercept registers middleware around calls to bound methods. In
// browsers it does nothing, as Bind does.
func Intercept(ms ...Middleware) {}

// Builds for browsers serve no custom scheme: web pages, which browsers
// do not show, are the only pages that would load them.

func appSchemes() []string { return nil }

func isHandled(scheme string) bool { return false }

func (h *windowHandler) SchemeRequest(req *platform.SchemeRequest) {}

func (h *windowHandler) SchemeDownload(rawURL string) {}

// downloadWriter serves scheme downloads, which browsers have none of.
type downloadWriter struct{}

// write serves no scheme download.
func (c *DownloadControl) write(*downloadWriter, int) error { return nil }

// randomText returns 26 random base32 characters (128 bits), as
// crypto/rand's Text does, from the runtime's generator, which the
// browser's crypto.getRandomValues seeds: crypto/rand would add some
// 300 KB to the build.
func randomText() string {
	const base32 = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	b := make([]byte, 26)
	for i := range b {
		b[i] = base32[rand.IntN(len(base32))]
	}
	return string(b)
}

// RequestSingleInstanceLock makes sure a single instance of the app runs.
// Browsers run an instance in every page that loads the app, unaware of
// the others: it returns true.
func (a *Application) RequestSingleInstanceLock() bool { return true }

// OnSecondInstance is called in the first instance when another instance
// was started, which browsers never tell.
func (a *Application) OnSecondInstance(fn func(args []string, workingDir string)) (off func()) {
	return func() {}
}

// Browsers show no web pages, for which `iuf generate` writes the client:
// builds for them leave out the TypeScript generator, with go/parser.

// GenerateTypeScript renders the typed TypeScript client, which browsers
// do not generate: it returns platform.ErrUnsupported.
func GenerateTypeScript() ([]byte, error) { return nil, platform.ErrUnsupported }

// WriteTypeScript writes the TypeScript client to path. Bind binds nothing
// in browsers, so there is no client and path is not written.
func WriteTypeScript(path string) error { return nil }

// writeClient writes nothing: there is no client in browsers.
func writeClient(path string) error { return nil }

// Browsers keep no window state (WindowOptions.StateKey): the page lays
// the windows out, and there is no PathUserData to keep the state file
// in. Builds for them leave out window_state.go, with encoding/json, and
// never call the WindowStateStore.

func saveWindowStates() {}

func clearWindowStates() error { return nil }

func restoreWindowState(key string, p *platform.WindowOptions) {}

func (w *Window) initState(p *platform.WindowOptions) {}

func (w *Window) restoreDevWindow(p *platform.WindowOptions, native uintptr) {}

func (w *Window) stateChanged() {}

func (w *Window) closeState() {}
