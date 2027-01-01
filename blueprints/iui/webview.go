package iui

import (
	"math"
	"strconv"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// WebViewLoadingOptions configures a WebViewLoadingOverlay.
type WebViewLoadingOptions struct {
	// Icon shows in the 52 DIP rounded tile above the title.
	Icon Icon
	// Title names the site being loaded, usually its host.
	Title string
	// StatusLabel says what is happening, e.g. "Loading…".
	StatusLabel string
	// Progress reports the load fraction 0..1, or a negative number for an
	// indeterminate load; nil is indeterminate. It is read reactively.
	Progress func() float32
	// Label names the overlay for assistive technology.
	Label string
}

// WebViewLoadingOverlay covers an embedded web view while its document
// loads, matching Solian's WebViewLoadingOverlay: an opaque theme surface
// with the page icon in a tonal tile, the site title, a 220 DIP linear
// progress bar, and the status with the rounded percentage. The caller owns
// visibility (for example with ui.Show) and destroys the overlay with the
// web view's page.
func WebViewLoadingOverlay(o WebViewLoadingOptions) ui.Element {
	label := o.Label
	if label == "" {
		label = o.StatusLabel
	}
	statusText := func() string {
		text := o.StatusLabel
		if o.Progress == nil {
			return text
		}
		value := o.Progress()
		if math.IsNaN(float64(value)) || value < 0 {
			return text
		}
		pct := int(math.Round(float64(min(value, 1)) * 100))
		return text + " · " + strconv.Itoa(pct) + "%"
	}

	overlay := ui.Box().Style(s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(Base100),
		s.Align(s.Center), s.Justify(s.Center), s.Padding(24),
	))
	if label != "" {
		overlay.Label(label)
	}
	overlay.Children(func() {
		col := ui.Column().Style(s.Of(
			s.Width(s.Fill), s.MaxWidth(280), s.Align(s.Center), s.Justify(s.Center), s.Gap(14),
		))
		col.Children(func() {
			tile := ui.Box().Style(s.Of(
				s.Width(52), s.Height(52), s.Radius(RadiusChip),
				s.Background(PrimaryContainer.Alpha(0.7)),
				s.Align(s.Center), s.Justify(s.Center),
			))
			tile.Children(func() {
				if !o.Icon.empty() {
					o.Icon.Element(26).Style(s.Of(
						s.Width(26), s.Height(26), s.TextColor(PrimaryContainerContent),
					))
				}
			})
			if o.Title != "" {
				ui.Text(o.Title).Style(s.Of(
					s.Font(FontSans), s.FontSize(14), s.FontWeight(s.Semibold),
					s.TextColor(BaseContent), s.SingleLine(true), s.TextAlign(s.Center),
				))
			}
			ui.ProgressBar(func() float64 {
				if o.Progress == nil {
					return -1
				}
				return float64(o.Progress())
			}).Style(s.Of(
				s.Width(220), s.Height(4), s.Radius(2),
				s.Background(LineSoft), s.TextColor(Primary),
			))
			ui.Dynamic(func() {
				ui.Text(statusText()).Style(s.Of(
					s.Font(FontSans), s.FontSize(12.5), s.TextColor(Dim),
					s.TextAlign(s.Center),
				))
			})
		})
	})
	return overlay
}
