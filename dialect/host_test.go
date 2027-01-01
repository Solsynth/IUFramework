package dialect

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/wait"
	"src.solsynth.dev/islandui/iuf/ui"
)

// fakeRuntime is a dialect runtime for tests: its code is its label, it
// keeps a counter, and "bad" and "panic" fail in the loader or on mount.
type fakeRuntime struct {
	label string
	n     *ui.Signal[int]
}

func (r *fakeRuntime) Snapshot() map[string]any {
	return map[string]any{"n": r.n.Peek()}
}

func (r *fakeRuntime) Mount(restore map[string]any) {
	if r.label == "panic" {
		panic("mount failed")
	}
	n := 0
	if v, ok := restore["n"].(int); ok {
		n = v
	}
	r.n = ui.NewSignal(n)
	r.mount()
}

func (r *fakeRuntime) mount() {
	ui.Box().Children(func() {
		ui.Text(func() string { return r.label + ":" + strconv.Itoa(r.n.Get()) })
		ui.Button("+").OnClick(func() { r.n.Update(func(v int) int { return v + 1 }) })
	})
}

func fakeLoad(code string) (Runtime, error) {
	if code == "bad" {
		return nil, errors.New("bad code")
	}
	return &fakeRuntime{label: code}, nil
}

func pushAsync(t *testing.T, h *Host, code string) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		h.Push(code)
		close(done)
	}()
	wait.For(t, "push "+code, done)
}

func TestHostPushPreservesStateAndRecoversFromFailure(t *testing.T) {
	h := New(fakeLoad, "one")
	tt := ui.NewTester(h.View(), 320, 240)
	t.Cleanup(tt.Close)
	if !tt.HasExactText("one:0") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("one:1") {
		t.Fatalf("after click = %q", tt.Texts())
	}

	pushAsync(t, h, "two")
	tt.Frame()
	if !tt.HasExactText("two:1") {
		t.Fatalf("after push = %q, want state kept", tt.Texts())
	}

	pushAsync(t, h, "bad")
	tt.Frame()
	if !tt.HasExactText("bad code") {
		t.Fatalf("after failed loader = %q", tt.Texts())
	}

	pushAsync(t, h, "three")
	tt.Frame()
	if !tt.HasExactText("three:1") {
		t.Fatalf("after recovery = %q, want state kept across failure", tt.Texts())
	}
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("three:2") {
		t.Fatalf("after click = %q", tt.Texts())
	}

	pushAsync(t, h, "panic")
	tt.Frame()
	if !tt.HasExactText("mount failed") {
		t.Fatalf("after mount panic = %q", tt.Texts())
	}

	pushAsync(t, h, "four")
	tt.Frame()
	if !tt.HasExactText("four:2") {
		t.Fatalf("after panic recovery = %q", tt.Texts())
	}
}

func TestHostInitialErrorRecovers(t *testing.T) {
	h := New(fakeLoad, "bad")
	tt := ui.NewTester(h.View(), 320, 240)
	t.Cleanup(tt.Close)
	if !tt.HasExactText("bad code") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	pushAsync(t, h, "ok")
	tt.Frame()
	if !tt.HasExactText("ok:0") {
		t.Fatalf("after push = %q", tt.Texts())
	}
}

func TestHostWatchFile(t *testing.T) {
	oldPeriod := watchPeriod
	watchPeriod = 5 * time.Millisecond
	defer func() { watchPeriod = oldPeriod }()

	path := filepath.Join(t.TempDir(), "bundle.js")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := New(fakeLoad, "one")
	h.WatchFile(path)
	tt := ui.NewTester(h.View(), 320, 240)
	defer tt.Close()
	if !tt.HasExactText("one:0") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	wait.Until(t, "the watched bundle to load", func() bool {
		tt.Frame()
		return tt.HasExactText("two:1")
	})

	tt.Close()
	h.mu.Lock()
	stop := h.watchStop
	h.mu.Unlock()
	if stop != nil {
		t.Error("watcher still running after the view closed")
	}
}

func TestHostWatchFileAfterMount(t *testing.T) {
	oldPeriod := watchPeriod
	watchPeriod = 5 * time.Millisecond
	defer func() { watchPeriod = oldPeriod }()

	path := filepath.Join(t.TempDir(), "bundle.js")
	if err := os.WriteFile(path, []byte("later"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := New(fakeLoad, "")
	tt := ui.NewTester(h.View(), 320, 240)
	defer tt.Close()
	h.WatchFile(path)
	wait.Until(t, "the watched bundle to load", func() bool {
		tt.Frame()
		return tt.HasExactText("later:0")
	})
}
