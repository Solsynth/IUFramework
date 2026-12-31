package core

import (
	"errors"
	"math"
	"slices"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// SetMovable sets whether the user can move the window. On Linux it
// controls drag regions (DragWindow, --app-region: drag) and the X11
// _MOTIF_WM_HINTS move hint; window managers and Wayland compositors may
// still let the user move a window themselves.
func (w *Window) SetMovable(v bool) { w.do(func(n platform.Window) { n.SetMovable(v) }) }

// IsMovable reports whether the user can move the window.
func (w *Window) IsMovable() bool { return get(w, platform.Window.IsMovable) }

// SetMinimizable sets whether the window can be minimized. On Linux it
// controls the minimize button of a hidden title bar and the X11
// _MOTIF_WM_HINTS minimize hint; window managers and Wayland compositors
// may ignore the hint.
func (w *Window) SetMinimizable(v bool) { w.do(func(n platform.Window) { n.SetMinimizable(v) }) }

// IsMinimizable reports whether the window can be minimized.
func (w *Window) IsMinimizable() bool { return get(w, platform.Window.IsMinimizable) }

// SetMaximizable sets whether the window can be maximized. On Linux it
// controls title-bar double-clicks, the maximize button of a hidden title
// bar, and the X11 _MOTIF_WM_HINTS maximize hint; window managers and
// Wayland compositors may ignore the hint, and a non-resizable window is
// never maximizable.
func (w *Window) SetMaximizable(v bool) { w.do(func(n platform.Window) { n.SetMaximizable(v) }) }

// IsMaximizable reports whether the window can be maximized.
func (w *Window) IsMaximizable() bool { return get(w, platform.Window.IsMaximizable) }

// SetClosable sets whether the user can close the window.
func (w *Window) SetClosable(v bool) { w.do(func(n platform.Window) { n.SetClosable(v) }) }

// IsClosable reports whether the user can close the window.
func (w *Window) IsClosable() bool { return get(w, platform.Window.IsClosable) }

// SetAlwaysOnTop keeps the window above other windows.
func (w *Window) SetAlwaysOnTop(v bool) { w.do(func(n platform.Window) { n.SetAlwaysOnTop(v) }) }

// IsAlwaysOnTop reports whether the window stays above other windows.
func (w *Window) IsAlwaysOnTop() bool { return get(w, platform.Window.IsAlwaysOnTop) }

// SetBackgroundColor sets the color shown behind the page, in the syntax of
// WindowOptions.BackgroundColor.
func (w *Window) SetBackgroundColor(color string) error {
	bg, err := parseBackground(color)
	if err != nil {
		return err
	}
	w.do(func(n platform.Window) {
		w.background = &bg
		n.SetBackgroundColor(*w.backgroundColor())
	})
	return nil
}

// SetOpacity sets the window opacity between 0 and 1.
func (w *Window) SetOpacity(v float64) {
	w.do(func(n platform.Window) { n.SetOpacity(min(max(v, 0), 1)) })
}

// Opacity returns the window opacity.
func (w *Window) Opacity() float64 { return get(w, platform.Window.Opacity) }

// SetHasShadow sets whether the window has a shadow. On Linux a window
// keeps the shadow it was created with (DisableShadow).
func (w *Window) SetHasShadow(v bool) { w.do(func(n platform.Window) { n.SetHasShadow(v) }) }

// HasShadow reports whether the window has a shadow.
func (w *Window) HasShadow() bool { return get(w, platform.Window.HasShadow) }

// SetIgnoreMouseEvents makes the window transparent to mouse events. It
// wins over SetInputRegion.
func (w *Window) SetIgnoreMouseEvents(v bool) {
	w.do(func(n platform.Window) { n.SetIgnoreMouseEvents(v) })
}

// IgnoresMouseEvents reports whether the window lets the mouse through, as
// SetIgnoreMouseEvents or WindowOptions.IgnoreMouseEvents made it. A
// window with an input region (SetInputRegion) takes the mouse on a part
// of it, and does not ignore it.
func (w *Window) IgnoresMouseEvents() bool { return get(w, platform.Window.IgnoresMouseEvents) }

// SetInputRegion limits the part of the window that takes the mouse to
// rects, in DIPs from the top-left corner of its content: presses, moves
// and the wheel elsewhere go through to what is behind the window, as
// with SetIgnoreMouseEvents, another app's window or the desktop. It is
// what a desktop pet needs, a frameless, transparent window always on
// top: its character and speech bubble take clicks, and the rest of the
// screen works as if the window were not there. Native UI's PassThrough
// only lets the pointer through an element to the window's own content.
//
// nil gives the window all of it back, as it starts; an empty slice none
// of it. Rectangles without area are dropped. Set the region again as
// what takes clicks moves or changes size.
//
// On Linux, the window's input shape is the region (X11's SHAPE
// extension, Wayland's input region). macOS and Windows shape no window's
// input: the window takes the mouse or lets all of it through, switched
// as the pointer comes into the region or leaves it, which macOS tells as
// it moves and Windows is asked at each tick of its clock (15.6 ms) while
// the window shows.
// A button held keeps it as it is, so that a drag that started on the
// character, as one moving the window, ends there; the release settles
// it. In browsers it does nothing.
func (w *Window) SetInputRegion(rects []Rectangle) {
	var region []platform.Rect
	if rects != nil {
		region = make([]platform.Rect, 0, len(rects))
		for _, r := range rects {
			if r.Width > 0 && r.Height > 0 {
				region = append(region, platform.Rect(r))
			}
		}
	}
	w.do(func(n platform.Window) {
		if n, ok := n.(platform.InputRegionWindow); ok {
			n.SetInputRegion(region)
		}
	})
}

// SetActiveAppearance keeps the window drawn as active, the key window of
// the app in front, while it is not (macOS): its controls and material keep
// their active look, as the clear Liquid Glass (VibrancyGlassClear) stays
// clear in a panel floating over another app, which never is active and
// whose glass the system would frost. It uses AppKit's private
// _setForceMainAppearance:, which a later macOS may drop: the window then
// looks as any other, but for its NSVisualEffectView material. Apps for
// the Mac App Store should not call it. On every platform, its pages and
// native UI stay active too (ui.Context.WindowActive).
func (w *Window) SetActiveAppearance(v bool) {
	w.do(func(n platform.Window) {
		n.SetActiveAppearance(v)
		w.keepActive = v
		scheduleActive()
	})
}

// SetWindowButtonsTheme draws the window controls of a window with a
// hidden title bar (TitleBarStyle) for a light or a dark background,
// whatever the app's appearance, for a page whose title bar differs from
// it, as a dark view under the controls of a light app: ThemeDark draws
// light glyphs, ThemeLight dark ones, and ThemeSystem follows the app's
// appearance again (Theme.SetSource). The page's prefers-color-scheme and
// the menus keep the app's. Windows only: the traffic lights of macOS and
// GTK's title buttons on Linux keep the app's appearance.
func (w *Window) SetWindowButtonsTheme(s ThemeSource) {
	if s == "" {
		s = ThemeSystem
	}
	w.do(func(n platform.Window) { n.SetWindowButtonsTheme(string(s)) })
}

// SetContentProtection keeps the window content out of screenshots and
// screen recordings.
func (w *Window) SetContentProtection(v bool) {
	w.do(func(n platform.Window) { n.SetContentProtection(v) })
}

// SetVibrancy sets the material behind the page; VibrancyNone removes it.
// On Windows, it changes the material of a window created with one, and
// shows none in other windows. See WindowOptions.Vibrancy.
func (w *Window) SetVibrancy(v Vibrancy) {
	w.do(func(n platform.Window) { n.SetVibrancy(string(v)) })
	// Native UI looks again whether the material shows.
	w.Invalidate()
}

// SetVibrancyTint tints the window's material, in the syntax of
// BackgroundColor, or "" to remove the tint. Only macOS 26's Liquid Glass
// takes one; other materials and platforms ignore it. See
// WindowOptions.VibrancyTint.
func (w *Window) SetVibrancyTint(color string) error {
	tint, err := backgroundOption(color)
	if err != nil {
		return err
	}
	w.do(func(n platform.Window) {
		w.vibrancyTint = tint
		n.SetVibrancyTint(w.vibrancyTintColor())
	})
	return nil
}

// ProgressState is the state of a progress bar; see ProgressBar.
type ProgressState string

// Progress states.
const (
	ProgressNone          ProgressState = ""
	ProgressNormal        ProgressState = "normal"
	ProgressIndeterminate ProgressState = "indeterminate"
	// ProgressPaused and ProgressError color the bar yellow and red on
	// Windows, and show it like ProgressNormal elsewhere.
	ProgressPaused ProgressState = "paused"
	ProgressError  ProgressState = "error"
)

// ProgressBar is the progress of a task, shown on the window's taskbar
// button (Windows), on the application's Dock icon (macOS) or on its
// launcher entry (Linux docks that implement the Unity launcher API, such
// as KDE Plasma's and Ubuntu's). The zero value shows no progress.
type ProgressBar struct {
	// State defaults to ProgressNormal when Value is above 0, else to
	// ProgressNone.
	State ProgressState
	// Value is the fraction done, between 0 and 1.
	Value float64
}

// SetProgressBar shows the progress of a task:
//
//	win.SetProgressBar(iuf.ProgressBar{Value: done / total})
//	win.SetProgressBar(iuf.ProgressBar{}) // done: remove it
//
// On macOS and Linux the progress belongs to the application: the window
// that set it last wins.
func (w *Window) SetProgressBar(p ProgressBar) {
	state, value := p.State, min(max(p.Value, 0), 1)
	if math.IsNaN(value) {
		value = 0 // done / total of a total not known yet, 0; AppKit traps on it
	}
	if state == ProgressNone && p.Value > 0 {
		state = ProgressNormal
	}
	w.do(func(n platform.Window) { n.SetProgressBar(string(state), value) })
}

// FlashFrame draws the user's attention to the window, or stops doing so:
// its taskbar button flashes until it is focused (Windows), it is marked
// urgent (Linux), or the Dock icon bounces (macOS, while the app is not
// active).
func (w *Window) FlashFrame(flash bool) {
	w.do(func(n platform.Window) { n.FlashFrame(flash) })
}

// SetSkipTaskbar hides the window from the taskbar, or shows it there again
// (Linux, Windows). See WindowOptions.SkipTaskbar.
func (w *Window) SetSkipTaskbar(v bool) {
	w.do(func(n platform.Window) { n.SetSkipTaskbar(v) })
}

// SetVisibleOnAllWorkspaces shows the window on every workspace (macOS
// Spaces, Linux virtual desktops), or on the current one only. On macOS it
// also shows over other apps in full screen, even with DisableFullScreen,
// if the app is an accessory (ActivationPolicyAccessory, Dock.Hide): macOS
// shows no windows of regular apps there.
func (w *Window) SetVisibleOnAllWorkspaces(v bool) {
	w.do(func(n platform.Window) { n.SetVisibleOnAllWorkspaces(v) })
}

// SetIcon sets the icon of the window, shown in its title bar and taskbar
// button (Linux, Windows), from a PNG image; nil restores the application
// icon. macOS windows show no icon of their own.
func (w *Window) SetIcon(png []byte) error {
	var err error
	w.do(func(n platform.Window) { err = n.SetIcon(png) })
	return err
}

// ThumbButton is a button of the window's thumbnail toolbar, the row of
// small buttons Windows shows under a taskbar button's live preview. See
// SetThumbBar.
type ThumbButton struct {
	// Icon is a PNG image for the button. On updates, nil keeps the
	// button's existing icon.
	Icon []byte
	// ToolTip names the button for the user.
	ToolTip string
	// Disabled grays the button out; Hidden keeps it out of the toolbar.
	Disabled bool
	Hidden   bool
	// Click is called on the main thread when the user clicks the button.
	Click func(b *ThumbButton, win *Window)
}

// SetThumbBar sets the window's thumbnail toolbar (Windows):
//
//	win.SetThumbBar([]iuf.ThumbButton{
//	    {Icon: back, ToolTip: "Back", Click: goBack},
//	    {Icon: play, ToolTip: "Play", Click: play},
//	})
//
// The first call fixes the buttons' count and order; later calls update
// their icons (passing new PNGs, or nil to keep them),
// tooltips, Disabled and Hidden state, and replace their Click functions.
// The toolbar takes one to 7 buttons, and a later call that changes their
// number fails with an error. A button's Click runs on the main thread.
// Elsewhere SetThumbBar returns errors.ErrUnsupported.
func (w *Window) SetThumbBar(buttons []ThumbButton) error {
	if len(buttons) == 0 {
		return errors.New("iuf: a thumbnail toolbar takes one or more buttons")
	}
	if len(buttons) > 7 {
		return errors.New("iuf: a thumbnail toolbar takes at most 7 buttons")
	}
	var err error
	w.do(func(n platform.Window) {
		tb, ok := n.(platform.ThumbBarWindow)
		if !ok {
			err = platform.ErrUnsupported
			return
		}
		// Link the backend hook on the main thread: WndProc and applyTaskbar
		// read these vars on that thread.
		linkThumbBars()
		updating := len(w.thumbBar) != 0
		if updating && len(buttons) != len(w.thumbBar) {
			err = errors.New("iuf: the buttons of a thumbnail toolbar cannot change once they are set")
			return
		}
		// The shell reports a click by the button's position.
		updated := make([]ThumbButton, len(buttons))
		native := make([]platform.ThumbButton, len(buttons))
		for i, b := range buttons {
			switch {
			case len(b.Icon) > 0:
				b.Icon = slices.Clone(b.Icon)
			case updating:
				b.Icon = w.thumbBar[i].Icon
			default:
				err = errors.New("iuf: a thumbnail toolbar button needs an icon")
				return
			}
			updated[i] = b
			native[i] = platform.ThumbButton{Icon: b.Icon, ToolTip: b.ToolTip,
				Disabled: b.Disabled, Hidden: b.Hidden}
		}
		if err = tb.SetThumbBar(native); err == nil {
			w.thumbBar = updated
		}
	})
	return err
}

// SetMenu sets the menu bar of this window (Linux, Windows). On macOS the
// menu bar belongs to the application; see Application.SetMenu.
func (w *Window) SetMenu(m *Menu) {
	onMain(func() {
		w.menu = m
		if w.native != nil {
			w.native.SetMenu(m.snapshot())
		}
	})
}

// SetAutoHideMenuBar keeps the menu bar of this window out of sight until
// the user presses Alt or F10, or shows it for good again (Linux,
// Windows). See WindowOptions.AutoHideMenuBar.
func (w *Window) SetAutoHideMenuBar(v bool) {
	w.do(func(n platform.Window) { n.SetAutoHideMenu(v) })
}

// NativeHandle returns the native window: NSWindow* on macOS, GtkWindow* on
// Linux and HWND on Windows.
func (w *Window) NativeHandle() uintptr { return get(w, platform.Window.Handle) }
