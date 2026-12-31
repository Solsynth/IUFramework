// Package core is the implementation of package iuf: root's aliases.go
// re-exports every exported name, so import iuf for the API.
package core

import (
	"runtime"

	"src.solsynth.dev/islandui/iuf/internal/appbackend"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// Version is the IUF version.
const Version = "1.0.0-beta.19"

func init() {
	// Cocoa, GTK and Win32 all require the UI to live on the thread that
	// started the process. Keep the main goroutine there.
	runtime.LockOSThread()
}

// backend returns the platform backend, creating it on first use, unless
// package apptest made it the fake one before (appbackend).
func backend() platform.Backend { return appbackend.Get() }
