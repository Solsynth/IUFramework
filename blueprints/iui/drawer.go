package iui

import (
	"strconv"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// DrawerWidth is Material 3's standard modal navigation drawer width, matching
// Flutter's Drawer default (304 DIP).
const DrawerWidth float32 = 304

// DrawerRadius is the inner-edge corner radius of a Material 3 navigation
// drawer, matching Solian's DrawerThemeData (SolRadius.xl = 24 DIP).
const DrawerRadius float32 = 24

// DrawerSide chooses which horizontal edge a Drawer slides in from.
type DrawerSide uint8

const (
	// DrawerStart anchors the drawer to the leading (left) edge.
	DrawerStart DrawerSide = iota
	// DrawerEnd anchors the drawer to the trailing (right) edge.
	DrawerEnd
)

// DrawerOptions configures a Drawer or NavigationDrawer.
type DrawerOptions struct {
	// Label is the accessible name of the drawer panel. Defaults to "Navigation".
	Label string
	// Side selects the leading (DrawerStart, default) or trailing (DrawerEnd) edge.
	Side DrawerSide
	// Width overrides the default DrawerWidth (304 DIP). On narrow windows the
	// drawer always leaves at least 56 DIP of scrim visible so it can be dismissed
	// by tapping outside.
	Width float32
	// Header renders optional content at the top of the drawer's scroll view,
	// above the body or destinations (for example an account banner card).
	Header func()
	// Footer renders optional content pinned to the bottom of the drawer.
	Footer func()
	// OnClose runs whenever the drawer transitions from open to closed
	// (via backdrop tap, Escape, destination selection, or signal change).
	OnClose func()
	// KeepOpenOnSelect keeps a NavigationDrawer open after a destination is
	// clicked. By default selecting a destination dismisses the drawer.
	KeepOpenOnSelect bool
}

// Drawer presents a Material 3 modal drawer over a dimmed scrim using
// ui.DialogBase. It slides in from the start (or end) edge with rounded inner
// corners on Base200 (surfaceContainerLow), respects safe-area insets, and
// dismisses on backdrop click or Escape while blocking clicks underneath.
func Drawer(open *ui.Signal[bool], o DrawerOptions, body func()) {
	targetW := o.Width
	if targetW <= 0 {
		targetW = DrawerWidth
	}
	label := o.Label
	if label == "" {
		label = "Navigation"
	}
	if o.OnClose != nil {
		ui.Watch(open.Get, func(now, prev bool) {
			if prev && !now {
				o.OnClose()
			}
		})
	}

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		c := ui.Current()
		safe := c.SafeArea()
		titleBar := c.TitleBar()
		justify := s.Start
		radius := s.Radius(0, DrawerRadius, DrawerRadius, 0)
		shadowX := float32(8)
		offscreenX := -targetW
		if o.Side == DrawerEnd {
			justify = s.End
			radius = s.Radius(DrawerRadius, 0, 0, DrawerRadius)
			shadowX = -8
			offscreenX = targetW
		}

		// edgeInset is the horizontal safe-area cutout on the edge the drawer
		// is anchored to (e.g. a phone's landscape notch). Adding it to the
		// drawer's width preserves the full content width inside the inset.
		edgeInset := func() float32 {
			in := safe.Get()
			if o.Side == DrawerEnd {
				return in.Right
			}
			return in.Left
		}
		topInset := func() float32 {
			in := safe.Get()
			tb := titleBar.Get()
			return max(in.Top, max(tb.Height, tb.Bottom))
		}

		backdrop.Style(
			s.Direction(s.Horizontal),
			s.Align(s.Stretch),
			s.Justify(justify),
			s.Padding(0),
			s.Background(s.RGBA(0, 0, 0, 0.45)),
		)

		panel.Style(s.Of(
			s.Direction(s.Vertical),
			s.Width(func() float32 {
				w := targetW + edgeInset()
				winW := c.Size().Get().Width
				if winW > 0 && winW-56 < w {
					if winW <= 56 {
						return winW
					}
					return winW - 56
				}
				return w
			}),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr {
				top := topInset()
				in := safe.Get()
				var left, right float32
				if o.Side == DrawerEnd {
					right = in.Right
				} else {
					left = in.Left
				}
				return s.Padding(top, right, 0, left)
			}),
			radius,
			s.Overflow(s.Clip),
			s.Background(Base200),
			s.TextColor(BaseContent),
			s.Font(FontSans),
			s.Shadow(s.BoxShadow{X: shadowX, Blur: 28, Spread: -8, Color: s.RGBA(0, 0, 0, 0.35)}),
			DrawerMotion,
			s.Enter(s.X(offscreenX)),
			s.Exit(s.X(offscreenX)),
		)).Label(label)

		panel.Children(func() {
			sv := ScrollView(ScrollOptions{Extent: 16, Color: Base200}, func() {
				ui.Column().Style(s.Of(
					s.Width(s.Fill),
					s.Dynamic(func() s.Attr {
						bottom := safe.Get().Bottom
						if o.Footer != nil {
							bottom = 0
						}
						return s.Padding(0, 0, bottom+12, 0)
					}),
				)).Children(func() {
					if o.Header != nil {
						o.Header()
					}
					if body != nil {
						body()
					}
				})
			})
			sv.Style(s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)))

			if o.Footer != nil {
				ui.Column().Style(s.Of(
					s.Width(s.Fill), s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						return s.Padding(8, 12, safe.Get().Bottom+12, 12)
					}),
				)).Children(o.Footer)
			}
		})
	})
}

