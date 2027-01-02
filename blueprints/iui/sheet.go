package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// SheetItem is one action row in a Sheet.
type SheetItem struct {
	// Label is the row's text, and its accessible name.
	Label string
	// Icon is the glyph shown before the label; an empty Icon leaves the
	// label flush with the panel's inset.
	Icon Icon
	// OnClick runs after the sheet has closed.
	OnClick func()
}

// SheetOptions configures a Sheet.
type SheetOptions struct {
	// Label is the accessible name of the sheet panel.
	Label string
	// Width is the panel width in DIPs; 216 when zero.
	Width float32
	// Place positions the sheet beside its anchor. The default opens below
	// the anchor, its end edge aligned with the anchor's.
	Place ui.Placement
}

// Sheet shows a floating action sheet beside anchor while open is true: a
// rounded card of icon-labeled rows, as the Explore page's overflow menu.
// Choosing a row sets open to false and then runs its OnClick; a press
// outside the sheet or Escape sets open to false, and the anchor keeps the
// focus it had before opening.
//
//	more := iui.IconButton("More", iui.MoreVerticalIcon, iui.ButtonOptions{
//		OnClick: func() { open.Set(!open.Peek()) },
//	})
//	iui.Sheet(more, open, []iui.SheetItem{
//		{Label: "Rename", Icon: iui.EditIcon, OnClick: rename},
//		{Label: "Delete", Icon: iui.DeleteIcon, OnClick: remove},
//	}, iui.SheetOptions{Label: "More"})
func Sheet(anchor ui.Element, open *ui.Signal[bool], items []SheetItem, opts ...SheetOptions) {
	o := SheetOptions{
		Width: 216,
		Place: ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 8},
	}
	if len(opts) > 0 {
		if opts[0].Label != "" {
			o.Label = opts[0].Label
		}
		if opts[0].Width > 0 {
			o.Width = opts[0].Width
		}
		if opts[0].Place != (ui.Placement{}) {
			o.Place = opts[0].Place
		}
	}
	// The sheet grows out of the anchor's corner: from its top edge when it
	// opens below the anchor, from its bottom edge when it opens above.
	enterY, originY := float32(-6), float32(0)
	if o.Place.Side == ui.SideTop {
		enterY, originY = 6, 1
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Label(o.Label).Style(s.Of(
			s.Width(o.Width), s.Padding(8), s.Radius(RadiusCard),
			s.Background(FrameBg), s.Font(FontSans),
			s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Spread: -12, Color: s.RGBA(0, 0, 0, 0.5)}),
			FloatMotion,
			s.Enter(s.Opacity(0), s.Y(enterY), s.Scale(0.96), s.Origin(1, originY)),
			s.Exit(s.Opacity(0), s.Y(enterY), s.Scale(0.96), s.Origin(1, originY)),
		))
		panel.Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(2))).Children(func() {
				for _, it := range items {
					item := it
					row := ui.ButtonBase().Label(item.Label).Style(s.Of(
						s.Width(s.Fill), s.Height(40), s.Padding(0, 12), s.Gap(10),
						s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start),
						s.Radius(RadiusControl), s.Background(s.Transparent),
						s.TextColor(BaseContent), s.Font(FontSans), s.FontSize(13.5),
						s.Hover(s.Background(PillBg)),
						s.Pressed(s.Background(Base300)),
						ButtonMotion,
					))
					row.OnClick(func() {
						open.Set(false)
						if item.OnClick != nil {
							item.OnClick()
						}
					})
					row.Children(func() {
						if !item.Icon.empty() {
							item.Icon.Element(18).Style(s.Of(s.Width(18), s.Height(18), s.TextColor(Dim)))
						}
						ui.Text(item.Label)
					})
				}
			})
		})
	}, o.Place)
}

// SheetScaffoldOptions configures a SheetScaffold.
type SheetScaffoldOptions struct {
	// Title is the text in the sheet's header, beside the close button.
	Title string
	// Label is the accessible name of the sheet panel; Title when empty.
	Label string
	// CloseLabel is the accessible name of the header close button;
	// "Close" when empty.
	CloseLabel string
	// Actions renders controls just before the header's close button.
	Actions func()
	// Footer renders controls pinned below the scrolling body.
	Footer func()
	// MaxWidth bounds the sheet width in DIPs; 520 when zero.
	MaxWidth float32
	// HeightFactor fixes the sheet height as a fraction of the window
	// height; zero sizes the sheet to its content, up to MaxHeight.
	HeightFactor float32
	// MaxHeight bounds the sheet height in DIPs; 80% of the window height
	// when zero and HeightFactor is zero.
	MaxHeight float32
	// OnClose runs after the sheet closes by the close button, Escape or a
	// press outside it.
	OnClose func()
}

