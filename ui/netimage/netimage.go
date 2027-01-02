// Package netimage shows pictures from the network, in any window of native UI:
//
//	netimage.Image("https://example.com/cat.jpg").Style(s.Width(80), s.Height(80), s.Radius(8))
//
// It is what a feed, a chat or a shop needs of every picture: while it comes a
// placeholder holds its place; once it came it fades in. Image picks a
// bitmap's resolution from the size it shows at and the display's pixel scale,
// within MaxSide. Pictures stay in memory as long as there is room, and on disk
// across runs, as their servers' caching headers say, so a list scrolled back
// shows them at once and a phone offline shows what it had. Once shown, a
// bitmap's CPU pixels are released while its GPU texture stays. What's on screen
// downloads before what a fling left behind, which doesn't download at all if
// it's gone by its turn.
package netimage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/gif"    // animated GIF decoding and first-frame check
	_ "image/jpeg" // pictures
	_ "image/png"  // pictures
	"io"
	"maps"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// Options say how a picture shows.
type Options struct {
	// Placeholder fills its place until it shows; by default the theme's
	// Border color.
	Placeholder style.Color
	// Fit says how it fills its element; Cover by default.
	Fit ui.Fit
	// MaxSide bounds the longest side of the bitmap kept, in pixels; by
	// default 2048. Image picks a side from the region it shows in and the
	// display's pixel scale, rounded up to a common step and no more than
	// MaxSide; Load uses MaxSide as given. Give about what it shows at, on a
	// screen of 3 pixels per DIP: a list of 80 DIP thumbnails holds 240,
	// not a phone's 4000 pixel photos.
	MaxSide int
	// NoFade shows it at once.
	NoFade bool
	// Blurhash, when set, paints the hash's blurred colours in place of
	// Placeholder until the picture comes, as Solian's drive files carry it.
	Blurhash string
}

// Image returns an element showing the picture at url: a placeholder, then
// the picture, fading in. Animated GIFs play while they show; Load gives a
// GIF's first frame for drawing it another way. Give it a size with Style;
// the picture fills it as Options.Fit says.
//
//	netimage.Image("https://example.com/cat.jpg").Style(s.Width(80), s.Height(80), s.Radius(8))
func Image(url string, o ...Options) ui.Element {
	c := ui.Current()
	var opt Options
	if len(o) > 0 {
		opt = o[0]
	}
	fit := opt.Fit
	if fit == 0 {
		fit = ui.Cover
	}
	fill := opt.Placeholder
	if !fill.IsSet() {
		fill = style.Palette.Border
	}
	root := ui.Box().BaseStyle(style.Overflow(style.Clip)).Role(ui.RoleImage)
	limit := side(opt.MaxSide)
	// Reuse a picture already in memory at once so rebuilding the view
	// (e.g. on window resize or sibling updates) does not flash a
	// placeholder for a frame while waiting for layout.
	initial := 0
	if fit == ui.NaturalSize {
		initial = limit
	} else {
		initial = shared.cachedSide(url, limit)
	}
	sized := ui.NewSignal(initial)
	if fit != ui.NaturalSize {
		// Pick the bitmap's side once the layout gives the region it shows in,
		// so a picture is no larger than the screen shows it at, whatever
		// MaxSide allows. If a smaller cached picture is already shown,
		// upgrade only when the laid-out region needs a larger side.
		measured := false
		ui.AfterFrame(func() {
			if measured {
				return
			}
			measured = true
			r := root.Bounds()
			if r.W <= 0 || r.H <= 0 {
				if sized.Peek() == 0 {
					// No region to fit: keep the explicit bound, as before.
					sized.Set(limit)
				}
				return
			}
			scale := c.Scale().Peek() * c.Zoom()
			if scale <= 0 {
				scale = 1
			}
			if k := autoSide(r, scale, fit, opt.MaxSide); k > sized.Peek() {
				sized.Set(k)
			}
		})
	}
	var lastSrc ui.ImageSource
	var lastPlayer *ui.VideoPlayer
	root.Children(func() {
		ui.DynamicOn(sized.Get, func(k int) {
			if k == 0 {
				placeholder(fill, opt.Blurhash)
				return
			}
			showImage(c, url, opt, fit, fill, k, &lastSrc, &lastPlayer)
		})
	})
	return root
}

func placeholder(fill style.Color, blurhash string) {
	ph := ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Background(fill))
	if blurhash != "" {
		ph.Children(func() { BlurhashImage(blurhash) })
	}
}

var imageFadeMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: fadeTime, Ease: ui.EaseOut},
	Opacity:   true,
})

