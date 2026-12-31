//go:build linux && !android && (amd64 || arm64 || loong64)

package e2e

import (
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/linux"
)

// The colors of a scheme the user's gtk.css defines for the desktop's
// appearance, as KDE's colors.css does over Breeze's, give way to the
// theme's own where the app chose the other appearance, and stay where it
// chose the same, under the app's own sheet (#3701).
func TestThemeColorsOverUserCSS(t *testing.T) {
	t.Cleanup(func() {
		iuf.Theme.SetSource(iuf.ThemeSystem)
		_ = iuf.Theme.SetGTKCSS("")
	})
	resolved := func(what string, want bool) {
		t.Helper()
		var dark, ok bool
		iuf.RunOnMain(func() { dark, ok = linux.TestResolvedDark() })
		if !ok {
			t.Fatalf("%s: GTK resolves no window background", what)
		}
		if dark != want {
			t.Errorf("%s: the window background GTK resolves is dark = %v, want %v", what, dark, want)
		}
	}
	scheme := func(bg, fg string) string {
		return "@define-color theme_bg_color " + bg + "; @define-color window_bg_color " + bg +
			"; @define-color theme_fg_color " + fg + "; @define-color window_fg_color " + fg + ";"
	}
	var remove func()
	userCSS := func(css string) {
		iuf.RunOnMain(func() {
			if remove != nil {
				remove()
			}
			remove = linux.TestAddUserCSS(css)
		})
	}
	t.Cleanup(func() { iuf.RunOnMain(func() { remove() }) })

	// A light desktop's colors.
	userCSS(scheme("#eff0f1", "#232629"))
	iuf.Theme.SetSource(iuf.ThemeSystem)
	resolved("the desktop's light scheme", false)
	iuf.Theme.SetSource(iuf.ThemeDark)
	resolved("ThemeDark over a light scheme", true)
	iuf.Theme.SetSource(iuf.ThemeLight)
	resolved("ThemeLight over a light scheme", false)
	iuf.Theme.SetSource(iuf.ThemeDark)
	resolved("ThemeDark over a light scheme again", true)
	iuf.Theme.SetSource(iuf.ThemeSystem)
	resolved("ThemeSystem over a light scheme", false)

	// A dark desktop's colors.
	userCSS(scheme("#202326", "#fcfcfc"))
	iuf.Theme.SetSource(iuf.ThemeLight)
	resolved("ThemeLight over a dark scheme", false)
	iuf.Theme.SetSource(iuf.ThemeDark)
	resolved("ThemeDark over a dark scheme", true)

	// The app's own sheet stays above the theme's colors.
	userCSS(scheme("#eff0f1", "#232629"))
	if err := iuf.Theme.SetGTKCSS(scheme("#ffffff", "#000000")); err != nil {
		t.Fatal(err)
	}
	iuf.Theme.SetSource(iuf.ThemeLight)
	iuf.Theme.SetSource(iuf.ThemeDark)
	resolved("ThemeDark with the app's light sheet", false)
}
