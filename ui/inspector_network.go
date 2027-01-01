//go:build !iuf_noinspector

package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/netwatch"
	"src.solsynth.dev/islandui/iuf/style"
)

// The Network tab shows the HTTP requests the app made while the panel was
// open, as Chrome's does: each request's method, URL, status, how long it
// took and how many bytes came back, with its headers and what went wrong
// when it failed.
//
// The requests are those of transports wrapped for the inspector:
// ui/inspectnet.Transport wraps an app's client's transport, and
// ui/netimage wraps the one images load with. Nothing is recorded while no
// panel is open.

// inspNetMax is how many requests the log keeps.
const inspNetMax = 500

// inspNetEntry is a request in the log.
type inspNetEntry struct {
	seq        uint64
	started    time.Time
	method     string
	url        string
	reqHead    []netwatch.Header
	reqBytes   int64
	status     int
	statusText string
	respHead   []netwatch.Header
	bytes      int64
	err        string
	done       bool
	duration   time.Duration
	initiator  string
}

// inspNetItem is a request as the list of the Network tab shows it.
type inspNetItem struct {
	seq     uint64
	method  string
	url     string
	status  int
	err     string
	done    bool
	bytes   int64
	elapsed time.Duration
}

// inspNetDetail is a request as the details of the Network tab show it.
type inspNetDetail struct {
	seq        uint64
	started    time.Time
	method     string
	url        string
	reqHead    []netwatch.Header
	reqBytes   int64
	status     int
	statusText string
	respHead   []netwatch.Header
	bytes      int64
	err        string
	done       bool
	duration   time.Duration
	initiator  string
}

// inspNetLog is the log of requests, and the panels open that follow it.
var inspNetLog struct {
	sync.Mutex
	last    uint64
	entries []*inspNetEntry
	open    map[*inspector]bool
}

// inspNetEvent takes a request as netwatch reports it, into the log, and
// tells the open panels.
func inspNetEvent(e netwatch.Entry) {
	inspNetLog.Lock()
	var ent *inspNetEntry
	for _, x := range inspNetLog.entries {
		if x.seq == e.ID {
			ent = x
			break
		}
	}
	if ent == nil {
		ent = &inspNetEntry{seq: e.ID}
		inspNetLog.entries = append(inspNetLog.entries, ent)
		if n := len(inspNetLog.entries); n > inspNetMax {
			drop := n - inspNetMax
			clear(inspNetLog.entries[:drop])
			inspNetLog.entries = inspNetLog.entries[drop:]
		}
	}
	if e.ID > inspNetLog.last {
		inspNetLog.last = e.ID
	}
	ent.started = e.Started
	ent.method = e.Method
	ent.url = e.URL
	ent.reqHead = e.ReqHeaders
	ent.reqBytes = e.ReqBytes
	ent.status = e.Status
	ent.statusText = e.StatusText
	ent.respHead = e.RespHeaders
	ent.bytes = e.Bytes
	ent.err = e.Err
	ent.done = e.Done
	ent.duration = e.Duration
	ent.initiator = e.Initiator
	inspNetLog.Unlock()
	inspNetNotify()
}

// inspNetMark returns the last recorded request's number.
func inspNetMark() uint64 {
	inspNetLog.Lock()
	n := inspNetLog.last
	inspNetLog.Unlock()
	return n
}

// inspNetListen has in follow the log while its panel is open, and has
// transports record the requests made while any panel is.
func inspNetListen(in *inspector) {
	inspNetLog.Lock()
	if inspNetLog.open == nil {
		inspNetLog.open = map[*inspector]bool{}
	}
	first := len(inspNetLog.open) == 0
	inspNetLog.open[in] = true
	inspNetLog.Unlock()
	if first {
		netwatch.SetListener(inspNetEvent)
	}
}

// inspNetUnlisten stops in following the log.
func inspNetUnlisten(in *inspector) {
	inspNetLog.Lock()
	delete(inspNetLog.open, in)
	none := len(inspNetLog.open) == 0
	inspNetLog.Unlock()
	if none {
		netwatch.SetListener(nil)
	}
}

// inspNetNotify tells the open panels that the log changed.
func inspNetNotify() {
	inspNetLog.Lock()
	if len(inspNetLog.open) == 0 {
		inspNetLog.Unlock()
		return
	}
	ins := make([]*inspector, 0, len(inspNetLog.open))
	for in := range inspNetLog.open {
		ins = append(ins, in)
	}
	inspNetLog.Unlock()
	for _, in := range ins {
		in.netPosted()
	}
}

