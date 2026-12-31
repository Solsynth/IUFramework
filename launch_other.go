//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64 || loong64)) && !(windows && (amd64 || arm64))

package iuf

import "src.solsynth.dev/islandui/iuf/internal/platform"

func launchExecutable(_ string, _ platform.LaunchOptions, done func(error)) {
	done(platform.ErrUnsupported)
}