func showImage(c *ui.Context, url string, opt Options, fit ui.Fit, fill style.Color, k int, lastSrc *ui.ImageSource, lastPlayer **ui.VideoPlayer) {
	opt.MaxSide = k
	src := Load(url, opt)
	ui.Show(func() bool { return src.Get() == nil }, func() {
		if *lastSrc != nil {
			styleFill := style.Of(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill))
			if *lastPlayer != nil {
				ui.Video(*lastPlayer).Fit(fit).Style(styleFill)
				return
			}
			s := *lastSrc
			ui.Image(func() ui.ImageSource { return s }).Fit(fit).Style(styleFill)
			return
		}
		placeholder(fill, opt.Blurhash)
	}, func() {
		s := ui.Untrack(src.Get)
		p := shared.player(url, k)
		hadImage := *lastSrc != nil
		*lastSrc, *lastPlayer = s, p
		styleFill := style.Of(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill))
		if age := shared.age(url, k); !hadImage && !opt.NoFade && age >= 0 && age < fadeTime {
			styleFill = style.Of(styleFill, imageFadeMotion, style.Enter(style.Opacity(0)))
		}
		if p != nil {
			ui.Video(p).Fit(fit).Style(styleFill)
			return
		}
		ui.Image(func() ui.ImageSource { return s }).Fit(fit).Style(styleFill)
	})
}

// Load returns a signal of the picture at url, nil until it comes, to draw
// it in some other way, as a ui.Avatar. A picture that fails to come is
// asked for again a while after, as long as the view lasts.
func Load(url string, o ...Options) ui.Reader[ui.ImageSource] {
	c := ui.Current()
	maxSide := 0
	if len(o) > 0 {
		maxSide = o[0].MaxSide
	}
	k := side(maxSide)
	var out *ui.Signal[ui.ImageSource]
	w := &waiter{}
	alive := true
	retry := func() {}       // cancels the next ask
	releaseStop := func() {} // cancels the release of the CPU pixels
	// failed asks again once it may be asked again.
	var ask func()
	failed := func(err error) {
		if err != nil {
			retry()
			retry = c.After(retryAfter, ask)
		}
	}
	release := func(src ui.ImageSource) {
		r := shared.releaseFunc(url, k, src)
		if r == nil {
			return
		}
		releaseStop()
		// Once it has shown and faded in: the GPU keeps its texture, and
		// the CPU pixels can be dropped until something needs them.
		releaseStop = c.After(fadeTime, r)
	}
	// ask runs as a handler does, after the view is made: it writes.
	ask = func() {
		if !alive {
			return
		}
		src, _, err := shared.request(url, k, w)
		if src == nil && err == nil {
			return // coming: w hears of it
		}
		// One retry at a time: told of a failure while one waits, as
		// another view asked again, the new one replaces it.
		retry()
		retry = func() {}
		if src != nil {
			out.Set(src)
			release(src)
		} else {
			failed(err)
		}
	}
	w.fn = func() { c.Post(ask) }
	// The first ask, as the view is made, gives the signal its value: a
	// picture in the cache shows at once.
	src, _, err := shared.request(url, k, w)
	out = ui.NewSignal(src)
	if src == nil {
		failed(err)
	} else {
		release(src)
	}
	ui.OnCleanup(func() {
		alive = false
		retry()
		releaseStop()
		shared.leave(url, k, w)
	})
	return out
}

// side returns the longest side of bitmaps of MaxSide.
func side(maxSide int) int {
	if maxSide <= 0 {
		return defaultSide
	}
	return maxSide
}

// autoSide picks the bitmap side for a picture shown in box DIPs at
// pixelScale pixels per DIP, rounded up to a common step and no more than
// MaxSide allows.
func autoSide(box ui.Rect, pixelScale float32, fit ui.Fit, maxSide int) int {
	limit := side(maxSide)
	if fit == ui.NaturalSize || box.W <= 0 || box.H <= 0 {
		return limit
	}
	long := max(box.W, box.H)
	need := float64(long) * float64(pixelScale)
	if fit == ui.ScaleDown {
		// ScaleDown shows a small bitmap at its own pixel size: keep the
		// box's DIPs so shrinking it doesn't change the layout.
		need = math.Max(need, float64(long))
	}
	if need < 1 {
		need = 1
	}
	if need >= float64(limit) {
		return limit
	}
	want := int(math.Ceil(need))
	for _, step := range sideSteps {
		if step >= want {
			want = step
			break
		}
	}
	if want > limit {
		want = limit
	}
	if want < 1 {
		want = 1
	}
	return want
}

// waiter is a view waiting for a picture, which fn tells it came, from any
// goroutine.
type waiter struct{ fn func() }

// Preload downloads pictures to disk before they show, as the next page of a
// list that's about to come.
func Preload(urls ...string) {
	for _, u := range urls {
		shared.preload(u)
	}
}

// Forget takes a picture out of memory and off the disk: its next showing
// downloads it again.
func Forget(url string) {
	shared.forget(url)
}

// Clear empties the memory and the disk of pictures.
func Clear() {
	shared.clear()
}

// SetClient sets what downloads pictures, as one that signs requests in or
// reaches a local or private server. Pass nil to restore the default client,
// which allows only http and https URLs on public addresses (refusing
// loopback, private, link-local, multicast, unspecified, and CGNAT addresses,
// as well as https-to-http redirects) and honors the system's proxy settings.
func SetClient(c *http.Client) {
	shared.mu.Lock()
	defer shared.mu.Unlock()
	shared.client = c
}

