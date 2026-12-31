package core

import (
	"errors"
	"fmt"
	"sync"

	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/surface"
)

// TrayOptions configures NewTray.
type TrayOptions struct {
	// ID names the icon across launches, unique among the app's icons: on
	// macOS, where the user moves menu bar items by dragging them with ⌘
	// held, the icon goes back where the user put it, as an app's several
	// items each keep their place. Empty, a new icon goes left of those
	// already there. On Windows, which places icons itself, the icon keeps
	// whether the user shows it on the taskbar or in its overflow, as the
	// app makes it again or makes its icons in another order. On Linux it
	// is the icon's StatusNotifierItem ID, after the program's name, by
	// which a panel keeps its settings for the icon, as KDE Plasma keeps
	// whether it shows the icon or hides it; empty, it is the program's
	// name and the icon's number among the app's icons.
	ID string
	// Icon is a PNG image, ideally 16x16 points (32x32 pixels for Retina).
	Icon []byte
	// IconIsTemplate lets macOS tint a black-and-transparent icon to match
	// the menu bar; Windows shows it white on a dark taskbar, and Linux
	// while the desktop prefers dark.
	IconIsTemplate bool
	// Title is shown next to the icon (macOS).
	Title string
	// MonospacedTitle draws the title in the system's monospaced font
	// (macOS), where every character is as wide as the others: a title of
	// a fixed number of characters keeps its width whatever they are, as a
	// rate whose unit changes ("60K", then "1.3M"). Otherwise only its
	// digits share a width.
	MonospacedTitle bool
	ToolTip         string
	// Removable allows the user to remove the icon from the menu bar by
	// dragging it out while holding ⌘ (macOS). Removal hides the icon
	// without quitting the app (Visible becomes false and OnVisibleChange
	// fires); SetVisible(true) brings it back. Ignored on other platforms.
	Removable bool
	// Menu is shown when the icon is clicked.
	Menu *Menu
}

// Tray is an icon in the menu bar (macOS) or notification area.
type Tray struct {
	native platform.Tray
	// menu is the menu set last, which only the main thread reads and
	// writes: calls of SetMenu reach it in the order they set menus.
	menu                 *Menu
	id                   string
	title                string
	toolTip              string
	removeFromAutomation func()
	onClick              listeners[func()]
	onRight              listeners[func()]
	onMenuOpen           listeners[func()]
	onAppearance         listeners[func()]
	onFileDrag           listeners[func(bool)]
	onFileDrop           listeners[func([]string)]
	onVisible            listeners[func(bool)]
}

type trayHandler struct{ t *Tray }

func (h trayHandler) Clicked()                    { fire(&h.t.onClick) }
func (h trayHandler) RightClicked()               { fire(&h.t.onRight) }
func (h trayHandler) MenuWillOpen()               { fire(&h.t.onMenuOpen) }
func (h trayHandler) AppearanceChanged()          { fire(&h.t.onAppearance) }
func (h trayHandler) FileDragOver(over bool)      { fire1(&h.t.onFileDrag, over) }
func (h trayHandler) FilesDropped(paths []string) { fire1(&h.t.onFileDrop, paths) }
func (h trayHandler) VisibleChanged(visible bool) { fire1(&h.t.onVisible, visible) }

// NewTray adds an icon to the menu bar or notification area. It must be
// called after the application is ready.
func NewTray(opts TrayOptions) (*Tray, error) {
	if !isMainThread() {
		App.waitReady()
	} else if !App.IsReady() {
		panic("iuf: NewTray called before the application is ready; create trays in App.WhenReady")
	}
	t := &Tray{id: opts.ID, title: opts.Title, toolTip: opts.ToolTip, menu: opts.Menu}
	var err error
	onMain(func() {
		linkTrays()
		t.native, err = backend().NewTray(opts.ID, trayHandler{t})
		if err != nil {
			return
		}
		if opts.ID != "" {
			t.native.SetID(opts.ID)
		}
		if opts.Removable {
			t.native.SetRemovable(true)
		}
		if len(opts.Icon) > 0 {
			if err = t.native.SetImage(opts.Icon, opts.IconIsTemplate); err != nil {
				// The icon is not returned, so nothing could remove it.
				t.native.Destroy()
				t.native = nil
				return
			}
		}
		if opts.MonospacedTitle {
			t.native.SetTitleMonospaced(true)
		}
		if opts.Title != "" {
			t.native.SetTitle(opts.Title)
		}
		if opts.ToolTip != "" {
			t.native.SetToolTip(opts.ToolTip)
		}
		if opts.Menu != nil {
			t.native.SetMenu(opts.Menu.snapshot())
		}
		if surface.TrayAutomate != nil {
			tr := surface.TrayAutomation{
				ID:      func() string { return t.id },
				Title:   func() string { return t.title },
				ToolTip: func() string { return t.toolTip },
				Menu: func() *platform.Menu {
					if t.menu == nil {
						return nil
					}
					return t.menu.snapshot()
				},
				HasClick: func() bool { return t.onClick.len() > 0 },
				Click: func() error {
					if t.native == nil {
						return errors.New("the tray is closed")
					}
					if t.onClick.len() == 0 {
						return errors.New("the tray has no click handler")
					}
					fire(&t.onClick)
					return nil
				},
				Invoke: func(id int) error { return t.invokeMenuItem(id) },
			}
			t.removeFromAutomation = surface.TrayAutomate(tr)
		}
	})
	if err != nil {
		return nil, err
	}
	if t.native == nil {
		return nil, errLoopStopped
	}
	return t, nil
}

