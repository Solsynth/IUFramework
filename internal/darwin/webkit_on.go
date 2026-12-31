//go:build darwin && !ios && !iuf_nowebview

package darwin

// webViewBuilt tells that the backend has web views: apps built with the
// tag iuf_nowebview have none (webkit_off.go), and the compiler leaves
// out what creates them behind it.
const webViewBuilt = true

// errBuiltWithoutWebView is nil: web views are built.
var errBuiltWithoutWebView error
