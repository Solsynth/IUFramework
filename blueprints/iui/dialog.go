package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// DialogOptions configures a styled IslandUI modal dialog built on ui.DialogBase.
type DialogOptions struct {
	Title      string
	CloseLabel string
	MaxWidth   float32
	Height     float32
	MaxHeight  float32
	Trailing   func()
	OnClose    func()
}

// Dialog presents a modal sheet over a dimmed backdrop using the engine's
// ui.DialogBase layer. Clicks outside the panel and Escape dismiss it by
// setting open to false (and calling OnClose if set); underlying content
// cannot be clicked through while open is true.
func Dialog(open *ui.Signal[bool], o DialogOptions, body func()) {
	maxW := o.MaxWidth
	if maxW <= 0 {
		maxW = 520
	}
	maxH := o.MaxHeight
	if maxH <= 0 {
		maxH = 680
	}
	closeLabel := o.CloseLabel
	if closeLabel == "" {
		closeLabel = "Close"
	}
	dismiss := func() {
		open.Set(false)
		if o.OnClose != nil {
			o.OnClose()
		}
	}

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Background(s.RGBA(0, 0, 0, 0.55)),
			s.Padding(24),
			s.Align(s.Center),
			s.Justify(s.Center),
		)
		panelStyle := s.Of(
			SheetStyle,
			s.Direction(s.Vertical),
			s.Width(s.Fill),
			s.MaxWidth(maxW),
			s.MaxHeight(maxH),
			s.Background(Base100),
			s.TextColor(BaseContent),
			s.Font(FontSans),
			s.Shadow(s.BoxShadow{Y: 30, Blur: 80, Spread: -40, Color: s.RGBA(0, 0, 0, 0.70)}),
			dialogMotion,
			s.Enter(s.Opacity(0), s.Y(8), s.Scale(0.96)),
			s.Exit(s.Opacity(0), s.Y(6), s.Scale(0.98)),
		)
		if o.Height > 0 {
			panelStyle = s.Of(panelStyle, s.Height(o.Height))
		}
		panel.Style(panelStyle).Label(o.Title)
		panel.Children(func() {
			ui.Row().Style(s.Of(
				s.Direction(s.Horizontal), s.Width(s.Fill),
				s.Padding(16, 16, 12, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8),
				s.NoShrink(true),
			)).Children(func() {
				ui.Text(o.Title).Style(s.Of(
					s.Font(FontSans), s.FontSize(17), s.FontWeight(s.Bold),
					s.TextColor(BaseContent), s.SingleLine(true),
				))
				ui.Row().Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6))).Children(func() {
					if o.Trailing != nil {
						o.Trailing()
					}
					closeBtn := ui.ButtonBase().Label(closeLabel).Style(s.Of(
						s.Width(32), s.Height(32), s.Radius(16),
						s.Align(s.Center), s.Justify(s.Center),
						s.Hover(s.Background(PillBg)),
					))
					addRipple(closeBtn, 16, BaseContent, ripplePressed)
					closeBtn.OnClick(dismiss)
					closeBtn.Children(func() {
						CloseIcon.Element(18).Style(s.TextColor(BaseContent))
					})
				})
			})
			sv := ScrollView(ScrollOptions{Extent: 20, Color: Base100}, func() {
				if body != nil {
					// No side padding here: the body owns its gutters, as
					// SheetScaffold's content does in Solian, so a body's own
					// horizontal padding is not doubled against the panel edge.
					ui.Box().Style(s.Of(
						s.Width(s.Fill), s.Padding(12, 0, 20), s.Direction(s.Vertical),
					)).Children(func() {
						body()
					})
				}
			})
			sv.Style(s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)))
		})
	})
}
