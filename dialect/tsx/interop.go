//go:build !js

package tsx

import (
	"maps"
	"sync"

	"github.com/MoeForge/moejs/engine"
)

// GoFunc is a Go function TSX calls: arguments arrive as Go values
// exported from JS (string, bool, int64/float64, []any, map[string]any)
// and its result enters JS as a value.
type GoFunc = func(args ...any) any

var (
	registryMu sync.RWMutex
	registry   = map[string]map[string]any{}
)

// Register publishes a Go module TSX can import: `import { greet } from
// "app/native"`. Exports that are GoFunc are callable from JavaScript;
// other values are converted with the engine's Go-to-JS conversion.
//
// Register before the app's view runs; register into a fresh module name
// for each test.
func Register(module string, exports map[string]any) {
	if module == "" || module == "iuf" {
		panic("tsx: Register needs a module name other than \"iuf\"")
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	m := registry[module]
	if m == nil {
		m = map[string]any{}
		registry[module] = m
	}
	maps.Copy(m, exports)
}

func registeredModule(module string) (map[string]any, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	m, ok := registry[module]
	if !ok {
		return nil, false
	}
	out := make(map[string]any, len(m))
	maps.Copy(out, m)
	return out, true
}

func (r *runtime) buildModule(module string, exports map[string]any) engine.Value {
	obj := r.realm.NewObject()
	for name, v := range exports {
		var val engine.Value
		switch fn := v.(type) {
		case func(args ...any) any:
			val = r.native(name, 0, func(args []engine.Value) engine.Value {
				goArgs := make([]any, len(args))
				for i, a := range args {
					goArgs[i] = r.toGo(a)
				}
				return r.propValue(fn(goArgs...))
			})
		case Component:
			id := module + "." + name
			r.components[id] = fn
			val = r.componentFunc(id)
		default:
			val = r.fromGo(v)
		}
		if err := obj.SetProp(r.realm, r.realm.KeyFromGoString(name), val); err != nil {
			panic(err)
		}
	}
	return engine.ObjectValue(obj)
}