// NavigationDrawer presents a Material 3 modal navigation drawer populated by
// items (evaluated reactively while open so active highlights and unread badges
// stay live). Selecting a destination closes the drawer unless
// KeepOpenOnSelect is set.
func NavigationDrawer(open *ui.Signal[bool], items func() []RailItem, onSelect func(RailItem), opts ...DrawerOptions) {
	var o DrawerOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	Drawer(open, o, func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill), s.Padding(4, 12, 4, 12), s.Gap(2),
		)).Children(func() {
			ui.Dynamic(func() {
				if items == nil {
					return
				}
				for _, item := range items() {
					it := item
					DrawerDestination(it, func(selected RailItem) {
						if !o.KeepOpenOnSelect {
							open.Set(false)
						}
						if onSelect != nil {
							onSelect(selected)
						}
					})
				}
			})
		})
	})
}

// DrawerDestination renders one Material 3 navigation drawer destination:
// a 56 DIP full-capsule row with a 24 DIP leading icon (outlined inactive,
// filled active), single-line label, optional trailing unread badge, and
// SecondaryContainer active indicator.
func DrawerDestination(it RailItem, onSelect func(RailItem)) ui.Element {
	row := ui.ButtonBase().Label(it.Label).Style(s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start),
		s.Width(s.Fill), s.Height(56), s.NoShrink(true),
		s.Padding(0, 24, 0, 16), s.Gap(12),
		s.Radius(RadiusCapsule),
		s.Background(s.Transparent), s.TextColor(Dim),
		s.Font(FontSans), s.FontSize(14), s.FontWeight(s.Medium),
		s.Hover(s.Background(BaseContent.Alpha(0.08)), s.TextColor(BaseContent)),
		s.Pressed(s.Background(BaseContent.Alpha(0.12))),
		s.When(it.Active,
			s.Background(SecondaryContainer),
			s.TextColor(SecondaryContainerContent),
			s.FontWeight(s.Semibold),
		),
		ButtonMotion,
	))
	addRipple(row, RadiusCapsule, BaseContent, ripplePressed)
	if onSelect != nil {
		row.OnClick(func() { onSelect(it) })
	}
	row.Children(func() {
		icon := it.Icon
		if it.Active && !it.ActiveIcon.empty() {
			icon = it.ActiveIcon
		}
		if it.Custom != nil || !icon.empty() {
			iconBox := ui.Box().Style(s.Of(
				s.Width(24), s.Height(24), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center),
			))
			iconBox.Children(func() {
				switch {
				case it.Custom != nil:
					it.Custom(it.Active)
				case !icon.empty():
					color := Dim
					if it.Active {
						color = SecondaryContainerContent
					}
					icon.Element(24).Style(s.TextColor(color))
				}
			})
		}
		ui.Text(it.Label).Style(s.Of(
			s.Grow(1), s.MinWidth(0), s.SingleLine(true),
		))
		if it.Badge > 0 {
			badge := ui.Box().Style(s.Of(
				s.MinWidth(20), s.Height(20), s.NoShrink(true),
				s.Padding(0, 6), s.Radius(10),
				s.Background(Error), s.TextColor(ErrorContent),
				s.Align(s.Center), s.Justify(s.Center),
				s.Font(FontSans), s.FontSize(11), s.FontWeight(s.Bold),
			)).Label(strconv.Itoa(it.Badge) + " unread")
			badge.Children(func() {
				ui.Text(strconv.Itoa(it.Badge))
			})
		}
	})
	return row
}

// DrawerSection renders a Material 3 drawer section headline above a group of
// destinations.
func DrawerSection(title string) ui.Element {
	return ui.Text(title).Style(s.Of(
		s.Width(s.Fill), s.Padding(16, 28, 8, 28),
		s.Font(FontSans), s.FontSize(12), s.FontWeight(s.Semibold),
		s.TextColor(Faint), s.SingleLine(true),
	))
}

// DrawerDivider renders a Material 3 horizontal divider between drawer sections.
func DrawerDivider() ui.Element {
	return ui.Box().Style(s.Of(
		s.Height(1), s.Margin(8, 28), s.Background(LineSoft), s.NoShrink(true),
	))
}
