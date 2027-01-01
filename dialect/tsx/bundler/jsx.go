//go:build !js

package bundler

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/MoeForge/moejs/syntax"
)

// The JSX lowering pass. esbuild has no hook between its parse and print,
// so each module first goes through esbuild's classic JSX transform
// (`<Box a={x()}>hi {y}</Box>` becomes `__jsx(Box, { a: x() }, "hi ", y)`
// in CommonJS), and this pass rewrites each call:
//
//   - host elements and components stay a __jsx call, with every
//     non-event prop wrapped as a thunk `() => (expr)` and style object
//     values wrapped the same way, so the runtime binds them to signals
//     reactively; events (on*) stay functions.
//   - children that are not literals or JSX calls are wrapped as thunks.
//   - `<If>` and `<Each>` become __if and __each calls.
//   - `<>...</>` becomes a __frag call.

const (
	jsxFactory  = "__jsx"
	jsxFragment = "__frag"
)

// lower rewrites the JSX calls of src, a module after esbuild's transform.
func lower(file, src string) (string, error) {
	prog, err := syntax.ParseScript(file, src, syntax.Options{})
	if err != nil {
		return "", fmt.Errorf("%s: the transformed module does not parse: %w", file, err)
	}
	l := &lowerer{file: file, src: src}
	syntax.Inspect(prog, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok {
			if id, ok := c.Callee.(*syntax.Ident); ok && id.Name == jsxFactory {
				l.calls = append(l.calls, c)
			}
		}
		return true
	})
	sort.SliceStable(l.calls, func(i, j int) bool { return l.calls[i].Pos < l.calls[j].Pos })
	out, err := l.rewrite(0, len(src))
	if err != nil {
		return "", err
	}
	return out, nil
}

type lowerer struct {
	file  string
	src   string
	calls []*syntax.CallExpr
}

