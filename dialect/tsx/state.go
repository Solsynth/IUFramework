//go:build !js

package tsx

import (
	"math"
	"reflect"

	"github.com/MoeForge/moejs/engine"

	"src.solsynth.dev/islandui/iuf/ui"
)

// maxStateDepth bounds how deep a signal value is kept across a reload.
const maxStateDepth = 64

// undefinedState keeps a signal that holds undefined distinct from one
// holding null.
type undefinedState struct{}

// signalRecord is a signal the runtime made, with the key that restores
// its value in the runtime that replaces this one.
type signalRecord struct {
	key string
	sig *ui.Signal[engine.Value]
}

// snapshotState returns the values of the runtime's signals as JSON-like
// Go values, omitting what cannot be restored.
func (r *runtime) snapshotState() map[string]any {
	out := make(map[string]any, len(r.signals))
	for _, rec := range r.signals {
		if v, ok := r.stateValue(rec.sig.Peek()); ok {
			out[rec.key] = v
		}
	}
	return out
}

// stateValue converts a JS value to the Go data Snapshot keeps, or
// reports false for values that cannot cross realms: functions, Dates,
// Maps, Sets, Go objects, cycles and anything else outside JSON-like
// data.
func (r *runtime) stateValue(v engine.Value) (any, bool) {
	switch v.Type() {
	case engine.TypeUndefined:
		return undefinedState{}, true
	case engine.TypeNull:
		return nil, true
	case engine.TypeBoolean:
		return v.AsBool(), true
	case engine.TypeNumber:
		f := v.AsNumber()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, false
		}
		return f, true
	case engine.TypeString:
		return v.AsString().GoString(), true
	case engine.TypeObject:
		if engine.IsCallable(v) {
			return nil, false
		}
		g, err := r.realm.ToGoStrict(v)
		if err != nil {
			return nil, false
		}
		return plainState(g, map[uintptr]bool{}, 0)
	default:
		return nil, false
	}
}

// plainState keeps JSON-like Go data from a JS export, rejecting values
// outside the allow list and shared or cyclic containers.
func plainState(v any, seen map[uintptr]bool, depth int) (any, bool) {
	if depth > maxStateDepth {
		return nil, false
	}
	switch x := v.(type) {
	case nil, bool, string,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return x, true
	case []any:
		if len(x) > 0 {
			if p := reflect.ValueOf(x).Pointer(); p != 0 {
				if seen[p] {
					return nil, false
				}
				seen[p] = true
				defer delete(seen, p)
			}
		}
		out := make([]any, len(x))
		for i, item := range x {
			g, ok := plainState(item, seen, depth+1)
			if !ok {
				return nil, false
			}
			out[i] = g
		}
		return out, true
	case map[string]any:
		if p := reflect.ValueOf(x).Pointer(); p != 0 {
			if seen[p] {
				return nil, false
			}
			seen[p] = true
			defer delete(seen, p)
		}
		out := make(map[string]any, len(x))
		for k, item := range x {
			g, ok := plainState(item, seen, depth+1)
			if !ok {
				return nil, false
			}
			out[k] = g
		}
		return out, true
	}
	return nil, false
}

// restoreValue converts saved state back into this realm's JS values.
func (r *runtime) restoreValue(saved any) (v engine.Value, ok bool) {
	defer func() {
		if recover() != nil {
			v, ok = engine.Value{}, false
		}
	}()
	if _, is := saved.(undefinedState); is {
		return engine.Undefined(), true
	}
	return r.fromGo(saved), true
}
