package iui

import (
	"math"
	"slices"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// OverlaySheetOptions configures a DraggableOverlaySheet.
type OverlaySheetOptions struct {
	// MinHeight is the collapsed height in DIPs; 26 when zero.
	MinHeight float32
	// InitialHeight is the height the sheet opens at.
	InitialHeight float32
	// MaxHeight is the tallest the sheet drags to; 400 when zero.
	MaxHeight float32
	// SnapHeights are the resting heights; MinHeight, InitialHeight and
	// MaxHeight when empty.
	SnapHeights []float32
	// HandleLabel names the drag strip for assistive technology.
	HandleLabel string
	// Background fills the sheet; Base200 when zero.
	Background s.Color
	// Body draws under the sheet, typically the page the sheet overlays.
	Body func()
	// Child draws the sheet content, shown while the sheet is not collapsed.
	Child func()
	// OnHeightChanged hears each target height change while dragging,
	// snapping or tapping the handle.
	OnHeightChanged func(float32)
}

// DraggableOverlaySheet is IslandUI's port of Solian's
// DraggableOverlaySheet: a bottom sheet floating over a body, dragged from
// its grab handle between MinHeight and MaxHeight and snapped to the
// nearest resting height when let go. Tapping the handle toggles between
// collapsed and the first expanded resting height. The height change is
// animated with IUF motion after a drag; dragging itself tracks the pointer
// frame by frame.
func DraggableOverlaySheet(o OverlaySheetOptions) ui.Element {
	if o.MaxHeight <= 0 {
		o.MaxHeight = 400
	}
	if o.MinHeight <= 0 {
		o.MinHeight = 26
	}
	if o.MaxHeight < o.MinHeight {
		o.MaxHeight = o.MinHeight
	}
	clamp := func(v float32) float32 {
		return max(o.MinHeight, min(v, o.MaxHeight))
	}
	if o.InitialHeight <= 0 {
		o.InitialHeight = clamp((o.MinHeight + o.MaxHeight) / 2)
	}
	initial := clamp(o.InitialHeight)

	rawSnaps := o.SnapHeights
	if len(rawSnaps) == 0 {
		rawSnaps = []float32{o.MinHeight, initial, o.MaxHeight}
	}
	snaps := make([]float32, 0, len(rawSnaps)+2)
	for _, h := range rawSnaps {
		snaps = append(snaps, clamp(h))
	}
	snaps = append(snaps, o.MinHeight, o.MaxHeight)
	slices.Sort(snaps)
	snaps = slices.Compact(snaps)

	nearest := func(v float32) float32 {
		best, dist := snaps[0], float32(math.Inf(1))
		for _, h := range snaps {
			if d := float32(math.Abs(float64(h - v))); d < dist {
				best, dist = h, d
			}
		}
		return best
	}

	bg := o.Background
	if bg == (s.Color{}) {
		bg = Base200
	}
	height := ui.NewAnimated(initial, ui.Animation{Duration: DurationBase, Ease: EaseOut})
	setHeight := func(v float32, animate bool) {
		v = clamp(v)
		if animate {
			height.Set(v)
		} else {
			height.Jump(v)
		}
		if o.OnHeightChanged != nil {
			o.OnHeightChanged(v)
		}
	}

	root := ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
	root.Children(func() {
		if o.Body != nil {
			body := ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
			body.Children(o.Body)
		}

		sheet := ui.Column().Style(s.Of(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
			s.Height(func() float32 { return height.Get() }),
			s.Background(bg), s.Radius(24, 24, 0, 0), s.Overflow(s.Clip),
			s.Shadow(s.BoxShadow{Y: -8, Blur: 30, Spread: -8, Color: s.RGBA(0, 0, 0, 0.42)}),
		))
		sheet.Children(func() {
			var (
				pressed     bool
				dragged     bool
				pressY      float32
				pressHeight float32
			)
			handle := ui.Box().Style(s.Of(
				s.Width(s.Fill), s.Height(26), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center),
			))
			if o.HandleLabel != "" {
				handle.Label(o.HandleLabel)
			}
			handle.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button != 0 {
						return
					}
					pressed, dragged = true, false
					pressY, pressHeight = ev.Window.Y, height.Peek()
					height.Stop()
				case ui.PointerMove:
					if !pressed {
						return
					}
					delta := pressY - ev.Window.Y
					if !dragged && math.Abs(float64(delta)) < 3 {
						return
					}
					dragged = true
					setHeight(pressHeight+delta, false)
				case ui.PointerRelease:
					if !pressed {
						return
					}
					pressed = false
					if dragged {
						dragged = false
						setHeight(nearest(height.Peek()), true)
						return
					}
					if height.Peek() <= o.MinHeight+4 && len(snaps) > 1 {
						setHeight(snaps[1], true)
					} else {
						setHeight(o.MinHeight, true)
					}
				case ui.PointerCancel:
					if pressed {
						pressed = false
						if dragged {
							dragged = false
							setHeight(nearest(height.Peek()), true)
						}
					}
				}
			})
			handle.Children(func() {
				ui.Box().Style(s.Of(
					s.Width(44), s.Height(5), s.Radius(RadiusCapsule),
					s.Background(Faint.Alpha(0.35)),
				))
			})

			if o.Child != nil {
				ui.Show(func() bool { return height.Get() > o.MinHeight+4 }, func() {
					content := ui.Box().Style(s.Of(
						s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip),
					))
					content.Children(o.Child)
				})
			}
		})
	})
	return root
}
