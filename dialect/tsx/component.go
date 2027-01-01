//go:build !js

package tsx

import (
	"strings"
	"sync"

	"github.com/MoeForge/moejs/engine"

	"src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/tw"
	"src.solsynth.dev/islandui/iuf/ui"
)

// Component is a Go component TSX renders as a function component. Its
// props are read through Props, which resolves the compiler's thunks, and
// the element it builds is mounted in the component's place. The runtime
// calls it inside a binding, so props and any IUF signals they read update
// the component in place.
type Component func(p *Props) ui.Element

// Props is the JSX props object of a Go component's invocation. A prop the
// compiler wrapped is re-evaluated on each read, so *Func accessors and
// Style return bindings that follow the app's signals.
type Props struct {
	r *runtime
	v engine.Value
}

// Value returns a prop's current value, re-evaluating its JSX thunk.
func (p *Props) Value(name string) engine.Value {
	v := p.r.get(p.v, name)
	if engine.IsCallable(v) {
		return p.r.call(v)
	}
	return v
}

// raw returns a prop without evaluating it, for event callbacks the
// compiler never wraps.
func (p *Props) raw(name string) engine.Value {
	return p.r.get(p.v, name)
}

// Has reports whether a prop is present and not undefined or null.
func (p *Props) Has(name string) bool {
	v := p.Value(name)
	return !v.IsUndefined() && !v.IsNull()
}

// String returns a prop as text, "" when absent.
func (p *Props) String(name string) string {
	v := p.Value(name)
	if v.IsUndefined() || v.IsNull() {
		return ""
	}
	return p.r.textOf(v)
}

// TrimmedText returns a prop as trimmed text, for a label falling back to
// its JSX children.
func (p *Props) TrimmedText(name string) string {
	return strings.TrimSpace(p.String(name))
}

// StringFunc returns a binding of a prop's text.
func (p *Props) StringFunc(name string) func() string {
	return func() string { return p.String(name) }
}

// Bool returns a prop as a boolean.
func (p *Props) Bool(name string) bool {
	return truthy(p.Value(name))
}

// BoolFunc returns a binding of a prop's boolean.
func (p *Props) BoolFunc(name string) func() bool {
	return func() bool { return p.Bool(name) }
}

// Float returns a prop as a number, 0 when absent or not a number.
func (p *Props) Float(name string) float64 {
	return float64(p.r.numOf(p.Value(name)))
}

// FloatFunc returns a binding of a prop's number.
func (p *Props) FloatFunc(name string) func() float64 {
	return func() float64 { return p.Float(name) }
}

// Int returns a prop as an integer, 0 when absent or not a number.
func (p *Props) Int(name string) int {
	return int(p.r.numOf(p.Value(name)))
}

// IntFunc returns a binding of a prop's integer.
func (p *Props) IntFunc(name string) func() int {
	return func() int { return p.Int(name) }
}

// Go returns a prop as its Go value: scalars as themselves, arrays as
// []any and objects as map[string]any.
func (p *Props) Go(name string) any {
	v := p.Value(name)
	if v.IsUndefined() || v.IsNull() {
		return nil
	}
	return p.r.toGo(v)
}

// Map returns a prop as a string-keyed object, nil when absent.
func (p *Props) Map(name string) map[string]any {
	m, _ := p.Go(name).(map[string]any)
	return m
}

