//go:build !(linux && !android && (amd64 || arm64 || loong64))

package core

func linkDMABUFProbe() {}
