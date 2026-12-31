//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64 || loong64)) && !(windows && (amd64 || arm64))

package core

import (
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func linkContentRules() {}

func linkContextMenus() {}

// linkDownloadControls returns no download controls: browsers and phones
// have none (ErrUnsupported).
func linkDownloadControls(platform.DownloadProgress) func(platform.Page, string, string, platform.DownloadAction) error {
	return nil
}

func linkFileChoosers() {}

func launchExecutable(_ string, _ platform.LaunchOptions, done func(error)) {
	done(platform.ErrUnsupported)
}

func linkMenuIcons() {}

func linkNotificationImages() {}

func supportsSessionProxy() bool { return false }
func openProxyStore(platform.AppController, platform.DataStoreOptions) (platform.DataStore, error) {
	return nil, platform.ErrUnsupported
}
