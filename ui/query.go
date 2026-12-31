package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/reactive"
)

// QueryKey identifies a cached query: a name for the family and the
// arguments that pick one member of it. Keys are made with NewQueryKey;
// the same name and arguments always give the same identity.
//
// Invalidate matches by prefix: a key matches another when the names are
// equal and the prefix's arguments are the leading arguments of the key.
// So NewQueryKey("post") invalidates every NewQueryKey("post", id), and
// NewQueryKey("post", id) invalidates just that one.
type QueryKey struct {
	name string
	args []string
	id   string
}

// NewQueryKey builds a query key from a family name and arguments. Arguments
// should be comparable values with a stable JSON form (ids, numbers,
// plain structs); they are canonicalized with JSON once, here.
func NewQueryKey(name string, args ...any) QueryKey {
	k := QueryKey{name: name}
	for _, arg := range args {
		k.args = append(k.args, canonicalQueryArg(arg))
	}
	k.id = name
	for _, a := range k.args {
		k.id += "\x1f" + a
	}
	return k
}

func canonicalQueryArg(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int:
		return fmt.Sprintf("%d", x)
	case int64:
		return fmt.Sprintf("%d", x)
	case float64:
		return fmt.Sprintf("%g", x)
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%T:%v", v, v)
	}
	return string(raw)
}

// Name returns the key's family name.
func (k QueryKey) Name() string { return k.name }

// String returns the key's canonical identity ("post:42"), for logs and
// debug views.
func (k QueryKey) String() string {
	if len(k.args) == 0 {
		return k.name
	}
	return k.name + ":" + strings.Join(k.args, ":")
}

// Matches reports whether k falls under prefix: same name and the
// prefix's arguments as its leading arguments.
func (k QueryKey) Matches(prefix QueryKey) bool {
	if k.name != prefix.name || len(prefix.args) > len(k.args) {
		return false
	}
	for i := range prefix.args {
		if k.args[i] != prefix.args[i] {
			return false
		}
	}
	return true
}

// QueryCacheConfig tunes a QueryCache. Durations of zero use the default
// described on each field.
type QueryCacheConfig struct {
	// StaleTime is how long a value stays fresh when a query does not set
	// its own. A fresh value is served to new subscribers without a
	// fetch; a stale one is served at once and refreshed in the background.
	// Zero means every mount revalidates (stale-while-revalidate).
	StaleTime time.Duration
	// GC drops entries that had no subscribers for this long, on the next
	// cache use. Zero keeps entries until Clear.
	GC time.Duration
	// Retry is how many extra attempts a failed fetch makes before its
	// error is shown. Retryable, when set, says whether an error is worth
	// retrying (a 4xx is not).
	Retry      int
	RetryDelay time.Duration
	Retryable  func(error) bool
	// Now is the clock; time.Now when nil. Tests set it to drive
	// StaleTime and GC without sleeping.
	Now func() time.Time
	// Log, when set, receives cache events for debugging (fetches, hits,
	// failures, invalidations, evictions).
	Log func(QueryEvent)
}

// QueryEvent is one cache event passed to QueryCacheConfig.Log.
type QueryEvent struct {
	// Kind is "fetch", "ok", "error", "hit", "set", "invalidate", "more"
	// or "evict".
	Kind string
	Key  QueryKey
	Err  error
}

// QueryInfo is a read-only snapshot of one cache entry, for debug views.
type QueryInfo struct {
	Key       QueryKey
	HasValue  bool
	Fetching  bool
	Pending   bool
	Refs      int
	FetchedAt time.Time
	Err       error
}

// QueryCache holds fetched values shared by every view and component of a
// window, as TanStack Query's cache or Riverpod's container does. It owns
// fetch deduplication, cancellation, staleness, retries and invalidation;
// views bind an Async to an entry with Query.Watch, which gives them
// Loading, Errored, IsPending, Refresh and RefreshCoalesced for free.
//
// A cache is used on the main thread only, as signals are: Watch it from
// views, invalidate and mutate it from handlers and effects. Fetch
// goroutines post their results back to the main thread themselves.
type QueryCache struct {
	cfg     QueryCacheConfig
	entries map[string]*queryEntry
	closed  bool
}

