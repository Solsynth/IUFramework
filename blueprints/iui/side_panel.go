package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// DefaultSidePanelBreakpoint is the default window width in DIPs at or above
// which SidePanel docks beside the main view instead of presenting a modal
// Drawer.
const DefaultSidePanelBreakpoint float32 = 960

// SidePanelOptions configures a responsive SidePanel wrapper.
type SidePanelOptions struct {
	// Label is the accessible name of the side panel or drawer.
	// Defaults to "Details".
	Label string
	// Leading docks the panel on the start (left) edge instead of the
	// trailing (right) edge.
	Leading bool
	// Width is the panel's width in DIPs while open. Defaults to DrawerWidth (304).
	Width float32
	// Wide reports whether the viewport is wide enough to dock the panel
	// beside main. When nil, defaults to window width >= DefaultSidePanelBreakpoint.
	Wide func() bool
	// Background overrides the docked panel's surface colour. Defaults to Base200.
	Background s.Color
	// Gap is the spacing between main and the docked panel on wide screens.
	// Defaults to 8 DIP when zero; set Flush to true for a 0 DIP hairline join.
	Gap float32
	// Flush docks the panel edge-to-edge with a 1 DIP LineSoft divider instead
	// of a spaced rounded card.
	Flush bool
	// OnClose runs whenever open transitions from true to false.
	OnClose func()
}

// SidePanel wraps main content with a responsive collapsible side panel:
//   - On wide viewports (o.Wide()), the panel docks beside main and animates
//     its width smoothly with PaneMotion while its content fades in with ContentMotion.
//   - On narrow viewports, the panel presents as a modal Drawer sliding in from
//     the matching edge with a dimmed scrim and Escape/backdrop dismiss.
func SidePanel(open *ui.Signal[bool], o SidePanelOptions, main, panel func()) ui.Element {
	c := ui.Current()
	targetW := o.Width
	if targetW <= 0 {
		targetW = DrawerWidth
	}
	label := o.Label
	if label == "" {
		label = "Details"
	}
	bg := o.Background
	if bg == (s.Color{}) {
		bg = Base200
	}
	gap := o.Gap
	if o.Flush {
		gap = 0
	} else if gap <= 0 {
		gap = 8
	}
	isWide := o.Wide
	if isWide == nil {
		isWide = func() bool {
			return c.Size().Get().Width >= DefaultSidePanelBreakpoint
		}
	}
	drawerSide := DrawerEnd
	slideX := float32(12)
	if o.Leading {
		drawerSide = DrawerStart
		slideX = -12
	}

	if o.OnClose != nil {
		ui.Watch(open.Get, func(now, prev bool) {
			if prev && !now {
				o.OnClose()
			}
		})
	}

	host := ui.Box().Style(s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
	))
	host.Children(func() {
		ui.DynamicOn(isWide, func(wide bool) {
			if !wide {
				ui.Box().Style(s.Of(
					s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
				)).Children(main)
				Drawer(open, DrawerOptions{
					Label: label,
					Side:  drawerSide,
					Width: targetW,
				}, panel)
				return
			}

			renderDocked := func() {
				outerW := targetW + gap
				dock := ui.Box().Style(s.Of(
					s.Width(func() float32 {
						if open.Get() {
							return outerW
						}
						return 0
					}),
					s.Height(s.Fill), s.MinHeight(0),
					s.NoShrink(true), s.Overflow(s.Clip),
					PaneMotion,
				))
				dock.Children(func() {
					ui.Show(open.Get, func() {
						padLeft, padRight := gap, float32(0)
						if o.Leading {
							padLeft, padRight = 0, gap
						}
						frame := ui.Box().Style(s.Of(
							s.Width(outerW), s.Height(s.Fill), s.MinHeight(0),
							s.Padding(0, padRight, 0, padLeft),
						))
						frame.Children(func() {
							surfaceStyle := []s.Attr{
								s.Direction(s.Vertical),
								s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
								s.Background(bg), s.TextColor(BaseContent), s.Font(FontSans),
								s.Overflow(s.Clip),
								ContentMotion,
								s.Enter(s.Opacity(0), s.X(slideX)),
								s.Exit(s.Opacity(0), s.X(slideX)),
							}
							if !o.Flush {
								surfaceStyle = append(surfaceStyle, s.Radius(RadiusCard, RadiusCard, 0, 0))
							}
							surface := ui.Box().Label(label).Style(s.Of(surfaceStyle...))
							surface.Children(func() {
								if o.Flush {
									ui.Row().Style(s.Of(
										s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
									)).Children(func() {
										if !o.Leading {
											ui.Box().Style(s.Of(s.Width(1), s.Height(s.Fill), s.Background(LineSoft), s.NoShrink(true)))
										}
										ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0))).Children(panel)
										if o.Leading {
											ui.Box().Style(s.Of(s.Width(1), s.Height(s.Fill), s.Background(LineSoft), s.NoShrink(true)))
										}
									})
									return
								}
								panel()
							})
						})
					})
				})
			}

			ui.Row().Style(s.Of(
				s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
			)).Children(func() {
				if o.Leading {
					renderDocked()
				}
				ui.Box().Style(s.Of(
					s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0),
				)).Children(main)
				if !o.Leading {
					renderDocked()
				}
			})
		})
	})
	return host
}
