package dialect

import (
	"bytes"
	"os"
	"sync"
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// DevBundleEnv is the environment variable `iuf dev` sets to the path of
// the code bundle it compiles from an interpreted app's sources.
const DevBundleEnv = "IUF_DIALECT_BUNDLE"

// watchPeriod is how often WatchFile reads its file.
var watchPeriod = 200 * time.Millisecond

// Runtime is one loaded dialect program mounted in an IUF view.
//
// Snapshot returns the state the next runtime should come back with, as
// JSON-like Go values (nil, bool, string, integer or float numbers,
// []any and map[string]any), keyed by stable names. Mount renders the
// runtime's root in the current ui view context, seeding its state from
// restore, which is nil on a first mount. Both are called on the main
// thread.
type Runtime interface {
	Snapshot() map[string]any
	Mount(restore map[string]any)
}

// Loader builds a Runtime from its code. It runs on the main thread
// inside the host's reactive boundary: an error or panic leaves the
// previous runtime mounted (hidden behind the error fallback) and shows
// the error until the next push.
type Loader func(code string) (Runtime, error)

// Host mounts a dialect program as a view and replaces the program as
// code is pushed or a watched file changes, preserving its state.
type Host struct {
	load Loader

	mu        sync.Mutex
	code      string
	gen       uint64
	path      string
	mounts    map[*mount]struct{}
	watchStop chan struct{}
}

// New makes a Host mounting code with load.
func New(load Loader, code string) *Host {
	return &Host{load: load, code: code, mounts: map[*mount]struct{}{}}
}

// current returns the code to mount and its generation.
func (h *Host) current() (string, uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.code, h.gen
}

// Push replaces every mounted runtime with one loaded from code,
// preserving state. It is safe from any goroutine; with no mounted view
// the next one starts from code. Pushing the current code does nothing.
func (h *Host) Push(code string) {
	h.mu.Lock()
	if code == h.code {
		h.mu.Unlock()
		return
	}
	h.code = code
	h.gen++
	mounts := make([]*mount, 0, len(h.mounts))
	for m := range h.mounts {
		mounts = append(mounts, m)
	}
	h.mu.Unlock()
	for _, m := range mounts {
		m.post(func() { m.reload() })
	}
}

// WatchFile reads path while views are mounted and pushes its contents
// when they change. Read errors are ignored, as while `iuf dev` replaces
// the file. It may be called before or after View.
func (h *Host) WatchFile(path string) {
	h.mu.Lock()
	h.path = path
	if len(h.mounts) > 0 {
		h.watchLocked()
	}
	h.mu.Unlock()
}

// watchLocked starts the watcher if there is a path and no watcher.
func (h *Host) watchLocked() {
	if h.path == "" || h.watchStop != nil {
		return
	}
	stop := make(chan struct{})
	h.watchStop = stop
	go h.watch(stop)
}

// watch polls the watched file until stop closes.
func (h *Host) watch(stop <-chan struct{}) {
	tick := time.NewTicker(watchPeriod)
	defer tick.Stop()
	var (
		seenPath string
		last     []byte
		seen     bool
	)
	for {
		select {
		case <-stop:
			return
		case <-tick.C:
		}
		h.mu.Lock()
		path := h.path
		h.mu.Unlock()
		if path == "" {
			continue
		}
		if path != seenPath {
			seenPath, seen, last = path, false, nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if seen && bytes.Equal(data, last) {
			continue
		}
		if !seen {
			seen = true
			last = data
			code, _ := h.current()
			if string(data) != code {
				h.Push(string(data))
			}
			continue
		}
		last = data
		h.Push(string(data))
	}
}

// add registers a mount and starts the watcher.
func (h *Host) add(m *mount) {
	h.mu.Lock()
	h.mounts[m] = struct{}{}
	h.watchLocked()
	h.mu.Unlock()
}

// remove unregisters a mount and stops the watcher after the last one.
func (h *Host) remove(m *mount) {
	h.mu.Lock()
	delete(h.mounts, m)
	if len(h.mounts) == 0 && h.watchStop != nil {
		close(h.watchStop)
		h.watchStop = nil
	}
	h.mu.Unlock()
}

// mount is one view running the host's program.
type mount struct {
	host  *Host
	post  func(func())
	epoch *ui.Signal[int]

	runtime Runtime
	gen     uint64
	mounted bool
	saved   map[string]any
	reset   func()
	gone    bool
}

// View returns a view function for ui.View: each call mounts an
// independent runtime in an error boundary. It must be called while a
// view is made.
func (h *Host) View() func() {
	return func() {
		c := ui.Current()
		m := &mount{host: h, post: c.Post, epoch: ui.NewSignal(0)}
		h.add(m)
		ui.OnCleanup(func() {
			m.gone = true
			h.remove(m)
		})
		ui.Errored(func(err error, reset func()) {
			m.reset = reset
			ui.Box().Style(s.Padding(16)).Children(func() {
				ui.Text(err.Error())
			})
		}, func() {
			ui.Dynamic(func() {
				m.epoch.Get()
				m.apply()
			})
		})
	}
}

// apply loads and mounts the current code, handing it the saved state.
// It runs inside the Dynamic effect on the main thread.
func (m *mount) apply() {
	code, gen := m.host.current()
	if m.mounted && gen == m.gen {
		return
	}
	rt, err := m.host.load(code)
	if err != nil {
		panic(err)
	}
	rt.Mount(m.saved)
	m.runtime = rt
	m.gen = gen
	m.mounted = true
	m.saved = nil
	m.reset = nil
}

// reload swaps in newly pushed code on the main thread.
func (m *mount) reload() {
	if m.gone {
		return
	}
	if _, gen := m.host.current(); m.mounted && gen == m.gen {
		return
	}
	if m.saved == nil && m.runtime != nil {
		m.saved = m.runtime.Snapshot()
	}
	if m.reset != nil {
		reset := m.reset
		m.reset = nil
		reset()
		return
	}
	m.epoch.Set(m.epoch.Peek() + 1)
}
