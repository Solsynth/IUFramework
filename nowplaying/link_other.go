//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64 || loong64)) && !(windows && (amd64 || arm64))

package nowplaying

// link links nothing: the platform has no code to serve NowPlaying with.
func link() {}