// SheetScaffold presents a modal bottom sheet over a dimmed backdrop: a
// rounded sheet with a drag handle, a title and close button, a scrolling
// body and an optional pinned footer, as Solian's SheetScaffold. The caller
// owns open: clicking outside the sheet, pressing Escape or the close button
// sets it to false. A press outside does not click through.
func SheetScaffold(open *ui.Signal[bool], o SheetScaffoldOptions, body func()) {
	if o.MaxWidth <= 0 {
		o.MaxWidth = 520
	}
	if o.CloseLabel == "" {
		o.CloseLabel = "Close"
	}
	label := o.Label
	if label == "" {
		label = o.Title
	}
	if o.OnClose != nil {
		ui.Watch(open.Get, func(now, prev bool) {
			if prev && !now {
				o.OnClose()
			}
		})
	}
	c := ui.Current()

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Of(
			s.Align(s.Center), s.Justify(s.End),
			s.Background(s.RGBA(0, 0, 0, 0.45)), s.Padding(16),
		))
		panelStyle := s.Of(
			SheetStyle,
			s.Direction(s.Vertical),
			s.Width(s.Fill), s.MaxWidth(o.MaxWidth),
			s.Background(Base200), s.TextColor(BaseContent), s.Font(FontSans),
			s.Shadow(s.BoxShadow{Y: 24, Blur: 60, Spread: -24, Color: s.RGBA(0, 0, 0, 0.60)}),
			FloatMotion,
			s.Enter(s.Opacity(0), s.Y(24)), s.Exit(s.Opacity(0), s.Y(16)),
		)
		if o.HeightFactor > 0 {
			panelStyle = s.Of(panelStyle, s.Height(func() float32 {
				return c.Size().Get().Height * o.HeightFactor
			}))
		} else if o.MaxHeight > 0 {
			panelStyle = s.Of(panelStyle, s.MaxHeight(o.MaxHeight))
		} else {
			panelStyle = s.Of(panelStyle, s.MaxHeight(func() float32 {
				return c.Size().Get().Height * 0.8
			}))
		}
		panel.Style(panelStyle).Label(label)
		panel.Children(func() {
			// ui.Box().Style(s.Of(
			// 	s.Width(s.Fill), s.Padding(12, 0, 4, 0),
			// 	s.Align(s.Center), s.NoShrink(true),
			// )).Children(func() {
			// 	ui.Box().Style(s.Of(
			// 		s.Width(32), s.Height(4), s.Radius(RadiusCapsule),
			// 		s.Background(BaseContent.Alpha(0.40)),
			// 	))
			// })
			ui.Row().Style(s.Of(
				s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Center), s.Gap(8),
				s.Padding(0, 20, 10, 8), s.NoShrink(true),
			)).Children(func() {
				if o.Title != "" {
					ui.Text(o.Title).Style(s.Of(
						s.Grow(1), s.Font(FontSans), s.FontSize(16), s.FontWeight(s.Bold),
						s.TextColor(BaseContent), s.SingleLine(true),
						s.MarginLeft(16),
					))
				}
				if o.Actions != nil {
					o.Actions()
				}
				closeBtn := ui.ButtonBase().Label(o.CloseLabel).Style(s.Of(
					s.Width(32), s.Height(32), s.NoShrink(true), s.Radius(16),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Transparent), s.TextColor(BaseContent),
					s.Hover(s.Background(PillBg)),
					s.Pressed(s.Background(Base300)),
					buttonMotion,
				))
				addRipple(closeBtn, RadiusControl, BaseContent, ripplePressed)
				closeBtn.OnClick(func() { open.Set(false) })
				closeBtn.Children(func() {
					CloseIcon.Element(18).Style(s.Of(s.Width(18), s.Height(18), s.TextColor(BaseContent)))
				})
			})
			sv := ScrollView(ScrollOptions{Extent: 20, Color: Base200}, func() {
				if body == nil {
					return
				}
				ui.Box().Style(s.Of(s.Width(s.Fill), s.Direction(s.Vertical))).Children(body)
			})
			sv.Style(s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)))
			if o.Footer != nil {
				ui.Column().Style(s.Of(
					s.Width(s.Fill), s.NoShrink(true), s.Padding(8, 20, 16, 20),
				)).Children(o.Footer)
			}
		})
	})
}