func (l *lowerer) errorf(pos int, format string, args ...any) error {
	line, col := 1, 1
	for i := range min(pos, len(l.src)) {
		if l.src[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return fmt.Errorf("%s:%d:%d: %s", l.file, line, col, fmt.Sprintf(format, args...))
}

// rewrite returns src[start:end] with every JSX call lowered.
func (l *lowerer) rewrite(start, end int) (string, error) {
	var b strings.Builder
	pos := start
	for _, c := range l.calls {
		if c.Pos < pos || c.Pos < start || c.End > end {
			continue
		}
		b.WriteString(l.src[pos:c.Pos])
		s, err := l.call(c)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
		pos = c.End
	}
	b.WriteString(l.src[pos:end])
	return b.String(), nil
}

// call lowers one __jsx(...) call.
func (l *lowerer) call(c *syntax.CallExpr) (string, error) {
	for _, a := range c.Args {
		if _, ok := a.(*syntax.SpreadElem); ok {
			return "", l.errorf(c.Pos, "spread arguments to %s are not supported", jsxFactory)
		}
	}
	if len(c.Args) == 0 {
		return "", l.errorf(c.Pos, "%s takes a tag", jsxFactory)
	}
	if id, ok := c.Args[0].(*syntax.Ident); ok {
		switch id.Name {
		case "If":
			return l.ifElement(c)
		case "Each":
			return l.eachElement(c)
		case jsxFragment:
			return l.fragment(c)
		}
	}
	tag, err := l.rewrite(pos(c.Args[0]), end(c.Args[0]))
	if err != nil {
		return "", err
	}
	props := "null"
	var children []syntax.Expr
	if len(c.Args) >= 2 {
		switch p := c.Args[1].(type) {
		case *syntax.NullLit:
			props = "null"
		case *syntax.ObjectLit:
			props, err = l.props(p)
			if err != nil {
				return "", err
			}
		default:
			return "", l.errorf(pos(p), "JSX props must be an object literal; spread or computed props are not supported yet")
		}
	}
	if len(c.Args) > 2 {
		children = c.Args[2:]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s(%s, %s", jsxFactory, tag, props)
	for _, ch := range children {
		s, err := l.child(ch)
		if err != nil {
			return "", err
		}
		b.WriteString(", ")
		b.WriteString(s)
	}
	b.WriteByte(')')
	return b.String(), nil
}

// props rewrites an object literal of JSX props.
func (l *lowerer) props(obj *syntax.ObjectLit) (string, error) {
	var parts []string
	for _, p := range obj.Props {
		if p.Kind == syntax.PropSpread {
			return "", l.errorf(p.Pos, "spread props are not supported yet; write the props out")
		}
		if p.Computed {
			return "", l.errorf(p.Pos, "computed JSX prop names are not supported")
		}
		name, err := propName(p.Key)
		if err != nil {
			return "", l.errorf(p.Pos, "%v", err)
		}
		key := propKey(name)
		switch {
		case isEventProp(name):
			if p.Kind == syntax.PropMethod {
				parts = append(parts, l.src[p.Pos:p.End])
				continue
			}
			if p.Kind != syntax.PropInit && p.Kind != syntax.PropShorthand {
				return "", l.errorf(p.Pos, "unsupported prop form for %q", name)
			}
			val, err := l.rewrite(pos(p.Value), end(p.Value))
			if err != nil {
				return "", err
			}
			parts = append(parts, key+": "+val)
		case name == "key" || name == "ref":
			val, err := l.rewrite(pos(p.Value), end(p.Value))
			if err != nil {
				return "", err
			}
			parts = append(parts, key+": "+val)
		case name == "style":
			val, err := l.styleValue(p.Value)
			if err != nil {
				return "", err
			}
			parts = append(parts, key+": () => ("+val+")")
		default:
			if p.Kind != syntax.PropInit && p.Kind != syntax.PropShorthand {
				return "", l.errorf(p.Pos, "unsupported prop form for %q", name)
			}
			val, err := l.rewrite(pos(p.Value), end(p.Value))
			if err != nil {
				return "", err
			}
			parts = append(parts, key+": () => ("+val+")")
		}
	}
	return "{" + strings.Join(parts, ", ") + "}", nil
}

// styleValue rewrites a style object literal: every value becomes a thunk
// `() => (expr)` so the runtime can bind each property reactively.
func (l *lowerer) styleValue(e syntax.Expr) (string, error) {
	obj, ok := e.(*syntax.ObjectLit)
	if !ok {
		return l.rewrite(pos(e), end(e))
	}
	var parts []string
	for _, p := range obj.Props {
		if p.Kind == syntax.PropSpread {
			return "", l.errorf(p.Pos, "spread in style is not supported yet")
		}
		if p.Computed {
			return "", l.errorf(p.Pos, "computed style keys are not supported")
		}
		name, err := propName(p.Key)
		if err != nil {
			return "", l.errorf(p.Pos, "%v", err)
		}
		if p.Kind != syntax.PropInit && p.Kind != syntax.PropShorthand {
			return "", l.errorf(p.Pos, "unsupported style value form for %q", name)
		}
		val, err := l.rewrite(pos(p.Value), end(p.Value))
		if err != nil {
			return "", err
		}
		if isLiteral(p.Value) {
			parts = append(parts, propKey(name)+": "+val)
		} else {
			parts = append(parts, propKey(name)+": () => ("+val+")")
		}
	}
	return "{" + strings.Join(parts, ", ") + "}", nil
}

// child compiles one JSX child expression.
func (l *lowerer) child(e syntax.Expr) (string, error) {
	val, err := l.rewrite(pos(e), end(e))
	if err != nil {
		return "", err
	}
	switch e.(type) {
	case *syntax.StringLit, *syntax.NumberLit, *syntax.BoolLit, *syntax.NullLit:
		return val, nil
	case *syntax.CallExpr:
		// A nested JSX call (or __frag/__if/__each) already builds a
		// descriptor or array; anything else is a dynamic value.
		if c, ok := e.(*syntax.CallExpr); ok {
			if id, ok := c.Callee.(*syntax.Ident); ok {
				switch id.Name {
				case jsxFactory, jsxFragment, "__if", "__each":
					return val, nil
				}
			}
		}
	}
	return "() => (" + val + ")", nil
}

// childrenValue compiles a list of children as one value: undefined,
// the child, or an array of them.
func (l *lowerer) childrenValue(children []syntax.Expr) (string, error) {
	switch len(children) {
	case 0:
		return "undefined", nil
	case 1:
		return l.child(children[0])
	}
	parts := make([]string, 0, len(children))
	for _, ch := range children {
		s, err := l.child(ch)
		if err != nil {
			return "", err
		}
		parts = append(parts, s)
	}
	return "[" + strings.Join(parts, ", ") + "]", nil
}

func (l *lowerer) fragment(c *syntax.CallExpr) (string, error) {
	var children []syntax.Expr
	if len(c.Args) > 2 {
		children = c.Args[2:]
	}
	parts := make([]string, 0, len(children))
	for _, ch := range children {
		s, err := l.child(ch)
		if err != nil {
			return "", err
		}
		parts = append(parts, s)
	}
	return jsxFragment + "(" + strings.Join(parts, ", ") + ")", nil
}

// flowProps reads the props of If or Each, allowing only the named ones.
func (l *lowerer) flowProps(c *syntax.CallExpr, name string, allowed ...string) (map[string]syntax.Expr, error) {
	out := map[string]syntax.Expr{}
	if len(c.Args) < 2 {
		return out, nil
	}
	obj, ok := c.Args[1].(*syntax.ObjectLit)
	if !ok {
		if _, ok := c.Args[1].(*syntax.NullLit); ok {
			return out, nil
		}
		return nil, l.errorf(pos(c.Args[1]), "<%s> props must be an object literal", name)
	}
	for _, p := range obj.Props {
		if p.Kind == syntax.PropSpread {
			return nil, l.errorf(p.Pos, "<%s> takes no spread props", name)
		}
		if p.Computed {
			return nil, l.errorf(p.Pos, "<%s> takes no computed props", name)
		}
		k, err := propName(p.Key)
		if err != nil {
			return nil, l.errorf(p.Pos, "%v", err)
		}
		ok := slices.Contains(allowed, k)
		if !ok {
			return nil, l.errorf(p.Pos, "<%s> takes %s, not %q", name, strings.Join(allowed, ", "), k)
		}
		out[k] = p.Value
	}
	return out, nil
}

func (l *lowerer) ifElement(c *syntax.CallExpr) (string, error) {
	attrs, err := l.flowProps(c, "If", "when", "else")
	if err != nil {
		return "", err
	}
	when, ok := attrs["when"]
	if !ok {
		return "", l.errorf(c.Pos, "<If> needs `when`")
	}
	var children []syntax.Expr
	if len(c.Args) > 2 {
		children = c.Args[2:]
	}
	thenVal, err := l.childrenValue(children)
	if err != nil {
		return "", err
	}
	whenSrc, err := l.rewrite(pos(when), end(when))
	if err != nil {
		return "", err
	}
	out := "__if(() => (" + whenSrc + "), () => (" + thenVal + ")"
	if els, ok := attrs["else"]; ok {
		src, err := l.rewrite(pos(els), end(els))
		if err != nil {
			return "", err
		}
		out += ", () => (" + src + ")"
	}
	return out + ")", nil
}

func (l *lowerer) eachElement(c *syntax.CallExpr) (string, error) {
	attrs, err := l.flowProps(c, "Each", "of", "key")
	if err != nil {
		return "", err
	}
	of, ok := attrs["of"]
	if !ok {
		return "", l.errorf(c.Pos, "<Each> needs `of`")
	}
	var children []syntax.Expr
	if len(c.Args) > 2 {
		children = c.Args[2:]
	}
	if len(children) != 1 {
		return "", l.errorf(c.Pos, "<Each> takes one child: a function rendering an item, `{(item, index) => ...}`")
	}
	switch children[0].(type) {
	case *syntax.StringLit, *syntax.NumberLit, *syntax.BoolLit, *syntax.NullLit:
		return "", l.errorf(pos(children[0]), "<Each> takes one child: a function rendering an item")
	}
	ofSrc, err := l.rewrite(pos(of), end(of))
	if err != nil {
		return "", err
	}
	rowSrc, err := l.rewrite(pos(children[0]), end(children[0]))
	if err != nil {
		return "", err
	}
	out := "__each(() => (" + ofSrc + "), " + rowSrc
	if key, ok := attrs["key"]; ok {
		src, err := l.rewrite(pos(key), end(key))
		if err != nil {
			return "", err
		}
		out += ", " + src
	}
	return out + ")", nil
}

func propName(key syntax.Expr) (string, error) {
	switch k := key.(type) {
	case *syntax.Ident:
		return k.Name, nil
	case *syntax.StringLit:
		return k.Value, nil
	}
	return "", fmt.Errorf("props must be named by an identifier or string")
}

func propKey(name string) string {
	ok := name != ""
	for i, r := range name {
		if !(unicode.IsLetter(r) || r == '_' || r == '$' || (i > 0 && unicode.IsDigit(r))) {
			ok = false
			break
		}
	}
	if ok {
		return name
	}
	return strconv.Quote(name)
}

func isEventProp(name string) bool {
	if len(name) <= 2 || !strings.HasPrefix(name, "on") {
		return false
	}
	r := rune(name[2])
	return unicode.IsUpper(r)
}

func isLiteral(e syntax.Expr) bool {
	switch e.(type) {
	case *syntax.StringLit, *syntax.NumberLit, *syntax.BoolLit, *syntax.NullLit:
		return true
	}
	return false
}

// pos and end are where a node starts and ends in its source.
func pos(n syntax.Node) int { p, _ := n.Range(); return p }
func end(n syntax.Node) int { _, e := n.Range(); return e }
