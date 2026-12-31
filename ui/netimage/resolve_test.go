package netimage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestResolverLoadsThroughCache(t *testing.T) {
	data := picture(t, 16, 12)
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Cache-Control", "max-age=3600")
		w.Write(data)
	}))
	defer srv.Close()
	m, _ := testCache(t)
	src, err := m.resolve(context.Background(), srv.URL, 100)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if src == nil {
		t.Fatal("resolve returned no picture")
	}
	if _, err := m.resolve(context.Background(), srv.URL, 100); err != nil {
		t.Fatalf("resolve again: %v", err)
	}
	if hits.Load() != 1 {
		t.Errorf("downloaded %d times, want once", hits.Load())
	}
}

func TestResolverStopsWhenContextEnds(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.Write(picture(t, 8, 8))
	}))
	defer srv.Close()
	defer close(release)
	m, _ := testCache(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := m.resolve(ctx, srv.URL, 100)
		done <- err
	}()
	<-started
	cancel()
	if err := <-done; err != context.Canceled {
		t.Errorf("resolve error = %v, want context canceled", err)
	}
}