// Strings returns a prop as a list of strings.
func (p *Props) Strings(name string) []string {
	list, ok := p.Go(name).([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// Style returns the component's class, className and style props as IUF
// style attributes, class first so inline styles win.
func (p *Props) Style() []style.Attr {
	return []style.Attr{
		style.Dynamic(func() style.Attr {
			for _, key := range []string{"class", "className"} {
				if v := p.Value(key); !v.IsUndefined() && !v.IsNull() {
					return tw.Attrs(p.r.textOf(v))
				}
			}
			return style.Attr{}
		}),
		style.Dynamic(func() style.Attr {
			v := p.Value("style")
			if v.IsUndefined() || v.IsNull() {
				return style.Attr{}
			}
			return p.r.styleOf(v)
		}),
	}
}

// Render returns a function that mounts a prop's JSX value where it is
// called, for components with named slots such as rail and content.
func (p *Props) Render(name string) func() {
	return func() {
		p.r.renderValue(p.Value(name))
	}
}

// Children returns a function that mounts the component's JSX children.
func (p *Props) Children() func() {
	return p.Render("children")
}

// Func returns an event prop (onClick, onSelect, …) as a Go callback, or
// nil when absent.
func (p *Props) Func(name string) func() {
	v := p.raw(name)
	if !engine.IsCallable(v) {
		return nil
	}
	return func() { p.r.call(v) }
}

// Call calls a JS callback prop with Go values converted to JS.
func (p *Props) Call(name string, args ...any) {
	v := p.raw(name)
	if !engine.IsCallable(v) {
		return
	}
	jsArgs := make([]engine.Value, len(args))
	for i, a := range args {
		jsArgs[i] = p.r.propValue(a)
	}
	p.r.call(v, jsArgs...)
}

// RegisterColors adds named colors for TSX style objects and classes, such
// as a design system's tokens: style={{ color: "baseContent" }}.
func RegisterColors(colors map[string]style.Color) {
	colorMu.Lock()
	defer colorMu.Unlock()
	if colorRegistry == nil {
		colorRegistry = map[string]style.Color{}
	}
	for name, c := range colors {
		colorRegistry[strings.ToLower(name)] = c
	}
}

var (
	colorMu       sync.RWMutex
	colorRegistry map[string]style.Color
)

func namedColor(name string) (style.Color, bool) {
	colorMu.RLock()
	defer colorMu.RUnlock()
	c, ok := colorRegistry[strings.ToLower(name)]
	return c, ok
}

// NamedColor returns a color registered with RegisterColors, for Go
// components that take a color prop from TSX.
func NamedColor(name string) (style.Color, bool) { return namedColor(name) }

// componentFunc returns the JS function of a registered Go component: it
// builds the descriptor the renderer mounts.
func (r *runtime) componentFunc(id string) engine.Value {
	return r.rt.Function("Component", 1, func(_ *engine.Realm, _ engine.Value, args []engine.Value) (engine.Value, error) {
		props := arg(args, 0)
		o := r.realm.NewObject()
		_ = o.SetProp(r.realm, r.realm.KeyFromGoString("$iuf"), engine.StringValue(engine.FromHostString("go")))
		_ = o.SetProp(r.realm, r.realm.KeyFromGoString("id"), engine.StringValue(engine.FromHostString(id)))
		_ = o.SetProp(r.realm, r.realm.KeyFromGoString("props"), props)
		return engine.ObjectValue(o), nil
	})
}

// renderGo mounts a Go component descriptor.
func (r *runtime) renderGo(v engine.Value) {
	id := jsString(r.get(v, "id"))
	comp, ok := r.components[id]
	if !ok {
		panic("tsx: unknown component " + id)
	}
	props := r.get(v, "props")
	ui.Dynamic(func() {
		comp(&Props{r: r, v: props})
	})
}

// propsFromGo builds a JS object from a Go props map for RunEntry.
func (r *runtime) propsFromGo(props map[string]any) engine.Value {
	o := r.realm.NewObject()
	for name, v := range props {
		_ = o.SetProp(r.realm, r.realm.KeyFromGoString(name), r.propValue(v))
	}
	return engine.ObjectValue(o)
}

// propValue converts a Go value for a JS prop or callback argument, keeping
// Go callbacks callable and recursing into maps and slices.
func (r *runtime) propValue(v any) engine.Value {
	switch x := v.(type) {
	case nil:
		return engine.Null()
	case engine.Value:
		return x
	case GoFunc:
		return r.rt.Function("", 0, func(_ *engine.Realm, _ engine.Value, args []engine.Value) (engine.Value, error) {
			goArgs := make([]any, len(args))
			for i, a := range args {
				goArgs[i] = r.toGo(a)
			}
			return r.propValue(x(goArgs...)), nil
		})
	case map[string]any:
		o := r.realm.NewObject()
		for name, val := range x {
			_ = o.SetProp(r.realm, r.realm.KeyFromGoString(name), r.propValue(val))
		}
		return engine.ObjectValue(o)
	case []any:
		items := make([]engine.Value, len(x))
		for i, val := range x {
			items[i] = r.propValue(val)
		}
		return engine.ObjectValue(r.realm.NewArray(items...))
	default:
		return r.fromGo(v)
	}
}
