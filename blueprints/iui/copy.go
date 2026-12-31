package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// CopyOptions configures a CopyButton.
type CopyOptions struct {
	// Label is the accessible name and tooltip at rest, e.g. "Copy API key".
	Label string
	// CopiedLabel is the accessible name and tooltip after a successful copy.
	CopiedLabel string
	// ResetAfter is how long the confirmation stays.
	ResetAfter time.Duration
	OnCopied   func(value string)
}

// CopyButton is a compact copy chip: a copy glyph that swaps to a check mark
// and the confirmation label after a successful write.
func CopyButton(value string, opts ...CopyOptions) ui.Element {
	o := CopyOptions{Label: "Copy", CopiedLabel: "Copied", ResetAfter: 2 * time.Second}
	if len(opts) > 0 {
		o = opts[0]
		if o.Label == "" {
			o.Label = "Copy"
		}
		if o.CopiedLabel == "" {
			o.CopiedLabel = "Copied"
		}
		if o.ResetAfter <= 0 {
			o.ResetAfter = 2 * time.Second
		}
	}
	c := ui.Current()
	copied := ui.NewSignal(false)
	var cancel func()
	title := func() string {
		if copied.Get() {
			return o.CopiedLabel
		}
		return o.Label
	}
	el := ui.ButtonBase().Style(s.Of(
		ChipStyle,
		s.Justify(s.Center), s.TextColor(Dim), buttonMotion,
	)).Label(title).Tooltip(title)
	addRipple(el, RadiusCapsule, BaseContent, ripplePressed)
	el.OnClick(func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		c.WriteClipboardThen(value, func(err error) {
			if err != nil {
				copied.Set(false)
				return
			}
			copied.Set(true)
			if o.OnCopied != nil {
				o.OnCopied(value)
			}
			cancel = c.After(o.ResetAfter, func() {
				cancel = nil
				copied.Set(false)
			})
		})
	})
	el.Children(func() {
		iconFunc(func() Icon {
			if copied.Get() {
				return CheckIcon
			}
			return CopyIcon
		}, 13).ContentTransition(ui.ContentTransition{
			Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
		})
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	})
	return el
}

// ThemeToggleOptions configures a ThemeToggle.
type ThemeToggleOptions struct {
	LightLabel string
	DarkLabel  string
}

// ThemeToggle switches the window between its light and dark theme. The
// glyph and accessible name describe the action the press will take.
func ThemeToggle(dark *ui.Signal[bool], opts ...ThemeToggleOptions) ui.Element {
	o := ThemeToggleOptions{LightLabel: "Switch to light theme", DarkLabel: "Switch to dark theme"}
	if len(opts) > 0 {
		if opts[0].LightLabel != "" {
			o.LightLabel = opts[0].LightLabel
		}
		if opts[0].DarkLabel != "" {
			o.DarkLabel = opts[0].DarkLabel
		}
	}
	label := func() string {
		if dark.Get() {
			return o.LightLabel
		}
		return o.DarkLabel
	}
	el := ui.ToggleBase(dark).Style(s.Of(
		buttonStyle(ButtonOptions{Kind: KindGhost, Size: SizeXSmall}),
		s.Padding(6, 8),
	)).Label(label).Tooltip(label)
	addRipple(el, RadiusCapsule, BaseContent, ripplePressed)
	el.Children(func() {
		iconFunc(func() Icon {
			if dark.Get() {
				return SunIcon
			}
			return MoonIcon
		}, 16).ContentTransition(ui.ContentTransition{
			Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
		})
	})
	return el
}

// LocaleOption is one language choice in a LocaleSwitch.
type LocaleOption struct {
	Value string
	Label string
}

// LocaleOptions configures a LocaleSwitch.
type LocaleOptions struct {
	Label string
}

// LocaleSwitch is a compact language picker for the app bar or footer.
func LocaleSwitch(selected *ui.Signal[string], locales []LocaleOption, opts ...LocaleOptions) ui.Element {
	o := LocaleOptions{Label: "Language"}
	if len(opts) > 0 && opts[0].Label != "" {
		o = opts[0]
	}
	current := func() string {
		v := selected.Get()
		for _, l := range locales {
			if l.Value == v {
				return l.Label
			}
		}
		if len(locales) > 0 {
			return locales[0].Label
		}
		return ""
	}
	open := ui.NewSignal(false)
	parts := ui.MenuBase(open)
	trigger := parts.Trigger
	trigger.Label(o.Label).Style(s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4),
		s.Height(28), s.PaddingStart(10), s.PaddingEnd(8),
		s.Radius(RadiusInput), s.Background(FieldFill),
		s.Font(FontSans), s.FontSize(FontLabelSize), s.TextColor(Dim),
		s.Hover(s.Background(FieldFillHover)),
		buttonMotion,
	))
	addRipple(trigger, RadiusInput, BaseContent, ripplePressed)
	trigger.Children(func() {
		ui.Text(current).ContentTransition(ui.ContentTransition{
			Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: EaseOut},
		})
		ChevronIcon.Element(12).Style(s.TextColor(Faint))
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(s.Of(
			s.Padding(6), s.Radius(RadiusCard), s.Background(Base200),
			s.Shadow(s.BoxShadow{Y: 24, Blur: 50, Spread: -28, Color: s.RGBA(0, 0, 0, 0.55)}),
			s.MinWidth(132),
			menuMotion, s.Origin(1, 0),
			s.Enter(s.Opacity(0), s.Y(-4), s.Scale(0.94)),
			s.Exit(s.Opacity(0), s.Y(-2), s.Scale(0.97)),
		))
		for _, l := range locales {
			item := parts.RadioItem(selected, l.Value).Style(menuRowStyle).Label(l.Label)
			addRipple(item, RadiusControl, BaseContent, ripplePressed)
			item.Children(func() { ui.Text(l.Label) })
		}
	})
	return trigger
}

var menuRowStyle = s.Of(
	s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
	s.Padding(6, 10), s.Radius(RadiusControl),
	s.Font(FontSans), s.FontSize(12), s.TextColor(Dim),
	s.Background(s.Transparent),
	s.Hover(s.Background(Base300), s.TextColor(BaseContent)),
	s.Focused(s.Background(Base300), s.TextColor(BaseContent)),
	s.Checked(s.TextColor(BaseContent), s.FontWeight(s.Semibold)),
	buttonMotion,
)
