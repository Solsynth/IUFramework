package express

import (
	"net/http"

	"src.solsynth.dev/islandui/iuf/internal/updatehttp"
)

// SetHTTPClient makes the plugin fetch the distribution API and the
// artifacts it names through client instead of its own, as for a corporate
// proxy, the app's own CA roots, or a RoundTripper of the app's policy; nil
// restores the default client. It may be called from any goroutine, and
// applies to the requests that start after it, including the download of an
// update the window already found. The same client serves iuf.Updater,
// which downloads through the same code (internal/updatehttp).
//
// The plugin keeps its rules over the client: it still requires HTTPS
// (but from the loopback interface) and refuses a redirect to anything
// else, before and after the client's own CheckRedirect, which it calls
// too. It keeps its own deadlines, for the headers of a response and for a
// body that stops arriving, and ignores Client.Timeout, which would end the
// download of a large archive. It takes a copy of client: changing client
// later changes nothing. The Transport and Jar must be safe for concurrent
// use.
//
// The default client goes through the system's proxy (package netproxy);
// a client of the app's replaces that, so a transport built from
// netproxy.Transport().Clone() keeps it. Requests carry the User-Agent
// iuf-updater: a transport that rewrites it with bytes outside ASCII gets
// 400 from GitHub's store of release assets.
func SetHTTPClient(client *http.Client) { updatehttp.SetClient(client) }
