//go:build iuf_updates && !js

package core

import "src.solsynth.dev/islandui/iuf/internal/updatehttp"

// iuf build builds an app with updates with the tag iuf_updates, which
// has its start judge the first start of an update (judgeUpdatedStart)
// and fetches updates over HTTPS: other apps carry neither, nor net/http.
func init() {
	updatedStart = judgeUpdatedStart
	httpGet = updatehttp.Get
}
