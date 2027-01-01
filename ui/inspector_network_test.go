//go:build !iuf_noinspector

package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"src.solsynth.dev/islandui/iuf/internal/netrecord"
)

// TestInspectorNetworkTab checks the Network tab: requests made while the
// panel is open are listed with their status, headers and duration, failed
// ones with their error, ones made before it opened are left out, Clear
// leaves the earlier ones out and Copy copies the table.
func TestInspectorNetworkTab(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Test", "yes")
		io.WriteString(w, "hello")
	}))
	defer srv.Close()
	client := &http.Client{Transport: netrecord.Transport(nil)}
	get := func(url string) {
		t.Helper()
		resp, err := client.Get(url)
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}
	tt, in := inspected(func() { Text("Hi") })
	// Made before the panel opened: not listed.
	get(srv.URL + "/before")
	openInspector(tt, in)
	if err := tt.Click("Network"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if in.tab.Peek() != inspNetwork {
		t.Fatalf("the tab is %d", in.tab.Peek())
	}
	if n := len(in.netRows.Peek()); n != 0 {
		t.Fatalf("the panel opened with %d requests: %+v", n, in.netRows.Peek())
	}
	if !tt.HasText("Choose a request to see its details") {
		t.Errorf("no hint to choose a request: %q", tt.Texts())
	}
	req, err := http.NewRequest("GET", srv.URL+"/ok", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Req", "one")
	if resp, err := client.Do(req); err != nil {
		t.Fatal(err)
	} else {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	get(srv.URL + "/missing")
	get("http://127.0.0.1:1/unreachable")
	tt.Frame()
	tt.Frame()
	rows := in.netRows.Peek()
	if len(rows) != 3 {
		t.Fatalf("the tab lists %d requests: %+v", len(rows), rows)
	}
	if rows[0].method != "GET" || rows[0].status != 200 || !strings.HasSuffix(rows[0].url, "/ok") || !rows[0].done {
		t.Errorf("the first request is %+v", rows[0])
	}
	if rows[1].status != 404 || !strings.HasSuffix(rows[1].url, "/missing") {
		t.Errorf("the second request is %+v", rows[1])
	}
	if rows[2].err == "" || rows[2].status != 0 {
		t.Errorf("the failed request is %+v", rows[2])
	}
	for _, s := range []string{"GET", "200", "404", "ERR", "/ok", "/missing", "3 requests"} {
		if !tt.HasText(s) {
			t.Errorf("the tab lacks %s: %q", s, tt.Texts())
		}
	}

	// Choosing a request shows its general info and headers.
	handle(func() { in.netSel.Set(rows[0].seq) })
	tt.Frame()
	for _, s := range []string{"General", "URL: " + srv.URL + "/ok", "Method: GET", "Status: 200 OK", "Size: 5 B", "Request headers", "X-Req: one", "Response headers", "X-Test: yes"} {
		if !tt.HasText(s) {
			t.Errorf("the request's details lack %s: %q", s, tt.Texts())
		}
	}
	// A failed one shows its error.
	handle(func() { in.netSel.Set(rows[2].seq) })
	tt.Frame()
	if !tt.HasText("Status: Failed:") && !strings.Contains(strings.Join(tt.Texts(), "\n"), "Status: Failed:") {
		t.Errorf("the failed request's details lack its error: %q", tt.Texts())
	}

	// Copy copies the table.
	if err := tt.Click("Copy the requests"); err != nil {
		t.Fatal(err)
	}
	clip := tt.Clipboard()
	if !strings.Contains(clip, "GET") || !strings.Contains(clip, "/ok") || !strings.Contains(clip, "404") {
		t.Errorf("Copy copied %q", clip)
	}
	// Clear leaves the requests shown out; the next one shows.
	if err := tt.Click("Clear the requests"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if n := len(in.netRows.Peek()); n != 0 || !tt.HasText("No requests") {
		t.Errorf("Clear left %d requests: %q", n, tt.Texts())
	}
	get(srv.URL + "/after")
	tt.Frame()
	tt.Frame()
	if rows := in.netRows.Peek(); len(rows) != 1 || !strings.HasSuffix(rows[0].url, "/after") {
		t.Errorf("after Clear the tab lists %+v", rows)
	}
}

// The inspector shows no requests while closed, and stops recording them.
func TestInspectorNetworkOnlyWhileOpen(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "hi")
	}))
	defer srv.Close()
	client := &http.Client{Transport: netrecord.Transport(nil)}
	tt, in := inspected(func() { Text("Hi") })
	openInspector(tt, in)
	tt.Click("Network")
	tt.Frame()
	resp, err := client.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	tt.Frame()
	if n := len(in.netRows.Peek()); n != 1 {
		t.Fatalf("the open panel lists %d requests", n)
	}
	tt.Click("Close")
	tt.Frame()
	resp, err = client.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	tt.Frame()
	openInspector(tt, in)
	tt.Click("Network")
	tt.Frame()
	if n := len(in.netRows.Peek()); n != 0 {
		t.Errorf("after closing and opening, the tab lists %d requests from before", n)
	}
}