// NewQueryCache returns an empty cache. Make one per app (or per test)
// and keep it for the window's life.
func NewQueryCache(cfg QueryCacheConfig) *QueryCache {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Retry < 0 {
		cfg.Retry = 0
	}
	return &QueryCache{cfg: cfg, entries: map[string]*queryEntry{}}
}

// Close cancels every fetch in flight and drops the cache. Watched
// Asyncs keep the last value they had.
func (c *QueryCache) Close() {
	if c == nil {
		return
	}
	c.closed = true
	for _, e := range c.entries {
		e.cancelAll()
	}
	c.entries = map[string]*queryEntry{}
}

// Clear drops every entry, canceling fetches in flight. Watchers heal
// when they mount again; use it on sign-out.
func (c *QueryCache) Clear() {
	if c == nil {
		return
	}
	for _, e := range c.entries {
		e.cancelAll()
	}
	c.entries = map[string]*queryEntry{}
}

// Invalidate marks every cached key matching prefix stale and refetches
// the ones a view is reading; entries nobody reads fetch on their next
// Watch. A mutation calls this after it succeeds.
func (c *QueryCache) Invalidate(prefix QueryKey) {
	if c == nil {
		return
	}
	c.purge()
	for _, e := range c.entries {
		if e.key.Matches(prefix) {
			c.invalidateEntry(e)
		}
	}
}

// InvalidateAll marks every entry stale, as Invalidate does per family.
func (c *QueryCache) InvalidateAll() {
	if c == nil {
		return
	}
	c.purge()
	for _, e := range c.entries {
		c.invalidateEntry(e)
	}
}

// Snapshot lists the cache entries for a debug view.
func (c *QueryCache) Snapshot() []QueryInfo {
	if c == nil {
		return nil
	}
	out := make([]QueryInfo, 0, len(c.entries))
	for _, e := range c.entries {
		out = append(out, QueryInfo{
			Key:       e.key,
			HasValue:  e.hasValue,
			Fetching:  e.fetching,
			Pending:   e.pending,
			Refs:      e.refs,
			FetchedAt: e.fetchedAt,
			Err:       e.err,
		})
	}
	return out
}

func (c *QueryCache) now() time.Time { return c.cfg.Now() }

func (c *QueryCache) log(ev QueryEvent) {
	if c.cfg.Log != nil {
		c.cfg.Log(ev)
	}
}

// purge drops entries nobody has read for GC time. Timers would wake the
// main thread for nothing; the next cache use does this in one short pass.
func (c *QueryCache) purge() {
	if c.cfg.GC <= 0 {
		return
	}
	now := c.now()
	for id, e := range c.entries {
		if e.refs == 0 && !e.fetching && !e.moreFetching && now.Sub(e.lastUsed) > c.cfg.GC {
			e.cancelAll()
			delete(c.entries, id)
			c.log(QueryEvent{Kind: "evict", Key: e.key})
		}
	}
}

// fresh reports whether the entry's value is still within its stale time.
func (c *QueryCache) fresh(e *queryEntry) bool {
	if !e.hasValue {
		return false
	}
	switch {
	case e.staleTime == NeverStale:
		return true
	case e.staleTime <= 0:
		return false
	default:
		return c.now().Sub(e.fetchedAt) < e.staleTime
	}
}

// AlwaysStale keeps a query revalidating on every mount whatever the
// cache's StaleTime is.
const AlwaysStale time.Duration = -1

// NeverStale keeps a query fresh until it is invalidated.
const NeverStale time.Duration = math.MaxInt64

func resolveStaleTime(q, fallback time.Duration) time.Duration {
	if q == 0 {
		return fallback
	}
	return q
}

type refetchMode uint8

const (
	refetchInitial   refetchMode = iota // first load: no pending, Loading shows
	refetchPending                      // background revalidation: SetPending
	refetchQuiet                        // Refresh: keep value, no pending
	refetchCoalesced                    // RefreshCoalesced: join in flight, fetch once after
)

type querySink interface {
	resolve(any)
	reject(error)
	stale(error)
	pending()
}

type typedSink[T any] struct{ source *AsyncSource[T] }

func (s typedSink[T]) resolve(v any)    { s.source.Resolve(v.(T)) }
func (s typedSink[T]) reject(err error) { s.source.Reject(err) }
func (s typedSink[T]) stale(err error)  { s.source.Stale(err) }
func (s typedSink[T]) pending()         { s.source.SetPending() }

