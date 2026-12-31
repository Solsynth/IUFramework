package ui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/wait"
)

type qReply struct {
	v   any
	err error
}

type qCall struct {
	arg    string
	cursor string
	ctx    context.Context
	reply  chan qReply
}

type qFetcher struct{ calls chan *qCall }

func newQFetcher() *qFetcher { return &qFetcher{calls: make(chan *qCall, 16)} }

func (f *qFetcher) stringFetch(ctx context.Context, arg string) (string, error) {
	c := &qCall{arg: arg, ctx: ctx, reply: make(chan qReply, 1)}
	f.calls <- c
	select {
	case r := <-c.reply:
		v, _ := r.v.(string)
		return v, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

type qPage struct {
	name string
	next string
}

func (f *qFetcher) pageFetch(ctx context.Context, arg, cursor string) (qPage, error) {
	c := &qCall{arg: arg, ctx: ctx, cursor: cursor, reply: make(chan qReply, 1)}
	f.calls <- c
	select {
	case r := <-c.reply:
		v, _ := r.v.(qPage)
		return v, r.err
	case <-ctx.Done():
		return qPage{}, ctx.Err()
	}
}

func (f *qFetcher) next(t *testing.T) *qCall {
	t.Helper()
	return wait.For(t, "a fetch", f.calls)
}

func (f *qFetcher) none(t *testing.T) {
	t.Helper()
	select {
	case c := <-f.calls:
		t.Fatalf("unexpected fetch of %q", c.arg)
	default:
	}
}

func landQ(t *testing.T, tt *Tester, c *qCall, r qReply) {
	t.Helper()
	c.reply <- r
	wait.Until(t, "the result posted", tt.h.pending)
	tt.Frame()
}

// landArgs answers n concurrent fetches by their argument, whatever order
// they arrive in.
func landArgs(t *testing.T, tt *Tester, f *qFetcher, n int, replies map[string]qReply) {
	t.Helper()
	calls := make([]*qCall, 0, n)
	for range n {
		c := f.next(t)
		if _, ok := replies[c.arg]; !ok {
			t.Fatalf("unexpected fetch of %q", c.arg)
		}
		calls = append(calls, c)
	}
	for _, c := range calls {
		landQ(t, tt, c, replies[c.arg])
	}
}

func TestQueryCacheHitSkipsLoadingAndFetch(t *testing.T) {
	f := newQFetcher()
	cache := NewQueryCache(QueryCacheConfig{StaleTime: NeverStale})
	q := NewQuery(cache, QueryOptions[string, string]{
		Name:  "greeting",
		Fetch: f.stringFetch,
	})
	q.SetData("en", "Hello")
	tt := NewTester(func() {
		Loading(func() { Text("loading") }, func() {
			a := q.Watch("en")
			Text(func() string { return a.Get() })
		})
	}, 200, 200)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("Hello") || tt.HasText("loading") {
		t.Fatalf("texts %q, want cached Hello without loading", tt.Texts())
	}
	f.none(t)
}

func TestQueryCacheLoadingFetchErrorRetry(t *testing.T) {
	f := newQFetcher()
	cache := NewQueryCache(QueryCacheConfig{})
	q := NewQuery(cache, QueryOptions[string, string]{
		Name:  "greeting",
		Fetch: f.stringFetch,
	})
	var reset func()
	tt := NewTester(func() {
		Errored(func(err error, r func()) { reset = r; Text("err " + err.Error()) }, func() {
			Loading(func() { Text("loading") }, func() {
				a := q.Watch("en")
				Text(func() string { return a.Get() })
			})
		})
	}, 200, 200)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("loading") {
		t.Fatalf("texts %q, want the loading fallback", tt.Texts())
	}
	landQ(t, tt, f.next(t), qReply{err: errors.New("offline")})
	if !tt.HasText("err offline") {
		t.Fatalf("texts %q, want the error boundary", tt.Texts())
	}
	reset()
	tt.Frame()
	if !tt.HasText("loading") {
		t.Fatalf("texts %q, want loading after retry", tt.Texts())
	}
	landQ(t, tt, f.next(t), qReply{v: "Hello"})
	if !tt.HasText("Hello") {
		t.Fatalf("texts %q, want the value", tt.Texts())
	}
}

func TestQueryCacheSharedSingleFlight(t *testing.T) {
	f := newQFetcher()
	cache := NewQueryCache(QueryCacheConfig{})
	q := NewQuery(cache, QueryOptions[string, string]{
		Name:  "greeting",
		Fetch: f.stringFetch,
	})
	tt := NewTester(func() {
		Loading(func() { Text("loading") }, func() {
			a := q.Watch("en")
			b := q.Watch("en")
			Text(func() string { return "a " + a.Get() })
			Text(func() string { return "b " + b.Get() })
		})
	}, 200, 200)
	defer tt.Close()
	tt.Frame()
	c := f.next(t)
	f.none(t)
	landQ(t, tt, c, qReply{v: "Hello"})
	if !tt.HasText("a Hello") || !tt.HasText("b Hello") {
		t.Fatalf("texts %q, want both watchers on one fetch", tt.Texts())
	}
}

func TestQueryCacheStaleRevalidateAndRefreshError(t *testing.T) {
	f := newQFetcher()
	cache := NewQueryCache(QueryCacheConfig{StaleTime: time.Nanosecond})
	q := NewQuery(cache, QueryOptions[string, string]{
		Name:  "greeting",
		Fetch: f.stringFetch,
	})
	show := NewSignal(true)
	var a *Async[string]
	tt := NewTester(func() {
		Show(show.Get, func() {
			Errored(func(err error, _ func()) { Text("boundary " + err.Error()) }, func() {
				Loading(func() { Text("loading") }, func() {
					a = q.Watch("en")
					Text(func() string { return a.Get() })
					Text(func() string {
						if err := a.Err(); err != nil {
							return "stale " + err.Error()
						}
						return "fresh"
					})
					Text(func() string {
						if IsPending(func() { a.Get() }) {
							return "updating"
						}
						return "idle"
					})
				})
			})
		})
		Button("reload").OnClick(func() { Refresh(a) })
	}, 200, 200)
	defer tt.Close()
	landQ(t, tt, f.next(t), qReply{v: "one"})
	if !tt.HasText("one") || !tt.HasText("fresh") || !tt.HasText("idle") {
		t.Fatalf("texts %q after first load", tt.Texts())
	}

	// Remount: the cached value shows at once, stale, and refreshes behind it.
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if !tt.HasText("one") || !tt.HasText("updating") {
		t.Fatalf("texts %q after remount, want cached value while updating", tt.Texts())
	}
	c := f.next(t)
	landQ(t, tt, c, qReply{err: errors.New("offline")})
	if !tt.HasText("one") || !tt.HasText("stale offline") || tt.HasText("updating") {
		t.Fatalf("texts %q after failed revalidation, want value kept with error", tt.Texts())
	}

	// A quiet Refresh keeps the value, is not pending, and cancels nothing
	// of the value on failure.
	tt.Click("reload")
	tt.Frame()
	if !tt.HasText("one") || !tt.HasText("idle") {
		t.Fatalf("texts %q while refreshing, want quiet refresh", tt.Texts())
	}
	c = f.next(t)
	landQ(t, tt, c, qReply{v: "two"})
	if !tt.HasText("two") || !tt.HasText("fresh") {
		t.Fatalf("texts %q after refresh, want the new value", tt.Texts())
	}
}

func TestQueryCacheInvalidateByPrefix(t *testing.T) {
	f := newQFetcher()
	cache := NewQueryCache(QueryCacheConfig{StaleTime: NeverStale})
	post := NewQuery(cache, QueryOptions[string, string]{
		Name:  "post",
		Fetch: f.stringFetch,
	})
	tt := NewTester(func() {
		Loading(func() { Text("loading") }, func() {
			a := post.Watch("1")
			b := post.Watch("2")
			Text(func() string { return "a " + a.Get() })
			Text(func() string { return "b " + b.Get() })
		})
	}, 200, 200)
	defer tt.Close()
	// Two keys watched: two fetches.
	landArgs(t, tt, f, 2, map[string]qReply{"1": {v: "p1"}, "2": {v: "p2"}})
	if !tt.HasText("a p1") || !tt.HasText("b p2") {
		t.Fatalf("texts %q after first load", tt.Texts())
	}
	f.none(t)

	// Invalidate the whole post family: both seen keys refetch, nothing else.
	cache.Invalidate(NewQueryKey("post"))
	tt.Frame()
	landArgs(t, tt, f, 2, map[string]qReply{"1": {v: "p1b"}, "2": {v: "p2b"}})
	f.none(t)
	if !tt.HasText("a p1b") || !tt.HasText("b p2b") {
		t.Fatalf("texts %q after family invalidation", tt.Texts())
	}

	// A narrower prefix touches only the matching key.
	cache.Invalidate(NewQueryKey("post", "1"))
	tt.Frame()
	c1 := f.next(t)
	f.none(t)
	if c1.arg != "1" {
		t.Fatalf("invalidating post/1 fetched %q, want 1", c1.arg)
	}
	landQ(t, tt, c1, qReply{v: "p1c"})
	if !tt.HasText("a p1c") || !tt.HasText("b p2b") {
		t.Fatalf("texts %q after key invalidation", tt.Texts())
	}
}

func TestQueryCacheGC(t *testing.T) {
	f := newQFetcher()
	now := time.Unix(1_700_000_000, 0)
	cache := NewQueryCache(QueryCacheConfig{
		StaleTime: NeverStale,
		GC:        time.Minute,
		Now:       func() time.Time { return now },
	})
	q := NewQuery(cache, QueryOptions[string, string]{
		Name:  "greeting",
		Fetch: f.stringFetch,
	})
	show := NewSignal(true)
	tt := NewTester(func() {
		Show(show.Get, func() {
			Loading(func() { Text("loading") }, func() {
				a := q.Watch("en")
				Text(func() string { return a.Get() })
			})
		})
	}, 200, 200)
	defer tt.Close()
	landQ(t, tt, f.next(t), qReply{v: "Hello"})
	show.Set(false)
	tt.Frame()
	f.none(t)

	// Within GC: remount is a cache hit.
	now = now.Add(30 * time.Second)
	show.Set(true)
	tt.Frame()
	if !tt.HasText("Hello") {
		t.Fatalf("texts %q, want cached value inside GC", tt.Texts())
	}
	f.none(t)
	show.Set(false)
	tt.Frame()

	// Past GC the entry is dropped on the next cache use, so a remount fetches.
	now = now.Add(2 * time.Minute)
	q.SetData("other", "x") // any cache use purges first
	show.Set(true)
	tt.Frame()
	if _, ok := q.Peek("en"); ok {
		t.Fatal("entry survived its GC time")
	}
	landQ(t, tt, f.next(t), qReply{v: "Hello again"})
	if !tt.HasText("Hello again") {
		t.Fatalf("texts %q after refetch", tt.Texts())
	}
}

func TestQueryCacheSetDataSupersedesFetch(t *testing.T) {
	f := newQFetcher()
	cache := NewQueryCache(QueryCacheConfig{})
	q := NewQuery(cache, QueryOptions[string, string]{
		Name:  "greeting",
		Fetch: f.stringFetch,
	})
	tt := NewTester(func() {
		Loading(func() { Text("loading") }, func() {
			a := q.Watch("en")
			Text(func() string { return a.Get() })
		})
	}, 200, 200)
	defer tt.Close()
	inFlight := f.next(t)
	q.SetData("en", "optimistic")
	if v, ok := q.Peek("en"); !ok || v != "optimistic" {
		t.Fatalf("Peek = %q, %v, want optimistic", v, ok)
	}
	// SetData cancels the fetch in flight; its dropped result posts once
	// and must not replace the optimistic value.
	wait.For(t, "the superseded fetch canceled", inFlight.ctx.Done())
	wait.Until(t, "the canceled fetch posted", tt.h.pending)
	tt.Frame()
	if !tt.HasText("optimistic") || tt.HasText("stale answer") {
		t.Fatalf("texts %q, want SetData to win", tt.Texts())
	}
}

func TestInfiniteQueryPagesAndLoadMore(t *testing.T) {
	f := newQFetcher()
	cache := NewQueryCache(QueryCacheConfig{StaleTime: NeverStale})
	q := NewInfiniteQuery(cache, InfiniteQueryOptions[string, string, qPage]{
		Name: "feed",
		Fetch: func(ctx context.Context, arg, cursor string) (qPage, error) {
			return f.pageFetch(ctx, arg, cursor)
		},
		Next: func(p qPage) (string, bool) { return p.next, p.next != "" },
	})
	var pages *Async[InfinitePages[string, qPage]]
	tt := NewTester(func() {
		Errored(func(err error, _ func()) { Text("err " + err.Error()) }, func() {
			Loading(func() { Text("loading") }, func() {
				pages = q.Watch("home")
				data := func() InfinitePages[string, qPage] { return pages.Get() }
				Text(func() string {
					names := make([]string, 0, len(data().Pages))
					for _, p := range data().Pages {
						names = append(names, p.name)
					}
					return "pages " + strings.Join(names, ",")
				})
				Text(func() string {
					if data().LoadingMore {
						return "loading more"
					}
					if err := data().MoreErr; err != nil {
						return "more error " + err.Error()
					}
					return "more idle"
				})
				Button("more").OnClick(func() { q.LoadMore("home") })
				Button("refresh").OnClick(func() { Refresh(pages) })
			})
		})
	}, 200, 200)
	defer tt.Close()
	tt.Frame()
	first := f.next(t)
	if first.cursor != "" {
		t.Fatalf("first page cursor = %q, want empty", first.cursor)
	}
	landQ(t, tt, first, qReply{v: qPage{name: "p1", next: "c2"}})
	if !tt.HasText("pages p1") || !tt.HasText("more idle") {
		t.Fatalf("texts %q after first page", tt.Texts())
	}

	// LoadMore fetches the next cursor, flags loading, then appends.
	tt.Click("more")
	tt.Frame()
	if !tt.HasText("loading more") {
		t.Fatalf("texts %q while loading more", tt.Texts())
	}
	second := f.next(t)
	if second.cursor != "c2" {
		t.Fatalf("second page cursor = %q, want c2", second.cursor)
	}
	// Clicking again while one is in flight starts nothing new.
	tt.Click("more")
	tt.Frame()
	f.none(t)
	landQ(t, tt, second, qReply{v: qPage{name: "p2", next: ""}})
	if !tt.HasText("pages p1,p2") || !tt.HasText("more idle") {
		t.Fatalf("texts %q after second page", tt.Texts())
	}
	// No more pages: LoadMore does nothing.
	tt.Click("more")
	tt.Frame()
	f.none(t)
}

func TestInfiniteQueryLoadMoreErrorAndRefreshKeepsPages(t *testing.T) {
	f := newQFetcher()
	cache := NewQueryCache(QueryCacheConfig{StaleTime: NeverStale})
	q := NewInfiniteQuery(cache, InfiniteQueryOptions[string, string, qPage]{
		Name: "feed",
		Fetch: func(ctx context.Context, arg, cursor string) (qPage, error) {
			return f.pageFetch(ctx, arg, cursor)
		},
		Next: func(p qPage) (string, bool) { return p.next, p.next != "" },
	})
	var pages *Async[InfinitePages[string, qPage]]
	tt := NewTester(func() {
		Errored(func(err error, _ func()) { Text("boundary " + err.Error()) }, func() {
			Loading(func() { Text("loading") }, func() {
				pages = q.Watch("home")
				data := func() InfinitePages[string, qPage] { return pages.Get() }
				Text(func() string {
					names := make([]string, 0, len(data().Pages))
					for _, p := range data().Pages {
						names = append(names, p.name)
					}
					return "pages " + strings.Join(names, ",")
				})
				Text(func() string {
					if data().LoadingMore {
						return "loading more"
					}
					if err := data().MoreErr; err != nil {
						return "more error " + err.Error()
					}
					if err := pages.Err(); err != nil {
						return "stale " + err.Error()
					}
					return "more idle"
				})
				Button("more").OnClick(func() { q.LoadMore("home") })
				Button("refresh").OnClick(func() { Refresh(pages) })
			})
		})
	}, 200, 200)
	defer tt.Close()
	tt.Frame()
	landQ(t, tt, f.next(t), qReply{v: qPage{name: "p1", next: "c2"}})

	// LoadMore failure: pages stay, error on the value, retry succeeds.
	tt.Click("more")
	tt.Frame()
	firstMore := f.next(t)
	landQ(t, tt, firstMore, qReply{err: errors.New("offline")})
	if !tt.HasText("pages p1") || !tt.HasText("more error offline") {
		t.Fatalf("texts %q after failed load more", tt.Texts())
	}
	tt.Click("more")
	tt.Frame()
	secondMore := f.next(t)
	landQ(t, tt, secondMore, qReply{v: qPage{name: "p2", next: "c3"}})
	if !tt.HasText("pages p1,p2") || !tt.HasText("more idle") {
		t.Fatalf("texts %q after retried load more", tt.Texts())
	}

	// A failed refresh keeps pages and reports through Err, no boundary.
	tt.Click("refresh")
	tt.Frame()
	refresh := f.next(t)
	if refresh.cursor != "" {
		t.Fatalf("refresh cursor = %q, want empty", refresh.cursor)
	}
	landQ(t, tt, refresh, qReply{err: errors.New("offline")})
	if !tt.HasText("pages p1,p2") || !tt.HasText("stale offline") || tt.HasText("boundary offline") {
		t.Fatalf("texts %q after failed refresh, want pages kept and stale error", tt.Texts())
	}

	// A successful refresh replaces the pages from the first one.
	tt.Click("refresh")
	tt.Frame()
	ok := f.next(t)
	landQ(t, tt, ok, qReply{v: qPage{name: "fresh", next: ""}})
	if !tt.HasText("pages fresh") || !tt.HasText("more idle") {
		t.Fatalf("texts %q after refresh", tt.Texts())
	}
}

func TestQueryCacheRetry(t *testing.T) {
	var attempts int
	cache := NewQueryCache(QueryCacheConfig{
		Retry:      2,
		RetryDelay: 0,
		Retryable:  func(err error) bool { return !strings.Contains(err.Error(), "400") },
	})
	q := NewQuery(cache, QueryOptions[string, string]{
		Name: "retrying",
		Fetch: func(ctx context.Context, arg string) (string, error) {
			attempts++
			if attempts < 3 {
				return "", errors.New("flaky")
			}
			return "ok", nil
		},
	})
	tt := NewTester(func() {
		Loading(func() { Text("loading") }, func() {
			a := q.Watch("x")
			Text(func() string { return a.Get() })
		})
	}, 200, 200)
	defer tt.Close()
	wait.Until(t, "the retried fetch to land", func() bool {
		tt.Frame()
		return tt.HasText("ok")
	})
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}

	// A non-retryable error fails after one attempt.
	attempts = 0
	bad := NewQuery(cache, QueryOptions[string, string]{
		Name: "bad",
		Fetch: func(ctx context.Context, arg string) (string, error) {
			attempts++
			return "", errors.New("400 bad request")
		},
	})
	var errText string
	tt2 := NewTester(func() {
		Errored(func(err error, _ func()) { errText = err.Error() }, func() {
			Loading(func() { Text("loading") }, func() {
				a := bad.Watch("y")
				Text(func() string { return a.Get() })
			})
		})
	}, 200, 200)
	defer tt2.Close()
	wait.Until(t, "the non-retryable error to show", func() bool {
		tt2.Frame()
		return errText != ""
	})
	if attempts != 1 || errText != "400 bad request" {
		t.Fatalf("attempts = %d, error = %q, want 1 attempt and the error", attempts, errText)
	}
}

func TestQueryCacheRefreshCancelsInFlight(t *testing.T) {
	f := newQFetcher()
	cache := NewQueryCache(QueryCacheConfig{})
	q := NewQuery(cache, QueryOptions[string, string]{
		Name:  "greeting",
		Fetch: f.stringFetch,
	})
	var a *Async[string]
	tt := NewTester(func() {
		Loading(func() { Text("loading") }, func() {
			a = q.Watch("en")
			Text(func() string { return a.Get() })
		})
		Button("reload").OnClick(func() { Refresh(a) })
	}, 200, 200)
	defer tt.Close()
	first := f.next(t)
	tt.Click("reload")
	tt.Frame()
	second := f.next(t)
	wait.For(t, "the superseded fetch canceled", first.ctx.Done())
	// The canceled fetch posts its dropped result too, so frame until the
	// refreshed one is in, whichever post lands first.
	second.reply <- qReply{v: "two"}
	wait.Until(t, "the refreshed value", func() bool {
		tt.Frame()
		return tt.HasText("two")
	})
}
