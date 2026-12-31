//go:build !(windows && (amd64 || arm64))

package core

func linkBadges() {}

// knownFolder returns "": only Windows' shell moves the user's folders.
func knownFolder(PathName) string { return "" }

// linkThumbBars is a no-op away from 64-bit Windows.
func linkThumbBars() {}
