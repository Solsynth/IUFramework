package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// Floating pill geometry and elevation, matching Solian's PillSurface.
const (
	PillSideGutter float32 = 12
	PillBarHeight  float32 = 60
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
	// Highlight is retained for compatibility; surfaces stay borderless.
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
	// Height overrides PillBarHeight (60) when positive.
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

// PillHeaderOptions configures a PillHeader.
type PillHeaderOptions struct {
	// Title is the page title shown in the middle capsule.
	Title string
	// Icon sits before the title when it is not the zero Icon.
	Icon Icon
	// Content fills the middle capsule instead of Title and Icon, for
	// headers whose identity needs a subtitle, status or avatar. It is laid
	// out in the 48 DIP capsule and should fill its height.
	Content func()
	// Leading renders the control inside the standalone leading circle (see
	// PillNavButton); nil omits the circle.
	Leading func()
	// ShowLeading reports whether the leading circle is shown; nil keeps it
	// shown whenever Leading is set.
	ShowLeading func() bool
	// Trailing renders actions inside the trailing capsule; nil omits it.
	Trailing func()
	// Surfaced controls whether the capsules show their fill and shadow;
	// nil keeps them always surfaced.
	Surfaced func() bool
	// Floating pins the header over scrolling content instead of taking its
	// band in the layout.
	Floating bool
}

// PillHeader is IslandUI's split floating page header: a standalone leading
// circle, a content-hugging title capsule and a trailing action capsule,
// instead of one full-width bar. The band is HeaderHeight (64 DIP): a 12 DIP
// top gutter, the 48 DIP capsules and their 4 DIP foot, matching Solian's
// split pill header. Geometry stays fixed; Surfaced morphs the surfaces
// between flat and elevated by fill and shadow alone.
func PillHeader(o PillHeaderOptions) ui.Element {
	band := ui.Box().Style(s.Of(
		s.Height(HeaderHeight),
		s.Padding(PillSideGutter, PillSideGutter, 4, PillSideGutter),
	))
	if o.Floating {
		band.Style(s.Of(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.ZIndex(40),
		))
		band.PassThrough(true)
	} else {
		band.Style(s.Of(s.Width(s.Fill), s.NoShrink(true)))
	}
	band.Children(func() {
		row := ui.Row().Style(s.Of(
			s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Gap(4),
		))
		row.Children(func() {
			if o.Leading != nil {
				show := o.ShowLeading
				if show == nil {
					show = func() bool { return true }
				}
				ui.Show(show, func() {
					circle := PillSurface(PillSurfaceOptions{
						Radius:   RadiusCapsule,
						Surfaced: o.Surfaced,
					}, func() {
						ui.Row().Style(s.Of(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
							s.Width(PillSplitSize), s.Height(PillSplitSize),
						)).Children(o.Leading)
					})
					circle.Style(s.Of(
						s.Width(PillSplitSize), s.Height(PillSplitSize), s.NoShrink(true),
						s.Enter(s.Opacity(0), s.Scale(0.9)),
						s.Exit(s.Opacity(0), s.Scale(0.9)),
					))
				})
			}

			title := PillSurface(PillSurfaceOptions{
				Radius:   RadiusCapsule,
				Surfaced: o.Surfaced,
			}, func() {
				if o.Content != nil {
					o.Content()
					return
				}
				ui.Row().Style(s.Of(
					s.Direction(s.Horizontal), s.Height(PillSplitSize),
					s.Align(s.Center), s.Gap(8), s.Padding(0, 16),
				)).Children(func() {
					if !o.Icon.empty() {
						o.Icon.Element(20).Style(s.Of(
							s.Width(20), s.Height(20), s.NoShrink(true), s.TextColor(BaseContent),
						))
					}
					ui.Text(o.Title).Style(s.Of(
						s.Font(FontSans), s.FontSize(16), s.FontWeight(s.Semibold),
						s.LineHeight(1.2), s.LetterSpacing(-0.1),
						s.TextColor(BaseContent), s.SingleLine(true), s.MinWidth(0),
					))
				})
			})
			title.Style(s.Of(s.Width(s.Fit), s.Height(PillSplitSize), s.MinWidth(0)))

			ui.Box().Style(s.Of(s.Grow(1)))

			if o.Trailing != nil {
				trailing := PillSurface(PillSurfaceOptions{
					Radius:   RadiusCapsule,
					Surfaced: o.Surfaced,
				}, func() {
					ui.Row().Style(s.Of(
						s.Direction(s.Horizontal), s.Height(PillSplitSize),
						s.Align(s.Center), s.Gap(2), s.Padding(0, 4),
					)).Children(o.Trailing)
				})
				trailing.Style(s.Of(s.NoShrink(true)))
			}
		})
	})
	return band
}

// PillNavButton is the icon control filling a PillHeader's leading circle.
func PillNavButton(label string, icon Icon, onClick func()) ui.Element {
	btn := ui.ButtonBase().Label(label).Tooltip(label).
		TooltipPlacement(ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 6}).
		Style(s.Of(
			s.Width(s.Fill), s.Height(s.Fill), s.Radius(RadiusCapsule),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.Transparent), s.TextColor(BaseContent),
			s.Hover(s.Background(PillBg)),
			s.Pressed(s.Background(Base300)),
			ButtonMotion,
		))
	if onClick != nil {
		btn.OnClick(onClick)
	}
	btn.Children(func() {
		icon.Element(22).Style(s.Of(s.Width(22), s.Height(22), s.TextColor(BaseContent)))
	})
	return btn
}

// PillHeaderAction is an icon action sized for a PillHeader's trailing
// capsule.
func PillHeaderAction(label string, icon Icon, onClick func()) ui.Element {
	btn := ui.ButtonBase().Label(label).Tooltip(label).
		TooltipPlacement(ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 6}).
		Style(s.Of(
			s.Width(40), s.Height(40), s.NoShrink(true), s.Radius(20),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.Transparent), s.TextColor(BaseContent),
			s.Hover(s.Background(PillBg)),
			s.Pressed(s.Background(Base300)),
			ButtonMotion,
		))
	if onClick != nil {
		btn.OnClick(onClick)
	}
	btn.Children(func() {
		icon.Element(21).Style(s.Of(s.Width(21), s.Height(21), s.TextColor(BaseContent)))
	})
	return btn
}
