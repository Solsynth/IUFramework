//go:build !iuf_noinspector

package ui

import (
	"sync"

	"src.solsynth.dev/islandui/iuf/style"
)

// InspectorKit is the look of the inspector's panel: the styles of its
// parts and the controls it builds. Package ui's is plain, drawn with the
// window's theme; a design system can register its own, as blueprints/iui
// does in its init, so that apps of that system get a panel in its look.
type InspectorKit interface {
	// Look returns the panel's styles, read as the panel is made.
	Look() InspectorLook
	// Button returns a button of the panel.
	Button(o InspectorButton) Element
	// Tabs returns the strip that chooses the tab indexed by selected.
	Tabs(selected *Signal[int], labels []string) Element
	// Input returns the field that edits a value.
	Input(o InspectorInput) Element
}

// InspectorLook is the styles of the parts of the panel.
type InspectorLook struct {
	// Panel is the panel's root: its background, text color and font.
	Panel style.Attr
	// TabBar is the row holding the panel's tabs, and the count of issues
	// at its end.
	TabBar style.Attr
	// Toolbar is the row holding the panel's controls: the picker, the
	// RTL toggle and Close.
	Toolbar style.Attr
	// Body is ordinary text of the panel.
	Body style.Attr
	// Muted is secondary text: the sections' headings and notes.
	Muted style.Attr
	// Tag is a tag of the tree.
	Tag style.Attr
	// Section is a column of the Styles tab: its gap.
	Section style.Attr
	// Value is a style's value, which a click edits.
	Value style.Attr
	// Link is a text that opens something.
	Link style.Attr
	// Chip is a chip of the panel: its Checked style shows it chosen.
	Chip style.Attr
	// Chart is the box the Performance tab draws the frames in.
	Chart style.Attr
	// Line is the color of the hairlines the panel draws itself.
	Line style.Color
	// Accent, Warning and Danger are the colors of the chart's bars and
	// the panel's marks.
	Accent, Warning, Danger style.Color
}

// InspectorButton configures a button of the panel.
type InspectorButton struct {
	// Label is the text the button shows.
	Label string
	// Name is its accessible name; Label when empty.
	Name string
	// Tooltip is the tooltip it shows, empty for none.
	Tooltip string
	// Checked, when not nil, makes it a toggle: it shows pressed while
	// Checked returns true, which it reads in a binding.
	Checked func() bool
	// Role is the button's role; RoleNone for the default.
	Role AccessRole
	// OnClick runs as the button is clicked.
	OnClick func()
}

// InspectorInput configures the field that edits a style value.
type InspectorInput struct {
	// Value holds the text being typed.
	Value *Signal[string]
	// Placeholder shows while Value is empty.
	Placeholder string
	// OnSubmit runs as Enter is pressed.
	OnSubmit func()
	// OnBlur runs as the field loses the focus.
	OnBlur func()
	// OnKey sees keys pressed in the field's box before the field takes
	// them, reporting whether it took one.
	OnKey func(KeyEvent) bool
}

// inspectorKit is the kit the panel is made with: package ui's own until
// a design system registers one.
var inspectorKit InspectorKit = basicInspectorKit{}

// SetInspectorKit sets the kit the inspector's panel is made with; nil
// restores the default. A package of the app's design system calls it in
// its init, so that every window of an app that imports it gets the panel
// in that look.
func SetInspectorKit(k InspectorKit) {
	if k == nil {
		k = basicInspectorKit{}
	}
	inspectorKit = k
}

// inspectorKitOf returns the kit the panel is made with.
func inspectorKitOf() InspectorKit { return inspectorKit }

// basicLook is the default look: the window's theme colors and the
// styles the panel had before it had kits.
var basicLookOf = sync.OnceValue(func() InspectorLook {
	return InspectorLook{
		Panel:   style.Of(style.Background(style.Palette.Background), style.TextColor(style.Palette.Text), style.FontSize(12)),
		TabBar:  style.Of(style.Gap(6), style.Padding(6, 8, 0, 8), style.Align(style.Center)),
		Toolbar: style.Of(style.Gap(6), style.Padding(4, 8, 6, 8), style.Align(style.Center)),
		Body:    style.Of(style.TextColor(style.Palette.Text), style.FontSize(12)),
		Muted:   style.Of(style.TextColor(style.Palette.TextMuted)),
		Tag:     style.Of(style.NoWrap(true), style.MaxLines(1)),
		Section: style.Of(style.Gap(2)),
		Value:   style.Of(style.TextColor(style.Palette.Accent), style.Cursor(style.CursorText)),
		Link:    style.Of(style.TextColor(style.Palette.Accent), style.Cursor(style.CursorPointer), style.Hover(style.Underline(true))),
		Chip: style.Of(style.Padding(1, 5), style.Radius(4), style.FontSize(11), style.TextColor(style.Palette.TextMuted),
			style.Cursor(style.CursorPointer), style.Hover(style.Background(style.Palette.SurfaceHover)),
			style.Checked(style.Background(style.Palette.Selection), style.TextColor(style.Palette.Text))),
		Chart:   style.Of(style.Background(style.Palette.Surface), style.Radius(4)),
		Line:    style.Palette.Border,
		Accent:  style.Palette.Accent,
		Warning: style.Palette.Warning,
		Danger:  style.Palette.Danger,
	}
})

// basicInspectorKit is the default kit: plain controls of the window's
// theme.
type basicInspectorKit struct{}

func (basicInspectorKit) Look() InspectorLook { return basicLookOf() }

// basicSmall is the style of the panel's small buttons.
var basicSmall = sync.OnceValue(func() style.Attr {
	return style.Of(style.Padding(2, 6), style.MinHeight(0), style.FontSize(11), style.NoShrink(true))
})

func (basicInspectorKit) Button(o InspectorButton) Element {
	el := Button(o.Label).Style(basicSmall())
	if o.Checked != nil {
		el.Style(style.Checked(style.Background(style.Palette.Selection))).Checked(o.Checked)
	}
	if o.Name != "" {
		el.Label(o.Name)
	}
	if o.Tooltip != "" {
		el.Tooltip(o.Tooltip)
	}
	if o.Role != 0 {
		el.Role(o.Role)
	}
	if o.OnClick != nil {
		el.OnClick(o.OnClick)
	}
	return el
}

func (basicInspectorKit) Tabs(selected *Signal[int], labels []string) Element {
	return Tabs(selected, labels...).Element
}

func (basicInspectorKit) Input(o InspectorInput) Element {
	el := Box().Style(style.Grow(1))
	if o.OnKey != nil {
		el.OnKey(o.OnKey)
	}
	el.Children(func() {
		ti := TextInput(o.Value).Placeholder(o.Placeholder).OnSubmit(o.OnSubmit)
		ti.Style(style.MinHeight(0), style.Padding(1, 4), style.Width(style.Fill))
		if o.OnBlur != nil {
			ti.OnFocus(func(on bool) {
				if !on {
					o.OnBlur()
				}
			})
		}
		ti.Focus()
	})
	return el
}
