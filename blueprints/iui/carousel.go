package iui

import (
	"math"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// CarouselOptions configures a Carousel.
type CarouselOptions struct {
	// State is the scroll state the strip tracks; nil makes one.
	State *ui.ScrollState
	// Gap is the space between cards, 8 DIPs when zero.
	Gap float32
	// Fraction is the share of the strip's width one card takes, 0.75 when
	// zero, so the next card peeks in from the right. A lone card ignores it
	// and takes the whole strip.
	Fraction float32
	// MaxItemWidth caps a card's width, 640 DIPs when zero. It only applies
	// when the strip holds several cards; a lone card takes the whole strip.
	MaxItemWidth float32
	// AspectRatio is the strip's width over height, 4/3 when zero.
	AspectRatio float32
	// MaxHeight caps the strip's height, 560 DIPs when zero.
	MaxHeight float32
	// Radius rounds the cards, RadiusInput when zero.
	Radius float32
	// Background fills each card until its picture shows.
	Background s.Color
	// FadeColor is what the left and right edge fades blend into; the
	// theme's Background when unset.
	FadeColor s.Color
	// PrevLabel and NextLabel name the hover chevrons for assistive technology.
	PrevLabel, NextLabel string
}

// Carousel is a horizontal strip of cards that snaps to each card as the user
// drags, flicks or rolls the wheel, as Solian's CarouselView: the cards take
// Fraction of the strip's width so the next one peeks at the right edge, and
// hovering near an edge that still has cards beyond shows a circular chevron
// that glides one card that way. A strip with a single card gives it the full
// width, ignoring Fraction and MaxItemWidth.
//
// card makes the content of card i; it fills the cell the Carousel gives it,
// which carries the radius, clip and background.
func Carousel(o CarouselOptions, count int, card func(i int) ui.Element) ui.Element {
	outer := ui.Box().Style(s.Of(s.Width(s.Fill), s.MinWidth(0)))
	if count <= 0 || card == nil {
		return outer
	}
	size := outer.Size()
	st := o.State
	if st == nil {
		st = ui.NewScrollState()
	}
	gap := o.Gap
	if gap <= 0 {
		gap = 8
	}
	fraction := o.Fraction
	if fraction <= 0 {
		fraction = 0.75
	}
	if fraction > 1 {
		fraction = 1
	}
	maxItem := o.MaxItemWidth
	if maxItem <= 0 {
		maxItem = 640
	}
	ratio := o.AspectRatio
	if ratio <= 0 {
		ratio = 4.0 / 3.0
	}
	maxHeight := o.MaxHeight
	if maxHeight <= 0 {
		maxHeight = 560
	}
	radius := o.Radius
	if radius <= 0 {
		radius = RadiusInput
	}
	// A card's width follows the strip's laid-out width; a percentage
	// width cannot resolve inside a horizontal scroll row, whose content
	// width is its cards'.
	itemWidth := func() float32 {
		w := size.Get().Width
		if w <= 0 {
			return 0
		}
		if count == 1 {
			return w
		}
		return float32(math.Min(float64(w*fraction), float64(maxItem)))
	}
	prevLabel := o.PrevLabel
	if prevLabel == "" {
		prevLabel = "Previous"
	}
	nextLabel := o.NextLabel
	if nextLabel == "" {
		nextLabel = "Next"
	}

	leftHover, rightHover := ui.NewSignal(false), ui.NewSignal(false)
	var host ui.Element
	wrap := ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)))
	wrap.Ref(&host)
	wrap.OnHover(func(in bool) {
		if !in {
			leftHover.Set(false)
			rightHover.Set(false)
		}
	})
	wrap.OnPointerMove(func(x, y float32) {
		w := host.Bounds().W
		leftHover.Set(x <= 72)
		rightHover.Set(x >= w-72)
	})
	wrap.Children(func() {
		row := ui.Row().Style(s.Of(
			s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
			s.Overflow(s.ScrollX), s.Gap(gap), s.Align(s.Stretch), s.Padding(0),
		)).ScrollSnap(s.SnapMandatory).TrackScroll(st)
		row.Scrollbars(ui.ScrollbarHidden)
		row.Children(func() {
			// Mount only slides near the viewport once the strip has a laid-out
			// width, so off-screen slides do not eagerly download images or
			// measure at width 0 (which makes netimage fall back to MaxSide).
			const overscan = 1
			shouldMount := func(i int) bool {
				item := itemWidth()
				if item <= 0 {
					return false
				}
				extent := item + gap
				w := size.Get().Width
				scrollX := st.X()
				first := int(math.Floor(float64(scrollX / extent)))
				last := int(math.Floor(float64((scrollX + w) / extent)))
				return i >= first-overscan && i <= last+overscan
			}
			for i := range count {
				idx := i
				cell := ui.Box().Style(s.Of(
					s.Width(func() float32 { return itemWidth() }), s.Height(s.Fill),
					s.NoShrink(true), s.SnapAlign(s.Start),
					s.Radius(radius), s.Overflow(s.Clip), s.Background(o.Background),
				))
				cell.Children(func() {
					ui.Show(func() bool { return shouldMount(idx) }, func() {
						card(idx)
					})
				})
			}
		})
		fadeColor := o.FadeColor
		if !fadeColor.IsSet() {
			fadeColor = s.Palette.Background
		}
		start := fadeLayer(true, true, 28, fadeColor)
		start.Style(s.Opacity(func() float32 {
			if st.X() > 0.5 {
				return 1
			}
			return 0
		}))
		end := fadeLayer(true, false, 28, fadeColor)
		end.Style(s.Opacity(func() float32 {
			if st.MaxX()-st.X() > 0.5 {
				return 1
			}
			return 0
		}))

		step := func(dir int) {
			item := itemWidth()
			if item <= 0 {
				return
			}
			extent := item + gap
			idx := int(math.Round(float64(st.X() / extent)))
			next := idx + dir
			if next < 0 {
				next = 0
			}
			if next > count-1 {
				next = count - 1
			}
			target := float32(next) * extent
			if maxX := st.MaxX(); target > maxX {
				target = maxX
			}
			if target < 0 {
				target = 0
			}
			if target != st.X() {
				st.ScrollTo(target, 0, ui.Smooth)
			}
		}
		edgeButton := func(label string, icon Icon, atEnd bool, dir int, show func() bool) {
			box := ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(60),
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
						s.Width(40), s.Height(40), s.NoShrink(true), s.Radius(20),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(MediaChromeBg), s.TextColor(MediaChromeFg),
						s.Hover(s.Background(s.RGBA(34, 34, 40, 0.90))),
						s.Pressed(s.Background(s.RGBA(54, 54, 62, 0.94))),
						s.Enter(s.Opacity(0), s.Scale(0.86)),
						s.Exit(s.Opacity(0), s.Scale(0.86)),
						buttonMotion,
					))
					addRipple(btn, 20, MediaChromeFg, ripplePressed)
					btn.OnClick(func() { step(dir) })
					btn.Children(func() {
						icon.Element(22).Style(s.TextColor(MediaChromeFg))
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

	outer.Style(s.Of(s.AspectRatio(ratio), s.MaxHeight(maxHeight)))
	outer.Children(func() { wrap.ReparentTo(outer) })
	return outer
}
