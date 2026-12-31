//go:build !(windows && (amd64 || arm64))

package iuf

// knownFolder returns "": only Windows' shell moves the user's folders.
func knownFolder(PathName) string { return "" }
