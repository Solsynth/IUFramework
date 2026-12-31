// Package eventlist is the listener list of the events of package iuf and
// of the feature packages built on it (iuf/nowplaying, ...).
package eventlist

import "sync"

// List is a goroutine safe list of event listeners of type F.
type List[F any] struct {
	mu   sync.Mutex
	next uint64
	list []entry[F]
}

type entry[F any] struct {
	id   uint64
	fn   F
	once bool
}

// Add registers fn and returns a function that removes it again.
func (l *List[F]) Add(fn F, once bool) func() {
	l.mu.Lock()
	l.next++
	id := l.next
	l.list = append(l.list, entry[F]{id: id, fn: fn, once: once})
	l.mu.Unlock()
	return func() { l.Remove(id) }
}

// Remove removes the listener Add gave id to.
func (l *List[F]) Remove(id uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, e := range l.list {
		if e.id == id {
			l.list = append(l.list[:i:i], l.list[i+1:]...)
			return
		}
	}
}

// Snapshot returns the current listeners, dropping once-listeners from the
// list, so they can be called without holding the lock.
func (l *List[F]) Snapshot() []F {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.list) == 0 {
		return nil
	}
	fns := make([]F, len(l.list))
	kept := l.list[:0:0]
	for i, e := range l.list {
		fns[i] = e.fn
		if !e.once {
			kept = append(kept, e)
		}
	}
	l.list = kept
	return fns
}

// Len returns how many listeners there are.
func (l *List[F]) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.list)
}

// Clear removes every listener.
func (l *List[F]) Clear() {
	l.mu.Lock()
	l.list = nil
	l.mu.Unlock()
}

// Fire calls listeners of an event without arguments.
func Fire(l *List[func()]) {
	for _, fn := range l.Snapshot() {
		fn()
	}
}

// Fire1 calls listeners of an event with one argument.
func Fire1[A any](l *List[func(A)], a A) {
	for _, fn := range l.Snapshot() {
		fn(a)
	}
}
