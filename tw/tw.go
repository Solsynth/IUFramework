// Package tw is a Tailwind-like utility class system for IUF. A class list
// such as "p-4 gap-2 bg-surface text-sm text-muted rounded-md" becomes
// IUF style attributes, measured with IUF's own metrics: the spacing
// scale is Theme.Spacing (4 DIPs by default), the radius scale is
// Theme.Radius (6), text sizes are multiples of Theme.FontSize (the
// system's interface text size), and colors are the colors of
// style.Palette, so they follow the window's light or dark theme.
//
//	ui.Column().Style(tw.Attrs("p-4 gap-2")).Children(func() { ... })
//
// Or in TSX: <Column class="p-4 gap-2">...</Column>.
//
// Utilities are constants, as Element.Style's are: a class stays as set
// when the theme's Spacing or Radius changes. `hover:bg-accent` and the
// other state variants wrap their utilities in IUF's state attributes
// (style.Hover and the rest), so they must be constants too.
package tw

import (
	"fmt"
	"strings"
	"sync"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// The metrics the scales are built on, taken from IUF's default theme:
// Spacing is one step of the spacing scale (Theme.Spacing, 4 DIPs),
// Radius is the base corner radius (Theme.Radius, 6 DIPs), and FontSize
// is the base text size (Theme.FontSize: 13 DIPs on macOS, 14 elsewhere).
// An app may change them before it parses classes to fit a theme of its
// own.
var (
	Spacing  = ui.LightTheme().Spacing
	Radius   = ui.LightTheme().Radius
	FontSize = ui.LightTheme().FontSize
)

// stateVariants maps a class prefix to the style attribute of the state
// it applies in.
var stateVariants = map[string]func(...s.Attr) s.Attr{
	"hover":              s.Hover,
	"pressed":            s.Pressed,
	"active":             s.Pressed,
	"focused":            s.Focused,
	"focus":              s.Focused,
	"focus-visible":      s.FocusVisible,
	"focus-within":       s.FocusWithin,
	"disabled":           s.Disabled,
	"checked":            s.Checked,
	"invalid":            s.Invalid,
	"group-hover":        s.GroupHover,
	"group-pressed":      s.GroupPressed,
	"group-focus-within": s.GroupFocusWithin,
	"enter":              s.Enter,
	"exit":               s.Exit,
}

var cache sync.Map // class list -> s.Attr

// Parse turns a class list into one style attribute bundle. An empty
// list gives the zero Attr. It reports the first unknown or malformed
// class.
func Parse(classes string) (s.Attr, error) {
	if strings.TrimSpace(classes) == "" {
		return s.Attr{}, nil
	}
	var plain []s.Attr
	states := map[string][]s.Attr{}
	var order []string
	for tok := range strings.FieldsSeq(classes) {
		variant := ""
		rest := tok
		if before, after, ok := strings.Cut(tok, ":"); ok {
			variant, rest = before, after
			if variant == "" || rest == "" || strings.Contains(rest, ":") {
				return s.Attr{}, fmt.Errorf("tw: invalid class %q: nested variants are not supported", tok)
			}
			if _, ok := stateVariants[variant]; !ok {
				return s.Attr{}, fmt.Errorf("tw: unknown variant %q in %q", variant, tok)
			}
		}
		negative := false
		if strings.HasPrefix(rest, "-") {
			negative = true
			rest = rest[1:]
		}
		if rest == "" {
			return s.Attr{}, fmt.Errorf("tw: invalid class %q", tok)
		}
		attrs, err := utility(rest, negative)
		if err != nil {
			return s.Attr{}, fmt.Errorf("tw: class %q: %w", tok, err)
		}
		if len(attrs) == 0 {
			continue
		}
		if variant == "" {
			plain = append(plain, attrs...)
			continue
		}
		if _, ok := states[variant]; !ok {
			order = append(order, variant)
		}
		states[variant] = append(states[variant], attrs...)
	}
	all := plain
	for _, v := range order {
		all = append(all, stateVariants[v](states[v]...))
	}
	return s.Of(all...), nil
}

// Attrs returns the attributes for a class list, caching them so one
// class list is parsed once. It panics on an unknown or malformed class;
// use Parse to handle errors.
func Attrs(classes string) s.Attr {
	if v, ok := cache.Load(classes); ok {
		return v.(s.Attr)
	}
	attr, err := Parse(classes)
	if err != nil {
		panic(err.Error())
	}
	cache.Store(classes, attr)
	return attr
}

// Apply sets the element's style to the class list, as Element.Style
// with Attrs.
func Apply(el ui.Element, classes string) ui.Element {
	if strings.TrimSpace(classes) == "" {
		return el
	}
	return el.Style(Attrs(classes))
}
