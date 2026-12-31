// Package globalshortcut registers system wide keyboard shortcuts: the
// shortcuts that work while the app is in the background. Use
// GlobalShortcut.
package globalshortcut

import (
	"errors"
	"runtime"
	"sync"

	"src.solsynth.dev/islandui/iuf/internal/accelerator"
	"src.solsynth.dev/islandui/iuf/internal/appbackend"
	"src.solsynth.dev/islandui/iuf/internal/hooks"
	"src.solsynth.dev/islandui/iuf/internal/mainloop"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func init() {
	hooks.HotkeyPressed = GlobalShortcut.pressed
	hooks.HotkeyBound = GlobalShortcut.bound
}

// GlobalShortcutModule registers system wide keyboard shortcuts.
type GlobalShortcutModule struct {
	mu      sync.Mutex
	next    int
	byKey   map[string]int
	byID    map[int]func()
	keyByID map[int]string
	onKeys  map[int]func(string)
	keys    map[int]string // what onKeys last heard
	names   map[int]string // GlobalShortcutOptions.ID
}

// GlobalShortcutOptions describes a shortcut to GlobalShortcut.RegisterWith.
type GlobalShortcutOptions struct {
	// ID names the shortcut to desktops that bind shortcuts for apps (the
	// GlobalShortcuts portal on Wayland), which keep the keys a user gave
	// it by it, and which a user's configuration names it by, as
	// Hyprland's global, "<app>:<ID>". The accelerator when empty: give
	// one that says what the shortcut does ("toggle-window") and stays the
	// same as the app changes its keys. IDs of the app's shortcuts differ.
	ID string
	// Description says what the shortcut does, such as "Stop all". Desktops
	// that bind shortcuts for apps, as on Wayland, show it where they ask
	// the user to confirm the shortcut and in their settings; empty, they
	// show the accelerator there.
	Description string
	// OnKeys is called on the main thread with the keys the desktop bound
	// to the shortcut, written as the desktop writes them ("Ctrl+Alt+."),
	// and with "" when it bound none: on Wayland the user may decline a
	// shortcut, which then does nothing, or pick other keys for it. It is
	// called once the desktop answered, and again when the keys change.
	// Where the app takes the keys itself (macOS, Windows, X11) it is not
	// called: the shortcut has its accelerator's keys once Register
	// returned without an error.
	OnKeys func(keys string)
}

// GlobalShortcut registers keyboard shortcuts that work while the app is in
// the background.
var GlobalShortcut = &GlobalShortcutModule{}

// Register calls fn on the main thread whenever accelerator (e.g.
// "CmdOrCtrl+Shift+Space") is pressed, even when the app is not focused.
//
// On Wayland the desktop binds the shortcut, through the XDG desktop
// portal, shortly after Register returns: it may ask the user to confirm
// it, lets them pick other keys, and needs the app installed with its
// desktop entry. The window fn shows or focuses first gets the activation
// token of the key press, which lets it take the focus.
//
// Register claims the accelerator before the desktop binds it, so that
// calls arriving at once cannot bind it twice: IsRegistered reports it
// while the desktop binds it, and a second Register of the same
// accelerator fails.
func (g *GlobalShortcutModule) Register(acc string, fn func()) error {
	return g.RegisterWith(acc, GlobalShortcutOptions{}, fn)
}

// RegisterWith is Register for a shortcut the desktop may show to the
// user, or bind to other keys than the accelerator's.
func (g *GlobalShortcutModule) RegisterWith(acc string, opts GlobalShortcutOptions, fn func()) error {
	hooks.NeedsApp("GlobalShortcut.Register")
	a, err := accelerator.Parse(acc, runtime.GOOS)
	if err != nil {
		return err
	}
	key := a.String()
	g.mu.Lock()
	if g.byKey == nil {
		g.byKey, g.byID, g.keyByID = map[string]int{}, map[int]func(){}, map[int]string{}
		g.onKeys, g.keys = map[int]func(string){}, map[int]string{}
	}
	if _, ok := g.byKey[key]; ok {
		g.mu.Unlock()
		return errors.New("iuf: shortcut " + key + " is already registered")
	}
	if opts.ID != "" {
		for _, name := range g.names {
			if name == opts.ID {
				g.mu.Unlock()
				return errors.New("iuf: another shortcut has the ID " + opts.ID)
			}
		}
	}
	g.next++
	id := g.next
	g.byKey[key] = id
	if opts.ID != "" {
		if g.names == nil {
			g.names = map[int]string{}
		}
		g.names[id] = opts.ID
	}
	if opts.OnKeys != nil {
		// Before the desktop hears of the shortcut: its answer may come
		// while this call is on its way back.
		g.onKeys[id] = opts.OnKeys
	}
	g.mu.Unlock()
	if err := mainloop.OnMainValue(func() error {
		return appbackend.Get().RegisterHotkey(id, acc, platform.HotkeyOptions{Name: opts.ID, Description: opts.Description})
	}); err != nil {
		g.mu.Lock()
		if g.byKey[key] == id {
			delete(g.byKey, key)
		}
		g.forgetKeys(id)
		g.mu.Unlock()
		return err
	}
	g.mu.Lock()
	if g.byKey[key] != id {
		// Unregistered, or registered again, while the desktop bound it:
		// give the desktop back the shortcut this call made.
		g.forgetKeys(id)
		g.mu.Unlock()
		mainloop.OnMain(func() { appbackend.Get().UnregisterHotkey(id) })
		return errors.New("iuf: shortcut " + key + " was unregistered while it was being registered")
	}
	g.byID[id], g.keyByID[id] = fn, key
	g.mu.Unlock()
	return nil
}

// IsRegistered reports whether accelerator is registered by this app.
func (g *GlobalShortcutModule) IsRegistered(acc string) bool {
	a, err := accelerator.Parse(acc, runtime.GOOS)
	if err != nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	_, ok := g.byKey[a.String()]
	return ok
}

// Unregister removes a shortcut.
func (g *GlobalShortcutModule) Unregister(acc string) {
	a, err := accelerator.Parse(acc, runtime.GOOS)
	if err != nil {
		return
	}
	g.mu.Lock()
	id, ok := g.byKey[a.String()]
	if ok {
		delete(g.byKey, a.String())
		delete(g.byID, id)
		delete(g.keyByID, id)
		g.forgetKeys(id)
	}
	g.mu.Unlock()
	if ok {
		mainloop.OnMain(func() { appbackend.Get().UnregisterHotkey(id) })
	}
}

// UnregisterAll removes all shortcuts registered by this app.
func (g *GlobalShortcutModule) UnregisterAll() {
	g.mu.Lock()
	var ids []int
	for id := range g.byID {
		ids = append(ids, id)
	}
	g.byKey, g.byID, g.keyByID = map[string]int{}, map[int]func(){}, map[int]string{}
	g.onKeys, g.keys, g.names = map[int]func(string){}, map[int]string{}, nil
	g.mu.Unlock()
	mainloop.OnMain(func() {
		for _, id := range ids {
			appbackend.Get().UnregisterHotkey(id)
		}
	})
}

func (g *GlobalShortcutModule) pressed(id int) {
	g.mu.Lock()
	fn := g.byID[id]
	g.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// forgetKeys drops what a shortcut that is gone heard of its keys. The
// caller holds g.mu.
func (g *GlobalShortcutModule) forgetKeys(id int) {
	delete(g.onKeys, id)
	delete(g.keys, id)
	delete(g.names, id)
}

// bound tells a shortcut the keys the desktop has for it, when it has not
// heard of them yet: desktops answer for every shortcut whenever one of
// the app's shortcuts changes.
func (g *GlobalShortcutModule) bound(id int, keys string) {
	g.mu.Lock()
	fn := g.onKeys[id]
	last, heard := g.keys[id]
	if fn != nil {
		g.keys[id] = keys
	}
	g.mu.Unlock()
	if fn != nil && (!heard || last != keys) {
		fn(keys)
	}
}