// SetMinFreshness sets the shortest time a picture on disk is trusted without
// asking the server, even when the response's Cache-Control or Expires says
// less. Zero, the default, follows the response's headers. A no-cache response
// still asks every time and a no-store response is still never kept. Use it
// for servers whose picture URLs never change but whose headers carry a short
// lifetime, as drive files do.
func SetMinFreshness(d time.Duration) {
	if d < 0 {
		d = 0
	}
	shared.mu.Lock()
	defer shared.mu.Unlock()
	shared.minFresh = d
}

const (
	fadeTime    = 180 * time.Millisecond
	defaultSide = 2048
	// memoryLimit bounds the pixels held, in bytes.
	memoryLimit = 128 << 20
	// diskLimit bounds the pictures on disk, in bytes.
	diskLimit = 256 << 20
	// workers download at a time.
	workers = 6
	// abandoned is how long after its last showing a picture still waiting
	// is given up: a fling went past it.
	abandoned = 2 * time.Second
	// onScreen is how long after its last showing a picture may still show.
	onScreen = 2 * time.Second
	// maxBytes and maxPixels bound what one picture may ask of the phone.
	maxBytes  = 64 << 20
	maxPixels = 64 << 20
	// tooManyEntries sweeps what failed and what's no longer asked for.
	tooManyEntries = 2048
	// retryAfter waits before asking again for what failed.
	retryAfter = 10 * time.Second
	// defaultFresh is how long a picture is trusted whose server says nothing.
	defaultFresh = 7 * 24 * time.Hour
)

// sideSteps are the sides automatic optimization decodes at, coarse so that
// views of a similar size share one bitmap.
var sideSteps = [...]int{16, 24, 32, 48, 64, 96, 128, 192, 256, 384, 512, 768, 1024, 1536, 2048}

// key names a picture at a size, in memory.
type key struct {
	url  string
	side int
}

type entry struct {
	key    key
	src    ui.ImageSource
	player *ui.VideoPlayer
	size   int64
	// heldSize is what this entry currently contributes to cache.held:
	// decoded bitmap bytes before release, or retained compressed bytes after
	// release when no disk copy exists.
	heldSize int64
	err      error
	// release drops the bitmap's CPU pixels once a view has shown it;
	// released records that it did.
	release  func()
	released bool
	// used is its last showing, came when it came to memory, failed when it
	// last failed.
	used, came, failed time.Time
	// loading says a worker has it or it waits for one.
	loading bool
	// fresh says the disk's copy showed at once, not after a wait: no fade.
	fresh bool
	// preload goes to disk alone, and isn't given up; forgotten was let go of as
	// it downloads, and keeps nothing.
	preload, forgotten bool
	// waiters are the views waiting for it.
	waiters []*waiter
}

type fetchCall struct {
	done chan struct{}
	res  fetched
	err  error
}

type cache struct {
	mu                sync.Mutex
	entries           map[key]*entry
	byURL             map[string][]*entry
	inflightFetch     map[string]*fetchCall
	queue             []*entry
	running           int
	held              int64
	client            *http.Client
	minFresh          time.Duration
	dir               string
	pruned            bool
	pruning           bool
	writtenSincePrune int64
	tmpSeq            uint64
	activeTmp         map[string]struct{}
	once              sync.Once
	now               func() time.Time
	// disk is held while files are put where they're read, and while what's
	// forgotten is removed: before mu, and not by what the views wait for.
	disk sync.Mutex
	// limit is memoryLimit, smaller in tests.
	limit int64
}

var shared = newCache()

func newCache() *cache {
	return &cache{
		entries: map[key]*entry{},
		byURL:   map[string][]*entry{},
		now:     time.Now,
		limit:   memoryLimit,
	}
}

func (m *cache) putLocked(e *entry) {
	m.entries[e.key] = e
	if !e.preload {
		if m.byURL == nil {
			m.byURL = map[string][]*entry{}
		}
		m.byURL[e.key.url] = append(m.byURL[e.key.url], e)
	}
}

func (m *cache) deleteLocked(k key) {
	e := m.entries[k]
	if e == nil {
		return
	}
	delete(m.entries, k)
	if list := m.byURL[k.url]; len(list) > 0 {
		if i := slices.Index(list, e); i >= 0 {
			list = slices.Delete(list, i, i+1)
			if len(list) == 0 {
				delete(m.byURL, k.url)
			} else {
				m.byURL[k.url] = list
			}
		}
	}
}

// cachedSide returns the largest cached side for url no greater than limit
// that already has a decoded picture in memory, or 0 if none.
func (m *cache) cachedSide(url string, limit int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	best := 0
	for _, e := range m.byURL[url] {
		if e.src != nil && e.key.side <= limit && e.key.side > best {
			best = e.key.side
		}
	}
	return best
}

// request returns the picture, and starts bringing it if it's not there: w,
// unless nil, is told when it comes or fails. age is how long ago it came, or
// -1 for long enough not to fade.
func (m *cache) request(url string, side int, w *waiter) (ui.ImageSource, time.Duration, error) {
	m.once.Do(func() {
		// Short of memory, the system would rather end the app.
		iuf.App.OnMemoryWarning(m.dropMemory)
	})
	k := key{url, side}
	now := m.now()
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.entries[k]
	if e == nil {
		e = &entry{key: k}
		m.putLocked(e)
	}
	e.used = now
	if e.src != nil {
		age := now.Sub(e.came)
		if e.fresh {
			age = -1
		}
		return e.src, age, nil
	}
	if w != nil && !slices.Contains(e.waiters, w) {
		e.waiters = append(e.waiters, w)
	}
	if !e.loading && (e.err == nil || now.Sub(e.failed) >= retryAfter) {
		e.loading = true
		m.queue = append(m.queue, e)
		m.startLocked()
	}
	return nil, -1, e.err
}

