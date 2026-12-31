package core

import (
	"encoding/json/v2"
	"fmt"
	"image/color"
	"log"
	"runtime"
	"slices"
	"sync"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// ThemeSource selects the appearance of the app.
type ThemeSource string

// Theme sources.
const (
	ThemeSystem ThemeSource = "system"
	ThemeLight  ThemeSource = "light"
	ThemeDark   ThemeSource = "dark"
)

// ThemePreferences are the accent color and the accessibility settings of
// the desktop, which an app and its pages should follow. Pages get them
// as JSON, as iuf-runtime's ThemePreferences, which is also what they
// encode to: {"accent": "#rrggbb" or null, "reduceMotion": …,
// "reduceTransparency": …, "highContrast": …, "textScale": …}.
type ThemePreferences struct {
	// Accent is the color of the desktop's controls, 8-bit sRGB with
	// straight alpha, or the zero color (A 0) where the desktop has none,
	// as Linux desktops whose settings portal has no accent-color and
	// browsers. Package ui's default theme already follows it; elsewhere
	// style.RGB(Accent.R, Accent.G, Accent.B) makes it a style.Color.
	Accent color.NRGBA
	// ReduceMotion reports that the desktop asks for less motion: macOS's
	// Reduce Motion, Windows's animation effects and GNOME's animations
	// turned off.
	ReduceMotion bool
	// ReduceTransparency reports that the desktop asks for opaque
	// surfaces in place of translucent ones, such as vibrancy: macOS's
	// Reduce Transparency, Windows's transparency effects turned off, and
	// prefers-reduced-transparency in browsers. Linux desktops have no
	// such setting, so it is false there.
	ReduceTransparency bool
	// HighContrast reports that the desktop asks for more contrast:
	// macOS's Increase Contrast, Windows's contrast themes, the settings
	// portal's higher contrast or a HighContrast GTK theme on Linux.
	HighContrast bool
	// TextScale is how many times larger than usual text should be, as
	// Windows's and GNOME's text size settings say; 1 is usual, and what
	// macOS, which has no such setting, reports.
	TextScale float64
}

// ThemeModule reads and overrides the light/dark appearance.
type ThemeModule struct {
	mu        sync.Mutex
	source    ThemeSource
	onUpdated listeners[func()]

	// The preferences read last, until the next change. Main thread only.
	prefs   ThemePreferences
	prefsOK bool
}

// Theme is the system appearance. Pages follow it through the
// prefers-color-scheme media query, and the accent color and accessibility
// settings through the --iuf-accent and --iuf-text-scale CSS variables
// and preferences and onPreferences of iuf-runtime.
var Theme = &ThemeModule{}

// IsDark reports whether the app currently uses a dark appearance.
func (t *ThemeModule) IsDark() bool {
	needsApp("Theme.IsDark")
	return onMainValue(func() bool { return backend().Theme().IsDark() })
}

// Preferences returns the accent color and the accessibility settings of
// the desktop, all read at once. It is safe from any goroutine; like the
// other calls that need the running app, it panics on the main goroutine
// before App.Run, and waits for Run elsewhere.
func (t *ThemeModule) Preferences() ThemePreferences {
	needsApp("Theme.Preferences")
	prefs := onMainValue(t.preferences)
	// After the app has quit, onMain drops the call and the zero value is
	// left; 0 is not a text scale.
	if prefs.TextScale <= 0 {
		prefs.TextScale = 1
	}
	return prefs
}

// preferences returns the desktop's preferences, read once per change. The
// read can call out to the desktop (the settings portal on Linux), so it is
// kept until the next change, as package ui keeps it. Main thread only.
func (t *ThemeModule) preferences() ThemePreferences {
	if !t.prefsOK {
		t.prefs = themePreferences(backend().Theme().Preferences())
		t.prefsOK = true
	}
	return t.prefs
}

// themePreferences is the public view of a backend's preferences. Policy
// lives here, not in the backends.
func themePreferences(p platform.Preferences) ThemePreferences {
	prefs := ThemePreferences{
		Accent:             color.NRGBA{R: p.Accent.R, G: p.Accent.G, B: p.Accent.B, A: p.Accent.A},
		ReduceMotion:       p.ReduceMotion,
		ReduceTransparency: p.ReduceTransparency,
		HighContrast:       p.HighContrast,
		TextScale:          p.TextScale,
	}
	if prefs.TextScale <= 0 {
		prefs.TextScale = 1 // the usual size, as package ui normalizes it
	}
	return prefs
}

// themePreferencesJSON is ThemePreferences as pages see it, iuf-runtime's
// ThemePreferences: the accent as a CSS color, null where there is none.
type themePreferencesJSON struct {
	Accent             *string `json:"accent"`
	ReduceMotion       bool    `json:"reduceMotion"`
	ReduceTransparency bool    `json:"reduceTransparency"`
	HighContrast       bool    `json:"highContrast"`
	TextScale          float64 `json:"textScale"`
}

// MarshalJSON encodes the preferences as pages get them, iuf-runtime's
// ThemePreferences, with the accent as "#rrggbb" ("#rrggbbaa" when it is
// not opaque), or null where the desktop has none.
func (p ThemePreferences) MarshalJSON() ([]byte, error) {
	v := themePreferencesJSON{
		ReduceMotion:       p.ReduceMotion,
		ReduceTransparency: p.ReduceTransparency,
		HighContrast:       p.HighContrast,
		TextScale:          p.TextScale,
	}
	if c := p.Accent; c.A != 0 {
		s := fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
		if c.A != 255 {
			s += fmt.Sprintf("%02x", c.A)
		}
		v.Accent = &s
	}
	return json.Marshal(v)
}

// UnmarshalJSON decodes what MarshalJSON encodes.
func (p *ThemePreferences) UnmarshalJSON(b []byte) error {
	var v themePreferencesJSON
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*p = ThemePreferences{
		ReduceMotion:       v.ReduceMotion,
		ReduceTransparency: v.ReduceTransparency,
		HighContrast:       v.HighContrast,
		TextScale:          v.TextScale,
	}
	if v.Accent != nil {
		c, err := parseColor(*v.Accent)
		if err != nil {
			return err
		}
		p.Accent = color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}
	}
	return nil
}