// netPosted has the panel read the log again on the main thread.
func (in *inspector) netPosted() {
	e := in.e
	e.host.post(func() {
		e.handle(func() { in.refreshNet() })
	})
}

// inspNetItems returns the requests after from, as the list shows them.
func inspNetItems(from uint64) []inspNetItem {
	inspNetLog.Lock()
	defer inspNetLog.Unlock()
	var out []inspNetItem
	for _, e := range inspNetLog.entries {
		if e.seq <= from {
			continue
		}
		out = append(out, inspNetItem{
			seq: e.seq, method: e.method, url: e.url, status: e.status,
			err: e.err, done: e.done, bytes: e.bytes, elapsed: e.duration,
		})
	}
	return out
}

// inspNetDetailOf returns the request seq as the details show it, or nil.
func inspNetDetailOf(seq uint64) *inspNetDetail {
	inspNetLog.Lock()
	defer inspNetLog.Unlock()
	for _, e := range inspNetLog.entries {
		if e.seq != seq {
			continue
		}
		return &inspNetDetail{
			seq: e.seq, started: e.started, method: e.method, url: e.url,
			reqHead: e.reqHead, reqBytes: e.reqBytes,
			status: e.status, statusText: e.statusText, respHead: e.respHead, bytes: e.bytes,
			err: e.err, done: e.done, duration: e.duration, initiator: e.initiator,
		}
	}
	return nil
}

// refreshNet has the Network tab show the log as it is now.
func (in *inspector) refreshNet() {
	if !in.open {
		return
	}
	items := inspNetItems(in.netFrom)
	if slices.Equal(items, in.netRows.Peek()) {
		return
	}
	in.netRows.Set(items)
	in.netVer.Set(in.netVer.Peek() + 1)
}

// clearNet has the Network tab show the requests from now on, leaving out
// those before.
func (in *inspector) clearNet() {
	in.netFrom = inspNetMark()
	in.netSel.Set(0)
	in.netVer.Set(in.netVer.Peek() + 1)
	in.refreshNet()
}

