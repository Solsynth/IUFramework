package core

import (
	"context"
	"errors"
	"unsafe"
)

var errDestroyed = errors.New("iuf: window has been destroyed")

// errNoPage is returned by the page methods of windows showing Content.
var errNoPage = errors.New("iuf: the window shows Content, not a web page")

// Eval evaluates JavaScript in the page and returns its result, decoded
// from JSON. An expression's value is returned, with promises awaited:
//
//	title, err := win.Page().Eval("document.title")
//	data, err := win.Page().Eval("fetch('/data.json').then(r => r.json())")
//
// Statements run as the body of an async function, so use return to produce
// a value:
//
//	n, err := win.Page().Eval("const items = document.querySelectorAll('li'); return items.length")
//
// Eval is not subject to the page's Content Security Policy. It returns an
// error when the page navigates away (a load, a reload, a change of
// location), the window closes or the app quits before the page answers.
// history.pushState and a new fragment stay in the page.
func (p *Page) Eval(code string) (any, error) {
	return p.EvalContext(context.Background(), code)
}

// EvalContext is Eval with a context that can abort the wait.
func (p *Page) EvalContext(ctx context.Context, code string) (any, error) {
	raw, err := p.w.eval(ctx, code)
	if err != nil || len(raw) == 0 {
		return nil, err
	}
	var v any
	if err := decodeResult(raw, &v); err != nil {
		return nil, err
	}
	return v, nil
}

// EvalAs evaluates JavaScript in a page like Page.Eval and decodes the
// result into a value of type T:
//
//	title, err := iuf.EvalAs[string](win.Page(), "document.title")
//
// A nil page, as a window showing native UI has, returns an error.
func EvalAs[T any](p *Page, code string) (T, error) {
	var v T
	if p == nil {
		return v, errNoPage
	}
	raw, err := p.w.eval(context.Background(), code)
	if err != nil || len(raw) == 0 {
		return v, err
	}
	err = decodeResult(raw, &v)
	return v, err
}

// EvalError is returned by Eval when the script throws.
type EvalError struct {
	Message string
}

func (e *EvalError) Error() string { return "iuf: javascript error: " + e.Message }

// SetWindowOpenHandler decides what happens on window.open() and clicks on
// target="_blank" links. The handler returns the options of the window to
// open, or nil to deny the request. Without a handler, http(s) URLs open in
// the default browser and everything else is denied.
// WindowOpenRequest.UserInitiated tells the windows a user opened from
// the pop-ups a script opened on its own.
//
// On macOS and Windows the new page keeps its relation to the opener
// (window.opener). On Linux it opens as an independent page, because
// WebKitGTK would share the opener's script message routing with a
// related page.
func (p *Page) SetWindowOpenHandler(fn func(req WindowOpenRequest) *WindowOptions) {
	p.w.mu.Lock()
	p.w.openHandler = fn
	p.w.mu.Unlock()
}

// resetPage starts a new page context; the previous one is canceled.
func (w *Window) resetPage() {
	ctx := context.WithValue(context.WithValue(context.Background(), callerKey{}, w.top()), pageKey{}, w.pg)
	ctx, cancel := context.WithCancel(ctx)
	w.mu.Lock()
	prev := w.pageCancel
	w.pageCtx, w.pageCancel = ctx, cancel
	w.channels = nil // they close with the previous page's context
	w.closedEarly = nil
	w.sourceStates = nil // they close with the previous page's context
	w.cancels = nil
	w.ran = nil
	w.canceledEarly = nil
	w.mu.Unlock()
	if prev != nil {
		prev()
	}
}

// pageCancel is a call of a page that the page may cancel. A call with no
// cancel left is one that ran and is over: it is kept, so a cancel that
// comes after the reply left for the page finds it here.
type pageCancel struct {
	token  string
	cancel context.CancelFunc
}

// maxCanceledEarly bounds the calls a page may cancel before their calls
// made them.
const maxCanceledEarly = 1024

// maxRan bounds the calls of a page that are remembered as run. A cancel
// reaches the page's window within a reply's journey of the call it gives
// up, so the ids of the calls that ran lately are enough.
const maxRan = 1024

// addCancel remembers the cancel of a call of the current page, so that
// the page may cancel it with a signal. A cancel that came before the
// call was made, as of a page aborting what it just started, cancels it
// here and now.
func (w *Window) addCancel(id int64, token string, cancel context.CancelFunc) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cancels == nil {
		w.cancels = map[int64]pageCancel{}
	}
	w.cancels[id] = pageCancel{token: token, cancel: cancel}
	if tok, ok := w.canceledEarly[id]; ok && tok == token {
		delete(w.canceledEarly, id)
		cancel()
	}
}