// Source returns the appearance override.
func (t *ThemeModule) Source() ThemeSource {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.source == "" {
		return ThemeSystem
	}
	return t.source
}

// SetSource forces a light or dark appearance, or follows the system. It
// may be called before App.Run, e.g. with a saved preference, to start the
// app in that appearance.
func (t *ThemeModule) SetSource(s ThemeSource) {
	if s == "" {
		s = ThemeSystem
	}
	t.mu.Lock()
	t.source = s
	t.mu.Unlock()
	onMain(func() {
		if !App.initialized {
			return // Run applies it
		}
		t.apply()
		// Not every backend reports its own change.
		updateBackgrounds()
		contentThemeChanged()
	})
}

// apply gives the backend the source set last, if any: calls made on
// several goroutines may reach the main thread in another order. Main
// thread only.
func (t *ThemeModule) apply() {
	t.mu.Lock()
	s := t.source
	t.mu.Unlock()
	if s != "" {
		backend().Theme().SetSource(string(s))
	}
}

// SetGTKCSS styles the widgets GTK draws for the app on Linux with css, a
// GTK 4 style sheet: the decorations GTK draws around windows, the title
// buttons of hidden title bars (TitleBarStyle, windowcontrols buttons),
// menus and dialogs, for a frame that matches the rest of the desktop, as
// flat header bars and round title buttons. Pages and native UI, which
// IUF draws, never see it. GTK takes the sheet at the user's priority
// (GTK_STYLE_PROVIDER_PRIORITY_USER), above the theme's rules and IUF's
// own. A later call replaces the sheet, and "" removes it. A sheet that
// does not parse returns GTK's error, and the sheet set before stays. On
// other platforms it does nothing and returns nil.
//
// It is safe from any goroutine, and may be called before App.Run: other
// goroutines wait for Run to load the sheet, and the main goroutine keeps
// it for Run, which logs a parse error, as no call is left to return it.
func (t *ThemeModule) SetGTKCSS(css string) error {
	if _, ok := backend().(platform.StyleBackend); !ok {
		return nil
	}
	if isMainThread() && !App.initialized {
		pendingGTKCSS = func() {
			if err := setGTKCSS(css); err != nil {
				log.Print(err)
			}
		}
		return nil
	}
	return onMainValue(func() error { return setGTKCSS(css) })
}

