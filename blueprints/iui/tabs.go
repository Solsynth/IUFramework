package iui

import (
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// Tab is one page or view choice in a TabBox.
type Tab struct {
	Key   string
	Label string
}

// TabBoxOptions configures a TabBox.
type TabBoxOptions struct {
	// Label is the accessible name of the tab strip.
	Label string
	// Flush drops the strip's bottom margin when the caller spaces it.
	Flush bool
}

// TabBox is the console's boxed tab strip: a tonal rail whose active tab is
// filled with raised stock. selected holds the key of the active tab.
func TabBox(selected *ui.Signal[string], tabs []Tab, opts ...TabBoxOptions) ui.Element {
	var o TabBoxOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	at := 0
	if k := selected.Peek(); k != "" {
		for i, t := range tabs {
			if t.Key == k {
				at = i
				break
			}
		}
	}
	idx := ui.NewSignal(at)
	ui.Effect(func() {
		k := selected.Get()
		for i, t := range tabs {
			if t.Key == k && idx.Peek() != i {
				idx.Set(i)
				return
			}
		}
	})
	ui.Effect(func() {
		i := idx.Get()
		if i >= 0 && i < len(tabs) && selected.Peek() != tabs[i].Key {
			selected.Set(tabs[i].Key)
		}
	})
	parts := ui.TabsBase(idx)
	strip := parts.List
	strip.BaseStyle(s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2),
		s.Padding(4), s.Radius(RadiusCapsule), s.Background(Base200.Alpha(0.75)),
		s.Width(s.Fit), s.MaxWidth(s.Fill), s.Overflow(s.ScrollX), s.NoShrink(true),
		buttonMotion,
	))
	if !o.Flush {
		strip.Style(s.MarginBottom(24))
	}
	if o.Label != "" {
		strip.Label(o.Label)
	}
	strip.Children(func() {
		for _, t := range tabs {
			tab := parts.Tab().Style(s.Of(
				s.Padding(6, 14), s.Radius(RadiusCapsule),
				s.Font(FontSans), s.FontSize(12.5), s.FontWeight(s.Semibold),
				s.LineHeight(1.3), s.NoWrap(true), s.NoShrink(true),
				s.Background(s.Transparent), s.TextColor(Faint),
				s.Hover(s.Background(Base300.Alpha(0.45)), s.TextColor(Dim)),
				s.Checked(s.Background(Base300), s.TextColor(BaseContent),
					s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.08)})),
				buttonMotion,
			)).Label(t.Label)
			tab.Children(func() { ui.Text(t.Label) })
		}
	})
	return strip
}
