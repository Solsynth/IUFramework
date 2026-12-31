//go:build linux && !android && (amd64 || arm64 || loong64) && !android

package core

import (
	"src.solsynth.dev/islandui/iuf/internal/linux"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func systemFileManager() platform.FileManager { return linux.FileManager{} }

func linkContentRules() { linux.LinkContentRules() }

func linkDownloadControls(progress platform.DownloadProgress) func(platform.Page, string, string, platform.DownloadAction) error {
	return linux.LinkDownloadControls(progress)
}

func linkNotificationImages() { linux.LinkNotificationImages() }

func linkMenuIcons() { linux.LinkMenuIcons() }

func linkContextMenus() { linux.LinkContextMenus() }

func linkFileChoosers() { linux.LinkFileChoosers() }

func linkDMABUFProbe() { linux.LinkDMABUFProbe() }

func linkTrays() { linux.LinkTrays() }

var openProxyStore = linux.NewProxyDataStore

func launchExecutable(path string, options platform.LaunchOptions, done func(error)) {
	done(linux.LaunchExecutable(path, options))
}

func supportsSessionProxy() bool { return true }
