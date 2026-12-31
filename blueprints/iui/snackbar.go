package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// SnackbarDuration is the default 1.5 s display time for IslandUI snackbars.
const SnackbarDuration = 1500 * time.Millisecond

// SnackbarOptions configures the floating IslandUI snackbar viewport.
type SnackbarOptions struct {
	// Bottom is the distance in DIPs from the bottom edge of the window.
	// Defaults to 16 when zero or negative.
	Bottom float32
}

// Snackbar installs IslandUI's floating snackbar presentation for the window's
// toasts (Context.Toast, Context.AddToast): a 400-wide rounded card centered
// near the bottom of the window that slides up and fades in over 300 ms
// (easeOutCubic) and slides down and fades out over 250 ms (easeInCubic).
func Snackbar(opts ...SnackbarOptions) {
	bottom := float32(16)
	if len(opts) > 0 && opts[0].Bottom > 0 {
		bottom = opts[0].Bottom
	}
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Of(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			s.Justify(s.End), s.Align(s.Center), s.Gap(8),
			s.Padding(0, 16, bottom, 16),
		)).PassThrough(true)
	}, func(t ui.ToastParts) {
		titleColor := BaseContent
		bodyColor := Dim
		actionColor := Primary
		actionHover := PillBg

		card := s.Of(
			s.Width(s.Fill), s.MaxWidth(400),
			s.Padding(16, 18), s.Radius(18),
			s.Background(CardBg), s.TextColor(BaseContent),
			s.Font(FontSans),
			s.Shadow(s.BoxShadow{Y: 7, Blur: 18, Spread: -4, Color: s.RGBA(0, 0, 0, 0.42)}),
			snackbarMotion,
			s.Enter(s.Opacity(0), s.TranslatePercent(0, 100)),
			s.Exit(s.Opacity(0), s.TranslatePercent(0, 100)),
		)
		if t.Type == "error" {
			card = s.Of(card, s.Background(Error), s.TextColor(ErrorContent))
			titleColor = ErrorContent
			bodyColor = ErrorContent
			actionColor = ErrorContent
			actionHover = ErrorContent.Alpha(0.14)
		}
		t.Root.Style(card)
		ui.Row().Style(s.Of(
			s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Start), s.Gap(14),
		)).Children(func() {
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(4))).Children(func() {
				if t.Description != "" {
					ui.Text(t.Title).Style(s.Of(
						s.Font(FontSans), s.FontSize(13), s.FontWeight(s.Bold),
						s.TextColor(titleColor), s.NoWrap(true),
					))
					ui.Text(t.Description).Style(s.Of(
						s.Font(FontSans), s.FontSize(12.5), s.LineHeight(1.35),
						s.TextColor(bodyColor),
					))
					return
				}
				ui.Text(t.Title).Style(s.Of(
					s.Font(FontSans), s.FontSize(13.5), s.LineHeight(1.35),
					s.TextColor(bodyColor),
				))
			})
			if t.Action != "" {
				btn := t.ActionButton()
				btn.Style(s.Of(
					s.Width(s.Fit), s.NoShrink(true), s.Padding(8, 12), s.Radius(10),
					s.Background(s.Transparent), s.TextColor(actionColor),
					s.Font(FontSans), s.FontSize(13), s.FontWeight(s.Bold),
					s.Hover(s.Background(actionHover)),
					buttonMotion,
				))
				addRipple(btn, 10, actionColor, ripplePressed)
				btn.Children(func() { ui.Text(t.Action) })
			}
		})
	})
}
