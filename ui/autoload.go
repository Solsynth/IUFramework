package ui

import "src.solsynth.dev/islandui/iuf/style"

// defaultAutoLoadDistance is how many DIPs from the edge AutoLoad loads
// when AutoLoadOptions.Distance is zero: about a third of a tall window,
// enough to fetch the next page before the user reaches its end.
const defaultAutoLoadDistance float32 = 240

// AutoLoadOptions configures AutoLoad.
type AutoLoadOptions struct {
	// Edge is the edge of the scroll container AutoLoad watches as it
	// scrolls near: s.End (the default) when AutoLoad sits after the
	// content to load more, or s.Start when it sits before the content
	// to load older content as the view scrolls back up.
	Edge style.Alignment
	// Distance is how many DIPs from Edge AutoLoad loads at: once the
	// element is within this distance of the container's edge, or shows
	// in it. 240 when zero.
	Distance float32
	// More reports whether there is more to load. Without it, there is.
	More func() bool
	// Loading reports whether a load is in flight. Without it, none is.
	Loading func() bool
	// Load starts loading the next page. AutoLoad runs it off the main
	// thread as EndReached asks; signal writes go through Context.Post.
	Load func()
	// Count returns how many items are loaded, or another number that
	// changes as pages arrive; 0 when nil. After a load it differs, so
	// AutoLoad loads again if the edge is still in range: a page too
	// short to push the element out of range fills it. A load that
	// leaves Count the same (a failure) is not retried until the
	// element leaves the range or More changes.
	Count func() int
}

type autoLoadState struct {
	near, more, loading bool
	count               int
}

// AutoLoad returns an element that, placed at the edge of a scroll
// container's content, loads the next page as the user scrolls near that
// edge: at the end for more items, or at the start for older messages.
// It replaces the "Load more" buttons of lists and feeds:
//
//	ui.ScrollView().Style(s.Grow(1)).Children(func() {
//		ui.Column().Children(func() {
//			ui.For(posts, Post.Key, postCard)
//			ui.AutoLoad(ui.AutoLoadOptions{
//				More:    func() bool { return hasMore.Get() },
//				Loading: func() bool { return loadingMore.Get() },
//				Count:   func() int { return len(posts.Get()) },
//				Load:    loadMore,
//			})
//		})
//	})
//
// Keep the AutoLoad element mounted: it watches its own place as the
// container scrolls, so put it outside a Dynamic that rebuilds the
// content. It is a small empty box; give it content to show a loading
// indicator or a retry control at the edge. The load runs when the edge
// comes within Distance DIPs, not while Loading is true, and not when
// More is false. When the content is shorter than the container, the
// element shows at once and loads page after page while Count changes,
// until More is false or the content grows past Distance.
func AutoLoad(o AutoLoadOptions) Element {
	el := Box().Style(style.MinWidth(1), style.MinHeight(1), style.NoShrink(true))
	edge := o.Edge
	if edge != style.Start {
		edge = style.End
	}
	distance := o.Distance
	if distance <= 0 {
		distance = defaultAutoLoadDistance
	}
	margin := style.Pad(0, 0, distance, 0)
	if edge == style.Start {
		margin = style.Pad(distance, 0, 0, 0)
	}
	near := el.InView(InViewOptions{Margin: margin})
	load := o.Load
	if load == nil {
		return el
	}
	more := o.More
	if more == nil {
		more = func() bool { return true }
	}
	loading := o.Loading
	if loading == nil {
		loading = func() bool { return false }
	}
	count := o.Count
	if count == nil {
		count = func() int { return 0 }
	}
	// A load finishing (Loading turning false, Count changing) changes
	// these signals between frames, while InView still says where the
	// element showed before the rows that came were laid out. Wait for
	// the frame that lays them out, then decide there, with the place
	// the frame left the element in.
	pending, fired := false, false
	var firedAt int
	ask := func() {
		if pending {
			return
		}
		pending = true
		el.Repaint()
	}
	Watch(func() autoLoadState {
		return autoLoadState{
			near:    near.Get(),
			more:    more(),
			loading: loading(),
			count:   count(),
		}
	}, func(_, _ autoLoadState) {
		ask()
	})
	AfterFrame(func() {
		if !pending {
			return
		}
		pending = false
		nearNow := near.Peek()
		moreNow := more()
		loadingNow := loading()
		countNow := count()
		if !nearNow || !moreNow {
			fired = false
		}
		if fired && countNow != firedAt {
			fired = false
		}
		if fired || !nearNow || !moreNow || loadingNow {
			return
		}
		fired, firedAt = true, countNow
		load()
	})
	return el
}