// player returns the animated player of the picture at url, nil for a
// still picture or one not there.
func (m *cache) player(url string, side int) *ui.VideoPlayer {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.entries[key{url, side}]; e != nil {
		return e.player
	}
	return nil
}

// releaseFunc returns how to drop the CPU pixels of src once it has shown,
// nil for a picture with nothing to drop.
func (m *cache) releaseFunc(url string, side int, src ui.ImageSource) func() {
	b, ok := src.(*ui.Bitmap)
	if !ok || b == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.entries[key{url, side}]
	if e == nil || e.release == nil || e.released {
		return nil
	}
	if eb, ok := e.src.(*ui.Bitmap); !ok || eb != b {
		return nil
	}
	return e.release
}

// age returns how long ago the picture came, -1 for long enough not to
// fade or not there.
func (m *cache) age(url string, side int) time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.entries[key{url, side}]
	if e == nil || e.src == nil || e.fresh {
		return -1
	}
	return m.now().Sub(e.came)
}

// leave takes w off the views waiting for a picture, as its view goes: one
// no view waits for is given up, as a fling leaves it behind.
func (m *cache) leave(url string, side int, w *waiter) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.entries[key{url, side}]; e != nil {
		if i := slices.Index(e.waiters, w); i >= 0 {
			e.waiters = slices.Delete(e.waiters, i, i+1)
		}
	}
}

// preload downloads a picture to disk, unless it's there or on its way.
func (m *cache) preload(url string) {
	k := key{url: url}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.entries[k] != nil {
		return
	}
	e := &entry{key: k, preload: true, loading: true, used: m.now()}
	m.putLocked(e)
	m.queue = append(m.queue, e)
	m.startLocked()
}

// startLocked gives workers what waits, the last asked for first: what's on
// screen now. What no view waits for any more, and wasn't asked for a while,
// is gone by its turn, and leaves.
func (m *cache) startLocked() {
	var told []*waiter
	for m.running < workers && len(m.queue) > 0 {
		e := m.queue[len(m.queue)-1]
		m.queue = m.queue[:len(m.queue)-1]
		if e.forgotten {
			told = append(told, e.waiters...)
			e.waiters = nil
			continue
		}
		if !e.preload && len(e.waiters) == 0 && m.now().Sub(e.used) > abandoned {
			e.loading = false
			told = append(told, e.waiters...)
			e.waiters = nil
			m.deleteLocked(e.key)
			continue
		}
		m.running++
		go m.bring(e)
	}
	if len(m.entries) > tooManyEntries {
		now := m.now()
		for k, e := range m.entries {
			if e.src == nil && !e.loading && now.Sub(e.failed) >= retryAfter {
				told = append(told, e.waiters...)
				m.deleteLocked(k)
			}
		}
	}
	if len(told) > 0 {
		go func() {
			for _, w := range told {
				w.fn()
			}
		}()
	}
}

// fetchShared deduplicates concurrent fetches for the same URL across
// different requested bitmap sides.
func (m *cache) fetchShared(rawURL string) (fetched, error, bool) {
	m.mu.Lock()
	if m.inflightFetch == nil {
		m.inflightFetch = map[string]*fetchCall{}
	}
	if call, ok := m.inflightFetch[rawURL]; ok {
		m.mu.Unlock()
		<-call.done
		res := call.res
		res.store = nil // owner writes to disk once
		return res, call.err, false
	}
	call := &fetchCall{done: make(chan struct{})}
	m.inflightFetch[rawURL] = call
	m.mu.Unlock()

	res, err := m.fetch(rawURL)
	call.res, call.err = res, err

	m.mu.Lock()
	delete(m.inflightFetch, rawURL)
	m.mu.Unlock()
	close(call.done)
	return res, err, true
}