// pendingGTKCSS loads the sheet main gave Theme.SetGTKCSS last before Run,
// which calls it once it has initialized the backend; nil without one.
// Main thread only.
var pendingGTKCSS func()

// setGTKCSS loads a sheet of Theme.SetGTKCSS. Main thread only.
func setGTKCSS(css string) error {
	if err := backend().(platform.StyleBackend).SetStyleSheet(css); err != nil {
		return fmt.Errorf("iuf: Theme.SetGTKCSS: %w", err)
	}
	return nil
}

// WindowButtons are the window controls the desktop puts in title bars, at
// their start and at their end: "minimize", "maximize" and "close", in the
// desktop's order. An app that hides the system's (HideWindowButtons) and
// draws its own can draw these, where the desktop wants them.
type WindowButtons struct {
	Start, End []string
}

// Has reports that the desktop puts button, "minimize", "maximize" or
// "close", in title bars.
func (b WindowButtons) Has(button string) bool {
	return slices.Contains(b.Start, button) || slices.Contains(b.End, button)
}

// Empty reports that the desktop puts no buttons in title bars.
func (b WindowButtons) Empty() bool { return len(b.Start) == 0 && len(b.End) == 0 }

// WindowButtons returns the window controls the desktop's title bars have.
// On macOS they are close, minimize and maximize at the start; on Windows
// minimize, maximize and close at the end. On Linux the desktop's button
// layout (gtk-decoration-layout) decides, as it does for the buttons of a
// hidden title bar (TitleBarStyle): none under a tiling Wayland compositor
// that decorates windows itself, as Hyprland and Sway, which draw no
// buttons (a stacking one that prefers server-side decorations, as xfwl4,
// has them once a window has shown, from GTK 4.20), and none where the
// user emptied the layout, as
// users of tiling window managers on X11 do. OnUpdated tells when it
// changes. It is safe from any goroutine; like the other calls that need
// the running app, it panics on the main goroutine before App.Run.
func (t *ThemeModule) WindowButtons() WindowButtons {
	needsApp("Theme.WindowButtons")
	if wb, ok := backend().(platform.WindowButtonsBackend); ok {
		return onMainValue(func() WindowButtons {
			start, end := wb.WindowButtons()
			return WindowButtons{Start: start, End: end}
		})
	}
	return defaultWindowButtons(runtime.GOOS)
}

// defaultWindowButtons are the title bars' buttons of a desktop whose
// backend does not tell them.
func defaultWindowButtons(goos string) WindowButtons {
	if goos == "darwin" {
		return WindowButtons{Start: []string{"close", "minimize", "maximize"}}
	}
	return WindowButtons{End: []string{"minimize", "maximize", "close"}}
}

// OnUpdated is called when the effective appearance, or the desktop's
// preferences (Preferences), change.
func (t *ThemeModule) OnUpdated(fn func()) (off func()) { return t.onUpdated.add(fn, false) }

// changed forgets the preferences read before and tells the listeners that
// the system appearance changed. Main thread only.
func (t *ThemeModule) changed() {
	t.prefs, t.prefsOK = ThemePreferences{}, false
	fire(&t.onUpdated)
}
