package core

import (
	"src.solsynth.dev/islandui/iuf/internal/mainloop"
)

// mainLoop is the queue of functions waiting to run on the main thread:
// package internal/mainloop, which the feature packages built on iuf
// (iuf/globalshortcut, ...) use too.
type mainLoop struct{}

var loop mainLoop

// errLoopStopped is what a call returns when the event loop has shut down
// and the work it asked for will never run.
var errLoopStopped = mainloop.ErrStopped

// post schedules fn on the main thread. It reports false when the event
// loop has already shut down and fn will never run.
func (mainLoop) post(fn func()) bool { return mainloop.Post(fn) }

// drain runs queued functions, one at a time, until the queue is empty.
func (mainLoop) drain() { mainloop.Drain() }

// stopped reports whether the loop has shut down.
func (mainLoop) stopped() bool { return mainloop.Stopped() }

// shutdown runs whatever is still queued and rejects later posts.
func (mainLoop) shutdown() { mainloop.Shutdown() }

// enqueue queues fns at once; tests use it behind a function that runs a
// loop of its own.
func (mainLoop) enqueue(fns ...func()) { mainloop.Enqueue(fns...) }

// setClosed is shutdown or its undoing, without dropping what is queued:
// for tests of what a quit leaves behind.
func (mainLoop) setClosed(closed bool) { mainloop.SetClosed(closed) }

func isMainThread() bool { return mainloop.IsMainThread() }

// RunOnMain runs fn on the main (UI) thread and waits for it to return.
// Use it to call native APIs directly, e.g. through Window.NativeHandle,
// or to read and change the state a window's Content shows without
// the redraw that Window.Update makes.
// It runs fn right away when called on the main thread, and drops it after
// the application has quit.
func RunOnMain(fn func()) { onMain(fn) }

// postMain runs fn asynchronously on the main thread.
func postMain(fn func()) bool { return mainloop.Post(fn) }

// onMain runs fn on the main thread and waits for it to return. It runs fn
// directly when called on the main thread. After the event loop has shut
// down fn is dropped.
func onMain(fn func()) { mainloop.OnMain(fn) }

// onMainValue is onMain for functions returning a value.
func onMainValue[T any](fn func() T) T { return mainloop.OnMainValue(fn) }

// await blocks until a value arrives on ch. On the main thread it keeps
// processing native events so the UI stays responsive and the value can
// actually be produced. Whoever sends on ch must call wake afterwards.
func await[T any](ch <-chan T) T { return mainloop.Await(ch) }

// deliver sends v on a buffered channel consumed by await and wakes the main
// thread in case it is waiting.
func deliver[T any](ch chan<- T, v T) { mainloop.Deliver(ch, v) }

// offMain runs fn, which may block for long, off the main thread of a
// running app: see internal/mainloop.OffMain.
func offMain[T any](fn func() T) T { return mainloop.OffMain(fn) }