func (m *cache) bring(e *entry) {
	r, err, _ := m.fetchShared(e.key.url)
	var src ui.ImageSource
	var player *ui.VideoPlayer
	size := int64(0)
	var decoded []byte
	usedFallback := false
	if err == nil && !e.preload {
		decoded = r.data
		src, player, size, err = safeDecode(r.data, e.key.side)
		if err != nil && r.fallback != nil {
			// A 200 of what's no picture, as a captive portal's page: what it
			// had stands.
			decoded = r.fallback
			usedFallback = true
			src, player, size, err = safeDecode(r.fallback, e.key.side)
			r.store = nil
		} else if err != nil && r.fromDisk {
			// Spoiled: the next time asks the server.
			m.disk.Lock()
			if body, meta := m.paths(e.key.url); body != "" {
				os.Remove(body)
				os.Remove(meta)
			}
			m.disk.Unlock()
		}
	} else if err == nil && r.store != nil && !isPicture(r.data) {
		r.store = nil
	}
	m.mu.Lock()
	gone := e.forgotten
	m.mu.Unlock()
	stored := false
	if err == nil && r.store != nil && !gone {
		stored = r.store(e)
	}
	diskPath := ""
	if err == nil && (r.fromDisk || stored || usedFallback) {
		if body, _ := m.paths(e.key.url); body != "" {
			if _, statErr := os.Stat(body); statErr == nil {
				diskPath = body
			}
		}
	}
	m.mu.Lock()
	gone = e.forgotten // as it was written, too
	e.loading = false
	now := m.now()
	switch {
	case gone || e.preload:
		if m.entries[e.key] == e {
			m.deleteLocked(e.key)
		}
	case err != nil:
		e.err, e.failed = err, now
	default:
		e.src, e.player, e.err, e.size, e.heldSize = src, player, nil, size, size
		e.came, e.fresh = now, r.fromDisk && now.Sub(e.used) < 50*time.Millisecond
		e.release = nil
		if b, ok := src.(*ui.Bitmap); ok && b != nil && (diskPath != "" || decoded != nil) {
			side := e.key.side
			// Prefer reloading from the disk cache file so compressed bytes are
			// not pinned indefinitely in Go heap memory after CPU pixels drop.
			var memData []byte
			var rawCost int64
			if diskPath == "" {
				memData = decoded
				rawCost = int64(len(memData))
			}
			path := diskPath
			var once sync.Once
			e.release = func() {
				once.Do(func() {
					m.mu.Lock()
					e.released = true
					if m.entries[e.key] == e && e.heldSize != rawCost {
						m.held += rawCost - e.heldSize
						e.heldSize = rawCost
					}
					m.mu.Unlock()
					b.ReleasePixelsWith(func() (image.Image, error) {
						data := memData
						if path != "" {
							d, rerr := os.ReadFile(path)
							if rerr != nil {
								return nil, rerr
							}
							data = d
						}
						return ui.DecodeImageScaled(data, side)
					})
				})
			}
		}
		m.held += e.heldSize
		m.evictLocked(e)
	}
	waiters := e.waiters
	e.waiters = nil
	m.running--
	m.startLocked()
	m.mu.Unlock()
	for _, w := range waiters {
		w.fn()
	}
}

// isPicture reports whether data can be a picture, without decoding it all.
func isPicture(data []byte) bool {
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		return true
	}
	return bytes.Contains(data[:min(len(data), 4096)], []byte("<svg"))
}

// safeDecode decodes what came from anywhere, which a decoder may panic on, and
// which may say it's enormous: a small file can ask for gigabytes, which would
// end the app.
func safeDecode(data []byte, side int) (src ui.ImageSource, player *ui.VideoPlayer, size int64, err error) {
	defer func() {
		if r := recover(); r != nil {
			src, player, size = nil, nil, 0
			err = fmt.Errorf("netimage: decoding: %v", r)
		}
	}()
	if c, _, cerr := image.DecodeConfig(bytes.NewReader(data)); cerr == nil && int64(c.Width)*int64(c.Height) > maxPixels {
		return nil, nil, 0, fmt.Errorf("netimage: %d×%d pixels is too many", c.Width, c.Height)
	}
	return decode(data, side)
}

// decode makes the bitmap, no larger than side pixels a side and upright
// as a photo's EXIF orientation says (ui.DecodeBitmapScaled), and a
// player for an animated GIF (decoded once, skipping 1-frame static GIFs).
func decode(data []byte, side int) (ui.ImageSource, *ui.VideoPlayer, int64, error) {
	if isGIF(data) && isAnimatedGIF(data) {
		g, err := gif.DecodeAll(bytes.NewReader(data))
		if err == nil && len(g.Image) > 1 {
			d := newMemGIFDecoder(g)
			p, perr := ui.NewVideoPlayer(d)
			if perr == nil {
				p.SetLoop(true)
				var frameBytes int64
				for _, f := range g.Image {
					r := f.Bounds()
					frameBytes += int64(r.Dx()) * int64(r.Dy())
				}
				w, h := d.pic.Bounds().Dx(), d.pic.Bounds().Dy()
				// Paletted frames + RGBA canvas + saved disposal buffer + player copy.
				size := frameBytes + int64(w)*int64(h)*12
				return ui.NewBitmap(g.Image[0]), p, size, nil
			}
		}
	}
	b, err := ui.DecodeBitmapScaled(data, side)
	if err != nil {
		// An SVG, which has no pixels to scale.
		s, serr := ui.ParseSVG(data)
		if serr != nil {
			return nil, nil, 0, err
		}
		return s, nil, int64(len(data)), nil
	}
	w, h := b.Size()
	return b, nil, int64(w) * int64(h) * 4, nil
}

// isGIF reports whether data starts with a GIF header.
func isGIF(data []byte) bool {
	return bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a"))
}

