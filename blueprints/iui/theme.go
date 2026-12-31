package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// LightTheme returns IUF's ui.Theme mapped to the IslandUI console-light
// palette. Apply it with Context.SetThemes(LightTheme(), DarkTheme()).
func LightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = s.Hex("#faf7f9")
	t.Surface = s.Hex("#f6f2f6")
	t.SurfaceHover = s.Hex("#e4e1e5")
	t.SurfacePressed = s.Hex("#dcd8dd")
	t.Border = s.Hex("#d3d1d5")
	t.BorderStrong = s.Hex("#cbc5cc")
	t.Text = s.Hex("#1f1f22")
	t.TextMuted = s.Hex("#4b4b4f")
	t.Accent = s.Hex("#515b92")
	t.AccentHover = s.Hex("#5d68a3")
	t.AccentPressed = s.Hex("#454e7d")
	t.AccentText = s.Hex("#ffffff")
	t.Danger = s.Hex("#9f352d")
	t.Warning = s.Hex("#6f4800")
	t.Success = s.Hex("#315936")
	t.Selection = s.Hex("#515b92").Alpha(0.30)
	t.Focus = s.Hex("#515b92")
	t.FocusRingWidth = FocusRingWidth
	t.FocusRingOffset = 2
	t.Scrollbar = s.Hex("#4b4b4f").Alpha(0.35)
	t.ScrollbarWidth = 4
	t.Radius = RadiusControl
	t.FontSize = FontBodySize
	t.Font = FontSans
	t.Spacing = SpaceUnit
	t.TooltipDelay = 600 * time.Millisecond
	// The console's floating plates and toasts are base-200, not an inverted
	// high-contrast fill.
	t.Inverse = s.Hex("#f6f2f6")
	t.InverseText = s.Hex("#1f1f22")
	t.MenuHighlight = s.Hex("#e4e1e5")
	t.MenuHighlightText = s.Hex("#1f1f22")
	return t
}

// DarkTheme returns IUF's ui.Theme mapped to the IslandUI console palette.
func DarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = s.Hex("#171618")
	t.Surface = s.Hex("#1d1d20")
	t.SurfaceHover = s.Hex("#2e2e31")
	t.SurfacePressed = s.Hex("#36363a")
	t.Border = s.Hex("#4b4b4f")
	t.BorderStrong = s.Hex("#3c3c40")
	t.Text = s.Hex("#edeaee")
	t.TextMuted = s.Hex("#c8c5ca")
	t.Accent = s.Hex("#bac3ff")
	t.AccentHover = s.Hex("#cdd4ff")
	t.AccentPressed = s.Hex("#a7b1ff")
	t.AccentText = s.Hex("#222c61")
	t.Danger = s.Hex("#ffb4ab")
	t.Warning = s.Hex("#fdba55")
	t.Success = s.Hex("#a8d1a8")
	t.Selection = s.Hex("#bac3ff").Alpha(0.30)
	t.Focus = s.Hex("#bac3ff")
	t.FocusRingWidth = FocusRingWidth
	t.FocusRingOffset = 2
	t.Scrollbar = s.Hex("#c8c5ca").Alpha(0.35)
	t.ScrollbarWidth = 4
	t.Radius = RadiusControl
	t.FontSize = FontBodySize
	t.Font = FontSans
	t.Spacing = SpaceUnit
	t.TooltipDelay = 600 * time.Millisecond
	t.Inverse = s.Hex("#1d1d20")
	t.InverseText = s.Hex("#edeaee")
	t.MenuHighlight = s.Hex("#2e2e31")
	t.MenuHighlightText = s.Hex("#edeaee")
	return t
}
