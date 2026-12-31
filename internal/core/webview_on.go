//go:build !iuf_nowebview || ios || android || js

package core

// webViewBuilt tells that windows can show pages. The tag iuf_nowebview
// leaves the web engine out of the desktops' backends (webview_off.go),
// and with it what only pages use here; phones keep their pages, and
// browsers have no backend of windows to leave out.
const webViewBuilt = true