// removeCancel ends the call of the page with the id: its cancel is of no
// use now, and a cancel that came before the call made it is dropped with
// it. The id stays as one that ran, so a cancel that comes after the reply
// left for the page finds it here and is dropped, rather than waiting in
// canceledEarly until the page reloads: a page that lives long would fill
// it, and its early cancels would be forgotten. The ids of the calls that
// ran go oldest first, as a cancel for a call that ended longer ago than
// a reply's journey would have come by now.
func (w *Window) removeCancel(id int64, token string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	c, ok := w.cancels[id]
	if !ok || c.token != token {
		// The page reloaded or navigated while the call ran: the call is
		// of no page's business now, and the id may be the one of a call
		// of the page that loaded since.
		return
	}
	delete(w.canceledEarly, id)
	w.cancels[id] = pageCancel{token: token}
	w.ran = append(w.ran, id)
	for len(w.ran) > maxRan {
		old := w.ran[0]
		w.ran = w.ran[1:]
		if c, ok := w.cancels[old]; ok && c.cancel == nil {
			delete(w.cancels, old)
		}
	}
}

// cancelCall cancels the call of the page with the id, if the page may
// cancel it: the method's context is canceled, and its reply is of no
// use to the page, which gave it up. Calls make their cancels on
// goroutines of their own, so the page may cancel one before its call
// made it, e.g. by aborting a request right after starting it: the call
// is then canceled as soon as it makes it.
func (w *Window) cancelCall(id int64, token string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	c, ok := w.cancels[id]
	if !ok {
		if len(w.canceledEarly) < maxCanceledEarly {
			if w.canceledEarly == nil {
				w.canceledEarly = map[int64]string{}
			}
			w.canceledEarly[id] = token
		}
		return
	}
	if c.token != token {
		return // another page's call
	}
	if c.cancel == nil {
		return // the call ran and is over: keep its tombstone for the next late cancel
	}
	// The call is given up but may still run: a cancel sent again, as a
	// redelivered batch does, finds it given up, and removeCancel
	// remembers it as run when it ends.
	w.cancels[id] = pageCancel{token: token}
	c.cancel()
}

// pageContext returns the context of the current page. It is canceled when
// the page navigates away or the window is destroyed.
func (w *Window) pageContext() context.Context {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.pageCtx
}

// message is a message for the page: a JSON object, in parts that are
// joined when it is sent, so that an encoded value, which can be large, is
// not copied into it.
type message struct {
	head, value, tail []byte
}

func (m message) len() int { return len(m.head) + len(m.value) + len(m.tail) }

func (m message) appendTo(b []byte) []byte {
	return append(append(append(b, m.head...), m.value...), m.tail...)
}

// maxHeldEvents bounds the events kept for a page that never becomes ready
// (e.g. an image or a failed load).
const maxHeldEvents = 1024

// enqueue schedules a message for the page. Messages are batched into a
// single script evaluation per main loop iteration. Events are held until
// the DOM of the page is ready; replies to calls are sent right away since
// the page is waiting for them.
func (w *Window) enqueue(msg message, event bool) {
	if w.content {
		return
	}
	w.outMu.Lock()
	if event && !w.domReady {
		if len(w.held) == maxHeldEvents {
			w.held = w.held[1:]
		}
		w.held = append(w.held, msg)
		w.outMu.Unlock()
		return
	}
	w.outbox = append(w.outbox, msg)
	schedule := !w.flushing
	w.flushing = true
	w.outMu.Unlock()
	if schedule {
		postMain(w.flush)
	}
}

func (w *Window) flush() {
	w.outMu.Lock()
	msgs := w.outbox
	w.outbox = nil
	w.flushing = false
	w.outMu.Unlock()
	if (w.native == nil && w.pageSink == nil) || len(msgs) == 0 {
		return
	}
	size := 64
	for _, m := range msgs {
		size += m.len() + 1
	}
	js := make([]byte, 0, size)
	// A script shaped like a.b(JSON) runs without being compiled: WebKit's
	// JavaScriptCore parses the value as JSON unless the inspector is on,
	// several times faster. Pages without the runtime only throw.
	js = append(js, "__iuf.receive(["...)
	for i, m := range msgs {
		if i > 0 {
			js = append(js, ',')
		}
		js = m.appendTo(js)
	}
	js = append(js, "])"...)
	// js is not used again, so the script can share its memory.
	script := unsafe.String(unsafe.SliceData(js), len(js))
	if w.native == nil {
		w.pageSink(script)
		return
	}
	w.native.Eval(script)
}

// releaseHeld records that the page's DOM is ready: the events held for
// it go with the next flush.
func (w *Window) releaseHeld() {
	w.outMu.Lock()
	w.domReady = true
	w.outbox = append(w.outbox, w.held...)
	w.held = nil
	w.outMu.Unlock()
}
