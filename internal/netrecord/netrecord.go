// Package netrecord instruments an http.RoundTripper for the inspector's
// Network tab: the requests a wrapped transport sends are reported to
// internal/netwatch as they start, as their response comes and as their
// bodies are read, while a listener is set.
package netrecord

import (
	"io"
	"net/http"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/netwatch"
)

// Transport returns base (http.DefaultTransport when nil) wrapped so that
// the requests it sends are reported to netwatch's listener.
func Transport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &transport{base: base}
}

// transport is a RoundTripper whose requests are recorded.
type transport struct{ base http.RoundTripper }

var idMu struct {
	sync.Mutex
	next uint64
}

func nextID() uint64 {
	idMu.Lock()
	idMu.next++
	id := idMu.next
	idMu.Unlock()
	return id
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !netwatch.Listening() {
		return t.base.RoundTrip(req)
	}
	start := time.Now()
	r := &record{entry: netwatch.Entry{
		ID: nextID(), Started: start, Method: req.Method, URL: requestURL(req),
		ReqHeaders: flatHeaders(req.Header.Clone()), Initiator: caller(),
	}}
	if req.ContentLength > 0 {
		r.entry.ReqBytes = req.ContentLength
	}
	r.report()
	if req.Body != nil && req.Body != http.NoBody {
		c := req.Clone(req.Context())
		c.Body = &body{rc: req.Body, r: r, req: true}
		req = c
	}
	resp, err := t.base.RoundTrip(req)
	r.finish(resp, err)
	return resp, err
}

// record is a request whose body may still be reading.
type record struct {
	mu    sync.Mutex
	entry netwatch.Entry
}

func (r *record) report() {
	r.mu.Lock()
	e := r.entry
	r.mu.Unlock()
	netwatch.Report(e)
}

func (r *record) finish(resp *http.Response, err error) {
	r.mu.Lock()
	r.entry.Done = true
	r.entry.Duration = time.Since(r.entry.Started)
	if err != nil {
		r.entry.Err = err.Error()
	} else if resp != nil {
		r.entry.Status = resp.StatusCode
		r.entry.StatusText = http.StatusText(resp.StatusCode)
		r.entry.RespHeaders = flatHeaders(resp.Header.Clone())
		if resp.ContentLength > 0 {
			r.entry.Bytes = resp.ContentLength
		}
		if resp.Body != nil && resp.Body != http.NoBody {
			resp.Body = &body{rc: resp.Body, r: r}
		}
	}
	e := r.entry
	r.mu.Unlock()
	netwatch.Report(e)
}

// body counts the bytes read of a request's or response's body.
type body struct {
	rc   io.ReadCloser
	r    *record
	req  bool
	read int64
}

func (b *body) Read(p []byte) (int, error) {
	n, err := b.rc.Read(p)
	if n > 0 {
		b.read += int64(n)
		b.r.mu.Lock()
		if b.req {
			if b.r.entry.ReqBytes < b.read {
				b.r.entry.ReqBytes = b.read
			}
		} else if b.r.entry.Bytes < b.read {
			b.r.entry.Bytes = b.read
		}
		b.r.mu.Unlock()
	}
	if err == io.EOF {
		b.r.report()
	}
	return n, err
}

func (b *body) Close() error {
	err := b.rc.Close()
	b.r.report()
	return err
}

// flatHeaders returns the headers as a sorted list of name and value.
func flatHeaders(h http.Header) []netwatch.Header {
	if len(h) == 0 {
		return nil
	}
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var out []netwatch.Header
	for _, k := range keys {
		for _, v := range h[k] {
			out = append(out, netwatch.Header{Name: k, Value: v})
		}
	}
	return out
}

// requestURL returns the URL of req, with the scheme and host it would
// request when they are relative.
func requestURL(req *http.Request) string {
	if req.URL == nil {
		return ""
	}
	u := *req.URL
	if u.Scheme == "" {
		u.Scheme = "http"
	}
	if u.Host == "" {
		u.Host = req.Host
	}
	return u.String()
}

// caller returns the file and line of the app's call that sent the
// request, or "" when it is a library's or a test's.
func caller() string {
	pcs := make([]uintptr, 24)
	n := runtime.Callers(3, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := frames.Next()
		fn := f.Function
		if f.File != "" && !strings.HasPrefix(fn, "net/http.") && !strings.HasPrefix(fn, "net.") &&
			!strings.HasPrefix(fn, "crypto/") && !strings.HasPrefix(fn, "runtime.") && !strings.HasPrefix(fn, "testing.") &&
			!strings.HasPrefix(fn, "src.solsynth.dev/islandui/iuf/internal/") &&
			!strings.HasPrefix(fn, "src.solsynth.dev/islandui/iuf/ui.") &&
			!strings.HasPrefix(fn, "src.solsynth.dev/islandui/iuf/ui/inspectnet.") {
			return f.File + ":" + strconv.Itoa(f.Line)
		}
		if !more {
			return ""
		}
	}
}
