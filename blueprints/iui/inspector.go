//go:build !iuf_noinspector

package iui

import (
	"strconv"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// init skins the inspector's panel: an app that imports the IslandUI
// blueprint gets its developer tools in the blueprint's look, with the
// same buttons, tabs, fields and type roles as its views.
func init() { ui.SetInspectorKit(iuiInspectorKit{}) }

// iuiInspectorKit is the IslandUI blueprint's ui.InspectorKit.
type iuiInspectorKit struct{}

func (iuiInspectorKit) Look() ui.InspectorLook {
	return ui.InspectorLook{
		Panel:   s.Of(s.Background(Base100), s.TextColor(BaseContent), s.Font(FontSans), s.FontSize(FontBodySize)),
		TabBar:  s.Of(s.Gap(6), s.Padding(8, 10, 0, 10), s.Align(s.Center)),
		Toolbar: s.Of(s.Gap(6), s.Padding(6, 10, 8, 10), s.Align(s.Center)),
		Body:    s.Of(s.Font(FontSans), s.FontSize(FontBodySize), s.TextColor(BaseContent)),
		Muted:   s.Of(s.Font(FontSans), s.FontSize(FontLabelSize), s.TextColor(Faint)),
		Tag:     s.Of(s.Font(FontMono), s.FontSize(FontMachine), s.TextColor(BaseContent), s.NoWrap(true), s.MaxLines(1)),
		Section: s.Of(s.Gap(4)),
		Value:   s.Of(s.Font(FontMono), s.FontSize(FontMachine), s.TextColor(Primary), s.Cursor(s.CursorText)),
		Link:    s.Of(s.TextColor(Primary), s.Cursor(s.CursorPointer), s.Hover(s.Underline(true))),
		Chip: s.Of(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(2, 8), s.Radius(RadiusCapsule),
			s.Font(FontSans), s.FontSize(FontLabelSize), s.FontWeight(s.Medium),
			s.TextColor(Dim), s.Background(Base200.Alpha(0.70)), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(Base300), s.TextColor(BaseContent)),
			s.Checked(s.Background(Primary.Alpha(0.16)), s.TextColor(Primary)),
		),
		Chart:   s.Of(s.Background(Base200.Alpha(0.70)), s.Radius(RadiusChip)),
		Line:    Line,
		Accent:  Primary,
		Warning: Warning,
		Danger:  Error,
	}
}

func (iuiInspectorKit) Button(o ui.InspectorButton) ui.Element {
	opts := ButtonOptions{Size: SizeXSmall, Tooltip: o.Tooltip, OnClick: o.OnClick}
	name := o.Name
	if name == "" {
		name = o.Label
	}
	named := func(el ui.Element) ui.Element {
		el.Label(name)
		if o.Role != 0 {
			el.Role(o.Role)
		}
		return el
	}
	if o.Checked == nil {
		return named(ButtonQuiet(o.Label, opts))
	}
	// A toggle is the blueprint's filled button while on, and its quiet
	// one while off.
	box := ui.Box().Style(s.Of(s.Width(s.Fit), s.NoShrink(true)))
	box.Children(func() {
		ui.Show(o.Checked, func() {
			named(ButtonPrimary(o.Label, opts))
		}, func() {
			named(ButtonQuiet(o.Label, opts))
		})
	})
	return box
}

func (iuiInspectorKit) Tabs(selected *ui.Signal[int], labels []string) ui.Element {
	at := selected.Peek()
	if at < 0 || at >= len(labels) {
		at = 0
	}
	key := ui.NewSignal(strconv.Itoa(at))
	tabs := make([]Tab, len(labels))
	for i, l := range labels {
		tabs[i] = Tab{Key: strconv.Itoa(i), Label: l}
	}
	ui.Watch(selected.Get, func(i, _ int) {
		if i >= 0 && i < len(labels) {
			if k := strconv.Itoa(i); key.Peek() != k {
				key.Set(k)
			}
		}
	})
	ui.Watch(key.Get, func(k, _ string) {
		if i, err := strconv.Atoi(k); err == nil && i >= 0 && i < len(labels) && selected.Peek() != i {
			selected.Set(i)
		}
	})
	return TabBox(key, tabs, TabBoxOptions{Flush: true, Label: "Tabs"})
}

func (iuiInspectorKit) Input(o ui.InspectorInput) ui.Element {
	box := ui.Box().Style(s.Of(
		s.Grow(1), s.Radius(RadiusMark), s.BorderWidth(1.5), s.BorderColor(s.Transparent),
		s.Background(FieldFill), s.FocusWithin(s.Background(FieldFillFocus), s.BorderColor(Primary)),
	))
	if o.OnKey != nil {
		box.OnKey(o.OnKey)
	}
	box.Children(func() {
		in := ui.TextInputBase(o.Value)
		in.BaseStyle(s.Of(
			s.MinHeight(0), s.Padding(2, 6), s.Width(s.Fill),
			s.Font(FontSans), s.FontSize(FontBodySize), s.TextColor(BaseContent), s.Background(s.Transparent),
		))
		in.Placeholder(o.Placeholder)
		if o.OnSubmit != nil {
			in.OnSubmit(o.OnSubmit)
		}
		if o.OnBlur != nil {
			in.OnFocus(func(on bool) {
				if !on {
					o.OnBlur()
				}
			})
		}
		in.Focus()
	})
	return box
}
