package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// Floating pill geometry and elevation, matching Solian's PillSurface.
const (
	PillSideGutter float32 = 12
	PillBarHeight  float32 = 56
	PillSplitSize  float32 = 48
)

// PillShadow is the crisp elevation shadow shared by floating IslandUI pills:
// light and airy (12% alpha) in light mode, clear without muddiness in dark.
var PillShadow = s.BoxShadow{
	Y:     4,
	Blur:  12,
	Color: s.LightDark(s.RGBA(0, 0, 0, 0.12), s.RGBA(0, 0, 0, 0.28)),
}

// PillSurfaceOptions configures a PillSurface.
type PillSurfaceOptions struct {
	// Radius is the corner radius of the surface; RadiusCapsule when zero.
	Radius float32
	// Background overrides FrameBg when non-zero.
	Background s.Color
	// PaddingY and PaddingX set the inner inset around content.
	PaddingY float32
	PaddingX float32
	// Surfaced controls whether the tonal fill and elevation shadow are shown.
	// When nil, the pill is always surfaced. When provided, geometry stays
	// fixed while fill and shadow animate via HeaderMotion.
	Surfaced func() bool
	// Loading laps an OutlineSpinner around the capsule's outline while true.
	Loading func() bool
	// LoadingLabel names the outline spinner for assistive technology.
	LoadingLabel string
	// Highlight draws a 1.5 DIP Primary rim around the surface while true
	// (e.g. during drag-over).
	Highlight func() bool
}

// PillSurface is IslandUI's floating capsule or rounded surface: fixed
// geometry, tonal surface fill, subtle elevation shadow, and an optional
// OutlineSpinner lapping the capsule's own edge while loading.
func PillSurface(o PillSurfaceOptions, content func()) ui.Element {
	radius := o.Radius
	if radius <= 0 {
		radius = RadiusCapsule
	}
	bg := o.Background
	if bg == (s.Color{}) {
		bg = FrameBg
	}

	base := []s.Attr{
		s.Radius(radius),
		s.Font(FontSans),
		s.TextColor(BaseContent),
		HeaderMotion,
	}
	if o.PaddingY > 0 || o.PaddingX > 0 {
		base = append(base, s.Padding(o.PaddingY, o.PaddingX))
	}
	var dyn []s.Attr
	if o.Surfaced != nil {
		base = append(base, s.Background(s.Transparent))
		dyn = append(dyn, s.When(o.Surfaced, s.Background(bg), s.Shadow(PillShadow)))
	} else {
		base = append(base, s.Background(bg), s.Shadow(PillShadow))
	}
	if o.Highlight != nil {
		base = append(base, s.BorderWidth(1.5), s.BorderColor(s.Transparent))
		dyn = append(dyn, s.When(o.Highlight, s.BorderColor(Primary)))
	}

	el := ui.Box().BaseStyle(s.Of(base...))
	if len(dyn) > 0 {
		el.Style(s.Of(dyn...))
	}
	el.Children(func() {
		if content != nil {
			content()
		}
		if o.Loading != nil {
			ui.Show(o.Loading, func() {
				ring := OutlineSpinner(OutlineSpinnerOptions{
					Radius: radius,
					Label:  o.LoadingLabel,
				})
				ring.Style(s.Of(
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
					s.ZIndex(1),
					HeaderMotion,
					s.Enter(s.Opacity(0)),
					s.Exit(s.Opacity(0)),
				))
			})
		}
	})
	return el
}

// PillBarOptions configures a PillBar.
type PillBarOptions struct {
	// Height overrides PillBarHeight (56) when positive.
	Height float32
	// Surfaced controls whether the bar shows its pill fill and shadow.
	// When nil, the bar is always surfaced.
	Surfaced func() bool
	// Loading laps an OutlineSpinner around the bar while true.
	Loading      func() bool
	LoadingLabel string
}

// PillBar is a full-width floating header capsule with horizontal inset wide
// enough that leading and trailing controls clear the curved end-caps.
func PillBar(o PillBarOptions, content func()) ui.Element {
	h := o.Height
	if h <= 0 {
		h = PillBarHeight
	}
	el := PillSurface(PillSurfaceOptions{
		Radius:       RadiusCapsule,
		Surfaced:     o.Surfaced,
		Loading:      o.Loading,
		LoadingLabel: o.LoadingLabel,
	}, func() {
		ui.Row().Style(s.Of(
			s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(h),
			s.Padding(0, 14), s.Gap(10), s.Align(s.Center),
		)).Children(func() {
			if content != nil {
				content()
			}
		})
	})
	el.Style(s.Of(s.Width(s.Fill)))
	return el
}

// PillSplitBarOptions configures a PillSplitBar.
type PillSplitBarOptions struct {
	// Leading renders an optional leading control (e.g. a circular nav button)
	// outside the content capsule.
	Leading func()
	// Trailing renders an optional action pinned to the trailing edge in its
	// own circular/capsule surface.
	Trailing func()
	// Surfaced controls whether the split surfaces show their fill and shadow.
	// When nil, they are always surfaced.
	Surfaced func() bool
	// Loading laps an OutlineSpinner around the middle content capsule.
	Loading      func() bool
	LoadingLabel string
}

// PillSplitBar is IslandUI's split floating header: an optional leading circle,
// a content-hugging middle capsule (with optional outline spinner), and an
// optional trailing action pinned to the far edge.
func PillSplitBar(o PillSplitBarOptions, content func()) ui.Element {
	bar := ui.Row().BaseStyle(s.Of(
		s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(PillSplitSize),
		s.Align(s.Center), s.Gap(6),
	))
	bar.Children(func() {
		if o.Leading != nil {
			o.Leading()
		}
		mid := PillSurface(PillSurfaceOptions{
			Radius:       RadiusCapsule,
			Surfaced:     o.Surfaced,
			Loading:      o.Loading,
			LoadingLabel: o.LoadingLabel,
		}, func() {
			ui.Row().Style(s.Of(
				s.Direction(s.Horizontal), s.Height(PillSplitSize), s.Align(s.Center),
			)).Children(func() {
				if content != nil {
					content()
				}
			})
		})
		mid.Style(s.Of(s.Width(s.Fit), s.NoShrink(true)))

		ui.Box().Style(s.Of(s.Grow(1)))

		if o.Trailing != nil {
			o.Trailing()
		}
	})
	return bar
}
