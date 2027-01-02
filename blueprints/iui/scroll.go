package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// FadeEdgesOptions configures a FadeEdges edge fade.
type FadeEdgesOptions struct {
	// State tracks the scroll container the fades follow. When nil, one is
	// made for the fades alone.
	State *ui.ScrollState
	// Extent is how far into the viewport each fade reaches, 28 DIPs when
	// zero. A negative extent disables the fades and returns scroll as is.
	Extent float32
	// Color is what the edge fades to; the theme's Background when unset,
	// which is the page panel's tone.
	Color s.Color
	// Horizontal fades the left and right edges of a horizontally
	// scrolling row instead of the top and bottom of a vertical one.
	Horizontal bool
}

// FadeEdges wraps a scrollable element (a ui.List, ui.ScrollView, or a Row
// with Overflow ScrollX) and softens its leading and trailing edges while
// there is content to scroll past them, as IslandUI's ScrollEdgeFade does:
// an edge only shows while the container can still travel that way.
//
// The scrollable is bound to opts.State and fills the wrapper, which takes
// the size its parent gives it; style the returned element to size or grow
// it, as Style(Grow(1), MinHeight(0)) for a feed in a column.
func FadeEdges(scroll ui.Element, opts ...FadeEdgesOptions) ui.Element {
	o := FadeEdgesOptions{Extent: 28}
	if len(opts) > 0 {
		o = opts[0]
		if o.Extent == 0 {
			o.Extent = 28
		}
	}
	if o.Extent < 0 {
		return scroll
	}
	st := o.State
	if st == nil {
		st = ui.NewScrollState()
	}
	scroll.TrackScroll(st)
	if o.Horizontal {
		scroll.Style(s.Of(s.Width(s.Fill), s.MinWidth(0)))
	} else {
		scroll.Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)))
	}
	color := o.Color
	if !color.IsSet() {
		color = s.Palette.Background
	}

	wrap := ui.Box().Style(s.Of(s.Width(s.Fill), s.MinWidth(0)))
	if !o.Horizontal {
		wrap.Style(s.Of(s.Height(s.Fill), s.MinHeight(0)))
	}
	if !scroll.ReparentTo(wrap) {
		return scroll
	}
	var start, end ui.Element
	wrap.Children(func() {
		start = fadeLayer(o.Horizontal, true, o.Extent, color)
		start.Style(s.Opacity(func() float32 {
			if fadeCanScroll(st, o.Horizontal, true) {
				return 1
			}
			return 0
		}))
		end = fadeLayer(o.Horizontal, false, o.Extent, color)
		end.Style(s.Opacity(func() float32 {
			if fadeCanScroll(st, o.Horizontal, false) {
				return 1
			}
			return 0
		}))
	})
	if !o.Horizontal {
		// The fades cover the window's edges while the scrollable goes on
		// under the safe-area insets there.
		scroll.FollowScrollInsets(start, end)
	}
	return wrap
}

func fadeCanScroll(st *ui.ScrollState, horizontal, start bool) bool {
	if horizontal {
		if start {
			return st.X() > 0.5
		}
		return st.MaxX()-st.X() > 0.5
	}
	if start {
		return st.Y() > 0.5
	}
	return st.MaxY()-st.Y() > 0.5
}

// fadeLayer is one edge of a fade: a gradient from the fade color at the
// scrollable's edge to transparent inward, taking no input.
func fadeLayer(horizontal, start bool, extent float32, color s.Color) ui.Element {
	grad := ui.LinearGradient{Angle: 180}
	if horizontal {
		grad.Angle = 90
	}
	if start {
		grad.From, grad.To = color, s.Transparent
	} else {
		grad.From, grad.To = s.Transparent, color
	}
	el := ui.Box().Style(s.Of(
		s.Position(s.Absolute), ui.GradientFill(grad),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: DurationFast, Ease: EaseOut}, Opacity: true,
		}),
	)).Role(ui.RoleNone)
	if start {
		el.Label("Scroll fade start")
	} else {
		el.Label("Scroll fade end")
	}
	if horizontal {
		el.Style(s.Of(s.Top(0), s.Bottom(0), s.Width(extent)))
		if start {
			el.Style(s.Left(0))
		} else {
			el.Style(s.Right(0))
		}
	} else {
		el.Style(s.Of(s.Left(0), s.Right(0), s.Height(extent)))
		if start {
			el.Style(s.Top(0))
		} else {
			el.Style(s.Bottom(0))
		}
	}
	el.PassThrough(true)
	return el
}

