//go:build !js

package tsx

import (
	"github.com/MoeForge/moejs/engine"

	"src.solsynth.dev/islandui/iuf/internal/reactive"
	"src.solsynth.dev/islandui/iuf/ui"
)

// signal is `signal(value)`: a function reading the value, with set and
// update. The value lives in an IUF signal, so a read inside a JSX
// binding or effect tracks it in IUF's reactive graph.
func (r *runtime) newSignal(args []engine.Value) engine.Value {
	key := r.signalKey()
	init := arg(args, 0)
	if r.restore != nil {
		if saved, ok := r.restore[key]; ok {
			if v, ok := r.restoreValue(saved); ok {
				init = v
			}
		}
	}
	s := ui.NewSignalFunc[engine.Value](init, engine.SameValue)
	r.signals = append(r.signals, signalRecord{key: key, sig: s})
	read := r.rt.Function("", 0, func(_ *engine.Realm, _ engine.Value, _ []engine.Value) (engine.Value, error) {
		return s.Get(), nil
	})
	set := r.native("set", 1, func(args []engine.Value) engine.Value {
		v := arg(args, 0)
		s.Set(v)
		return v
	})
	update := r.native("update", 1, func(args []engine.Value) engine.Value {
		fn := arg(args, 0)
		v := r.call(fn, s.Peek())
		s.Set(v)
		return v
	})
	obj := read.AsObject()
	_ = obj.SetProp(r.realm, r.realm.KeyFromGoString("set"), set)
	_ = obj.SetProp(r.realm, r.realm.KeyFromGoString("update"), update)
	return read
}

// computed is `computed(fn)`: a memo over the values fn reads.
func (r *runtime) newComputed(args []engine.Value) engine.Value {
	fn := arg(args, 0)
	m := ui.NewMemoFunc[engine.Value](func() engine.Value {
		return r.call(fn)
	}, engine.SameValue)
	return r.native("", 0, func([]engine.Value) engine.Value { return m.Get() })
}

// effect is `effect(fn)`: fn runs now and again when what it reads
// changes; a function it returns runs before the next run and on cleanup.
func (r *runtime) newEffect(args []engine.Value) engine.Value {
	fn := arg(args, 0)
	ui.Effect(func() {
		out := r.call(fn)
		if engine.IsCallable(out) {
			ui.OnCleanup(func() { r.call(out) })
		}
	})
	return engine.Undefined()
}

// batch is `batch(fn)`: writes inside fn apply together.
func (r *runtime) newBatch(args []engine.Value) engine.Value {
	fn := arg(args, 0)
	var out engine.Value
	reactive.Batch(func() { out = r.call(fn) })
	return out
}