// isAnimatedGIF scans GIF block headers and reports whether it contains at
// least two image frames, without decoding pixel data.
func isAnimatedGIF(data []byte) bool {
	if len(data) < 13 {
		return false
	}
	i := 13
	if data[10]&0x80 != 0 {
		i += 3 << (data[10]&7 + 1)
	}
	skipSubBlocks := func(pos int) int {
		for pos < len(data) {
			n := int(data[pos])
			pos++
			if n == 0 {
				return pos
			}
			pos += n
		}
		return -1
	}
	frames := 0
	for i >= 0 && i < len(data) {
		switch data[i] {
		case 0x21: // extension
			i = skipSubBlocks(i + 2)
		case 0x2c: // image descriptor
			frames++
			if frames > 1 {
				return true
			}
			if i+10 > len(data) {
				return false
			}
			flags := data[i+9]
			i += 10
			if flags&0x80 != 0 {
				i += 3 << (flags&7 + 1)
			}
			i = skipSubBlocks(i + 1)
		default:
			return false
		}
	}
	return false
}

// memGIFDecoder adapts an already-decoded *gif.GIF into a ui.VideoDecoder so
// animated GIFs are decoded only once in netimage.
type memGIFDecoder struct {
	g       *gif.GIF
	next    int
	pic     *image.RGBA
	saved   []byte
	palette [256][4]byte
}

func newMemGIFDecoder(g *gif.GIF) *memGIFDecoder {
	w, h := g.Config.Width, g.Config.Height
	if w == 0 || h == 0 {
		var r image.Rectangle
		for _, f := range g.Image {
			r = r.Union(f.Bounds())
		}
		w, h = r.Max.X, r.Max.Y
	}
	return &memGIFDecoder{g: g, pic: image.NewRGBA(image.Rect(0, 0, w, h))}
}

func (d *memGIFDecoder) Next() (ui.VideoFrame, error) {
	g := d.g
	i := d.next
	if i >= len(g.Image) {
		return ui.VideoFrame{}, io.EOF
	}
	if i > 0 {
		switch d.disposal(i - 1) {
		case gif.DisposalBackground:
			r := g.Image[i-1].Bounds().Intersect(d.pic.Rect)
			for y := r.Min.Y; y < r.Max.Y; y++ {
				clear(d.pic.Pix[d.pic.PixOffset(r.Min.X, y):d.pic.PixOffset(r.Max.X, y)])
			}
		case gif.DisposalPrevious:
			if d.saved != nil {
				copy(d.pic.Pix, d.saved)
			}
		}
	}
	if d.disposal(i) == gif.DisposalPrevious {
		d.saved = append(d.saved[:0], d.pic.Pix...)
	}
	d.draw(g.Image[i])
	d.next++
	delay := 100 * time.Millisecond
	if i < len(g.Delay) && g.Delay[i] > 1 {
		delay = time.Duration(g.Delay[i]) * 10 * time.Millisecond
	}
	return ui.VideoFrame{Image: d.pic, Duration: delay}, nil
}

func (d *memGIFDecoder) Rewind() error {
	d.next = 0
	clear(d.pic.Pix)
	return nil
}

func (d *memGIFDecoder) disposal(i int) byte {
	if i < len(d.g.Disposal) {
		return d.g.Disposal[i]
	}
	return 0
}

func (d *memGIFDecoder) draw(f *image.Paletted) {
	for i, c := range f.Palette {
		r, g, b, a := c.RGBA()
		d.palette[i] = [4]byte{byte(r >> 8), byte(g >> 8), byte(b >> 8), byte(a >> 8)}
	}
	for i := len(f.Palette); i < len(d.palette); i++ {
		d.palette[i] = [4]byte{}
	}
	r := f.Rect.Intersect(d.pic.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		src := f.Pix[f.PixOffset(r.Min.X, y):f.PixOffset(r.Max.X, y)]
		dst := d.pic.Pix[d.pic.PixOffset(r.Min.X, y):]
		for x, idx := range src {
			c := d.palette[idx]
			if c[3] == 0 {
				continue
			}
			copy(dst[4*x:4*x+4], c[:])
		}
	}
}

// evictLocked lets go of the pictures shown longest ago, down to the limit, but
// keep, which just came, and what showed a moment ago: pictures on screen that
// don't fit the limit go over it, rather than each pushing out the next for good.
func (m *cache) evictLocked(keep *entry) {
	if m.held <= m.limit {
		return
	}
	now := m.now()
	for _, e := range m.heldOldestFirstLocked() {
		if m.held <= m.limit || now.Sub(e.used) < onScreen {
			return
		}
		if e != keep {
			m.held -= e.heldSize
			e.heldSize = 0
			m.deleteLocked(e.key)
		}
	}
}

func (m *cache) heldOldestFirstLocked() []*entry {
	var held []*entry
	for _, e := range m.entries {
		if e.src != nil {
			held = append(held, e)
		}
	}
	slices.SortFunc(held, func(a, b *entry) int { return a.used.Compare(b.used) })
	return held
}

// dropMemory lets go of the oldest three quarters. What's on screen is the last
// to go: a window that hasn't built lately still shows it, and would flicker.
func (m *cache) dropMemory() {
	clearBlurhashCache()
	m.mu.Lock()
	defer m.mu.Unlock()
	target := m.held / 4
	for _, e := range m.heldOldestFirstLocked() {
		if m.held <= target {
			return
		}
		m.held -= e.heldSize
		e.heldSize = 0
		m.deleteLocked(e.key)
	}
}

