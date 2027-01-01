package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// DialogOptions configures a styled IslandUI modal dialog.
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
// cannot be clicked through while open is true. The body owns its padding:
// put content in a column with the insets you want.
func Dialog(open *ui.Signal[bool], o DialogOptions, body func()) {
	o = dialogDefaults(o)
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
		panel.Style(dialogSheetStyle(o)).Label(o.Title)
		panel.Children(func() { dialogContent(o, dismiss, body) })
	})
}

// DialogFor presents an IslandUI dialog for the non-zero value of item, as
// the item being edited or the song being picked: fn gets the value and
// builds the body. A click outside the panel or Escape sets item to its zero
// value, which closes the dialog. It has the same sheet, header, scrolling
// body and motion as Dialog.
func DialogFor[T comparable](item *ui.Signal[T], o DialogOptions, body func(v T)) {
	o = dialogDefaults(o)
	var zero T
	dismiss := func() {
		item.Set(zero)
		if o.OnClose != nil {
			o.OnClose()
		}
	}
	ui.DialogFor(item, func(v T, panel ui.Element) {
		panel.Style(dialogSheetStyle(o)).Label(o.Title)
		panel.Children(func() {
			dialogContent(o, dismiss, func() { body(v) })
		})
	})
}

func dialogDefaults(o DialogOptions) DialogOptions {
	if o.MaxWidth <= 0 {
		o.MaxWidth = 520
	}
	if o.MaxHeight <= 0 {
		o.MaxHeight = 680
	}
	if o.CloseLabel == "" {
		o.CloseLabel = "Close"
	}
	return o
}

func dialogSheetStyle(o DialogOptions) s.Attr {
	st := s.Of(
		SheetStyle,
		s.Direction(s.Vertical),
		s.Width(s.Fill), s.MaxWidth(o.MaxWidth), s.MaxHeight(o.MaxHeight),
		// Override the default ui dialog look under DialogFor: IUI sheets
		// are flat tonal plates without borders.
		s.MinWidth(0), s.Padding(0), s.Gap(0), s.BorderWidth(0),
		s.Background(Base100), s.TextColor(BaseContent), s.Font(FontSans),
		s.Shadow(s.BoxShadow{Y: 30, Blur: 80, Spread: -40, Color: s.RGBA(0, 0, 0, 0.70)}),
		dialogMotion,
		s.Enter(s.Opacity(0), s.Y(8), s.Scale(0.96)),
		s.Exit(s.Opacity(0), s.Y(6), s.Scale(0.98)),
	)
	if o.Height > 0 {
		st = s.Of(st, s.Height(o.Height))
	}
	return st
}

func dialogContent(o DialogOptions, dismiss func(), body func()) {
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
			closeBtn := ui.ButtonBase().Label(o.CloseLabel).Style(s.Of(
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
			// No padding here: the body owns its insets, as SheetScaffold's
			// content does in Solian, so the body's own padding is not
			// added on top of chrome padding on any side.
			ui.Box().Style(s.Of(
				s.Width(s.Fill), s.Direction(s.Vertical),
			)).Children(func() {
				body()
			})
		}
	})
	sv.Style(s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)))
}