type queryEntry struct {
	cache     *QueryCache
	key       QueryKey
	staleTime time.Duration

	hasValue  bool
	value     any
	err       error
	fetchedAt time.Time
	lastUsed  time.Time

	refs     int
	nextSink int
	sinks    map[int]querySink

	fetching bool
	pending  bool
	queued   bool
	seq      uint64
	cancel   context.CancelFunc

	moreFetching bool
	moreCancel   context.CancelFunc
	clearMore    func()

	// post delivers a fetch result on the main thread of the window the
	// entry was watched in. It is kept so a later Refresh, Invalidate or
	// LoadMore from app code outside a handler still lands.
	post func(func())

	run func(context.Context) (any, error)
}

// rememberPost captures the current window context's main-thread post
// when there is one, so fetches started later can land there.
func rememberPost(e *queryEntry) {
	if top != &outside {
		e.post = top.Post
	}
}

func (e *queryEntry) cancelAll() {
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	e.fetching = false
	e.pending = false
	e.queued = false
	if e.moreCancel != nil {
		e.moreCancel()
		e.moreCancel = nil
	}
	e.moreFetching = false
}

func (e *queryEntry) notify(fn func(querySink)) {
	if len(e.sinks) == 0 {
		return
	}
	sinks := make([]querySink, 0, len(e.sinks))
	for _, s := range e.sinks {
		sinks = append(sinks, s)
	}
	reactive.Batch(func() {
		for _, s := range sinks {
			fn(s)
		}
	})
}

// startFetch runs run on its own goroutine and lands the result on the
// main thread, unless a newer fetch or SetData superseded it.
func (c *QueryCache) startFetch(e *queryEntry, mode refetchMode) {
	if c.closed || e.run == nil {
		return
	}
	if e.fetching {
		switch mode {
		case refetchPending:
			if e.hasValue && !e.pending {
				e.pending = true
				e.notify(func(s querySink) { s.pending() })
			}
			return
		case refetchCoalesced:
			e.queued = true
			return
		}
		// Quiet, initial and pending restarts cancel the fetch in flight.
	}
	rememberPost(e)
	post := e.post
	if post == nil {
		// No window to land on: leave the entry stale so the next Watch
		// from a window fetches it.
		return
	}
	if e.clearMore != nil {
		e.clearMore()
	}
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	e.seq++
	seq := e.seq
	ctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel
	e.fetching = true
	if mode == refetchPending && e.hasValue {
		e.pending = true
		e.notify(func(s querySink) { s.pending() })
	} else {
		e.pending = false
	}
	run := e.run
	retry, delay, retryable := c.cfg.Retry, c.cfg.RetryDelay, c.cfg.Retryable
	c.log(QueryEvent{Kind: "fetch", Key: e.key})
	go func() {
		v, err := fetchWithRetry[any](ctx, run, retry, delay, retryable)
		cancel()
		post(func() {
			if c.closed || e.seq != seq {
				return
			}
			e.fetching = false
			e.cancel = nil
			e.pending = false
			if err != nil {
				e.err = err
				c.log(QueryEvent{Kind: "error", Key: e.key, Err: err})
				if e.hasValue {
					e.notify(func(s querySink) { s.stale(err) })
				} else {
					e.notify(func(s querySink) { s.reject(err) })
				}
			} else {
				e.value = v
				e.hasValue = true
				e.err = nil
				e.fetchedAt = c.now()
				c.log(QueryEvent{Kind: "ok", Key: e.key})
				e.notify(func(s querySink) { s.resolve(v) })
			}
			if e.queued && !c.closed {
				e.queued = false
				c.startFetch(e, refetchQuiet)
			}
		})
	}()
}

func fetchWithRetry[T any](
	ctx context.Context,
	run func(context.Context) (T, error),
	retry int,
	delay time.Duration,
	retryable func(error) bool,
) (T, error) {
	var zero T
	var lastErr error
	for attempt := 0; ; attempt++ {
		if ctx.Err() != nil {
			return zero, ctx.Err()
		}
		v, err := run(ctx)
		if err == nil {
			return v, nil
		}
		lastErr = err
		if attempt >= retry || ctx.Err() != nil {
			return zero, lastErr
		}
		if retryable != nil && !retryable(err) {
			return zero, lastErr
		}
		if delay > 0 {
			t := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				t.Stop()
				return zero, ctx.Err()
			case <-t.C:
			}
		}
	}
}