func (m *cache) forget(url string) {
	m.dropLocked(func(k key) bool { return k.url == url })
	m.disk.Lock()
	defer m.disk.Unlock()
	if body, meta := m.paths(url); body != "" {
		os.Remove(body)
		os.Remove(meta)
	}
}

func (m *cache) clear() {
	clearBlurhashCache()
	m.dropLocked(func(key) bool { return true })
	m.disk.Lock()
	defer m.disk.Unlock()
	if dir := m.directory(); dir != "" {
		os.RemoveAll(dir)
	}
}

// dropLocked lets go of the entries match says: those downloading finish for
// nothing, keeping nothing, as after logging out.
func (m *cache) dropLocked(match func(key) bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, e := range m.entries {
		if !match(k) {
			continue
		}
		e.forgotten = true
		m.held -= e.heldSize
		e.size = 0
		e.heldSize = 0
		m.deleteLocked(k)
	}
}

func (m *cache) directory() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.dir == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return ""
		}
		m.dir = filepath.Join(cache, "iuf-netimage")
	}
	return m.dir
}

func (m *cache) paths(url string) (body, meta string) {
	dir := m.directory()
	if dir == "" {
		return "", ""
	}
	sum := sha256.Sum256([]byte(url))
	name := hex.EncodeToString(sum[:])
	return filepath.Join(dir, name), filepath.Join(dir, name+".json")
}

// metadata is what a picture's response said of its caching.
type metadata struct {
	ETag         string    `json:"etag,omitempty"`
	LastModified string    `json:"lastModified,omitempty"`
	CacheControl string    `json:"cacheControl,omitempty"`
	Expires      string    `json:"expires,omitempty"`
	FreshUntil   time.Time `json:"freshUntil"`
}

// fetched is what fetch found.
type fetched struct {
	data []byte
	// fromDisk says it took no download; store writes it to disk, once it's
	// known to be a picture; fallback is the disk's copy, older, while data is
	// new.
	fromDisk bool
	store    func(*entry) bool
	fallback []byte
}