func (t *Tray) do(fn func(n platform.Tray)) {
	onMain(func() {
		if t.native != nil {
			fn(t.native)
		}
	})
}

// SetIcon replaces the icon with a PNG image.
func (t *Tray) SetIcon(png []byte, template bool) error {
	var err error
	t.do(func(n platform.Tray) { err = n.SetImage(png, template) })
	return err
}

// SetIconSize replaces the icon with a PNG image drawn at width × height
// points (macOS), where SetIcon scales the image to 18 points tall: for
// icons of another size, or of a width that changes, such as a sparkline.
// The image's pixels may be at any density: a 2x PNG of 64 × 22 points is
// 128 × 44 pixels. An empty png removes the image, leaving the title alone.
// On Windows and Linux, which size tray icons themselves, it is SetIcon.
func (t *Tray) SetIconSize(png []byte, template bool, width, height int) error {
	if width < 1 || height < 1 {
		return errors.New("iuf: Tray.SetIconSize: size must be positive")
	}
	var err error
	t.do(func(n platform.Tray) { err = n.SetImageSize(png, template, width, height) })
	return err
}

// SetAccessibilityLabel sets the accessibility label describing an image-only
// status item (macOS). Other platforms ignore it.
func (t *Tray) SetAccessibilityLabel(label string) {
	t.do(func(n platform.Tray) { n.SetAccessibilityLabel(label) })
}

var trayFileDropOnce sync.Once

// SetFileDropEnabled opts this status icon into native file drops (macOS).
// Other platforms leave the icon unchanged.
func (t *Tray) SetFileDropEnabled(enabled bool) {
	t.do(func(n platform.Tray) {
		if enabled {
			trayFileDropOnce.Do(linkTrayFileDrop)
		}
		n.SetFileDropEnabled(enabled)
	})
}

// OnFileDragOver observes file drag entry and exit over this status icon
// when file drops are enabled (macOS).
func (t *Tray) OnFileDragOver(fn func(bool)) func() { return t.onFileDrag.add(fn, false) }

// OnFileDrop receives local file paths dropped onto this status icon when
// file drops are enabled (macOS).
func (t *Tray) OnFileDrop(fn func([]string)) func() { return t.onFileDrop.add(fn, false) }

// SetTitle sets the text next to the icon (macOS). Its digits all have
// the same width, so a number that changes, such as a rate, keeps the
// item's width as long as the text keeps its length: pad the value to a
// fixed number of characters with figure spaces (U+2007), as wide as a
// digit, rather than ordinary spaces. Letters and punctuation keep their
// own widths, so text that changes them changes the item's width, unless
// the tray was made with TrayOptions.MonospacedTitle.
func (t *Tray) SetTitle(title string) {
	t.do(func(n platform.Tray) {
		t.title = title
		n.SetTitle(title)
	})
}

// SetToolTip sets the hover text.
func (t *Tray) SetToolTip(tip string) {
	t.do(func(n platform.Tray) {
		t.toolTip = tip
		n.SetToolTip(tip)
	})
}

// SetMenu sets the menu shown when the icon is clicked; nil removes it so
// clicks reach OnClick.
func (t *Tray) SetMenu(m *Menu) {
	snap := m.snapshot()
	onMain(func() {
		t.menu = m
		if t.native != nil {
			t.native.SetMenu(snap)
		}
	})
}

// PopUpMenu shows the tray menu programmatically.
func (t *Tray) PopUpMenu() {
	t.do(func(n platform.Tray) { n.PopUpMenu(t.menu.snapshot()) })
}

// Bounds returns the position of the icon on screen. macOS shows a menu bar
// item on each display: Bounds is the one the user last clicked, so a window
// placed against it, as a flyout, goes on the display the user clicked.
//
// Bounds is empty where the icon has no place on screen to report: on
// Linux, whose panels never say where their icons are, and on Windows for
// an icon the user keeps in the notification area's overflow while that
// flyout is closed. An empty Bounds does not mean the icon is gone: IUF
// adds every icon again when the notification area restarts, so don't
// rebuild the tray on it.
func (t *Tray) Bounds() Rectangle {
	return onMainValue(func() Rectangle {
		if t.native == nil {
			return Rectangle{}
		}
		return Rectangle(t.native.Bounds())
	})
}

