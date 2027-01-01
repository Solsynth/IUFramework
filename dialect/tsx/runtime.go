//go:build !js

package tsx

import (
	"fmt"
	"os"
	"strconv"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"

	"src.solsynth.dev/islandui/iuf/dialect"
)

// runtime is one JS realm running an IUF view's app: its modules, the
// installed iuf module and the reactive bindings it made.
type runtime struct {
	rt         *moejs.Runtime
	realm      *engine.Realm
	modules    map[string]engine.Value
	components map[string]Component

	script  *moejs.Script
	entry   string
	props   map[string]any
	restore map[string]any

	signals        []signalRecord
	frames         []componentFrame
	instances      map[string]int
	moduleSignals  int
	dynamicSignals int
	booting        bool
}

// componentFrame is one component call while the runtime renders: its
// name and instance tell its signals apart across reloads.
type componentFrame struct {
	name     string
	instance int
	next     int
}

// New returns a host that runs bundle and can swap in pushed code while
// keeping signal state. Under iuf dev it reads and watches the bundle
// named in the environment.
func New(bundle string) *dialect.Host {
	return newHost(bundle, "", nil)
}

// NewEntry is New for the named export of bundle, with props.
func NewEntry(bundle, entry string, props map[string]any) *dialect.Host {
	return newHost(bundle, entry, props)
}

func newHost(bundle, entry string, props map[string]any) *dialect.Host {
	code := bundle
	path := os.Getenv(dialect.DevBundleEnv)
	if path != "" {
		if data, err := os.ReadFile(path); err == nil {
			code = string(data)
		}
	}
	load := func(src string) (dialect.Runtime, error) {
		return compileRuntime(src, entry, props)
	}
	h := dialect.New(load, code)
	if path != "" {
		h.WatchFile(path)
	}
	return h
}

// Run returns a view function that runs bundle in a fresh JS realm and
// mounts what its default or App export returns. The bundle is the
// output of package bundler.
func Run(bundle string) func() {
	return New(bundle).View()
}

// RunEntry returns a view function that runs bundle in a fresh JS realm and
// mounts the named export (or its default/App export when entry is empty,
// "default" or "App") with props. Props values that are GoFuncs arrive as JS
// functions; maps, slices and scalars convert as JSON-like values.
func RunEntry(bundle, entry string, props map[string]any) func() {
	return NewEntry(bundle, entry, props).View()
}

func compileRuntime(code, entry string, props map[string]any) (dialect.Runtime, error) {
	script, err := moejs.CompileScript("bundle.js", code)
	if err != nil {
		return nil, fmt.Errorf("tsx: compile bundle.js: %w", err)
	}
	rt := moejs.NewRuntime(moejs.Options{MutableIntrinsics: true})
	return &runtime{
		rt:         rt,
		realm:      rt.Realm(),
		modules:    map[string]engine.Value{},
		components: map[string]Component{},
		script:     script,
		entry:      entry,
		props:      props,
		instances:  map[string]int{},
	}, nil
}

// Snapshot keeps the values of the runtime's signals for the next
// runtime.
func (r *runtime) Snapshot() map[string]any {
	return r.snapshotState()
}

// Mount boots the bundle in the current UI context, restoring the
// signals saved in restore, and renders the root export.
func (r *runtime) Mount(restore map[string]any) {
	r.restore = restore
	r.booting = true
	r.install()
	r.runScript("prelude.js", preludeSource())
	r.runCompiled("bundle.js", r.script)
	r.booting = false
	r.renderEntry(r.entry, r.props)
}

func (r *runtime) runScript(name, src string) {
	script, err := moejs.CompileScript(name, src)
	if err != nil {
		panic(fmt.Errorf("tsx: compile %s: %w", name, err))
	}
	r.runCompiled(name, script)
}

func (r *runtime) runCompiled(name string, script *moejs.Script) {
	if _, err := r.rt.RunScript(script); err != nil {
		panic(fmt.Errorf("tsx: run %s: %w", name, err))
	}
}

// pushFrame enters a component call; popFrame leaves it.
func (r *runtime) pushFrame(name string) {
	i := r.instances[name]
	r.instances[name] = i + 1
	r.frames = append(r.frames, componentFrame{name: name, instance: i})
}

func (r *runtime) popFrame() {
	r.frames = r.frames[:len(r.frames)-1]
}

// signalKey names a signal by its component call and index within it,
// or by its module or dynamic creation order outside components.
func (r *runtime) signalKey() string {
	if n := len(r.frames); n > 0 {
		f := &r.frames[n-1]
		i := f.next
		f.next++
		return fmt.Sprintf("%s#%d:%d", f.name, f.instance, i)
	}
	if r.booting {
		i := r.moduleSignals
		r.moduleSignals++
		return fmt.Sprintf("module:%d", i)
	}
	i := r.dynamicSignals
	r.dynamicSignals++
	return fmt.Sprintf("dynamic:%d", i)
}

// componentCall is __iuf_call: it runs a JSX component in a component
// frame and returns what it made.
func (r *runtime) componentCall(args []engine.Value) engine.Value {
	fn := arg(args, 0)
	props := arg(args, 1)
	name := jsString(r.get(fn, "name"))
	if name == "" {
		name = "component"
	}
	r.pushFrame(name)
	defer r.popFrame()
	return r.call(fn, props)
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
	call := r.native("__iuf_call", 2, func(args []engine.Value) engine.Value { return r.componentCall(args) })
	if err := r.realm.Global.SetProp(r.realm, r.realm.KeyFromGoString("__iuf_call"), call); err != nil {
		panic(err)
	}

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

// renderEntry mounts a named export of the bundle, or its default/App
// export when entry is empty, "default" or "App".
func (r *runtime) renderEntry(entry string, props map[string]any) {
	g := engine.ObjectValue(r.realm.Global)
	exp := r.get(g, "__iuf_exports")
	var v engine.Value
	switch entry {
	case "", "default", "App":
		v = r.get(exp, "default")
		if v.IsUndefined() || v.IsNull() {
			v = r.get(exp, "App")
		}
	default:
		v = r.get(exp, entry)
	}
	if v.IsUndefined() || v.IsNull() {
		panic(fmt.Errorf("tsx: the bundle exports no %q component", entry))
	}
	if engine.IsCallable(v) {
		func() {
			r.pushFrame("root")
			defer r.popFrame()
			v = r.call(v, r.propsFromGo(props))
		}()
	}
	r.renderValue(v)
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
