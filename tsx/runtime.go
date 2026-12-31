//go:build !js

package tsx

import (
	"fmt"
	"strconv"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"
)

// runtime is one JS realm running an IUF view's app: its modules, the
// installed iuf module and the reactive bindings it made.
type runtime struct {
	rt      *moejs.Runtime
	realm   *engine.Realm
	modules map[string]engine.Value
}

// Run returns a view function that runs bundle in a fresh JS realm and
// mounts what its default or App export returns. The bundle is the
// output of package bundler.
func Run(bundle string) func() {
	return func() {
		r := newRuntime()
		r.boot(bundle)
		r.renderRoot()
	}
}

func newRuntime() *runtime {
	rt := moejs.NewRuntime(moejs.Options{MutableIntrinsics: true})
	return &runtime{rt: rt, realm: rt.Realm(), modules: map[string]engine.Value{}}
}

func (r *runtime) boot(bundle string) {
	r.install()
	r.runScript("prelude.js", preludeSource())
	r.runScript("bundle.js", bundle)
}

func (r *runtime) runScript(name, src string) {
	script, err := moejs.CompileScript(name, src)
	if err != nil {
		panic(fmt.Errorf("tsx: compile %s: %w", name, err))
	}
	if _, err := r.rt.RunScript(script); err != nil {
		panic(fmt.Errorf("tsx: run %s: %w", name, err))
	}
}

// install sets up global require and the iuf module.
func (r *runtime) install() {
	mod := r.realm.NewObject()
	set := func(name string, v engine.Value) {
		if err := mod.SetProp(r.realm, r.realm.KeyFromGoString(name), v); err != nil {
			panic(err)
		}
	}
	for _, tag := range []string{"Box", "Row", "Column", "Text", "Button", "PrimaryButton", "Scroll", "AnimatedView"} {
		set(tag, r.fromGo(tag))
	}
	set("signal", r.native("signal", 1, func(args []engine.Value) engine.Value { return r.newSignal(args) }))
	set("computed", r.native("computed", 1, func(args []engine.Value) engine.Value { return r.newComputed(args) }))
	set("effect", r.native("effect", 1, func(args []engine.Value) engine.Value { return r.newEffect(args) }))
	set("batch", r.native("batch", 1, func(args []engine.Value) engine.Value { return r.newBatch(args) }))
	r.modules["iuf"] = engine.ObjectValue(mod)

	req := r.native("require", 1, func(args []engine.Value) engine.Value {
		name := jsString(arg(args, 0))
		if m, ok := r.modules[name]; ok {
			return m
		}
		if exports, ok := registeredModule(name); ok {
			m := r.buildModule(name, exports)
			r.modules[name] = m
			return m
		}
		panic(fmt.Errorf("tsx: module %q is not available", name))
	})
	if err := r.realm.Global.SetProp(r.realm, r.realm.KeyFromGoString("require"), req); err != nil {
		panic(err)
	}
}

func (r *runtime) native(name string, length int, fn func(args []engine.Value) engine.Value) engine.Value {
	return r.rt.Function(name, length, func(_ *engine.Realm, _ engine.Value, args []engine.Value) (engine.Value, error) {
		return fn(args), nil
	})
}

// renderRoot calls the bundle's default or App export and mounts what it
// returns in the current UI context.
func (r *runtime) renderRoot() {
	g := engine.ObjectValue(r.realm.Global)
	exp := r.get(g, "__iuf_exports")
	var entry engine.Value
	if exp.IsObject() {
		if d := r.get(exp, "default"); engine.IsCallable(d) {
			entry = d
		} else if a := r.get(exp, "App"); engine.IsCallable(a) {
			entry = a
		} else if !d.IsUndefined() && !d.IsNull() {
			entry = d
		}
	}
	if entry.IsUndefined() || entry.IsNull() {
		panic(fmt.Errorf("tsx: the entry exports no default or App component"))
	}
	if engine.IsCallable(entry) {
		r.renderValue(r.call(entry))
		return
	}
	r.renderValue(entry)
}

func arg(args []engine.Value, i int) engine.Value {
	if i < len(args) {
		return args[i]
	}
	return engine.Undefined()
}

func (r *runtime) fromGo(v any) engine.Value {
	if o, ok := v.(*engine.Object); ok {
		return engine.ObjectValue(o)
	}
	val, err := r.rt.FromGo(v)
	if err != nil {
		panic(fmt.Errorf("tsx: Go value to JS: %w", err))
	}
	return val
}

func (r *runtime) toGo(v engine.Value) any {
	out, err := r.rt.ToGo(v)
	if err != nil {
		panic(fmt.Errorf("tsx: JS value to Go: %w", err))
	}
	return out
}

func (r *runtime) get(v engine.Value, key string) engine.Value {
	if !v.IsObject() {
		return engine.Undefined()
	}
	out, err := r.rt.Get(v, key)
	if err != nil {
		panic(fmt.Errorf("tsx: get %q: %w", key, err))
	}
	return out
}

func (r *runtime) getIndex(v engine.Value, i int) engine.Value {
	return r.get(v, strconv.Itoa(i))
}

func (r *runtime) call(fn engine.Value, args ...engine.Value) engine.Value {
	if !engine.IsCallable(fn) {
		panic(fmt.Errorf("tsx: value is not callable"))
	}
	out, err := r.rt.CallFunction(fn, engine.Undefined(), args...)
	if err != nil {
		panic(fmt.Errorf("tsx: JS call: %w", err))
	}
	return out
}

// resolve unwraps a prop or child value: a function is a compiler thunk
// and is called; any other value is converted from Go.
func (r *runtime) resolve(raw any) engine.Value {
	if o, ok := raw.(*engine.Object); ok {
		v := engine.ObjectValue(o)
		if engine.IsCallable(v) {
			return r.call(v)
		}
		return v
	}
	return r.fromGo(raw)
}

// fnOf returns a raw prop as a callable engine.Value when it is one.
func (r *runtime) fnOf(raw any) (engine.Value, bool) {
	o, ok := raw.(*engine.Object)
	if !ok {
		return engine.Undefined(), false
	}
	v := engine.ObjectValue(o)
	if !engine.IsCallable(v) {
		return engine.Undefined(), false
	}
	return v, true
}

// dynOf returns a compiler thunk from a raw prop value.
func (r *runtime) dynOf(raw any) (engine.Value, bool) {
	o, ok := raw.(*engine.Object)
	if !ok {
		return engine.Undefined(), false
	}
	v := engine.ObjectValue(o)
	if !engine.IsCallable(v) {
		return engine.Undefined(), false
	}
	return v, true
}

// prop returns a function giving a prop's current value, calling its
// compiler thunk if it is one.
func (r *runtime) prop(raw any) func() engine.Value {
	if fn, ok := r.dynOf(raw); ok {
		return func() engine.Value { return r.call(fn) }
	}
	v := r.fromGo(raw)
	return func() engine.Value { return v }
}

func jsString(v engine.Value) string {
	switch v.Type() {
	case engine.TypeUndefined, engine.TypeNull:
		return ""
	case engine.TypeString:
		return v.AsString().GoString()
	default:
		return v.String()
	}
}

func truthy(v engine.Value) bool {
	switch v.Type() {
	case engine.TypeUndefined, engine.TypeNull:
		return false
	case engine.TypeBoolean:
		return v.AsBool()
	case engine.TypeNumber:
		n := v.AsNumber()
		return n != 0 && n == n
	case engine.TypeString:
		return v.AsString().GoString() != ""
	}
	return true
}
