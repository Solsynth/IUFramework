// Package power reports power and session changes and keeps the computer awake: use Power.
package power

import (
	"sync"
	"time"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/appbackend"
	"src.solsynth.dev/islandui/iuf/internal/eventlist"
	"src.solsynth.dev/islandui/iuf/internal/hooks"
	"src.solsynth.dev/islandui/iuf/internal/mainloop"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// PowerModule reports power and session changes and keeps the computer
// awake. Use the Power singleton.
type PowerModule struct {
	mu       sync.Mutex
	watching bool

	onSuspend, onResume, onLockScreen, onUnlockScreen eventlist.List[func()]
}

// Power reports power and session changes and keeps the computer awake.
var Power = &PowerModule{}

// OnSuspend is called when the system is about to sleep.
func (p *PowerModule) OnSuspend(fn func()) (off func()) { return p.add(&p.onSuspend, fn) }

// OnResume is called when the system woke up.
func (p *PowerModule) OnResume(fn func()) (off func()) { return p.add(&p.onResume, fn) }

// OnLockScreen is called when the screen locks (on Linux, when the screen
// saver starts, which usually locks it).
func (p *PowerModule) OnLockScreen(fn func()) (off func()) { return p.add(&p.onLockScreen, fn) }

// OnUnlockScreen is called when the screen unlocks.
func (p *PowerModule) OnUnlockScreen(fn func()) (off func()) { return p.add(&p.onUnlockScreen, fn) }

// add registers a listener and starts watching the system once.
func (p *PowerModule) add(l *eventlist.List[func()], fn func()) func() {
	off := l.Add(fn, false)
	p.mu.Lock()
	start := !p.watching
	p.watching = true
	p.mu.Unlock()
	if start {
		iuf.App.WhenReady(func() { appbackend.Get().Power().Watch() })
	}
	return off
}

func (p *PowerModule) event(event string) {
	switch event {
	case "suspend":
		eventlist.Fire(&p.onSuspend)
	case "resume":
		eventlist.Fire(&p.onResume)
	case "lock-screen":
		eventlist.Fire(&p.onLockScreen)
	case "unlock-screen":
		eventlist.Fire(&p.onUnlockScreen)
	}
}

// KeepAwake keeps the computer from sleeping while idle, and with display
// the display from turning off, e.g. during a long task or while a video
// plays, until release is called:
//
//	release := iuf.Power.KeepAwake("Exporting the video", false)
//	defer release()
//
// The reason shows where the system lists what keeps it awake.
func (p *PowerModule) KeepAwake(reason string, display bool) (release func()) {
	hooks.NeedsApp("Power.KeepAwake")
	var r func()
	mainloop.OnMain(func() { r = appbackend.Get().Power().KeepAwake(display, reason) })
	if r == nil {
		return func() {}
	}
	var once sync.Once
	return func() { once.Do(func() { mainloop.OnMain(r) }) }
}

// KeepRunning keeps the app at full speed while none of its windows shows,
// for an app that serves the network, streams or syncs out of sight, until
// release is called, and leaves the computer free to sleep when idle:
//
//	release := iuf.Power.KeepRunning("Serving the phones")
//	defer release()
//
// macOS otherwise puts an app whose windows are hidden, minimized or
// covered, or behind the locked screen, into App Nap within a minute: it
// lowers the app's priority, coalesces its timers and throttles its I/O.
// Windows throttles a process it doesn't see in much the same way, slowing
// its threads and moving them to the efficiency cores of hybrid processors,
// and KeepRunning turns that off too, until the last release leaves it to
// Windows again. Linux desktops don't slow an app out of sight. KeepAwake
// keeps App Nap off too, but the computer awake as well, which an app that
// stays in the menu bar all day should not do.
//
// Phones suspend an app soon after it leaves the screen: there KeepRunning
// gives work the user started, as a transfer or an SSH session, time to
// finish: iOS's background task, about 30 seconds, and Android's short
// foreground service, about 3 minutes, whose notification shows reason.
// Android starts one only while the app is in front.
func (p *PowerModule) KeepRunning(reason string) (release func()) {
	hooks.NeedsApp("Power.KeepRunning")
	var r func()
	mainloop.OnMain(func() { r = appbackend.Get().Power().KeepRunning(reason) })
	if r == nil {
		return func() {}
	}
	var once sync.Once
	return func() { once.Do(func() { mainloop.OnMain(r) }) }
}

// IsOnBattery reports whether the computer runs on battery power.
func (p *PowerModule) IsOnBattery() bool {
	return mainloop.OnMainValue(func() bool { return appbackend.Get().Power().OnBattery() })
}

// IdleTime returns how long the user has not used the keyboard or mouse,
// or 0 when the system does not tell (some Linux desktops).
func (p *PowerModule) IdleTime() time.Duration {
	hooks.NeedsApp("Power.IdleTime")
	return mainloop.OnMainValue(func() time.Duration { return appbackend.Get().Power().IdleTime() })
}

var _ platform.Power // the backends implement it

func init() {
	hooks.PowerEvent = Power.event
}

// BatteryStatus is the state of a device's battery.
type BatteryStatus struct {
	// Level is from 0 to 1, or negative where it is not known, as on
	// computers.
	Level float64
	// Charging is true while it is plugged in.
	Charging bool
	// LowPower is true in the system's low power mode: do less in the
	// background, and animate less.
	LowPower bool
}

// Battery tells the state of the battery, on phones and tablets.
func (p *PowerModule) Battery() BatteryStatus {
	hooks.NeedsApp("Power.Battery")
	return mainloop.OnMainValue(func() BatteryStatus {
		if d, ok := appbackend.Get().(platform.DeviceBackend); ok {
			b := d.Battery()
			return BatteryStatus{Level: b.Level, Charging: b.Charging, LowPower: b.LowPower}
		}
		return BatteryStatus{Level: -1}
	})
}