// ScrollOptions configures a ScrollView.
type ScrollOptions struct {
	State *ui.ScrollState
	// Extent is the fade reach in DIPs, 28 when zero; negative disables it.
	Extent float32
	Color  s.Color
}

// ScrollView is ui.ScrollView with the IslandUI edge fades: its content
// fades at the top and bottom edges while more lies beyond them. It fills
// the room its parent leaves, as a shell page's scrolling area does.
//
// For long collections or image-heavy feeds, prefer VirtualScrollView so
// off-screen rows are unmounted and their images are not loaded until scrolled
// into view.
func ScrollView(o ScrollOptions, content func()) ui.Element {
	sv := ui.ScrollView()
	if content != nil {
		sv.Children(content)
	}
	w := FadeEdges(sv, FadeEdgesOptions{State: o.State, Extent: o.Extent, Color: o.Color})
	w.Style(s.Of(s.Grow(1), s.MinHeight(0), s.MinWidth(0)))
	return w
}

// VirtualScrollOptions configures a VirtualScrollView.
type VirtualScrollOptions[T any, K comparable] struct {
	ScrollOptions
	// Gap is the vertical space between rows in DIPs.
	Gap float32
	// Padding insets the scrolling content.
	Padding s.Attr
	// RowHeight fixes every row's height for O(1) layout on very large lists.
	// Leave 0 for variable-height measured rows.
	RowHeight float32
	// NearEnd triggers EndReached when within this many rows of the bottom.
	NearEnd int
	// EndReached is called when the user scrolls near the end of the list.
	EndReached func(count int)
	// Label names the list for assistive technology.
	Label string
	// HideScrollbar hides the vertical scrollbar when edge fades suffice.
	HideScrollbar bool
	// Overscan sets how many rows beyond each edge remain mounted.
	Overscan int
}

// VirtualScrollView wraps a virtualized ui.List with IslandUI edge fades and
// ScrollOptions, mounting only visible rows (plus overscan) so large feeds,
// directories, and image grids stay fast and bounded in memory.
func VirtualScrollView[T any, K comparable, V ui.ListValue[T]](
	items V,
	key func(T) K,
	row func(item T, r ui.ListRow),
	opts ...VirtualScrollOptions[T, K],
) (ui.Element, *ui.ListElement[T, K]) {
	var o VirtualScrollOptions[T, K]
	if len(opts) > 0 {
		o = opts[0]
	}
	list := ui.List(items, key, row)
	listStyle := s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.MinWidth(0))
	if o.Gap > 0 {
		listStyle = s.Of(listStyle, s.Gap(o.Gap))
	}
	list.Style(listStyle)
	if o.Padding != (s.Attr{}) {
		list.Style(o.Padding)
	}
	if o.RowHeight > 0 {
		list.RowHeight(o.RowHeight)
	}
	if o.NearEnd > 0 {
		list.NearEnd(o.NearEnd)
	}
	if o.EndReached != nil {
		list.EndReached(o.EndReached)
	}
	if o.Label != "" {
		list.Label(o.Label)
	}
	if o.HideScrollbar {
		list.Element.Scrollbars(ui.ScrollbarHidden)
	}
	if o.Overscan > 0 {
		list.Overscan(o.Overscan)
	}
	w := FadeEdges(list.Element, FadeEdgesOptions{
		State:  o.State,
		Extent: o.Extent,
		Color:  o.Color,
	})
	w.Style(s.Of(s.Grow(1), s.MinHeight(0), s.MinWidth(0)))
	return w, list
}

// HScrollOptions configures an HScroll.
type HScrollOptions struct {
	State *ui.ScrollState
	// Extent is how far the left and right fades reach, 28 DIPs when zero.
	Extent float32
	Color  s.Color
	// Gap is the space between items, 12 DIPs when zero.
	Gap float32
	// PaddingX and PaddingY inset the row's content.
	PaddingX, PaddingY float32
	// Align places the row's items across its direction (top, middle,
	// bottom). Center when zero, matching ui.Row.
	Align s.Alignment
	// Step is how far a chevron button scrolls, 260 DIPs when zero.
	Step float32
	// NoScrollButtons hides the hover chevrons and leaves the fades alone.
	NoScrollButtons bool
	// Scrollbars leaves the row's horizontal scrollbar in its auto mode
	// (shown on scroll and over its area); hidden by default, as the edge
	// fade and hover chevrons are its scroll affordance.
	Scrollbars bool
	// PrevLabel and NextLabel name the chevrons for assistive technology.
	PrevLabel, NextLabel string
	Content              func()
}

