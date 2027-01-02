package iui

import (
	"strconv"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// PillStyle is a floating capsule over the page, for header controls once
// the page's content scrolls under them.
var PillStyle = s.Of(
	s.Radius(RadiusCapsule), s.Background(FrameBg),
	s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Spread: -6, Color: s.RGBA(0, 0, 0, 0.35)}),
)

// TitleBar is the window's custom title bar: a drag region with the centred
// window title. Use it in a window with iuf.TitleBarHidden and
// TitleBarHeight: int(iui.TitleBarHeight), over a background of FrameBg.
// Avoid iuf.TitleBarHiddenInset with this 32 px bar: its NSToolbar insets
// macOS traffic lights horizontally for a taller (~52 px) title bar.
func TitleBar(title string) ui.Element {
	bar := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.Height(TitleBarHeight), s.NoShrink(true),
		s.Background(FrameBg), s.Align(s.Center), s.Justify(s.Center),
		s.Font(FontSans),
	)).DragWindow()
	bar.Children(func() {
		ui.Text(title).Style(s.Of(
			s.Font(FontSans), s.FontSize(13.5), s.FontWeight(s.Regular),
			s.TextColor(BaseContent), s.NoWrap(true),
		))
	})
	return bar
}

// FrameOptions configures a Frame.
type FrameOptions struct {
	Title string
	// Wide reports whether the icon rail shows. When it is false the rail
	// folds to nothing and the page panel fills the window; a response to
	// the window's width. Nil keeps the rail shown.
	Wide func() bool
	// Rail makes the icon rail's content (a NavRail).
	Rail func()
	// Content makes the page panel's content; it fills the panel.
	Content func()
	// Background, when it returns a picture, paints it over the page
	// panel's surface behind Content: cropped to fill and drawn at 20%
	// opacity, as Solian's custom app background does. Pages over it keep
	// their own fills; leave their roots transparent for it to show.
	Background func() ui.ImageSource
}

// Frame is the Solian-style window frame: a custom title bar over an icon
// rail beside a rounded page panel. The rail folds away when Wide is false.
// On phones and in browsers there is no window chrome to sit under, so the
// title bar is left out, the page fills the top edge and its panel stays
// square to the display instead of rounding against a frame.
func Frame(o FrameOptions) ui.Element {
	wide := func() bool {
		if o.Wide == nil {
			return true
		}
		return o.Wide()
	}
	safe := ui.Current().SafeArea()
	// The page panel keeps its top corners rounded while letting a scroll
	// container that goes on under the bottom inset paint into it: the root
	// and the panel clip there with ClipInset, expanded downwards by the
	// inset instead of Overflow(Clip) cutting it off at the safe area.
	// A desktop window's title bar sits inside the top inset; never let the
	// page paint over it. Phones have no title bar, so their scroll content
	// goes on under the status bar and notch as well.
	insets := func() (top, bottom float32) {
		in := safe.Get()
		top, bottom = in.Top, in.Bottom
		if hasWindowChrome {
			top = 0
		}
		return top, bottom
	}
	root := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(FrameBg), s.TextColor(BaseContent), s.Font(FontSans),
	)).Style(s.Dynamic(func() s.Attr {
		top, bottom := insets()
		if wide() || (top <= 0 && bottom <= 0) {
			return s.Overflow(s.Clip)
		}
		return s.Of(
			s.Overflow(s.ClipX),
			s.ClipInset(s.Inset{Top: -(top + 0.01), Bottom: -(bottom + 0.01)}),
		)
	}))
	root.Children(func() {
		if hasWindowChrome {
			TitleBar(o.Title)
		}
		body := ui.Row().Style(s.Of(
			s.Direction(s.Horizontal), s.Width(s.Fill), s.Grow(1),
			s.MinHeight(0), s.MinWidth(0), s.Align(s.Stretch),
		))
		body.Children(func() {
			railWrap := ui.Box().Style(s.Of(
				s.NoShrink(true), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(FrameBg),
				s.Width(func() float32 {
					if wide() {
						return RailWidth
					}
					return 0
				}),
				shellMotion,
			))
			railWrap.Children(func() {
				if o.Rail != nil {
					o.Rail()
				}
			})
			panel := ui.Box().Style(s.Of(
				s.Grow(1), s.MinWidth(0), s.Height(s.Fill),
				s.Background(Base100),
				s.Dynamic(func() s.Attr {
					tl, tr, br, bl := panelCornerRadii(wide(), hasWindowChrome)
					if wide() {
						return s.Of(s.Radius(tl, tr, br, bl), s.Overflow(s.Clip))
					}
					edge := s.Radius(tl, tr, br, bl)
					top, bottom := insets()
					if top <= 0 && bottom <= 0 {
						return s.Of(edge, s.Overflow(s.Clip))
					}
					return s.Of(edge,
						s.Overflow(s.ClipX),
						s.ClipInset(s.Inset{
							Top:    -(top + 0.01),
							Bottom: -(bottom + 0.01),
							Radius: tl,
						}),
					)
				}),
				buttonMotion,
			))
			panel.Children(func() {
				if o.Background != nil {
					back := ui.Box().Style(s.Of(
						s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
					)).IgnoreInput(true).AccessHidden(true)
					back.Children(func() {
						ui.Image(func() ui.ImageSource { return o.Background() }).
							Fit(ui.Cover).
							Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Opacity(0.2)))
					})
				}
				if o.Content != nil {
					o.Content()
				}
			})
		})
	})
	return root
}