// Destroy removes the icon.
func (t *Tray) Destroy() {
	onMain(func() {
		if t.native != nil {
			if t.removeFromAutomation != nil {
				t.removeFromAutomation()
				t.removeFromAutomation = nil
			}
			t.native.Destroy()
			t.native = nil
		}
	})
}

func (t *Tray) invokeMenuItem(id int) error {
	if t.native == nil {
		return errors.New("the tray is closed")
	}
	m := t.menu.snapshot()
	var item *platform.MenuItem
	var find func(*platform.Menu)
	find = func(menu *platform.Menu) {
		if menu == nil || item != nil {
			return
		}
		for _, it := range menu.Items {
			if it.ID == id {
				item = it
				return
			}
			find(it.Submenu)
		}
	}
	find(m)
	if item == nil {
		return fmt.Errorf("the tray has no menu item %d", id)
	}
	if !item.Enabled {
		return errors.New("the tray menu item is disabled")
	}
	if item.Type == platform.MenuItemSeparator {
		return errors.New("the tray menu item is a separator")
	}
	if item.Type == platform.MenuItemSubmenu || item.Submenu != nil {
		return errors.New("the tray menu item is a submenu")
	}
	menuItemClicked(id, nil)
	return nil
}

// OnClick is called when the icon is clicked and it has no menu. On Linux
// it is the panel's activation (StatusNotifierItem's Activate): KDE
// Plasma, waybar and quickshell send it for a click, GNOME's AppIndicator
// extension for a double click, opening the menu for a single one after
// the double click time. While nothing listens the icon answers no
// activation, so its menu still opens on the first click.
func (t *Tray) OnClick(fn func()) func() {
	off := t.onClick.add(fn, false)
	t.activatable()
	return func() {
		off()
		t.activatable()
	}
}

// activatable tells the native tray whether a click has anywhere to go. It
// reads the listeners on the main thread, so that the last call wins
// whichever goroutines add and remove them.
func (t *Tray) activatable() {
	t.do(func(n platform.Tray) { n.SetActivatable(t.onClick.len() > 0) })
}

// OnRightClick is called when the icon is right-clicked, or Control-clicked
// on macOS.
func (t *Tray) OnRightClick(fn func()) (off func()) { return t.onRight.add(fn, false) }

// OnMenuWillOpen is called on the main thread as the icon's menu opens,
// for a menu that shows live state, as latencies or a sorted list, built
// as it opens rather than pushed with SetMenu while it is closed: a SetMenu
// or an item's Set method in fn changes the menu that opens. On macOS and
// Windows the menu waits for fn; on Linux the panel asks as it opens the
// menu (dbusmenu's AboutToShow) and shows the changes as they come. Give
// the items of a menu made again the same MenuItem.ID: on Linux they keep
// their places, so a menu that is open stays open. It is not called for an
// icon with no menu (SetMenu(nil)).
func (t *Tray) OnMenuWillOpen(fn func()) (off func()) { return t.onMenuOpen.add(fn, false) }

// Dark reports whether the bar the icon shows on is dark: the macOS menu
// bar, as AppKit tints its items (by the system's appearance, or the
// wallpaper under a translucent menu bar), or the Windows taskbar, in
// the system's mode, which may differ from the apps'. On Linux, where
// panels tell nothing of their theme, it is the desktop's color scheme
// (the settings portal's color-scheme), false without a portal.
//
// A template icon (TrayOptions.IconIsTemplate) follows the bar by itself:
// Dark is for an icon in color, as one drawing its measures in theirs,
// which draws its ink light on a dark bar, and dark on a light one. With
// several displays, it is the bar of the display with the menu bar.
func (t *Tray) Dark() bool {
	return onMainValue(func() bool { return t.native != nil && t.native.Dark() })
}

// OnAppearanceChange is called when the bar the icon shows on turns dark
// or light (see Dark), on the main thread: set the icon drawn for it
// again.
func (t *Tray) OnAppearanceChange(fn func()) (off func()) { return t.onAppearance.add(fn, false) }

// Visible reports whether the icon is currently shown. On macOS, it becomes
// false when the user removes a Removable icon by dragging it out of the
// menu bar while holding ⌘, or after SetVisible(false).
func (t *Tray) Visible() bool {
	return onMainValue(func() bool { return t.native != nil && t.native.Visible() })
}

// SetVisible shows or hides the icon. Calling SetVisible(true) restores an
// icon that the user removed from the macOS menu bar with ⌘-drag.
func (t *Tray) SetVisible(visible bool) { t.do(func(n platform.Tray) { n.SetVisible(visible) }) }

// OnVisibleChange is called on the main thread when the icon's visibility
// changes, such as when the user removes a Removable icon from the macOS
// menu bar by dragging it out while holding ⌘.
func (t *Tray) OnVisibleChange(fn func(visible bool)) (off func()) {
	return t.onVisible.add(fn, false)
}