// HScroll is a horizontally scrolling row with the IslandUI edge fades and,
// on pointer devices, a circular chevron button that appears when the
// pointer rests near an edge that still has content beyond it. Clicking it
// glides one step that way.
func HScroll(o HScrollOptions) ui.Element {
	st := o.State
	if st == nil {
		st = ui.NewScrollState()
	}
	extent := o.Extent
	if extent == 0 {
		extent = 28
	}
	gap := o.Gap
	if gap == 0 {
		gap = 12
	}
	step := o.Step
	if step <= 0 {
		step = 260
	}
	color := o.Color
	if !color.IsSet() {
		color = s.Palette.Background
	}
	prevLabel := o.PrevLabel
	if prevLabel == "" {
		prevLabel = "Scroll back"
	}
	nextLabel := o.NextLabel
	if nextLabel == "" {
		nextLabel = "Scroll forward"
	}

	leftHover, rightHover := ui.NewSignal(false), ui.NewSignal(false)
	var host ui.Element
	wrap := ui.Box().Style(s.Of(s.Width(s.Fill), s.MinWidth(0)))
	wrap.Ref(&host)
	if !o.NoScrollButtons {
		wrap.OnHover(func(in bool) {
			if !in {
				leftHover.Set(false)
				rightHover.Set(false)
			}
		})
		wrap.OnPointerMove(func(x, y float32) {
			w := host.Bounds().W
			leftHover.Set(x <= 84)
			rightHover.Set(x >= w-84)
		})
	}
	wrap.Children(func() {
		row := ui.Row().Style(s.Of(
			s.Direction(s.Horizontal), s.Width(s.Fill), s.MinWidth(0),
			s.Overflow(s.ScrollX), s.Gap(gap), s.Padding(o.PaddingY, o.PaddingX),
		))
		if o.Align != 0 {
			row.Style(s.Of(s.Align(o.Align)))
		}
		row.TrackScroll(st)
		if !o.Scrollbars {
			row.Scrollbars(ui.ScrollbarHidden)
		}
		row.Children(func() {
			if o.Content != nil {
				o.Content()
			}
		})
		left := fadeLayer(true, true, extent, color)
		left.Style(s.Opacity(func() float32 {
			if st.X() > 0.5 {
				return 1
			}
			return 0
		}))
		right := fadeLayer(true, false, extent, color)
		right.Style(s.Opacity(func() float32 {
			if st.MaxX()-st.X() > 0.5 {
				return 1
			}
			return 0
		}))
		if o.NoScrollButtons {
			return
		}
		edgeButton := func(label string, icon Icon, atEnd bool, dir float32, show func() bool) {
			box := ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(54),
				s.Align(s.Center), s.Justify(s.Center), s.ZIndex(2),
			)).PassThrough(true)
			if atEnd {
				box.Style(s.Right(0))
			} else {
				box.Style(s.Left(0))
			}
			box.Children(func() {
				ui.Show(show, func() {
					btn := ui.ButtonBase().Label(label).Tooltip(label).Style(s.Of(
						s.Width(32), s.Height(32), s.NoShrink(true), s.Radius(16),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(FrameBg), s.TextColor(BaseContent),
						s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Spread: -4, Color: s.RGBA(0, 0, 0, 0.35)}),
						s.Hover(s.Background(PillBg), s.TextColor(BaseContent)),
						s.Pressed(s.Background(Base300)),
						buttonMotion,
						s.Enter(s.Opacity(0), s.Scale(0.86)),
						s.Exit(s.Opacity(0), s.Scale(0.86)),
						ui.Animate(&ui.Transition{
							Animation:    ui.Animation{Duration: DurationBase, Ease: EaseOut},
							Opacity:      true,
							Pose:         true,
							Colors:       true,
							Radius:       true,
							Shadow:       true,
							ExitDuration: DurationFast,
							ExitEase:     EaseIn,
						}),
					))
					addRipple(btn, 16, BaseContent, ripplePressed)
					btn.OnClick(func() {
						cur := st.X()
						target := cur + dir*step
						if max := st.MaxX(); target > max {
							target = max
						}
						if target < 0 {
							target = 0
						}
						if target != cur {
							st.ScrollTo(target, 0, ui.Smooth)
						}
					})
					btn.Children(func() {
						icon.Element(17).Style(s.TextColor(BaseContent))
					})
				})
			})
		}
		edgeButton(prevLabel, ChevronLeftIcon, false, -1, func() bool {
			return leftHover.Get() && st.X() > 0.5
		})
		edgeButton(nextLabel, ChevronRightIcon, true, 1, func() bool {
			return rightHover.Get() && st.MaxX()-st.X() > 0.5
		})
	})
	return wrap
}