// panelCornerRadii returns the page panel's corner radii: the rail-side top
// corner rounds against the rail while it shows; in a narrow window with
// window chrome both top corners round against the frame. Phones and browsers
// have no frame around the page, so their panel stays square to the display.
func panelCornerRadii(wide, chrome bool) (tl, tr, br, bl float32) {
	if wide {
		return PageRadius, 0, 0, 0
	}
	if chrome {
		return PageRadius, PageRadius, 0, 0
	}
	return 0, 0, 0, 0
}

// RailItem is one destination in a NavRail or BottomNav.
type RailItem struct {
	Key   string
	Label string
	Icon  Icon
	// ActiveIcon replaces Icon while the item is active, for a filled
	// variant of the same glyph; an empty ActiveIcon draws Icon in both
	// states.
	ActiveIcon Icon
	Active     bool
	// Invert puts an active icon in a filled circle, as Solian's Explore
	// control is drawn.
	Invert bool
	// Badge is a count shown on the item's corner; zero hides it.
	Badge int
	// Custom makes the item's content in place of Icon, for an avatar.
	Custom func(active bool) ui.Element
}

// NavRailOptions configures a NavRail.
type NavRailOptions struct {
	// Footer is pinned to the rail's bottom edge.
	Footer func()
}

// NavRail is the vertical icon rail beside the page panel: 42×36 buttons
// with their icons centred, an active item filled with RailActiveBg, and a
// footer at the bottom. It fills the width the Frame gives it.
func NavRail(items []RailItem, onSelect func(RailItem), opts ...NavRailOptions) ui.Element {
	var o NavRailOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	rail := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center),
		s.Padding(12, 0), s.Gap(12), s.Font(FontSans),
	))
	rail.Children(func() {
		for _, item := range items {
			it := item
			rail.Children(func() {
				railItem(it, onSelect)
			})
		}
		ui.Box().Style(s.Grow(1))
		if o.Footer != nil {
			foot := ui.Column().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.PaddingBottom(4)))
			foot.Children(o.Footer)
		}
	})
	return rail
}

func railItem(it RailItem, onSelect func(RailItem)) ui.Element {
	el := ui.ButtonBase().Label(it.Label).Tooltip(it.Label).
		TooltipPlacement(ui.Placement{Side: ui.SideRight, Align: s.Center, Offset: 8}).
		Style(s.Of(
			s.Width(56), s.Height(32), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.Radius(RadiusCapsule), s.Background(s.Transparent), s.TextColor(RailInk),
			s.Hover(s.Background(PillBg), s.TextColor(BaseContent)),
			s.Pressed(s.Background(Base300)),
			s.When(it.Active, s.Background(RailActiveBg), s.TextColor(RailActiveInk)),
			buttonMotion,
		))
	addRipple(el, RadiusCapsule, BaseContent, ripplePressed)
	if onSelect != nil {
		el.OnClick(func() { onSelect(it) })
	}
	el.Children(func() {
		itemContent(it, 21)
	})
	return el
}

// itemContent draws an item's glyph or custom content inside its button,
// with the badge tucked onto its top-right corner.
func itemContent(it RailItem, iconSize float32) {
	icon := it.Icon
	if it.Active && !it.ActiveIcon.empty() {
		icon = it.ActiveIcon
	}
	boxSize := iconSize + 10
	holder := ui.Box().Style(s.Of(
		s.Width(boxSize), s.Height(boxSize), s.Align(s.Center), s.Justify(s.Center),
	))
	holder.Children(func() {
		switch {
		case it.Custom != nil:
			it.Custom(it.Active)
		case !icon.empty() && it.Active && it.Invert:
			dot := ui.Box().Style(s.Of(
				s.Width(22), s.Height(22), s.Radius(11), s.Background(RailActiveInk),
				s.Align(s.Center), s.Justify(s.Center), s.TextColor(RailActiveGlyph),
			))
			dot.Children(func() {
				icon.Element(16).Style(s.TextColor(RailActiveGlyph))
			})
		case !icon.empty():
			color := RailInk
			if it.Active {
				color = RailActiveInk
			}
			icon.Element(iconSize).Style(s.TextColor(color))
		}
		if it.Badge > 0 {
			badge := ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Top(-2), s.Right(-4),
				s.MinWidth(16), s.Height(16), s.Padding(0, 4), s.Radius(8),
				s.Background(Error), s.TextColor(ErrorContent),
				s.Align(s.Center), s.Justify(s.Center),
				s.Font(FontSans), s.FontSize(10), s.FontWeight(s.Bold),
			)).Label(strconv.Itoa(it.Badge) + " unread")
			badge.Children(func() {
				ui.Text(strconv.Itoa(it.Badge))
			})
		}
	})
}