func (c *QueryCache) invalidateEntry(e *queryEntry) {
	e.fetchedAt = time.Time{}
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	e.fetching = false
	e.pending = false
	e.queued = false
	e.seq++
	if e.clearMore != nil {
		e.clearMore()
	}
	c.log(QueryEvent{Kind: "invalidate", Key: e.key})
	if len(e.sinks) > 0 {
		c.startFetch(e, refetchPending)
	}
}

// watchEntry binds a view's Async to an entry: a fresh value lands at
// once (no Loading flash), a stale one lands and refreshes behind it, a
// missing one fetches, and an error lands for Errored.
func watchEntry[T any](c *QueryCache, e *queryEntry) *Async[T] {
	a, source := NewAsyncSource[T]()
	rememberPost(e)
	id := e.nextSink
	e.nextSink++
	e.sinks[id] = typedSink[T]{source}
	e.refs++
	e.lastUsed = c.now()
	source.OnRetry(func() { c.startFetch(e, refetchQuiet) })
	OnCleanup(func() {
		delete(e.sinks, id)
		if e.refs > 0 {
			e.refs--
		}
		e.lastUsed = c.now()
	})
	switch {
	case e.hasValue:
		c.log(QueryEvent{Kind: "hit", Key: e.key})
		source.Resolve(e.value.(T))
		if e.err != nil {
			source.Stale(e.err)
		}
		if e.fetching {
			if e.pending {
				source.SetPending()
			}
		} else if !c.fresh(e) {
			c.startFetch(e, refetchPending)
		}
	case e.err != nil:
		source.Reject(e.err)
		c.startFetch(e, refetchQuiet)
	case e.fetching:
		// Join the first load already in flight.
	default:
		c.startFetch(e, refetchInitial)
	}
	return a
}

// QueryOptions configures a Query.
type QueryOptions[K comparable, T any] struct {
	// Name is the family name the default key is made from.
	Name string
	// Key builds the cache key from the argument; when nil the key is
	// NewQueryKey(Name, arg).
	Key func(K) QueryKey
	// Fetch runs on a goroutine of its own with the argument the key was
	// watched with. Its context is canceled on Refresh, when a newer fetch
	// supersedes it, and on Close.
	Fetch func(ctx context.Context, arg K) (T, error)
	// StaleTime overrides the cache's StaleTime for this query.
	StaleTime time.Duration
}

// Query is one cached request type: a key family and the fetch that
// fills it. Make queries once (at package or app level) and Watch them
// from any view.
type Query[K comparable, T any] struct {
	cache     *QueryCache
	key       func(K) QueryKey
	fetch     func(context.Context, K) (T, error)
	staleTime time.Duration
}

// NewQuery defines a query on cache. The same arguments always share one
// entry; different Queries must use different key families.
func NewQuery[K comparable, T any](cache *QueryCache, opts QueryOptions[K, T]) *Query[K, T] {
	if cache == nil {
		panic("ui.NewQuery: nil QueryCache")
	}
	if opts.Fetch == nil {
		panic("ui.NewQuery: nil Fetch")
	}
	keyFn := opts.Key
	if keyFn == nil {
		name := opts.Name
		keyFn = func(arg K) QueryKey { return NewQueryKey(name, arg) }
	}
	return &Query[K, T]{
		cache:     cache,
		key:       keyFn,
		fetch:     opts.Fetch,
		staleTime: opts.StaleTime,
	}
}

func (q *Query[K, T]) entry(arg K) *queryEntry {
	q.cache.purge()
	key := q.key(arg)
	if e, ok := q.cache.entries[key.id]; ok {
		e.lastUsed = q.cache.now()
		return e
	}
	e := &queryEntry{
		cache:     q.cache,
		key:       key,
		staleTime: resolveStaleTime(q.staleTime, q.cache.cfg.StaleTime),
		sinks:     map[int]querySink{},
	}
	rememberPost(e)
	argCopy := arg
	fetch := q.fetch
	e.run = func(ctx context.Context) (any, error) { return fetch(ctx, argCopy) }
	q.cache.entries[key.id] = e
	return e
}

