//go:build !(darwin && !ios)

package iuf

import "src.solsynth.dev/islandui/iuf/internal/platform"

func enableNotificationSenders() {}

func notificationSendersSupported(platform.Backend) bool { return false }
