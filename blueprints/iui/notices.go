package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// Notice is one message in a StatusNotice stack.
type Notice struct {
	ID      string
	Message string
	Tone    Tone
}

// NoticeOptions configures a StatusNotice stack.
type NoticeOptions struct {
	// DismissLabel names each close button; "Dismiss" when empty.
	DismissLabel string
}

// StatusNotice is the shell's floating status stack. It floats above the page
// and modal sheets, keeps the console's OK / ERROR marker, and lets the reader
// dismiss any item. The app owns the notice list and updates it through
// dismiss.
func StatusNotice(items *ui.Signal[[]Notice], dismiss func(id string), opts ...NoticeOptions) {
	o := NoticeOptions{DismissLabel: "Dismiss"}
	if len(opts) > 0 && opts[0].DismissLabel != "" {
		o = opts[0]
	}
	ui.Overlay(func() {
		host := ui.Box().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(16),
			s.Align(s.Center), s.PaddingX(16), s.ZIndex(1100),
		).PassThrough(true)
		host.Children(func() {
			stack := ui.Column().Style(
				s.Width(s.Fill), s.MaxWidth(448), s.Gap(8),
			)
			stack.Children(func() {
				ui.For(items, func(n Notice) string { return n.ID }, func(n Notice) {
					alert := n.Tone == ToneDanger
					role := ui.RoleStatus
					if alert {
						role = ui.RoleAlert
					}
					card := ui.Row().Style(
						s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10),
						s.Padding(12, 16), s.Radius(RadiusCard), s.Background(Base200),
						s.Shadow(s.BoxShadow{Y: 18, Blur: 44, Spread: -20, Color: s.RGBA(0, 0, 0, 0.50)}),
						s.Font(FontSans),
						noticeMotion,
						s.Enter(s.Opacity(0), s.Y(8)),
						s.Exit(s.Opacity(0), s.Y(4)),
					).Role(role).Label(n.Message)
					card.Children(func() {
						marker, label := "OK", "OK"
						color := Success
						if alert {
							marker, label, color = "ERROR", "ERROR", Error
						}
						ui.Text(marker).Style(
							s.Font(FontSans), s.FontSize(FontLabelSize), s.FontWeight(s.Semibold),
							s.LetterSpacing(1.32), s.TextColor(color),
							s.MarginTop(2), s.NoShrink(true),
						).Label(label)
						ui.Text(n.Message).Style(
							s.FontSize(12), s.LineHeight(1.6), s.TextColor(BaseContent),
							s.Grow(1), s.MinWidth(0),
						)
						close := ui.ButtonBase().Style(s.Of(
							s.Width(20), s.Height(20), s.NoShrink(true),
							s.Align(s.Center), s.Justify(s.Center), s.Radius(RadiusCapsule),
							s.Background(s.Transparent), s.TextColor(Faint),
							s.Hover(s.Background(Base300.Alpha(0.70)), s.TextColor(BaseContent)),
							s.MarginTop(-2), s.MarginEnd(-6), buttonMotion,
						)).Label(o.DismissLabel).Tooltip(o.DismissLabel)
						addRipple(close, RadiusCapsule, BaseContent, ripplePressed)
						if dismiss != nil {
							id := n.ID
							close.OnClick(func() { dismiss(id) })
						}
						close.Children(func() {
							CloseIcon.Element(12)
						})
					})
				})
			})
		})
	})
}
