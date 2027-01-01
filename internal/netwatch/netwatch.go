// Package netwatch is how the inspector's Network tab hears of HTTP
// requests without package ui importing net/http: internal/netrecord
// reports each request as an Entry of plain data, and the inspector
// listens while its panel is open.
package netwatch

import (
	"sync"
	"time"
)

// Header is one header of a request or a response.
type Header struct {
	Name  string
	Value string
}

// Entry is a request as the inspector hears of it: as it starts, as its
// response comes and as its body is read, each report a snapshot of what
// is known so far.
type Entry struct {
	ID          uint64
	Started     time.Time
	Method      string
	URL         string
	ReqHeaders  []Header
	ReqBytes    int64
	Status      int
	StatusText  string
	RespHeaders []Header
	Bytes       int64
	Err         string
	Done        bool
	Duration    time.Duration
	Initiator   string
}

// Listener hears the requests of the transports netrecord wraps, on the
// goroutine of the request.
type Listener func(Entry)

var (
	mu  sync.Mutex
	lis Listener
)

// SetListener sets the listener requests are reported to; nil stops the
// recording, and the transports pass requests through untouched.
func SetListener(fn Listener) {
	mu.Lock()
	lis = fn
	mu.Unlock()
}

// Listening reports whether a listener is set.
func Listening() bool {
	mu.Lock()
	on := lis != nil
	mu.Unlock()
	return on
}

// Report gives e to the listener, if one is set.
func Report(e Entry) {
	mu.Lock()
	fn := lis
	mu.Unlock()
	if fn != nil {
		fn(e)
	}
}