// netText returns the requests shown as text, one a line.
func (in *inspector) netText() string {
	items := inspNetItems(in.netFrom)
	if len(items) == 0 {
		return "No requests."
	}
	var b strings.Builder
	for _, n := range items {
		status := "…"
		switch {
		case n.err != "":
			status = "failed"
		case n.status != 0:
			status = strconv.Itoa(n.status)
		}
		fmt.Fprintf(&b, "%-6s %-6s %-8s %-8s %s\n", n.method, status, netDuration(n), netSize(n.bytes), n.url)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// netDuration returns how long a request took, as the list shows it.
func netDuration(n inspNetItem) string {
	if !n.done {
		return "…"
	}
	return netDurationOf(n.elapsed)
}

func netDurationOf(d time.Duration) string {
	if d >= time.Second {
		return fmt.Sprintf("%.2f s", d.Seconds())
	}
	return fmt.Sprintf("%d ms", d.Milliseconds())
}

// netSize returns b bytes, as the list shows it.
func netSize(b int64) string {
	switch {
	case b <= 0:
		return "0 B"
	case b < 1024:
		return fmt.Sprintf("%d B", b)
	case b < 1024*1024:
		return fmt.Sprintf("%.1f kB", float64(b)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
	}
}

// networkTab shows the requests made while the panel was open: the list of
// them, and below it the headers and timings of the one chosen.
func (in *inspector) networkTab() {
	kit := inspectorKitOf()
	look := kit.Look()
	Column().Style(style.Grow(1), style.Height(style.Fill), style.MinHeight(0)).Children(func() {
		Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(4, 8)).Children(func() {
			Text(func() string {
				switch n := len(in.netRows.Get()); n {
				case 0:
					return "No requests"
				case 1:
					return "1 request"
				default:
					return fmt.Sprintf("%d requests", n)
				}
			}).Style(look.Muted, style.Grow(1))
			kit.Button(InspectorButton{Label: "Copy", Name: "Copy the requests", OnClick: func() { in.copyText(in.netText()) }})
			kit.Button(InspectorButton{Label: "Clear", Name: "Clear the requests", OnClick: in.clearNet})
		})
		Divider()
		List(in.netRows, func(n inspNetItem) uint64 { return n.seq }, in.netRow).
			Select(in.netSel).RowHeight(20).Label("Requests").
			Style(style.Grow(1), style.MinHeight(80))
		Divider()
		ScrollView().Style(style.Height(style.Percent(45))).Label("Request details").Children(func() {
			Dynamic(func() {
				in.netVer.Get()
				in.netSel.Get()
				Untrack(func() struct{} { in.netDetails(); return struct{}{} })
			})
		})
	})
}

// netRow makes a row of the requests' list.
func (in *inspector) netRow(n inspNetItem, _ ListRow) {
	look := inspectorKitOf().Look()
	Row().Style(style.Padding(0, 8), style.Gap(6), style.Align(style.Center), style.Height(style.Fill)).Children(func() {
		Text(n.method).Style(look.Muted, style.Width(44), style.NoWrap(true), style.MaxLines(1))
		switch {
		case n.err != "":
			Text("ERR").Style(style.Width(32), style.TextAlign(style.End), style.NoWrap(true), style.MaxLines(1), style.TextColor(look.Danger))
		case n.status != 0:
			s := strconv.Itoa(n.status)
			switch {
			case n.status >= 500:
				Text(s).Style(style.Width(32), style.TextAlign(style.End), style.NoWrap(true), style.MaxLines(1), style.TextColor(look.Danger))
			case n.status >= 400:
				Text(s).Style(style.Width(32), style.TextAlign(style.End), style.NoWrap(true), style.MaxLines(1), style.TextColor(look.Warning))
			default:
				Text(s).Style(look.Body, style.Width(32), style.TextAlign(style.End), style.NoWrap(true), style.MaxLines(1))
			}
		default:
			Text("…").Style(look.Muted, style.Width(32), style.TextAlign(style.End), style.NoWrap(true), style.MaxLines(1))
		}
		Text(n.url).Style(look.Tag, style.Grow(1), style.MinWidth(0), style.MaxLines(1))
		Text(netDuration(n)).Style(look.Muted, style.Width(48), style.TextAlign(style.End), style.NoWrap(true), style.MaxLines(1))
		Text(netSize(n.bytes)).Style(look.Muted, style.Width(54), style.TextAlign(style.End), style.NoWrap(true), style.MaxLines(1))
	})
}

// netDetails shows the selected request's general info and headers.
func (in *inspector) netDetails() {
	look := inspectorKitOf().Look()
	seq := in.netSel.Peek()
	if seq == 0 {
		Box().Style(style.Padding(10)).Children(func() {
			Text("Choose a request to see its details. The requests the app makes while the panel is open show above.").Style(look.Muted)
		})
		return
	}
	d := inspNetDetailOf(seq)
	if d == nil {
		Box().Style(style.Padding(10)).Children(func() {
			Text("The request is no longer in the log.").Style(look.Muted)
		})
		return
	}
	status := "in flight"
	switch {
	case d.err != "":
		status = "Failed: " + d.err
	case d.status != 0:
		status = strings.TrimSpace(fmt.Sprintf("%d %s", d.status, d.statusText))
	}
	Column().Style(style.Padding(8, 10), style.Gap(8)).Children(func() {
		Column().Style(look.Section).Children(func() {
			Text("General").Style(look.Muted)
			Text("URL: " + d.url)
			Text("Method: " + d.method)
			Text("Status: " + status)
			Text("Started: " + d.started.Format("15:04:05.000"))
			if d.done {
				Text("Duration: " + netDurationOf(d.duration))
			}
			if d.bytes > 0 {
				Text("Size: " + netSize(d.bytes))
			}
			if d.reqBytes > 0 {
				Text("Request size: " + netSize(d.reqBytes))
			}
			if d.initiator != "" {
				Text("Initiator: " + d.initiator).Tooltip(d.initiator)
			}
		})
		in.netHeaders("Request headers", d.reqHead, look)
		in.netHeaders("Response headers", d.respHead, look)
	})
}

// netHeaders shows the headers of a request or its response.
func (in *inspector) netHeaders(title string, h []netwatch.Header, look InspectorLook) {
	if len(h) == 0 {
		return
	}
	Column().Style(look.Section).Children(func() {
		Text(title).Style(look.Muted)
		for _, v := range h {
			Text(v.Name + ": " + v.Value)
		}
	})
}
