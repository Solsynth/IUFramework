//go:build !android

package core

func javaVM() uintptr { return 0 }

func androidContext() uintptr { return 0 }
