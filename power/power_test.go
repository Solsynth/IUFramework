//go:build !js

package power

import (
	"os"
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

// onMainValue is onMain for functions returning a value.
func onMainValue[T any](fn func() T) T {
	var v T
	onMain(func() { v = fn() })
	return v
}

func TestPower(t *testing.T) {
	var got []string
	record := func(event string) func() { return func() { got = append(got, event) } }
	offs := []func(){
		Power.OnSuspend(record("suspend")),
		Power.OnResume(record("resume")),
		Power.OnLockScreen(record("lock")),
		Power.OnUnlockScreen(record("unlock")),
	}
	defer func() {
		for _, off := range offs {
			off()
		}
	}()
	wait.Until(t, "the backend asked to watch power events", func() bool { return onMainValue(func() bool { return fb.Watching }) })
	onMain(func() {
		for _, e := range []string{"suspend", "resume", "lock-screen", "unlock-screen", "unknown"} {
			fb.EmitPower(e)
		}
	})
	if want := "suspend resume lock unlock"; join(got) != want {
		t.Errorf("events = %q, want %q", join(got), want)
	}

	release := Power.KeepAwake("testing", true)
	if n := onMainValue(func() int { return fb.Awake }); n != 1 {
		t.Errorf("awake = %d", n)
	}
	release()
	release() // once
	if n := onMainValue(func() int { return fb.Awake }); n != 0 {
		t.Errorf("awake after release = %d", n)
	}

	release = Power.KeepRunning("serving")
	if n := onMainValue(func() int { return fb.Running }); n != 1 {
		t.Errorf("running = %d", n)
	}
	if n := onMainValue(func() int { return fb.Awake }); n != 0 {
		t.Errorf("KeepRunning kept the computer awake (%d)", n)
	}
	release()
	release() // once
	if n := onMainValue(func() int { return fb.Running }); n != 0 {
		t.Errorf("running after release = %d", n)
	}
	if Power.IsOnBattery() || Power.IdleTime() != 42*time.Second {
		t.Error("IsOnBattery or IdleTime")
	}
}

func join(s []string) string {
	out := ""
	for i, x := range s {
		if i > 0 {
			out += " "
		}
		out += x
	}
	return out
}

// A computer does not know its battery.
func TestBatteryOnDesktop(t *testing.T) {
	if b := Power.Battery(); b.Level != -1 || b.Charging || b.LowPower {
		t.Errorf("Battery = %+v, want level -1", b)
	}
}
