package iui

import (
	"math"
	"runtime"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// nativePullIndicator reports whether the platform renders a native
// pull-to-refresh indicator via ui.Element.PullToRefresh (iOS UIRefreshControl
// spokes, Android SwipeRefreshLayout disc). Tests may override this.
var nativePullIndicator = runtime.GOOS == "ios" || runtime.GOOS == "android"

// RefreshableOptions configures a RefreshableView.
type RefreshableOptions struct {
	// Scroll is the underlying scroll container to bind PullToRefresh and
	// TrackScroll to when content is a wrapper (such as FadeEdges or a
	// composite page containing a floating header). When zero, content is
	// used directly.
	Scroll ui.Element
	// State tracks the scroll container's offset so the hover refresh pill
	// tracks the leading edge as the content scrolls and pull-to-refresh
	// gestures only arm when starting at the top. When nil, one is created.
	State *ui.ScrollState
	// Refreshing reports whether a refresh is currently in flight. Passing a
	// signal keeps the spinning indicator visible until the app clears it,
	// and drives native PullToRefresh on touch screens.
	Refreshing *ui.Signal[bool]
	// OnRefresh runs when the user clicks the hover refresh pill or releases
	// a pull-to-refresh gesture past PullThreshold.
	OnRefresh func()
	// Label names the hover refresh pill button and the refreshing progress
	// indicator for assistive technology. Defaults to "Refresh".
	Label string
	// LeadingInset offsets the resting pill and pull indicator below a
	// floating header (such as HeaderHeight). As the content scrolls past
	// LeadingInset, the pill moves up to 12 DIPs from the top edge, matching
	// Solian's ExtendedRefreshIndicator.
	LeadingInset float32
	// HoverExtent is the depth in DIPs of the top-edge hover activation zone.
	// Defaults to 72 DIPs (matching Solian).
	HoverExtent float32
	// PullThreshold is the damped pull distance in DIPs needed to arm and
	// trigger a refresh from a trackpad/precision-scroll gesture. Defaults to
	// 64 DIPs.
	PullThreshold float32
	// NoHover hides the top-edge hover refresh pill on pointer devices.
	NoHover bool
	// NoPull disables pull-to-refresh gestures (both native touch and
	// trackpad/precision-scroll).
	NoPull bool
	// Disabled reactively suppresses the hover pill and pull-to-refresh
	// gesture (for example while initial skeleton loading or showing an empty
	// state).
	Disabled func() bool
	// ZIndex sets the overlay z-index for the hover pill, pull disc and
	// refreshing spinner. Defaults to 45 so it stays above headers (40) and
	// below popovers (60).
	ZIndex int
}

const (
	defaultRefreshHoverExtent   float32 = 72
	defaultRefreshPullThreshold float32 = 64
	defaultRefreshZIndex                = 45
	refreshPillHeight           float32 = 34
	refreshDiscSize             float32 = 40
	refreshEdgePadding          float32 = 12
)

// RefreshableView wraps a scrollable element (a ui.List, ui.ScrollView,
// FadeEdges wrapper, or a page container holding one) with IslandUI's refresh
// affordances: a floating refresh pill on top-edge pointer hover (matching
// Solian's ExtendedRefreshIndicator), native touch pull-to-refresh via
// ui.Element.PullToRefresh, trackpad/precision-scroll pull-to-refresh on
// desktop, and a floating spinner indicator while refreshing.
func RefreshableView(content ui.Element, opts ...RefreshableOptions) ui.Element {
	var o RefreshableOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	label := o.Label
	if label == "" {
		label = "Refresh"
	}
	hoverExtent := o.HoverExtent
	if hoverExtent <= 0 {
		hoverExtent = defaultRefreshHoverExtent
	}
	threshold := o.PullThreshold
	if threshold <= 0 {
		threshold = defaultRefreshPullThreshold
	}
	zIndex := o.ZIndex
	if zIndex == 0 {
		zIndex = defaultRefreshZIndex
	}
	leadingInset := max(o.LeadingInset, 0)
	st := o.State
	if st == nil {
		st = ui.NewScrollState()
	}

	target := o.Scroll
	if target.Valid() {
		if o.State == nil {
			target.TrackScroll(st)
		}
	} else {
		target = content
		if o.State == nil {
			target.TrackScroll(st)
		}
	}

	hasExternalRefreshing := o.Refreshing != nil
	refreshing := o.Refreshing
	if refreshing == nil {
		refreshing = ui.NewSignal(false)
	}

	isDisabled := func() bool {
		return o.Disabled != nil && o.Disabled()
	}
	isRefreshing := func() bool {
		return refreshing.Get()
	}

	trigger := func() {
		if isDisabled() {
			return
		}
		if o.OnRefresh != nil {
			o.OnRefresh()
		}
		if !hasExternalRefreshing {
			refreshing.Set(false)
		}
	}

	if !o.NoPull && target.Valid() {
		if !hasExternalRefreshing {
			target.PullToRefresh(refreshing, func() {
				trigger()
			})
		} else {
			target.PullToRefresh(refreshing, func() {
				if isDisabled() {
					refreshing.Set(false)
					return
				}
				if o.OnRefresh != nil {
					o.OnRefresh()
				}
			})
		}
	}

	hover := ui.NewSignal(false)
	pullDist := ui.NewSignal(float32(0))

	actionTop := func() float32 {
		top := leadingInset + refreshEdgePadding - st.Y()
		if top < refreshEdgePadding {
			top = refreshEdgePadding
		}
		if maxTop := leadingInset + refreshEdgePadding; top > maxTop {
			top = maxTop
		}
		return top
	}

	wrap := ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)))
	if !content.ReparentTo(wrap) {
		return content
	}

	if !o.NoHover && !nativePullIndicator {
		wrap.OnHover(func(in bool) {
			if !in {
				hover.Set(false)
			}
		})
		wrap.OnPointerMove(func(_, y float32) {
			if isDisabled() {
				hover.Set(false)
				return
			}
			zoneBottom := max(hoverExtent, actionTop()+refreshPillHeight+refreshEdgePadding)
			hover.Set(y >= 0 && y <= zoneBottom)
		})
	}

	if !o.NoPull {
		var (
			gestureActive bool
			beganAtTop    bool
			pulling       bool
			pullRaw       float32
		)
		resetPull := func() {
			gestureActive = false
			beganAtTop = false
			pulling = false
			pullRaw = 0
			if pullDist.Peek() != 0 {
				pullDist.Set(0)
			}
		}
		wrap.OnScroll(func(ev ui.ScrollEvent) bool {
			if nativePullIndicator || isDisabled() || !ev.Precise {
				if pulling {
					resetPull()
				}
				return false
			}
			y := st.Y()
			switch ev.Phase {
			case ui.ScrollBegan:
				gestureActive = true
				beganAtTop = y <= 0.5
				pulling = false
				pullRaw = 0
				if pullDist.Peek() != 0 {
					pullDist.Set(0)
				}
				return false
			case ui.ScrollMoved:
				if ev.Momentum {
					return false
				}
				if !gestureActive {
					gestureActive = true
					beganAtTop = y <= 0.5
				}
				if !pulling {
					if !beganAtTop || y > 0.5 || refreshing.Peek() {
						return false
					}
					if ev.DY >= 0 || absF32(ev.DY) <= absF32(ev.DX) {
						return false
					}
					pulling = true
					pullRaw = 0
				}
				pullRaw += -ev.DY
				if pullRaw <= 0 {
					pullRaw = 0
					pulling = false
					pullDist.Set(0)
					return false
				}
				pullDist.Set(dampRefreshPull(pullRaw, threshold))
				return true
			case ui.ScrollEnded:
				if !pulling {
					gestureActive = false
					beganAtTop = false
					return false
				}
				shouldFire := pullDist.Peek() >= threshold && !refreshing.Peek()
				resetPull()
				if shouldFire {
					if hasExternalRefreshing {
						refreshing.Set(true)
					}
					trigger()
				}
				return true
			case ui.ScrollCanceled:
				if !pulling {
					gestureActive = false
					beganAtTop = false
					return false
				}
				resetPull()
				return true
			default:
				return false
			}
		})
	}

	wrap.Children(func() {
		if nativePullIndicator {
			return
		}

		// Hover refresh pill at the top edge.
		if !o.NoHover {
			ui.Show(func() bool {
				return hover.Get() && !isDisabled() && !isRefreshing() && pullDist.Get() <= 0.5
			}, func() {
				host := ui.Box().Style(s.Of(
					s.Position(s.Absolute), s.Top(actionTop), s.Left(0), s.Right(0),
					s.Align(s.Center), s.Justify(s.Center), s.ZIndex(zIndex),
					refreshPillMotion,
					s.Enter(s.Opacity(0), s.Y(-8), s.Scale(0.94)),
					s.Exit(s.Opacity(0), s.Y(-8), s.Scale(0.94)),
				)).PassThrough(true)
				host.Children(func() {
					PillButton(label, RefreshIcon, ButtonOptions{OnClick: trigger})
				})
			})
		}

		// Trackpad / precision-scroll pull indicator disc.
		if !o.NoPull {
			ui.Show(func() bool {
				return !isDisabled() && !isRefreshing() && pullDist.Get() > 0.5
			}, func() {
				armed := func() bool { return pullDist.Get() >= threshold }
				top := func() float32 {
					base := leadingInset - refreshDiscSize
					if st.Y() > leadingInset {
						base = -refreshDiscSize
					}
					return base + pullDist.Get() + refreshEdgePadding
				}
				host := ui.Box().Style(s.Of(
					s.Position(s.Absolute), s.Top(top), s.Left(0), s.Right(0),
					s.Align(s.Center), s.Justify(s.Center), s.ZIndex(zIndex),
					refreshPillMotion,
					s.Enter(s.Opacity(0), s.Y(-10), s.Scale(0.85)),
					s.Exit(s.Opacity(0), s.Y(-10), s.Scale(0.85)),
				)).PassThrough(true)
				host.Children(func() {
					disc := ui.Box().Style(s.Of(
						s.Width(refreshDiscSize), s.Height(refreshDiscSize), s.Radius(refreshDiscSize/2),
						s.Background(FrameBg), s.Align(s.Center), s.Justify(s.Center),
						s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Spread: -6, Color: s.RGBA(0, 0, 0, 0.35)}),
						s.Scale(func() float32 {
							if armed() {
								return 1.08
							}
							return 1
						}),
						ui.Animate(&ui.Transition{
							Animation: ui.Animation{Duration: DurationFast, Ease: EaseOut},
							Pose:      true,
						}),
					))
					disc.Children(func() {
						RefreshIcon.Element(20).Style(s.Of(
							s.Width(20), s.Height(20),
							s.TextColor(Dim),
							s.When(armed, s.TextColor(Primary)),
							s.Dynamic(func() s.Attr {
								progress := min(pullDist.Get()/threshold, 1.25)
								return s.Rotate(progress * 270)
							}),
							ui.Animate(&ui.Transition{
								Animation: ui.Animation{Duration: DurationFast, Ease: EaseOut},
								Colors:    true,
							}),
						))
					})
				})
			})
		}

		// Active refreshing spinner disc (hidden on iOS/Android where the
		// native PullToRefresh indicator is already painted).
		ui.Show(func() bool {
			return !isDisabled() && isRefreshing()
		}, func() {
			host := ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Top(actionTop), s.Left(0), s.Right(0),
				s.Align(s.Center), s.Justify(s.Center), s.ZIndex(zIndex),
				refreshPillMotion,
				s.Enter(s.Opacity(0), s.Y(-8), s.Scale(0.88)),
				s.Exit(s.Opacity(0), s.Y(-8), s.Scale(0.88)),
			)).PassThrough(true)
			host.Children(func() {
				disc := ui.Box().Style(s.Of(
					s.Width(refreshDiscSize), s.Height(refreshDiscSize), s.Radius(refreshDiscSize/2),
					s.Background(FrameBg), s.Align(s.Center), s.Justify(s.Center),
					s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Spread: -6, Color: s.RGBA(0, 0, 0, 0.35)}),
				))
				disc.Children(func() {
					ProgressRing(ProgressRingOptions{
						Size:   20,
						Stroke: 2.5,
						Color:  Primary,
						Track:  s.Transparent,
						Value:  func() float32 { return -1 },
						Label:  label,
					})
				})
			})
		})
	})

	return wrap
}

// dampRefreshPull maps raw gesture travel past the top edge to the indicator's
// displayed offset: half-rate up to threshold (matching SwipeRefreshLayout),
// then smoothly rubber-banding past it.
func dampRefreshPull(raw, threshold float32) float32 {
	if raw <= 0 {
		return 0
	}
	linear := raw * 0.5
	if linear <= threshold {
		return linear
	}
	extra := linear - threshold
	cap := threshold * 0.55
	return threshold + cap*(1-1/(extra/cap+1))
}

func absF32(v float32) float32 {
	return float32(math.Abs(float64(v)))
}
