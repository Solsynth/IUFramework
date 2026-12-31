//go:build windows

package e2e

import (
	"testing"

	"src.solsynth.dev/islandui/iuf"
	win "src.solsynth.dev/islandui/iuf/internal/windows"
)

// WebView2 saves what is typed into a page's fields and suggests it later.
// The setting lives on the profile, so each session is turned off on its
// own. WKWebView and WebKitGTK keep no form history.
func TestGeneralAutofillOff(t *testing.T) {
	for _, tc := range []struct {
		name string
		page iuf.PageOptions
	}{
		{"the default session", iuf.PageOptions{}},
		{"another session", iuf.PageOptions{Session: iuf.NewSession("autofill-e2e")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWindow(t, iuf.WindowOptions{Title: "Autofill", Width: 300, Height: 200, Page: tc.page})
			w.Page().LoadHTML("<p>autofill</p>", "")
			waitFor(t, w, "document.readyState == 'complete'")
			var on, ok bool
			iuf.RunOnMain(func() { on, ok = win.TestGeneralAutofill(w.NativeHandle()) })
			if !ok {
				t.Skip("the WebView2 Runtime has no ICoreWebView2Settings4")
			}
			if on {
				t.Error("general autofill is on")
			}
		})
	}
}