// BottomNavOptions configures a BottomNav.
type BottomNavOptions struct {
	Label string
}

// BottomNav is the floating navigation bar of narrow windows: a capsule of
// items with the active one tinted like the rail's active item.
func BottomNav(items []RailItem, onSelect func(RailItem), opts ...BottomNavOptions) ui.Element {
	var o BottomNavOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	bar := ui.Row().BaseStyle(s.Of(
		s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(56), s.Padding(3, 16),
		s.Gap(4), s.Radius(RadiusCapsule), s.Background(FrameBg),
		s.Align(s.Stretch), s.Font(FontSans),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Spread: -10, Color: s.RGBA(0, 0, 0, 0.45)}),
	))
	if o.Label != "" {
		bar.Label(o.Label)
	} else {
		bar.Label("Navigation")
	}
	bar.Children(func() {
		for _, item := range items {
			it := item
			tab := ui.ButtonBase().Label(it.Label).Style(s.Of(
				s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
				s.Radius(RadiusCapsule), s.Background(s.Transparent), s.TextColor(RailInk),
				s.Hover(s.Background(PillBg), s.TextColor(BaseContent)),
				s.Pressed(s.Background(Base300)),
				s.When(it.Active, s.Background(RailActiveBg), s.TextColor(RailActiveInk)),
				buttonMotion,
			))
			addRipple(tab, RadiusCapsule, BaseContent, ripplePressed)
			if onSelect != nil {
				tab.OnClick(func() { onSelect(it) })
			}
			tab.Children(func() {
				itemContent(it, 22)
			})
		}
	})
	return bar
}

// Fab is the floating compose button, a rounded square in the brand's deep
// indigo with the glyph in its light ink.
func Fab(label string, icon Icon, onClick func()) ui.Element {
	if icon.empty() {
		icon = EditIcon
	}
	btn := ui.ButtonBase().Label(label).Tooltip(label).Style(s.Of(
		s.Width(56), s.Height(56), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(24), s.Background(FabBg), s.TextColor(FabInk),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 24, Spread: -8, Color: s.RGBA(0, 0, 0, 0.45)}),
		s.Hover(s.Y(-1), s.Shadow(s.BoxShadow{Y: 14, Blur: 28, Spread: -8, Color: s.RGBA(0, 0, 0, 0.50)})),
		s.Pressed(s.Y(1)),
		buttonMotion,
	))
	addRipple(btn, 24, FabInk, ripplePressed)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	btn.Children(func() {
		icon.Element(22).Style(s.TextColor(FabInk))
	})
	return btn
}

// PillButton is a compact floating action capsule with an optional leading
// glyph, such as the feed's Refresh control at the top edge.
func PillButton(label string, icon Icon, opts ...ButtonOptions) ui.Element {
	var o ButtonOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	el := ui.ButtonBase().Label(label).Style(s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
		s.Width(s.Fit), s.Height(34), s.Padding(0, 14), s.NoShrink(true),
		s.Radius(RadiusCapsule), s.Background(FrameBg), s.TextColor(BaseContent),
		s.Font(FontSans), s.FontSize(12.5), s.FontWeight(s.Semibold),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Spread: -6, Color: s.RGBA(0, 0, 0, 0.35)}),
		s.Hover(s.Background(PillBg)),
		s.Pressed(s.Background(Base300), s.Y(1)),
		buttonMotion,
	))
	if o.Disabled {
		el.Disabled(true)
	}
	if !o.Disabled {
		addRipple(el, RadiusCapsule, BaseContent, ripplePressed)
	}
	if o.OnClick != nil {
		el.OnClick(o.OnClick)
	}
	if o.Tooltip != "" {
		el.Tooltip(o.Tooltip)
	}
	el.Children(func() {
		if !icon.empty() {
			icon.Element(15).Style(s.NoShrink(true))
		}
		ui.Text(label).Style(s.NoWrap(true))
	})
	return el
}
