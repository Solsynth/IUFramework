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

// tabIndicator is the Match identity of a TabBox's selection pill. The
// strip's selected signal names it, so the pill can only morph within its
// own TabBox and keeps its identity when the caller rebuilds the strip.
type tabIndicator struct {
	strip *ui.Signal[string]
}

// TabBoxOptions configures a TabBox.
type TabBoxOptions struct {
	// Label is the accessible name of the tab strip.
	Label string
	// Flush drops the strip's bottom margin when the caller spaces it.
	Flush bool
}

// SegmentedTabs is a full-width capsule tab bar with equal-width segments and
// the same animated selection pill as TabBox. It matches Solian's pill tab
// bars across Search, Categories, Account, and Wallet screens.
func SegmentedTabs(selected *ui.Signal[string], tabs []Tab, opts ...TabBoxOptions) ui.Element {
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
	ui.Watch(selected.Get, func(k, _ string) {
		for i, t := range tabs {
			if t.Key == k && idx.Peek() != i {
				idx.Set(i)
				return
			}
		}
	})
	ui.Watch(idx.Get, func(i, _ int) {
		if i >= 0 && i < len(tabs) && selected.Peek() != tabs[i].Key {
			selected.Set(tabs[i].Key)
		}
	})
	parts := ui.TabsBase(idx)
	strip := parts.List
	strip.BaseStyle(s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4),
		s.Width(s.Fill), s.Height(40), s.Padding(4),
		s.Radius(RadiusCapsule), s.Background(CardBg), s.NoShrink(true),
		buttonMotion,
	))
	if o.Label != "" {
		strip.Label(o.Label)
	}
	pill := &ui.Transition{
		Animation: indicatorAnim,
		Match:     tabIndicator{strip: selected},
		Shadow:    true,
		Colors:    true,
	}
	strip.Children(func() {
		// Background indicator track behind all tab labels so the sliding
		// pill never paints over neighbouring tab text during a transition.
		ui.Row().Role(ui.RoleNone).Style(s.Of(
			s.Position(s.Absolute), s.Left(4), s.Top(4), s.Right(4), s.Bottom(4),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.ZIndex(0),
		)).PassThrough(true).Children(func() {
			for i := range tabs {
				at := i
				ui.Box().Role(ui.RoleNone).Style(s.Of(
					s.Grow(1), s.Basis(0), s.Height(s.Fill),
				)).Children(func() {
					ui.Show(func() bool { return idx.Get() == at }, func() {
						ui.Box().Label("Tab selection").Role(ui.RoleNone).Style(s.Of(
							s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
							s.Radius(RadiusCapsule), s.Background(RailActiveBg),
							ui.Animate(pill),
						))
					})
				})
			}
		})

		for _, t := range tabs {
			tab := parts.Tab().Style(s.Of(
				s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Radius(RadiusCapsule),
				s.Align(s.Center), s.Justify(s.Center), s.ZIndex(1),
				s.Font(FontSans), s.FontSize(13.5), s.FontWeight(s.Semibold),
				s.LineHeight(1.2), s.NoWrap(true),
				s.Background(s.Transparent), s.TextColor(Dim),
				s.Hover(s.Background(PillBg.Alpha(0.55)), s.TextColor(BaseContent)),
				s.Checked(s.Background(s.Transparent), s.TextColor(RailActiveInk)),
				buttonMotion,
			)).Label(t.Label)
			addRipple(tab, RadiusCapsule, BaseContent, ripplePressed)
			tab.Children(func() {
				ui.Text(t.Label)
			})
		}
	})
	return strip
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
	ui.Watch(selected.Get, func(k, _ string) {
		for i, t := range tabs {
			if t.Key == k && idx.Peek() != i {
				idx.Set(i)
				return
			}
		}
	})
	ui.Watch(idx.Get, func(i, _ int) {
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
	pill := &ui.Transition{
		Animation: indicatorAnim,
		Match:     tabIndicator{strip: selected},
		Shadow:    true,
		Colors:    true,
	}
	strip.Children(func() {
		for i, t := range tabs {
			at := i
			tab := parts.Tab().Style(s.Of(
				s.Padding(6, 14), s.Radius(RadiusCapsule),
				s.Font(FontSans), s.FontSize(12.5), s.FontWeight(s.Semibold),
				s.LineHeight(1.3), s.NoWrap(true), s.NoShrink(true),
				s.Background(s.Transparent), s.TextColor(Faint),
				s.Hover(s.Background(Base300.Alpha(0.45)), s.TextColor(Dim)),
				s.Checked(s.TextColor(BaseContent)),
				buttonMotion,
			)).Label(t.Label)
			tab.Children(func() {
				// One selection pill exists at a time. When the selection
				// moves, the old pill leaves and the new one appears with
				// the same Match, so it flies from the old tab's box to
				// this one, morphing its width as it crosses the gap.
				ui.Show(func() bool { return idx.Get() == at }, func() {
					ui.Box().Label("Tab selection").Role(ui.RoleNone).Style(s.Of(
						s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
						s.ZIndex(0), s.Radius(RadiusCapsule), s.Background(Base300),
						s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.08)}),
						ui.Animate(pill),
					))
				})
				addRipple(tab, RadiusCapsule, BaseContent, ripplePressed)
				ui.Text(t.Label).Style(s.ZIndex(1))
			})
		}
	})
	return strip
}
