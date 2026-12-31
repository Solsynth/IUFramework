//go:build linux && !android && (amd64 || arm64 || loong64) && !iuf_nowebview

package linux

// webViewBuilt tells that the backend has web views: apps built with the
// tag iuf_nowebview have none (webkit_off.go), and the compiler leaves
// out WebKitGTK's loading and what creates web views behind it.
const webViewBuilt = true

// errBuiltWithoutWebView is nil: web views are built.
var errBuiltWithoutWebView error
