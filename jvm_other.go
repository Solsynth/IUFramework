//go:build !android

package iuf

func javaVM() uintptr { return 0 }

func androidContext() uintptr { return 0 }
