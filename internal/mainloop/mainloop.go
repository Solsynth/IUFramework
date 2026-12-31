// Package mainloop is the FIFO of functions waiting to run on the main
// thread, and the calls that post to it or wait for it: what package iuf
// calls postMain, onMain, await and deliver, for package iuf and for the
// feature packages built on it (iuf/globalshortcut, ...).
package mainloop

import (
	"errors"
	"sync"

	"src.solsynth.dev/islandui/iuf/internal/appbackend"
	"src.solsynth.dev/islandui/iuf/internal/hooks"
)

// ErrStopped is what a call returns when the event loop has shut down and
// the work it asked for will never run.
var ErrStopped = errors.New("iuf: the event loop has stopped")

// queue is the FIFO of functions waiting to run on the main thread. The
// backend drains it (AppHandler.Dispatch) whenever it has been signaled.
var queue struct {
	mu     sync.Mutex
	fns    []func()
	closed bool
}

// Post schedules fn on the main thread. It reports false when the event
// loop has already shut down and fn will never run.
func Post(fn func()) bool {
	queue.mu.Lock()
	if queue.closed {
		queue.mu.Unlock()
		return false
	}
	queue.fns = append(queue.fns, fn)
	first := len(queue.fns) == 1
	queue.mu.Unlock()
	if first {
		appbackend.Get().Signal()
	}
	return true
}

// Drain runs queued functions, one at a time, until the queue is empty.
// Main thread only. A function running a loop of its own, as a context
// menu, a modal dialog or Await does, runs those queued behind it, which
// it may be waiting for: the backend is signaled again while some wait.
func Drain() {
	for {
		queue.mu.Lock()
		if len(queue.fns) == 0 {
			queue.mu.Unlock()
			return
		}
		fn := queue.fns[0]
		queue.fns[0] = nil
		queue.fns = queue.fns[1:]
		more := len(queue.fns) > 0
		queue.mu.Unlock()
		if more {
			appbackend.Get().Signal()
		}
		fn()
	}
}

// Stopped reports whether the loop has shut down.
func Stopped() bool {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	return queue.closed
}

// Shutdown runs whatever is still queued and rejects later posts. The
// queue is closed in the same critical section that finds it empty, so no
// post is accepted without running.
func Shutdown() {
	for {
		Drain()
		queue.mu.Lock()
		if len(queue.fns) == 0 {
			queue.closed = true
			queue.mu.Unlock()
			return
		}
		queue.mu.Unlock()
	}
}

// Enqueue appends fns to the queue as one step, signaling the backend when
// they are the first. Tests use it to queue behind a function that runs a
// loop of its own.
func Enqueue(fns ...func()) {
	queue.mu.Lock()
	first := len(queue.fns) == 0
	queue.fns = append(queue.fns, fns...)
	queue.mu.Unlock()
	if first {
		appbackend.Get().Signal()
	}
}

// SetClosed marks the whole loop shut down or running again, for tests
// that reach the state a quit leaves behind: nothing is posted then.
func SetClosed(closed bool) {
	queue.mu.Lock()
	queue.closed = closed
	queue.mu.Unlock()
}

// IsMainThread reports whether the caller runs on the main (UI) thread.
func IsMainThread() bool { return appbackend.Get().IsMainThread() }

// OnMain runs fn on the main thread and waits for it to return. It runs fn
// directly when called on the main thread. After the event loop has shut
// down fn is dropped.
func OnMain(fn func()) {
	if IsMainThread() {
		fn()
		return
	}
	done := make(chan struct{})
	if !Post(func() {
		defer close(done)
		fn()
	}) {
		return
	}
	<-done
}

// OnMainValue is OnMain for functions returning a value.
func OnMainValue[T any](fn func() T) T {
	var v T
	OnMain(func() { v = fn() })
	return v
}

// Await blocks until a value arrives on ch. On the main thread it keeps
// processing native events so the UI stays responsive and the value can
// actually be produced. Whoever sends on ch must call wake afterwards.
func Await[T any](ch <-chan T) T {
	if !IsMainThread() {
		return <-ch
	}
	for {
		select {
		case v := <-ch:
			return v
		default:
		}
		appbackend.Get().Step()
	}
}

// Deliver sends v on a buffered channel consumed by Await and wakes the
// main thread in case it is waiting.
func Deliver[T any](ch chan<- T, v T) {
	ch <- v
	appbackend.Get().Wake()
}

// OffMain runs fn, which may block for long, e.g. while the system asks the
// user something, without blocking the event loop: on the main thread of a
// running app fn runs on another goroutine while Await handles native
// events. Elsewhere, before Run and after the loop stopped, it runs fn
// directly.
func OffMain[T any](fn func() T) T {
	if !IsMainThread() || hooks.AppInitialized == nil || !hooks.AppInitialized() || Stopped() {
		return fn()
	}
	ch := make(chan T, 1)
	go func() { Deliver(ch, fn()) }()
	return Await(ch)
}
