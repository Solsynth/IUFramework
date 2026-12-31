//go:build !js

package core

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/wait"
)

// TestLoopInsideQueuedFunction checks that a function on the main thread
// running a loop of its own, as a context menu does, runs the functions
// queued behind it, which it may be waiting for.
func TestLoopInsideQueuedFunction(t *testing.T) {
	done := make(chan struct{})
	waited := make(chan bool, 1)
	// Both at once, as when a test asks for the menu just as it opens.
	loop.enqueue(func() {
		for deadline := time.Now().Add(wait.Guard); time.Now().Before(deadline); {
			select {
			case <-done:
				waited <- true
				return
			default:
			}
			backend().Step()
		}
		waited <- false
	}, func() { close(done) })
	if !<-waited {
		t.Fatal("the function queued behind one running a loop did not run")
	}
}
