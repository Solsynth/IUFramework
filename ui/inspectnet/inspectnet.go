// Package inspectnet sends an app's HTTP requests to the native UI
// inspector's Network tab. Wrap the transport of an http.Client with
// Transport, and the requests it sends show in the panel while it is open:
//
//	client := &http.Client{
//		Timeout:   10 * time.Second,
//		Transport: inspectnet.Transport(netproxy.Transport()),
//	}
//
// Requests of the images ui/netimage loads show without it. A client with
// no transport wrapped is not seen; good for credentials an app would
// not put in a log.
package inspectnet

import (
	"net/http"

	"src.solsynth.dev/islandui/iuf/internal/netrecord"
)

// Transport returns base wrapped so that the requests it sends are listed
// in the inspector's Network tab while its panel is open; nil wraps
// http.DefaultTransport.
func Transport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return netrecord.Transport(base)
}
