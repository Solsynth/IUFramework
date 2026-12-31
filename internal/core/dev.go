package core

import (
	"os"
	"sync/atomic"
)

// production is set to "1" by `iuf build` through
// -ldflags "-X src.solsynth.dev/islandui/iuf/internal/core.production=1".
var production string

// IsDev reports whether the app runs in development: true unless it was
// built for production with `iuf build`, or IUF_ENV=production is set.
// Development builds enable the web inspector by default.
func IsDev() bool {
	if production == "1" {
		return false
	}
	return os.Getenv("IUF_ENV") != "production"
}

// devLaunched tells that `iuf dev` launched the app, which it does with
// IUF_DEV=1: App.Relaunch then has iuf dev start it again, and the app comes
// back as it was (KeepState). It is atomic: inDevelopment and the crash
// logger read it off the main thread.
var devLaunched atomic.Bool

func init() { takeDevMarker() }

// takeDevMarker takes the variable, which isn't meant for child processes. It
// runs again as the app starts: Android's host sets the environment after this
// package's init.
func takeDevMarker() {
	// Unset only what's there: unsetting reaches the C environment, where
	// Android's host may be setting it right now, as the library loads.
	v, ok := os.LookupEnv("IUF_DEV")
	if !ok {
		return
	}
	os.Unsetenv("IUF_DEV")
	if v == "1" && production != "1" {
		devLaunched.Store(true)
	}
}

// devRelaunchFile is the file in which `iuf dev` looks for the arguments
// of the build that App.Relaunch has it start again, IUF_DEV_RELAUNCH,
// which the core takes out of its environment as IUF_DEV.
var devRelaunchFile = func() string {
	f := os.Getenv("IUF_DEV_RELAUNCH")
	os.Unsetenv("IUF_DEV_RELAUNCH")
	return f
}()

// devBackground tells that `iuf dev -background` launched the app, with
// IUF_DEV_BACKGROUND=1: it starts without coming to the front, and its
// windows show without the focus until it takes it (backgroundShow), so
// that the rebuild of a save leaves the focus in the editor. Production
// builds ignore it.
var devBackground = func() bool {
	set := os.Getenv("IUF_DEV_BACKGROUND") == "1"
	os.Unsetenv("IUF_DEV_BACKGROUND")
	return set && production != "1"
}()

// launchedByDev reports whether `iuf dev` launched the app.
func launchedByDev() bool {
	takeDevMarker()
	return devLaunched.Load()
}

// startDevBrowser starts serving the app to browser tabs, which only the
// builds of `iuf dev` do (devbrowser.go): nil in every other build.
var startDevBrowser func()