// Watch binds a view's Async to the entry for arg. Call it in a view,
// Show branch, For row or Dynamic; the entry lives as long as the cache
// and shares its value with every other watcher of the same key.
func (q *Query[K, T]) Watch(arg K) *Async[T] {
	return watchEntry[T](q.cache, q.entry(arg))
}

// Peek reads the cached value without subscribing or fetching.
func (q *Query[K, T]) Peek(arg K) (T, bool) {
	var zero T
	e, ok := q.cache.entries[q.key(arg).id]
	if !ok || !e.hasValue {
		return zero, false
	}
	v, ok := e.value.(T)
	return v, ok
}

// SetData writes value into the cache as if a fetch landed, resolving
// every watcher at once: optimistic updates write here first and restore
// the snapshot they took if the mutation fails. A fetch in flight is
// superseded.
func (q *Query[K, T]) SetData(arg K, v T) {
	e := q.entry(arg)
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	e.fetching = false
	e.pending = false
	e.queued = false
	e.seq++
	e.hasValue = true
	e.value = v
	e.err = nil
	e.fetchedAt = q.cache.now()
	q.cache.log(QueryEvent{Kind: "set", Key: e.key})
	e.notify(func(s querySink) { s.resolve(v) })
}

// Invalidate marks this entry stale and refetches it when watched.
func (q *Query[K, T]) Invalidate(arg K) {
	q.cache.invalidateEntry(q.entry(arg))
}

// Refresh fetches this entry again now, keeping its value and without
// IsPending: the quiet refresh ui.Refresh asks for. From a view handler
// ui.Refresh(async) does the same.
func (q *Query[K, T]) Refresh(arg K) {
	q.cache.startFetch(q.entry(arg), refetchQuiet)
}

// InfinitePages is the cached value of an InfiniteQuery: the pages
// loaded so far and where the next one starts.
type InfinitePages[C comparable, P any] struct {
	Pages       []P
	Next        C
	HasMore     bool
	LoadingMore bool
	MoreErr     error
}

// InfiniteQueryOptions configures an InfiniteQuery.
type InfiniteQueryOptions[K comparable, C comparable, P any] struct {
	Name string
	Key  func(K) QueryKey
	// Fetch loads one page at cursor.
	Fetch func(ctx context.Context, arg K, cursor C) (P, error)
	// Next says where the page after p starts, and whether there is one.
	Next func(page P) (next C, hasMore bool)
	// Initial is the cursor of the first page.
	Initial   C
	StaleTime time.Duration
}

// InfiniteQuery is a cursor-paginated query: the cache stores the pages
// loaded so far, LoadMore appends the next, and Refresh or Invalidate
// replaces them from the first page. It is the timeline/search pattern
// of useInfiniteQuery.
type InfiniteQuery[K comparable, C comparable, P any] struct {
	cache     *QueryCache
	key       func(K) QueryKey
	fetch     func(context.Context, K, C) (P, error)
	next      func(P) (C, bool)
	initial   C
	staleTime time.Duration
}

// NewInfiniteQuery defines a paginated query on cache.
func NewInfiniteQuery[K comparable, C comparable, P any](
	cache *QueryCache,
	opts InfiniteQueryOptions[K, C, P],
) *InfiniteQuery[K, C, P] {
	if cache == nil {
		panic("ui.NewInfiniteQuery: nil QueryCache")
	}
	if opts.Fetch == nil || opts.Next == nil {
		panic("ui.NewInfiniteQuery: nil Fetch or Next")
	}
	keyFn := opts.Key
	if keyFn == nil {
		name := opts.Name
		keyFn = func(arg K) QueryKey { return NewQueryKey(name, arg) }
	}
	return &InfiniteQuery[K, C, P]{
		cache:     cache,
		key:       keyFn,
		fetch:     opts.Fetch,
		next:      opts.Next,
		initial:   opts.Initial,
		staleTime: opts.StaleTime,
	}
}

