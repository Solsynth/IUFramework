package core

import "src.solsynth.dev/islandui/iuf/internal/mobile"

func javaVM() uintptr { return mobile.JavaVM() }

func androidContext() uintptr { return mobile.AppContext() }
