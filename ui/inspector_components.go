//go:build !iuf_noinspector

package ui

import (
	"runtime"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The components of the tree.
//
// A component in IUF is a plain Go function that makes elements, as
// Flutter's widgets are classes with a build method: there is no node of
// the framework to hang a name on. The inspector reads the functions on
// the stack when an element was made instead (the return addresses inspSrc
// kept), and shows the app's components that its parent's making did not
// run in as wrappers around its tag, as if a component made a node of its
// own:
//
//	<Root>
//	  <main.appView>
//	    <Column>
//	      <iui.TitleBar>
//	        <Column>
//	          <Text>Hello</Text>
//
// Closures stand for the function that wrote them, so an element made in
// a Children callback, a Show branch or a For row belongs to the component
// that wrote the callback, also when it is made later, after that
// component returned. An unexported function of a package called under an
// exported one of the same package (a helper of a widget's) is part of it,
// not a component of its own.
//
// The path is read from the return addresses once per node, when the tree
// first shows it.

// compFrame is a frame of a stack as the component tree reads it.
type compFrame struct {
	pkg  string // the package's import path
	name string // the function in it, as Foo, T.M or App.view
	// exported says the function's name starts uppercase, which a helper
	// inside a widget's package does not.
	exported bool
}

// show is the namespace and name the tree shows the frame as: the last
// part of the package's path and the function, as iui.Frame or
// main.appView.
func (f compFrame) show() string {
	pkg := f.pkg
	if i := strings.LastIndexByte(pkg, '/'); i >= 0 {
		pkg = pkg[i+1:]
	}
	return pkg + "." + f.name
}

// compPath returns the components that made node id, outermost first, or
// nil when there are none (or the node's making was not noted).
func (in *inspector) compPath(id nodeID) []string {
	if int(id) >= len(in.src) {
		return nil
	}
	e := in.e
	s := &in.src[id]
	if s.gen != e.n(id).gen {
		return nil
	}
	if s.comped {
		return s.comp
	}
	s.comped = true
	s.comp = in.compPathOf(s.pc[:s.n])
	return s.comp
}

// compPathOf reads the components of a stack's return addresses, from the
// innermost call out.
func (in *inspector) compPathOf(pcs []uintptr) []string {
	if len(pcs) == 0 {
		return nil
	}
	var inner []compFrame
	frames := runtime.CallersFrames(pcs)
	for {
		f, more := frames.Next()
		if cf, ok := compFunc(f.Function); ok {
			inner = append(inner, cf)
		}
		if !more {
			break
		}
	}
	if len(inner) == 0 {
		return nil
	}
	// Unexported helpers of a package under an exported function of it
	// are part of that component.
	keep := make([]bool, len(inner))
	next := -1
	for i := len(inner) - 1; i >= 0; i-- {
		f := inner[i]
		if !f.exported && next >= 0 && inner[next].exported && inner[next].pkg == f.pkg {
			continue
		}
		keep[i] = true
		next = i
	}
	// Outermost first, consecutive calls of the same function (a closure
	// under what wrote it, a function calling itself synchronously) one.
	var out []string
	prev := compFrame{}
	have := false
	for i := len(inner) - 1; i >= 0; i-- {
		if !keep[i] {
			continue
		}
		f := inner[i]
		if have && f == prev {
			continue
		}
		prev, have = f, true
		name := f.show()
		if in.compNames != nil {
			if s, ok := in.compNames[name]; ok {
				name = s
			} else {
				in.compNames[name] = name
			}
		} else {
			in.compNames = map[string]string{name: name}
		}
		out = append(out, name)
	}
	return out
}

// compFunc reads a frame's function name (runtime.Frame.Function) as a
// component, reporting false for what is not one: package ui's own calls,
// the module's internals, the runtime's machinery and tests'.
func compFunc(fn string) (compFrame, bool) {
	if fn == "" || strings.HasPrefix(fn, uiPackage) || strings.HasPrefix(fn, "src.solsynth.dev/islandui/iuf/internal/reactive.") ||
		strings.HasPrefix(fn, "runtime.") || strings.HasPrefix(fn, "testing.") || strings.HasPrefix(fn, "reflect.") {
		return compFrame{}, false
	}
	fn = stripBrackets(fn)
	fn = stripClosures(fn)
	if strings.HasSuffix(fn, "-fm") {
		fn = fn[:len(fn)-3]
	}
	slash := strings.LastIndexByte(fn, '/')
	dot := strings.IndexByte(fn[slash+1:], '.')
	if dot < 0 {
		return compFrame{}, false
	}
	dot += slash + 1
	pkg, sym := fn[:dot], fn[dot+1:]
	if sym == "" {
		return compFrame{}, false
	}
	if strings.HasPrefix(sym, "(*") {
		// A pointer receiver's method, as (*App).view.
		if i := strings.Index(sym, ")."); i >= 0 {
			sym = sym[2:i] + sym[i+1:]
		}
	}
	sym = strings.TrimPrefix(sym, "*")
	if sym == "" {
		return compFrame{}, false
	}
	last := sym
	if i := strings.LastIndexByte(last, '.'); i >= 0 {
		last = last[i+1:]
	}
	r, _ := utf8.DecodeRuneInString(last)
	return compFrame{pkg: pkg, name: sym, exported: unicode.IsUpper(r)}, true
}

// stripBrackets removes type arguments of generic functions, as in
// pkg.Map[int, string].
func stripBrackets(s string) string {
	if !strings.ContainsRune(s, '[') {
		return s
	}
	var b strings.Builder
	depth := 0
	for i := range len(s) {
		switch s[i] {
		case '[':
			depth++
		case ']':
			if depth > 0 {
				depth--
			} else {
				b.WriteByte(s[i])
			}
		default:
			if depth == 0 {
				b.WriteByte(s[i])
			}
		}
	}
	return b.String()
}

// stripClosures cuts the suffix a closure adds to the function that wrote
// it: .func1, .func1.1 and the like.
func stripClosures(s string) string {
	for {
		i := strings.LastIndex(s, ".func")
		if i < 0 || i+5 >= len(s) {
			return s
		}
		rest := s[i+5:]
		if rest[0] < '0' || rest[0] > '9' {
			return s
		}
		ok := true
		for j := 1; j < len(rest); j++ {
			if c := rest[j]; (c < '0' || c > '9') && c != '.' {
				ok = false
				break
			}
		}
		if !ok {
			return s
		}
		s = s[:i]
	}
}

// splitComps returns the components path adds around an element under ctx,
// and the context of what is inside the element. path may start at any
// outer component still on the stack (a callback's writer) and miss those
// that returned: the longest part of ctx that path starts with is what
// the two agree on.
func splitComps(ctx, path []string) (added, next []string) {
	k := min(len(ctx), len(path))
	for ; k > 0; k-- {
		if slices.Equal(path[:k], ctx[len(ctx)-k:]) {
			break
		}
	}
	if k == len(path) {
		return nil, ctx
	}
	added = path[k:]
	next = make([]string, 0, len(ctx)+len(added))
	next = append(next, ctx...)
	next = append(next, added...)
	return added, next
}

// compKey names a component's wrapper around an element: the wrappers of
// the element from the outermost down to this one, joined.
func compKey(names []string) string { return strings.Join(names, "\x00") }

// setCompOpen opens or closes a component's wrapper in the tree.
func (in *inspector) setCompOpen(key inspKey, open bool) {
	if in.compOpen == nil {
		in.compOpen = map[inspKey]bool{}
	}
	in.compOpen[key] = open
	in.refresh()
}

// openComps opens in the tree the components around node id, on the path
// from the root to it, and the wrappers of id itself.
func (in *inspector) openComps(id nodeID) {
	if in.compOpen == nil {
		return
	}
	e := in.e
	var chain []nodeID
	for a := id; a != 0; a = e.n(a).parent {
		chain = append(chain, a)
	}
	slices.Reverse(chain)
	var ctx []string
	for _, a := range chain {
		added, next := splitComps(ctx, in.compPath(a))
		for i := range added {
			delete(in.compOpen, inspKey{id: a, comp: compKey(added[:i+1])})
		}
		ctx = next
	}
}