// fetch returns the picture's bytes, from disk while they're fresh, asking the
// server whether they changed once they aren't. A phone offline shows what it
// has, however old.
func (m *cache) fetch(rawURL string) (fetched, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fetched{}, err
	}
	m.mu.Lock()
	client, minFresh := m.client, m.minFresh
	m.mu.Unlock()
	if client == nil {
		if err := validateURL(u); err != nil {
			return fetched{}, err
		}
		client = defaultClient()
	} else if s := strings.ToLower(u.Scheme); s != "http" && s != "https" {
		return fetched{}, fmt.Errorf("netimage: unsupported URL scheme %q", u.Scheme)
	}
	body, metaPath := m.paths(rawURL)
	var meta metadata
	var cached []byte
	if body != "" {
		if d, err := os.ReadFile(body); err == nil {
			cached = d
			if raw, err := os.ReadFile(metaPath); err == nil {
				json.Unmarshal(raw, &meta)
			}
			if m.now().Before(meta.FreshUntil) {
				if info, serr := os.Stat(body); serr == nil && time.Since(info.ModTime()) > time.Hour {
					now := time.Now()
					os.Chtimes(body, now, now)
				}
				return fetched{data: cached, fromDisk: true}, nil
			}
		}
	}
	stale := fetched{data: cached, fromDisk: true}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		return fetched{}, err
	}
	if cached != nil {
		if meta.ETag != "" {
			req.Header.Set("If-None-Match", meta.ETag)
		}
		if meta.LastModified != "" {
			req.Header.Set("If-Modified-Since", meta.LastModified)
		}
	}
	res, err := client.Do(req)
	if err != nil {
		if cached != nil {
			return stale, nil
		}
		return fetched{}, err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotModified && cached != nil:
		// What it doesn't say again stays as the picture came with it.
		h := http.Header{}
		h.Set("ETag", meta.ETag)
		h.Set("Last-Modified", meta.LastModified)
		h.Set("Cache-Control", meta.CacheControl)
		h.Set("Expires", meta.Expires)
		maps.Copy(h, res.Header)
		next := m.metadataOf(&http.Response{Header: h}, minFresh)
		stale.store = func(e *entry) bool {
			m.place(e, func() { m.writeMeta(metaPath, next) })
			return true
		}
		return stale, nil
	case res.StatusCode != http.StatusOK:
		if cached != nil && res.StatusCode >= 500 {
			return stale, nil
		}
		return fetched{}, fmt.Errorf("netimage: %s: %s", rawURL, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err == nil && len(data) > maxBytes {
		err = fmt.Errorf("netimage: %s is larger than %d bytes", rawURL, maxBytes)
	}
	if err != nil {
		if cached != nil {
			return stale, nil
		}
		return fetched{}, err
	}
	r := fetched{data: data, fallback: cached}
	if body != "" && !noStore(res) {
		meta := m.metadataOf(res, minFresh)
		r.store = func(e *entry) bool { return m.store(e, body, metaPath, data, meta) }
	}
	return r, nil
}

// cacheControl returns the directives of every Cache-Control line.
func cacheControl(res *http.Response) string {
	return strings.ToLower(strings.Join(res.Header.Values("Cache-Control"), ","))
}

func noStore(res *http.Response) bool {
	for part := range strings.SplitSeq(cacheControl(res), ",") {
		if strings.TrimSpace(part) == "no-store" {
			return true
		}
	}
	return false
}

// metadataOf reads Cache-Control's max-age and no-cache, then Expires, which
// is past when it's no date, as "0". minFresh, from SetMinFreshness, raises
// the lifetime except for no-cache.
func (m *cache) metadataOf(res *http.Response, minFresh time.Duration) metadata {
	meta := metadata{
		ETag: res.Header.Get("ETag"), LastModified: res.Header.Get("Last-Modified"),
		CacheControl: cacheControl(res), Expires: res.Header.Get("Expires"),
	}
	now := m.now()
	fresh := defaultFresh
	found, noCache := false, false
	for part := range strings.SplitSeq(cacheControl(res), ",") {
		part = strings.TrimSpace(part)
		if part == "no-cache" {
			fresh, found, noCache = 0, true, true
			break
		}
		if v, ok := strings.CutPrefix(part, "max-age="); ok {
			const maxSeconds = uint64(math.MaxInt64 / time.Second)
			if n, err := strconv.ParseUint(v, 10, 64); err == nil {
				if n > maxSeconds {
					fresh = time.Duration(math.MaxInt64)
				} else {
					fresh = time.Duration(n) * time.Second
				}
				found = true
			} else if errors.Is(err, strconv.ErrRange) {
				fresh, found = time.Duration(math.MaxInt64), true
			}
		}
	}
	if v := res.Header.Get("Expires"); !found && v != "" {
		fresh = 0
		if t, err := http.ParseTime(v); err == nil {
			fresh = t.Sub(now)
		}
	}
	if !noCache && minFresh > fresh {
		fresh = minFresh
	}
	meta.FreshUntil = now.Add(fresh)
	return meta
}

// place runs f, which puts e's files where they're read, unless e was forgotten.
// Forgetting removes them once f is done, if it didn't come first.
func (m *cache) place(e *entry, f func()) {
	m.disk.Lock()
	defer m.disk.Unlock()
	m.mu.Lock()
	gone := e.forgotten
	m.mu.Unlock()
	if !gone {
		f()
	}
}

// store writes the picture, whole or not at all, as other goroutines read it.
func (m *cache) store(e *entry, body, metaPath string, data []byte, meta metadata) bool {
	dir := filepath.Dir(body)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	m.mu.Lock()
	m.tmpSeq++
	prefix := fmt.Sprintf("tmp-%d-", m.tmpSeq)
	if m.activeTmp == nil {
		m.activeTmp = map[string]struct{}{}
	}
	m.activeTmp[prefix] = struct{}{}
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.activeTmp, prefix)
		m.mu.Unlock()
	}()
	tmp, err := os.CreateTemp(dir, prefix)
	if err != nil {
		return false
	}
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	placed := false
	if err == nil {
		m.place(e, func() {
			if os.Rename(tmp.Name(), body) == nil {
				placed = true
				m.writeMeta(metaPath, meta)
			}
		})
	}
	if !placed {
		os.Remove(tmp.Name())
		return false
	}
	m.mu.Lock()
	m.writtenSincePrune += int64(len(data))
	shouldPrune := !m.pruning && (!m.pruned || m.writtenSincePrune >= diskLimit/4)
	if shouldPrune {
		m.pruned = true
		m.pruning = true
		m.writtenSincePrune = 0
	}
	m.mu.Unlock()
	if shouldPrune {
		go func() {
			defer func() {
				m.mu.Lock()
				m.pruning = false
				m.mu.Unlock()
			}()
			m.prune(dir, diskLimit)
		}()
	}
	return true
}

func (m *cache) writeMeta(path string, meta metadata) {
	if raw, err := json.Marshal(meta); err == nil {
		os.WriteFile(path, raw, 0o644)
	}
}

// prune removes what was written longest ago, once a run: a cache may not grow
// without end on a phone.
func (m *cache) prune(dir string, limit int64) {
	m.disk.Lock()
	defer m.disk.Unlock()
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	m.mu.Lock()
	active := make([]string, 0, len(m.activeTmp))
	for prefix := range m.activeTmp {
		active = append(active, prefix)
	}
	m.mu.Unlock()
	isActive := func(name string) bool {
		for _, prefix := range active {
			if strings.HasPrefix(name, prefix) {
				return true
			}
		}
		return false
	}
	type file struct {
		path string
		size int64
		at   time.Time
	}
	var all []file
	var total int64
	for _, f := range files {
		info, err := f.Info()
		if err != nil || strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		if strings.HasPrefix(f.Name(), "tmp-") {
			if !isActive(f.Name()) {
				os.Remove(filepath.Join(dir, f.Name())) // of a run that ended early
			}
			continue
		}
		all = append(all, file{filepath.Join(dir, f.Name()), info.Size(), info.ModTime()})
		total += info.Size()
	}
	slices.SortFunc(all, func(a, b file) int { return a.at.Compare(b.at) })
	for _, f := range all {
		if total <= limit {
			return
		}
		os.Remove(f.path)
		os.Remove(f.path + ".json")
		total -= f.size
	}
}
