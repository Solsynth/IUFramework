package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// ConfirmOptions configures a ConfirmAction dialog.
type ConfirmOptions struct {
	Title string
	Body  string
	// Action is the verb of the confirming button; keep it identical to the
	// action label that opened the dialog.
	Action       string
	Tone         Tone
	Busy         bool
	CancelLabel  string
	WorkingLabel string
	OnConfirm    func()
	OnCancel     func()
}

// ConfirmAction is the one confirmation surface: a destructive action states
// what it destroys in the body and repeats the verb on the button. The caller
// owns open and closes it from OnConfirm or OnCancel.
func ConfirmAction(open *ui.Signal[bool], o ConfirmOptions) {
	if o.CancelLabel == "" {
		o.CancelLabel = "Cancel"
	}
	if o.WorkingLabel == "" {
		o.WorkingLabel = "Working…"
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.55)), s.Padding(20))
		panel.Style(s.Of(
			SheetStyle,
			s.Width(s.Fill), s.MinWidth(320), s.MaxWidth(384),
			s.Background(Base100), s.TextColor(BaseContent), s.Font(FontSans),
			s.Shadow(s.BoxShadow{Y: 30, Blur: 80, Spread: -40, Color: s.RGBA(0, 0, 0, 0.70)}),
			dialogMotion,
			s.Enter(s.Opacity(0), s.Y(8), s.Scale(0.96)),
			s.Exit(s.Opacity(0), s.Y(6), s.Scale(0.98)),
		)).Label(o.Title)
		panel.Children(func() {
			head := ui.Column().Style(s.Padding(20, 24), s.Gap(8))
			head.Children(func() {
				if o.Tone == ToneDanger {
					row := ui.Row().Style(s.Gap(8), s.Align(s.Center))
					row.Children(func() {
						ui.Icon(WarningIcon).Style(s.Width(16), s.Height(16), s.TextColor(Error), s.NoShrink(true))
						ui.Text(o.Title).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(BaseContent))
					})
				} else {
					ui.Text(o.Title).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(BaseContent))
				}
				if o.Body != "" {
					ui.Text(o.Body).Style(VoiceStyle, s.MarginTop(2))
				}
			})
			foot := ui.Row().Style(
				s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8),
				s.Padding(12, 20), s.Background(Base200.Alpha(0.50)),
			)
			foot.Children(func() {
				cancel := Button(o.CancelLabel, ButtonOptions{Kind: KindQuiet, Size: SizeXSmall, Disabled: o.Busy})
				cancel.OnClick(func() {
					if o.Busy {
						return
					}
					open.Set(false)
					if o.OnCancel != nil {
						o.OnCancel()
					}
				})
				kind := KindPrimary
				if o.Tone == ToneDanger {
					kind = KindDanger
				}
				label := o.Action
				if o.Busy && o.WorkingLabel != "" {
					label = o.WorkingLabel
				}
				confirm := Button(label, ButtonOptions{Kind: kind, Size: SizeXSmall, Disabled: o.Busy})
				confirm.OnClick(func() {
					if o.Busy {
						return
					}
					if o.OnConfirm != nil {
						o.OnConfirm()
					}
				})
			})
		})
	})
}
