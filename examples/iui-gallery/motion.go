package main

import (
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

type motionCurve struct {
	Name  string
	Value string
	Use   string
	Run   s.Attr
}

var motionCurves = []motionCurve{
	{
		Name: "Ease out", Value: "cubic-bezier(0.33, 1, 0.68, 1)",
		Use: "Things settle: state layers, width, page swaps",
		Run: ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 650 * time.Millisecond, Ease: iui.EaseOut}, Pose: true}),
	},
	{
		Name: "Ease in", Value: "cubic-bezier(0.32, 0, 0.67, 0)",
		Use: "Things leave: dismissing, collapsing, closing",
		Run: ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 650 * time.Millisecond, Ease: iui.EaseIn}, Pose: true}),
	},
	{
		Name: "Ease in-out", Value: "cubic-bezier(0.65, 0, 0.35, 1)",
		Use: "Symmetric movement between two resting places",
		Run: ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 650 * time.Millisecond, Ease: iui.EaseInOut}, Pose: true}),
	},
	{
		Name: "Ease out back", Value: "cubic-bezier(0.34, 1.56, 0.64, 1)",
		Use: "Arrival with a short overshoot: menus and dialogs",
		Run: ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 650 * time.Millisecond, Ease: iui.EaseBack}, Pose: true}),
	},
}

var collapseMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.CubicBezier(0.2, 0.7, 0.2, 1)},
	Opacity:   true,
	Pose:      true,
})

func (g *gallery) motionPage() {
	ui.Column().Style(pageStack).Children(func() {
		iui.PageHeader(iui.PageHeaderOptions{
			Title: "Motion",
			Description: "Motion explains a change, never decorates. Controls settle in 180 ms; " +
				"the curve previews run for 650 ms and the reveal region grows in 220 ms.",
		})

		iui.ConsolePanel(iui.PanelOptions{
			Title:       "Easing curves",
			Description: "IslandUI's four curves. Press Play motion to move every dot along its curve.",
			Icon:        pages[1].Icon,
			Header: func() {
				iui.ButtonPrimary("Play motion", iui.ButtonOptions{
					OnClick: func() { g.travel.Set(true) },
				})
				iui.ButtonQuiet("Reset", iui.ButtonOptions{
					OnClick: func() { g.travel.Set(false) },
				})
			},
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
				for _, c := range motionCurves {
					curve := c
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						ui.Row().Style(
							s.Width(s.Fill), s.Gap(16), s.Align(s.Center), s.Justify(s.SpaceBetween),
						).Children(func() {
							ui.Column().Style(s.Gap(2), s.MinWidth(0)).Children(func() {
								ui.Text(curve.Name).Style(
									s.Font(iui.FontSans), s.FontSize(12.5), s.FontWeight(s.Semibold),
									s.TextColor(iui.BaseContent),
								)
								ui.Text(curve.Value).Style(iui.MonoStyle)
							})
							ui.Text(curve.Use).Style(
								s.Font(iui.FontSans), s.FontSize(12), s.TextColor(iui.Faint),
								s.MaxWidth(360), s.TextAlign(s.End),
							)
						})
						ui.Box().Style(s.Of(
							s.Width(300), s.Height(28), s.Padding(6),
							s.Radius(iui.RadiusCapsule), s.Background(iui.Base200.Alpha(0.75)),
							s.Overflow(s.Clip),
						)).Children(func() {
							ui.Box().Style(s.Of(
								s.Width(16), s.Height(16), s.Radius(8),
								s.Background(iui.Primary), curve.Run,
								s.X(func() float32 {
									if g.travel.Get() {
										return 240
									}
									return 0
								}),
							))
						})
					})
				}
			})
		})

		iui.ConsolePanel(iui.PanelOptions{
			Title:       "Live controls",
			Description: "Hover and press the buttons, open a menu, reveal the region, or open the confirmation.",
			Icon:        pages[2].Icon,
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				rowWrap(func() {
					iui.ButtonPrimary("Play press", iui.ButtonOptions{
						OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) },
					})
					iui.Button("Reveal details", iui.ButtonOptions{
						OnClick: func() { g.expanded.Set(!g.expanded.Peek()) },
					})
					iui.ButtonQuiet("Show notice", iui.ButtonOptions{
						OnClick: func() { g.addNotice(iui.ToneSuccess, "The notice slides in and fades out") },
					})
					iui.ButtonDanger("Delete pool", iui.ButtonOptions{
						OnClick: func() { g.confirmOpen.Set(true) },
					})
					iui.ThemeToggle(g.dark)
					iui.LocaleSwitch(g.locale, []iui.LocaleOption{
						{Value: "en", Label: "English"},
						{Value: "zh", Label: "简体中文"},
						{Value: "ja", Label: "日本語"},
					}, iui.LocaleOptions{Label: "Language"})
					g.accountMenu()
				})
				ui.Box().Style(s.Width(280)).Children(func() {
					iui.TextField(g.name, iui.FieldOptions{
						Label: "Field caption", Placeholder: "Focus or type to raise it",
					})
				})
				g.countText("Button presses")
				ui.Show(func() bool { return g.expanded.Get() }, func() {
					ui.Box().Style(s.Of(
						s.Width(s.Fill), s.Padding(14), s.Radius(iui.RadiusCard),
						s.Background(iui.Tint),
						collapseMotion,
						s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)),
					)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
							ui.Text("Revealed content").Style(
								s.Font(iui.FontSans), s.FontSize(13), s.FontWeight(s.Semibold),
								s.TextColor(iui.BaseContent),
							)
							ui.Text("The region grows in over 220 ms, moving the controls below it.").Style(iui.VoiceStyle)
						})
					})
				})
			})
		})

		iui.ConsolePanel(iui.PanelOptions{
			Title: "Tab swap", Description: "The selection pill springs to the new tab and resizes to fit it; the panel swaps with a slide and fade.",
			Icon: pages[4].Icon,
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				iui.TabBox(g.tab, []iui.Tab{
					{Key: "overview", Label: "Overview"},
					{Key: "activity", Label: "Activity"},
					{Key: "settings", Label: "Settings"},
				}, iui.TabBoxOptions{Label: "Motion sections"})
				ui.DynamicOn(g.tab.Get, func(tab string) {
					ui.Box().Style(s.Of(
						s.Width(s.Fill), tabMotion,
						s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(-4)),
					)).Children(func() {
						switch tab {
						case "activity":
							iui.Note(iui.ToneInfo, "Activity: the new panel slides in and the old one leaves.")
						case "settings":
							iui.Note(iui.ToneWarning, "Settings: changes apply on the next deploy.")
						default:
							iui.Note(iui.ToneSuccess, "Overview: all systems operational.")
						}
					})
				})
			})
		})

		iui.ConsolePanel(iui.PanelOptions{
			Title: "Skeleton pulse", Description: "One soft sweep, 1.4 s ease-in-out, never decoration.",
			Icon: iui.PlugIcon,
		}, func() {
			iui.LoadingSkeleton(iui.SkeletonOptions{Variant: iui.SkeletonRows, Rows: 2})
		})
	})
}
