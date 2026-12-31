//go:build !js

package globalshortcut

import (
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/appbackend"
	"src.solsynth.dev/islandui/iuf/internal/fake"
	"src.solsynth.dev/islandui/iuf/internal/wait"
)

// fb is the fake backend the tests run the app on.
var fb *fake.Backend

func TestMain(m *testing.M) {
	fb = fake.New()
	appbackend.Once.Do(func() { appbackend.Backend = fb })
	iuf.App.SetName("IUFTest")
	// Keep running when tests close their windows.
	iuf.App.OnWindowAllClosed(func() {})
	iuf.App.WhenReady(func() {
		go func() { os.Exit(m.Run()) }()
	})
	if err := iuf.App.Run(); err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}

// onMain runs fn on the main thread and waits for it to return.
func onMain(fn func()) { iuf.RunOnMain(fn) }

func TestGlobalShortcut(t *testing.T) {
	pressed := make(chan struct{}, 1)
	if err := GlobalShortcut.Register("CmdOrCtrl+Shift+K", func() { pressed <- struct{}{} }); err != nil {
		t.Fatal(err)
	}
	if err := GlobalShortcut.Register("Shift+CmdOrCtrl+k", func() {}); err == nil {
		t.Error("equivalent accelerator registered twice")
	}
	if !GlobalShortcut.IsRegistered("cmdorctrl+shift+k") {
		t.Error("IsRegistered")
	}
	onMain(func() { fb.PressHotkey("CmdOrCtrl+Shift+K") })
	select {
	case <-pressed:
	case <-time.After(wait.Guard):
		t.Error("shortcut callback not called")
	}
	GlobalShortcut.Unregister("CmdOrCtrl+Shift+K")
	if GlobalShortcut.IsRegistered("CmdOrCtrl+Shift+K") {
		t.Error("Unregister")
	}
}

// A shortcut's ID is what the desktop keeps it by, the accelerator
// without one; two shortcuts cannot share one (#3158).
func TestGlobalShortcutID(t *testing.T) {
	defer GlobalShortcut.UnregisterAll()
	opts := GlobalShortcutOptions{ID: "toggle-window", Description: "Show or hide the window"}
	if err := GlobalShortcut.RegisterWith("CmdOrCtrl+Alt+J", opts, func() {}); err != nil {
		t.Fatal(err)
	}
	if err := GlobalShortcut.Register("CmdOrCtrl+Alt+K", func() {}); err != nil {
		t.Fatal(err)
	}
	onMain(func() {
		if id := fb.HotkeyID("CmdOrCtrl+Alt+J"); id != "toggle-window" {
			t.Errorf("the desktop heard the ID %q", id)
		}
		if id := fb.HotkeyID("CmdOrCtrl+Alt+K"); id != "" {
			t.Errorf("a shortcut without an ID got %q", id)
		}
	})
	if err := GlobalShortcut.RegisterWith("CmdOrCtrl+Alt+L", opts, func() {}); err == nil {
		t.Error("a second shortcut took the same ID")
	}
	GlobalShortcut.Unregister("CmdOrCtrl+Alt+J")
	if err := GlobalShortcut.RegisterWith("CmdOrCtrl+Alt+L", opts, func() {}); err != nil {
		t.Errorf("the ID of a shortcut that went: %v", err)
	}
}

func TestGlobalShortcutKeys(t *testing.T) {
	defer GlobalShortcut.UnregisterAll()
	const acc = "CmdOrCtrl+Alt+."
	var got []string
	opts := GlobalShortcutOptions{Description: "Stop all", OnKeys: func(keys string) { got = append(got, keys) }}
	if err := GlobalShortcut.RegisterWith(acc, opts, func() {}); err != nil {
		t.Fatal(err)
	}
	if err := GlobalShortcut.Register("CmdOrCtrl+Alt+,", func() {}); err != nil {
		t.Fatal(err)
	}
	onMain(func() {
		if d := fb.HotkeyDescription(acc); d != "Stop all" {
			t.Errorf("the desktop heard the description %q", d)
		}
		if d := fb.HotkeyDescription("CmdOrCtrl+Alt+,"); d != "" {
			t.Errorf("a shortcut without a description got %q", d)
		}
		fb.BindHotkey("CmdOrCtrl+Alt+,", "Ctrl+Alt+,") // nobody listens
		fb.BindHotkey(acc, "")                         // the user declined it
		fb.BindHotkey(acc, "")                         // the desktop answers again as other shortcuts change
		fb.BindHotkey(acc, "Meta+S")                   // the user picked keys in the desktop's settings
		fb.BindHotkey(acc, "Meta+S")
		fb.BindHotkey(acc, "")
	})
	if want := []string{"", "Meta+S", ""}; !slices.Equal(got, want) {
		t.Errorf("the shortcut heard the keys %q, want %q", got, want)
	}
	// A shortcut registered again starts over: it hears keys it heard before.
	got = nil
	GlobalShortcut.Unregister(acc)
	if err := GlobalShortcut.RegisterWith(acc, opts, func() {}); err != nil {
		t.Fatal(err)
	}
	onMain(func() { fb.BindHotkey(acc, "") })
	if want := []string{""}; !slices.Equal(got, want) {
		t.Errorf("registered again, the shortcut heard the keys %q, want %q", got, want)
	}
}

func TestGlobalShortcutRegisterRace(t *testing.T) {
	defer GlobalShortcut.UnregisterAll()
	const acc = "CmdOrCtrl+Alt+Shift+J"
	var bound, calls atomic.Int32
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			<-start
			if err := GlobalShortcut.Register(acc, func() { calls.Add(1) }); err == nil {
				bound.Add(1)
			}
		})
	}
	close(start)
	wg.Wait()
	if n := bound.Load(); n != 1 {
		t.Errorf("Register(%q) succeeded %d times, want 1", acc, n)
	}
	GlobalShortcut.Unregister(acc)
	if GlobalShortcut.IsRegistered(acc) {
		t.Error("IsRegistered after Unregister")
	}
	onMain(func() { fb.PressHotkey(acc) })
	if n := calls.Load(); n != 0 {
		t.Errorf("a shortcut left bound by a lost race fired %d time(s) after Unregister", n)
	}
}