func (q *InfiniteQuery[K, C, P]) entry(arg K) *queryEntry {
	q.cache.purge()
	key := q.key(arg)
	if e, ok := q.cache.entries[key.id]; ok {
		e.lastUsed = q.cache.now()
		return e
	}
	e := &queryEntry{
		cache:     q.cache,
		key:       key,
		staleTime: resolveStaleTime(q.staleTime, q.cache.cfg.StaleTime),
		sinks:     map[int]querySink{},
	}
	rememberPost(e)
	argCopy := arg
	qc := q
	e.run = func(ctx context.Context) (any, error) {
		page, err := qc.fetch(ctx, argCopy, qc.initial)
		if err != nil {
			return nil, err
		}
		next, more := qc.next(page)
		return InfinitePages[C, P]{Pages: []P{page}, Next: next, HasMore: more}, nil
	}
	e.clearMore = func() {
		if e.moreCancel != nil {
			e.moreCancel()
			e.moreCancel = nil
		}
		if !e.moreFetching {
			return
		}
		e.moreFetching = false
		if data, ok := e.value.(InfinitePages[C, P]); ok && data.LoadingMore {
			data.LoadingMore = false
			e.value = data
			e.notify(func(s querySink) { s.resolve(data) })
		}
	}
	q.cache.entries[key.id] = e
	return e
}

// Watch binds a view's Async to the pages loaded so far for arg.
func (q *InfiniteQuery[K, C, P]) Watch(arg K) *Async[InfinitePages[C, P]] {
	return watchEntry[InfinitePages[C, P]](q.cache, q.entry(arg))
}

// Peek reads the cached pages without subscribing or fetching.
func (q *InfiniteQuery[K, C, P]) Peek(arg K) (InfinitePages[C, P], bool) {
	var zero InfinitePages[C, P]
	e, ok := q.cache.entries[q.key(arg).id]
	if !ok || !e.hasValue {
		return zero, false
	}
	v, ok := e.value.(InfinitePages[C, P])
	return v, ok
}

// LoadMore fetches the next page and appends it. It does nothing while a
// first load, another LoadMore or a refresh is in flight, or when HasMore
// is false. LoadingMore and MoreErr on the cached value carry its state.
func (q *InfiniteQuery[K, C, P]) LoadMore(arg K) {
	c := q.cache
	e := q.entry(arg)
	if c.closed || e.moreFetching || e.fetching || !e.hasValue {
		return
	}
	data, ok := e.value.(InfinitePages[C, P])
	if !ok || !data.HasMore || data.LoadingMore {
		return
	}
	rememberPost(e)
	post := e.post
	if post == nil {
		return
	}
	cursor := data.Next
	data.LoadingMore = true
	data.MoreErr = nil
	e.value = data
	c.log(QueryEvent{Kind: "more", Key: e.key})
	e.notify(func(s querySink) { s.resolve(data) })
	seq := e.seq
	ctx, cancel := context.WithCancel(context.Background())
	e.moreCancel = cancel
	e.moreFetching = true
	retry, delay, retryable := c.cfg.Retry, c.cfg.RetryDelay, c.cfg.Retryable
	fetch := q.fetch
	nextOf := q.next
	go func() {
		page, err := fetchWithRetry[P](ctx, func(ctx context.Context) (P, error) {
			return fetch(ctx, arg, cursor)
		}, retry, delay, retryable)
		cancel()
		post(func() {
			if c.closed || e.seq != seq {
				return
			}
			e.moreFetching = false
			e.moreCancel = nil
			cur, ok := e.value.(InfinitePages[C, P])
			if !ok {
				return
			}
			if err != nil {
				cur.LoadingMore = false
				cur.MoreErr = err
				e.value = cur
				c.log(QueryEvent{Kind: "error", Key: e.key, Err: err})
				e.notify(func(s querySink) { s.resolve(cur) })
				return
			}
			next, more := nextOf(page)
			cur.Pages = append(cur.Pages, page)
			cur.Next = next
			cur.HasMore = more
			cur.LoadingMore = false
			cur.MoreErr = nil
			e.value = cur
			c.log(QueryEvent{Kind: "ok", Key: e.key})
			e.notify(func(s querySink) { s.resolve(cur) })
		})
	}()
}

// Invalidate marks the query stale and refetches it from the first page
// when watched.
func (q *InfiniteQuery[K, C, P]) Invalidate(arg K) {
	q.cache.invalidateEntry(q.entry(arg))
}

// Refresh refetches from the first page, keeping the pages on screen and
// without IsPending; a failed refresh keeps them and reports through Err.
// From a view handler ui.Refresh(pages) does the same.
func (q *InfiniteQuery[K, C, P]) Refresh(arg K) {
	q.cache.startFetch(q.entry(arg), refetchQuiet)
}
