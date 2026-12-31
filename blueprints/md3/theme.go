package md3

import (
	"time"

	"src.solsynth.dev/islandui/iuf/ui"
)

// LightUITheme returns IUF's ui.Theme mapped to the Material 3 light color
// roles. Apply it with Context.SetThemes(LightUITheme(), DarkUITheme()), or
// call ApplyTheme.
func LightUITheme(theme ...*Theme) *ui.Theme {
	t := uiTheme(themeOf(firstTheme(theme)), false)
	return t
}

// DarkUITheme returns IUF's ui.Theme mapped to the Material 3 dark color
// roles.
func DarkUITheme(theme ...*Theme) *ui.Theme {
	t := uiTheme(themeOf(firstTheme(theme)), true)
	return t
}

// UIThemes returns the light and dark ui.Theme for a token Theme.
func UIThemes(theme *Theme) (light, dark *ui.Theme) {
	t := themeOf(theme)
	return uiTheme(t, false), uiTheme(t, true)
}

// ApplyTheme sets a window's light and dark ui.Themes to this token theme.
func ApplyTheme(c *ui.Context, theme ...*Theme) {
	light, dark := UIThemes(themeOf(firstTheme(theme)))
	c.SetThemes(light, dark)
}

func firstTheme(theme []*Theme) *Theme {
	if len(theme) > 0 {
		return theme[0]
	}
	return nil
}

func uiTheme(theme *Theme, dark bool) *ui.Theme {
	scheme := theme.Light
	t := ui.LightTheme()
	if dark {
		scheme = theme.Dark
		t = ui.DarkTheme()
	}
	c, comp := scheme.Sys.Color, scheme.Comp
	// Components here paint their own M3 disabled containers and contents;
	// turn off the built-in half-fade so disabled roles keep their contrast.
	t.DisableAutoDimming = true
	t.DisabledOpacity = 1
	t.Background = c.Background
	t.Surface = c.SurfaceContainer
	t.SurfaceHover = c.SurfaceContainerHigh
	t.SurfacePressed = c.SurfaceContainerHighest
	t.Border = c.OutlineVariant
	t.BorderStrong = c.Outline
	t.Text = c.OnSurface
	t.TextMuted = c.OnSurfaceVariant
	t.Accent = c.Primary
	t.AccentHover = c.Primary
	t.AccentPressed = c.Primary
	t.AccentText = c.OnPrimary
	t.Danger = c.Error
	// Material 3 has no warning or success color roles; map them to the
	// nearest sys roles so built-in IUF controls stay in the palette.
	t.Warning = c.Tertiary
	t.Success = c.Primary
	t.Selection = c.Primary.Alpha(0.30)
	t.Focus = c.Role(comp.Focus.Indicator.Role)
	t.FocusRingWidth = comp.Focus.Width
	t.FocusRingOffset = comp.Focus.Offset
	t.Scrollbar = c.OutlineVariant
	t.ScrollbarWidth = 10
	t.Radius = scheme.Sys.Shape.ExtraSmall
	t.FontSize = scheme.Sys.Type.BodyMedium.Size
	t.Font = FontFamily
	t.Spacing = 4
	t.TooltipDelay = 600 * time.Millisecond
	t.Inverse = c.InverseSurface
	t.InverseText = c.InverseOnSurface
	t.MenuHighlight = c.SurfaceContainerHighest
	t.MenuHighlightText = c.OnSurface
	return t
}
