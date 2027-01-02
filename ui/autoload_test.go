package ui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/style"
)

// autoLoadCalls counts AutoLoad's Load calls through a state the test
// drives: loading is set while a call is in flight, and more and count
// are what the page loader changes.
type autoLoadCalls struct {
	more, loading *Signal[bool]
	count         *Signal[int]
	n             int
}

func newAutoLoadCalls() *autoLoadCalls {
	return &autoLoadCalls{
		more:    NewSignal(true),
		loading: NewSignal(false),
		count:   NewSignal(0),
	}
}

func (c *autoLoadCalls) options(edge style.Alignment, distance float32) AutoLoadOptions {
	return AutoLoadOptions{
		Edge:     edge,
		Distance: distance,
		More:     c.more.Get,
		Loading:  c.loading.Get,
		Count:    c.count.Get,
		Load: func() {
			c.n++
			c.loading.Set(true)
		},
	}
}

// finish completes a load with count added items, as a page landing.
func (c *autoLoadCalls) finish(count int) {
	c.count.Set(count)
	c.loading.Set(false)
}

// TestAutoLoadEnd loads as scrolling nears the end, once while it stays
// there, and again only as the page changes the count.
func TestAutoLoadEnd(t *testing.T) {
	c := newAutoLoadCalls()
	tt := NewTester(func() {
		ScrollView().Style(style.Width(200), style.Height(200)).Children(func() {
			Box().Style(style.Width(200), style.Height(1000))
			AutoLoad(c.options(style.End, 100))
		})
	}, 400, 400)
	tt.Frame()
	tt.Frame()
	if c.n != 0 {
		t.Fatalf("loaded %d times at the top of a long page", c.n)
	}
	// Sentinel at 1000; with 100 DIPs of margin it is near from offset 700.
	tt.Scroll(Point{100, 100}, 0, 500)
	tt.Frame()
	if c.n != 0 {
		t.Fatalf("loaded %d times far from the end", c.n)
	}
	tt.Scroll(Point{100, 100}, 0, 250)
	tt.Frame()
	if c.n != 1 {
		t.Fatalf("loaded %d times near the end, want 1", c.n)
	}
	// Still loading: not again.
	tt.Scroll(Point{100, 100}, 0, -20)
	tt.Frame()
	if c.n != 1 {
		t.Fatalf("loaded %d times while loading, want 1", c.n)
	}
	// Failure: loading ends, count unchanged, still near: no retry loop.
	c.finish(0)
	tt.Frame()
	tt.Frame()
	if c.n != 1 {
		t.Fatalf("loaded %d times after a failed load, want 1", c.n)
	}
	// Leaving the range and coming back retries.
	tt.Scroll(Point{100, 100}, 0, -800)
	tt.Frame()
	tt.Scroll(Point{100, 100}, 0, 800)
	tt.Frame()
	if c.n != 2 {
		t.Fatalf("loaded %d times after leaving and returning, want 2", c.n)
	}
	// A page that lands while still near loads again after Count changes.
	c.finish(20)
	tt.Frame()
	if c.n != 3 {
		t.Fatalf("loaded %d times after the page landed near the end, want 3", c.n)
	}
	// No more: nothing.
	c.more.Set(false)
	c.finish(40)
	tt.Frame()
	if c.n != 3 {
		t.Fatalf("loaded %d times with More false, want 3", c.n)
	}
}

// TestAutoLoadStart loads older content as scrolling comes near the start.
func TestAutoLoadStart(t *testing.T) {
	c := newAutoLoadCalls()
	tt := NewTester(func() {
		ScrollView().Style(style.Width(200), style.Height(200)).Children(func() {
			AutoLoad(c.options(style.Start, 100))
			Box().Style(style.Width(200), style.Height(1000))
		})
	}, 400, 400)
	tt.Frame()
	tt.Frame()
	if c.n != 1 {
		t.Fatalf("loaded %d times at the start, want 1", c.n)
	}
	c.finish(20)
	tt.Frame()
	// Still at the start and the count changed: it loads again.
	if c.n != 2 {
		t.Fatalf("loaded %d times staying at the start, want 2", c.n)
	}
	c.finish(40)
	tt.Frame()
	if c.n != 3 {
		t.Fatalf("loaded %d times, want 3", c.n)
	}
	// Scroll to the end: away from the watched edge, no load.
	tt.Scroll(Point{100, 100}, 0, 1000)
	tt.Frame()
	if c.n != 3 {
		t.Fatalf("loaded %d times at the end of the scroll, want 3", c.n)
	}
	c.finish(60)
	tt.Frame()
	if c.n != 3 {
		t.Fatalf("loaded %d times away from the start, want 3", c.n)
	}
	// Back near the start with a fresh count: it loads older content.
	tt.Scroll(Point{100, 100}, 0, -800)
	tt.Frame()
	if c.n != 4 {
		t.Fatalf("loaded %d times back near the start, want 4", c.n)
	}
}

// TestAutoLoadShortContent fills a view shorter than its content page by
// page, stopping when More turns false or the content pushes the edge
// out of range.
func TestAutoLoadShortContent(t *testing.T) {
	c := newAutoLoadCalls()
	items := NewSignal(1)
	tt := NewTester(func() {
		ScrollView().Style(style.Width(200), style.Height(300)).Children(func() {
			Box().Style(style.Height(func() float32 { return float32(items.Get()) * 40 }))
			AutoLoad(c.options(style.End, 100))
		})
	}, 400, 400)
	tt.Frame()
	tt.Frame()
	if c.n != 1 {
		t.Fatalf("loaded %d times with content shorter than the view, want 1", c.n)
	}
	// Two more items (120 DIPs) still leave the sentinel within reach.
	items.Set(3)
	c.finish(3)
	tt.Frame()
	if c.n != 2 {
		t.Fatalf("loaded %d times with content still short, want 2", c.n)
	}
	// Enough items push the sentinel past the margin: no further load.
	items.Set(20)
	c.finish(20)
	tt.Frame()
	if c.n != 2 {
		t.Fatalf("loaded %d times once content filled the view, want 2", c.n)
	}
	// Reaching the end again loads.
	tt.Scroll(Point{100, 100}, 0, 5000)
	tt.Frame()
	if c.n != 3 {
		t.Fatalf("loaded %d times at the end, want 3", c.n)
	}
}

// TestAutoLoadNoMoreAndMounted checks the element stays mounted and does
// not load with no more content or no Load callback.
func TestAutoLoadNoMoreAndMounted(t *testing.T) {
	c := newAutoLoadCalls()
	c.more.Set(false)
	tt := NewTester(func() {
		ScrollView().Style(style.Width(200), style.Height(200)).Children(func() {
			AutoLoad(c.options(style.End, 100))
		})
	}, 400, 400)
	tt.Frame()
	tt.Frame()
	if c.n != 0 {
		t.Fatalf("loaded %d times with More false", c.n)
	}
	c.more.Set(true)
	tt.Frame()
	if c.n != 1 {
		t.Fatalf("loaded %d times after More turned true, want 1", c.n)
	}
	var el Element
	tt2 := NewTester(func() {
		el = AutoLoad(AutoLoadOptions{})
	}, 100, 100)
	tt2.Frame()
	if !el.Valid() {
		t.Fatal("AutoLoad without Load made no element")
	}
}
