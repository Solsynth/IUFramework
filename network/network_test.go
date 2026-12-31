//go:build !js

package network

import (
	"encoding/json/v2"
	"os"
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/appbackend"
	"src.solsynth.dev/islandui/iuf/internal/fake"
	"src.solsynth.dev/islandui/iuf/internal/mainloop"
	"src.solsynth.dev/islandui/iuf/internal/platform"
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

func TestNetwork(t *testing.T) {
	set := func(online, metered bool) {
		onMain(func() { fb.Online, fb.Metered = online, metered })
	}
	set(true, false)
	defer set(false, false)
	if s := Network.Status(); s != (NetworkStatus{Online: true}) {
		t.Errorf("Status = %+v, want online", s)
	}
	set(true, true)
	if s := Network.Status(); s != (NetworkStatus{Online: true, Metered: true}) {
		t.Errorf("Status = %+v, want online and metered", s)
	}

	var got []NetworkStatus
	mainOK := true
	off := Network.OnChanged(func(s NetworkStatus) {
		got = append(got, s)
		mainOK = mainOK && mainloop.IsMainThread()
	})
	defer off()
	wait.Until(t, "the backend asked to watch the network", func() bool { return onMainValue(func() bool { return fb.WatchingNetwork }) })

	// The status when watching started is the one changes are told from,
	// and a report that changes nothing calls no listener.
	onMain(func() {
		fb.EmitNetwork(platform.NetworkStatus{Online: true, Metered: true})
		fb.EmitNetwork(platform.NetworkStatus{Online: false})
		fb.EmitNetwork(platform.NetworkStatus{Online: false})
		fb.EmitNetwork(platform.NetworkStatus{Online: true})
	})
	want := []NetworkStatus{{}, {Online: true}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("changes = %+v, want %+v", got, want)
	}
	if !mainOK {
		t.Error("OnChanged did not run on the main thread")
	}

	off()
	onMain(func() { fb.EmitNetwork(platform.NetworkStatus{Metered: true}) })
	if len(got) != len(want) {
		t.Errorf("changes after off = %+v, want %+v", got, want)
	}
}

// TestNetworkStatusJSON checks the status's JSON, which pages get through
// an event.
func TestNetworkStatusJSON(t *testing.T) {
	b, err := json.Marshal(NetworkStatus{Online: true, Metered: true})
	if err != nil || string(b) != `{"online":true,"metered":true}` {
		t.Errorf("JSON = %s, %v", b, err)
	}
}
