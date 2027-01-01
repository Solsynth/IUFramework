//go:build !js

package tsx

import (
	"fmt"
	"strings"
	"time"

	"github.com/MoeForge/moejs/engine"

	"src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/tw"
	"src.solsynth.dev/islandui/iuf/ui"
)

// renderValue mounts a descriptor, array, thunk or scalar in the current
// UI context.
func (r *runtime) renderValue(v engine.Value) {
	switch v.Type() {
	case engine.TypeUndefined, engine.TypeNull:
		return
	case engine.TypeBoolean:
		if !v.AsBool() {
			return
		}
		return
	case engine.TypeString, engine.TypeNumber:
		ui.Text(r.textOf(v))
		return
	case engine.TypeObject:
		if engine.IsArray(v) {
			n := int(v.AsObject().ArrayLength())
			for i := range n {
				r.renderValue(r.getIndex(v, i))
			}
			return
		}
		if engine.IsCallable(v) {
			ui.Dynamic(func() { r.renderValue(r.call(v)) })
			return
		}
		r.renderDescriptor(v)
		return
	case engine.TypeSymbol, engine.TypeBigInt:
		ui.Text(r.textOf(v))
		return
	}
}

func (r *runtime) renderDescriptor(v engine.Value) {
	kind := r.get(v, "$iuf")
	if !kind.IsString() {
		panic(fmt.Errorf("tsx: expected an element, got %s", kind.String()))
	}
	switch kind.AsString().GoString() {
	case "host":
		r.renderHost(v)
	case "go":
		r.renderGo(v)
	case "if":
		r.renderIf(v)
	case "each":
		r.renderEach(v)
	default:
		panic(fmt.Errorf("tsx: unknown descriptor %q", kind.AsString().GoString()))
	}
}

func (r *runtime) renderHost(v engine.Value) {
	tag := jsString(r.get(v, "tag"))
	props := r.get(v, "props")
	children := r.get(v, "children")
	switch tag {
	case "Text":
		el := ui.Text(r.textFunc(children))
		r.applyProps(el, props)
		return
	case "Button", "PrimaryButton":
		var el ui.Element
		if tag == "Button" {
			el = ui.Button(r.textFunc(children))
		} else {
			el = ui.PrimaryButton(r.textFunc(children))
		}
		r.applyProps(el, props)
		return
	}
	var el ui.Element
	switch tag {
	case "Box":
		el = ui.Box()
	case "Row":
		el = ui.Row()
	case "Column":
		el = ui.Column()
	case "Scroll":
		el = ui.ScrollView()
	case "AnimatedView":
		el = ui.AnimatedView(r.animationFromProps(props))
	default:
		panic(fmt.Errorf("tsx: unknown host element %q", tag))
	}
	r.applyProps(el, props)
	el.Children(func() {
		n := int(r.arrayLen(children))
		for i := range n {
			r.renderValue(r.getIndex(children, i))
		}
	})
}

// textFunc binds a Text or Button label to its children: literals are
// joined now, and thunks are called inside the binding so signals they
// read update the text itself.
func (r *runtime) textFunc(children engine.Value) func() string {
	n := int(r.arrayLen(children))
	parts := make([]engine.Value, n)
	for i := range parts {
		parts[i] = r.getIndex(children, i)
	}
	return func() string {
		var b strings.Builder
		for _, p := range parts {
			val := p
			if engine.IsCallable(val) {
				val = r.call(val)
			}
			b.WriteString(r.textOf(val))
		}
		return b.String()
	}
}

func (r *runtime) textOf(v engine.Value) string {
	switch v.Type() {
	case engine.TypeUndefined, engine.TypeNull:
		return ""
	case engine.TypeString:
		return v.AsString().GoString()
	case engine.TypeNumber, engine.TypeBoolean:
		return v.String()
	case engine.TypeObject:
		if engine.IsArray(v) {
			var b strings.Builder
			n := int(v.AsObject().ArrayLength())
			for i := range n {
				b.WriteString(r.textOf(r.getIndex(v, i)))
			}
			return b.String()
		}
		if engine.IsCallable(v) {
			return r.textOf(r.call(v))
		}
	}
	panic(fmt.Errorf("tsx: value %s cannot be shown as text", v.String()))
}

func (r *runtime) renderIf(v engine.Value) {
	when := r.get(v, "when")
	then := r.get(v, "then")
	otherwise := r.get(v, "else")
	ui.Show(func() bool {
		return truthy(r.call(when))
	}, func() {
		r.renderValue(r.call(then))
	}, func() {
		if engine.IsCallable(otherwise) {
			r.renderValue(r.call(otherwise))
		}
	})
}

// eachItem is one element of an Each: the JS value and its index, keyed
// by the app's key function or by index.
type eachItem struct {
	v engine.Value
	i int
}

func (a eachItem) Equal(b eachItem) bool {
	return a.i == b.i && engine.SameValue(a.v, b.v)
}

func (r *runtime) renderEach(v engine.Value) {
	of := r.get(v, "of")
	row := r.get(v, "row")
	key := r.get(v, "key")

	items := func() []eachItem {
		val := of
		if engine.IsCallable(val) {
			val = r.call(val)
		}
		if val.IsUndefined() || val.IsNull() {
			return nil
		}
		if engine.IsArray(val) {
			n := int(val.AsObject().ArrayLength())
			out := make([]eachItem, n)
			for i := range out {
				out[i] = eachItem{v: r.getIndex(val, i), i: i}
			}
			return out
		}
		panic(fmt.Errorf("tsx: Each needs an array, got %s", val.String()))
	}
	keyFn := func(it eachItem) any {
		if engine.IsCallable(key) {
			k := r.call(key, it.v, r.fromGo(float64(it.i)))
			if !k.IsUndefined() && !k.IsNull() {
				if g := r.toGo(k); g != nil {
					return g
				}
			}
		}
		return it.i
	}
	ui.For[eachItem, any](items, keyFn, func(it eachItem) {
		if !engine.IsCallable(row) {
			return
		}
		func() {
			r.pushFrame("each")
			defer r.popFrame()
			r.renderValue(r.call(row, it.v, r.fromGo(float64(it.i))))
		}()
	})
}

// arrayLen is the length of a children array from the JSX runtime.
func (r *runtime) arrayLen(v engine.Value) uint32 {
	if v.IsUndefined() || v.IsNull() {
		return 0
	}
	if engine.IsArray(v) {
		return v.AsObject().ArrayLength()
	}
	panic(fmt.Errorf("tsx: expected an array of children, got %s", v.String()))
}

// applyProps applies host props to el: style, label and testID, disabled
// and the click/press events.
func (r *runtime) applyProps(el ui.Element, props engine.Value) {
	if !props.IsObject() {
		return
	}
	m, ok := r.toGo(props).(map[string]any)
	if !ok {
		return
	}
	if raw, ok := m["label"]; ok {
		el = el.Label(func() string { return r.textOf(r.resolve(raw)) })
	}
	if raw, ok := m["testID"]; ok {
		el = el.Label(func() string { return r.textOf(r.resolve(raw)) })
	}
	if raw, ok := m["disabled"]; ok {
		el = el.Disabled(func() bool { return truthy(r.resolve(raw)) })
	}
	if raw, ok := m["onClick"]; ok {
		if fn, ok := r.fnOf(raw); ok {
			el = el.OnClick(func() { r.call(fn) })
		}
	}
	if raw, ok := m["onPress"]; ok {
		if fn, ok := r.fnOf(raw); ok {
			el = el.OnClick(func() { r.call(fn) })
		}
	}
	if raw, ok := m["tooltip"]; ok {
		el = el.Tooltip(func() string { return r.textOf(r.resolve(raw)) })
	}
	if raw, ok := m["selectable"]; ok && truthy(r.resolve(raw)) {
		el = el.Selectable()
	}
	// Utility classes first, then the style object, so inline styles win.
	for _, key := range []string{"class", "className"} {
		raw, ok := m[key]
		if !ok {
			continue
		}
		el = el.Style(style.Dynamic(func() style.Attr {
			return tw.Attrs(r.textOf(r.resolve(raw)))
		}))
	}
	if raw, ok := m["style"]; ok {
		el = el.Style(style.Dynamic(func() style.Attr {
			return r.styleOf(r.resolve(raw))
		}))
	}
	_ = el
}

// styleOf converts a JS style object into IUF style attributes. A value
// that is a function is a compiler thunk and is bound reactively; a plain
// value is a constant.
func (r *runtime) styleOf(v engine.Value) style.Attr {
	if v.IsUndefined() || v.IsNull() {
		return style.Attr{}
	}
	m, ok := r.toGo(v).(map[string]any)
	if !ok {
		panic(fmt.Errorf("tsx: style must be an object, got %s", v.String()))
	}
	attrs := make([]style.Attr, 0, len(m))
	for key, raw := range m {
		get := r.prop(raw)
		switch key {
		case "width":
			attrs = append(attrs, style.Width(func() style.Length { return r.lengthOf(get()) }))
		case "height":
			attrs = append(attrs, style.Height(func() style.Length { return r.lengthOf(get()) }))
		case "minWidth":
			attrs = append(attrs, style.MinWidth(func() style.Length { return r.lengthOf(get()) }))
		case "minHeight":
			attrs = append(attrs, style.MinHeight(func() style.Length { return r.lengthOf(get()) }))
		case "maxWidth":
			attrs = append(attrs, style.MaxWidth(func() style.Length { return r.lengthOf(get()) }))
		case "maxHeight":
			attrs = append(attrs, style.MaxHeight(func() style.Length { return r.lengthOf(get()) }))
		case "padding":
			attrs = append(attrs, style.Padding(func() float32 { return r.numOf(get()) }))
		case "paddingX":
			attrs = append(attrs, style.PaddingX(func() float32 { return r.numOf(get()) }))
		case "paddingY":
			attrs = append(attrs, style.PaddingY(func() float32 { return r.numOf(get()) }))
		case "paddingTop":
			attrs = append(attrs, style.PaddingTop(func() float32 { return r.numOf(get()) }))
		case "paddingRight":
			attrs = append(attrs, style.PaddingRight(func() float32 { return r.numOf(get()) }))
		case "paddingBottom":
			attrs = append(attrs, style.PaddingBottom(func() float32 { return r.numOf(get()) }))
		case "paddingLeft":
			attrs = append(attrs, style.PaddingLeft(func() float32 { return r.numOf(get()) }))
		case "margin":
			attrs = append(attrs, style.Margin(func() float32 { return r.numOf(get()) }))
		case "marginX":
			attrs = append(attrs, style.MarginX(func() float32 { return r.numOf(get()) }))
		case "marginY":
			attrs = append(attrs, style.MarginY(func() float32 { return r.numOf(get()) }))
		case "marginTop":
			attrs = append(attrs, style.MarginTop(func() float32 { return r.numOf(get()) }))
		case "marginRight":
			attrs = append(attrs, style.MarginRight(func() float32 { return r.numOf(get()) }))
		case "marginBottom":
			attrs = append(attrs, style.MarginBottom(func() float32 { return r.numOf(get()) }))
		case "marginLeft":
			attrs = append(attrs, style.MarginLeft(func() float32 { return r.numOf(get()) }))
		case "gap":
			attrs = append(attrs, style.Gap(func() float32 { return r.numOf(get()) }))
		case "gapX":
			attrs = append(attrs, style.GapX(func() float32 { return r.numOf(get()) }))
		case "gapY":
			attrs = append(attrs, style.GapY(func() float32 { return r.numOf(get()) }))
		case "wrap", "flexWrap":
			attrs = append(attrs, style.Wrap(func() bool { return r.boolOf(get()) }))
		case "flexGrow", "grow":
			attrs = append(attrs, style.Grow(func() float32 { return r.numOf(get()) }))
		case "flexShrink", "shrink":
			attrs = append(attrs, style.Shrink(func() float32 { return r.numOf(get()) }))
		case "flexBasis", "basis":
			attrs = append(attrs, style.Basis(func() style.Length { return r.lengthOf(get()) }))
		case "aspectRatio":
			attrs = append(attrs, style.AspectRatio(func() float32 { return r.numOf(get()) }))
		case "position":
			attrs = append(attrs, style.Position(func() style.PositionMode { return r.positionOf(get()) }))
		case "top":
			attrs = append(attrs, style.Top(func() style.Length { return r.lengthOf(get()) }))
		case "right":
			attrs = append(attrs, style.Right(func() style.Length { return r.lengthOf(get()) }))
		case "bottom":
			attrs = append(attrs, style.Bottom(func() style.Length { return r.lengthOf(get()) }))
		case "left":
			attrs = append(attrs, style.Left(func() style.Length { return r.lengthOf(get()) }))
		case "zIndex":
			attrs = append(attrs, style.ZIndex(func() int { return r.intOf(get()) }))
		case "overflow":
			attrs = append(attrs, style.Overflow(func() style.OverflowMode { return r.overflowOf(get()) }))
		case "letterSpacing":
			attrs = append(attrs, style.LetterSpacing(func() float32 { return r.numOf(get()) }))
		case "maxLines":
			attrs = append(attrs, style.MaxLines(func() int { return r.intOf(get()) }))
		case "noWrap":
			attrs = append(attrs, style.NoWrap(func() bool { return r.boolOf(get()) }))
		case "singleLine":
			attrs = append(attrs, style.SingleLine(func() bool { return r.boolOf(get()) }))
		case "alignItems":
			attrs = append(attrs, style.Align(func() style.Alignment { return r.alignOf(get()) }))
		case "justifyContent":
			attrs = append(attrs, style.Justify(func() style.Alignment { return r.alignOf(get()) }))
		case "alignSelf":
			attrs = append(attrs, style.AlignSelf(func() style.Alignment { return r.alignOf(get()) }))
		case "alignContent":
			attrs = append(attrs, style.AlignContent(func() style.Alignment { return r.alignOf(get()) }))
		case "flexDirection", "direction":
			attrs = append(attrs, style.Direction(func() style.Axis { return r.axisOf(get()) }))
		case "backgroundColor", "background":
			attrs = append(attrs, style.Background(func() style.Color { return r.colorOf(get()) }))
		case "color":
			attrs = append(attrs, style.TextColor(func() style.Color { return r.colorOf(get()) }))
		case "fontSize":
			attrs = append(attrs, style.FontSize(func() float32 { return r.numOf(get()) }))
		case "fontWeight":
			attrs = append(attrs, style.FontWeight(func() style.Weight { return r.weightOf(get()) }))
		case "textAlign":
			attrs = append(attrs, style.TextAlign(func() style.Alignment { return r.alignOf(get()) }))
		case "lineHeight":
			attrs = append(attrs, style.LineHeight(func() float32 { return r.numOf(get()) }))
		case "borderRadius", "radius":
			attrs = append(attrs, style.Radius(func() float32 { return r.numOf(get()) }))
		case "borderWidth":
			attrs = append(attrs, style.BorderWidth(func() float32 { return r.numOf(get()) }))
		case "borderColor":
			attrs = append(attrs, style.BorderColor(func() style.Color { return r.colorOf(get()) }))
		case "opacity":
			attrs = append(attrs, style.Opacity(func() float32 { return r.numOf(get()) }))
		}
	}
	return style.Of(attrs...)
}

func (r *runtime) numOf(v engine.Value) float32 {
	switch v.Type() {
	case engine.TypeNumber:
		return float32(v.AsNumber())
	case engine.TypeBoolean:
		if v.AsBool() {
			return 1
		}
		return 0
	case engine.TypeString:
		// A percentage or bare number string is not a number; ignore.
		var f float64
		if _, err := fmt.Sscanf(strings.TrimSpace(v.AsString().GoString()), "%f", &f); err == nil {
			return float32(f)
		}
	}
	return 0
}

func (r *runtime) lengthOf(v engine.Value) style.Length {
	switch v.Type() {
	case engine.TypeNumber:
		return style.Px(float32(v.AsNumber()))
	case engine.TypeString:
		s := strings.ToLower(strings.TrimSpace(v.AsString().GoString()))
		switch s {
		case "fill", "100%":
			return style.Fill
		case "auto":
			return style.Auto
		case "fit":
			return style.Fit
		case "min", "min-content":
			return style.MinContent
		case "max", "max-content":
			return style.MaxContent
		}
		if strings.HasSuffix(s, "%") {
			var p float64
			if _, err := fmt.Sscanf(strings.TrimSuffix(s, "%"), "%f", &p); err == nil {
				return style.Percent(float32(p))
			}
		}
		return style.Px(r.numOf(v))
	}
	return 0
}

func (r *runtime) colorOf(v engine.Value) style.Color {
	if v.Type() != engine.TypeString {
		return style.Transparent
	}
	s := strings.TrimSpace(v.AsString().GoString())
	if strings.EqualFold(s, "transparent") {
		return style.Transparent
	}
	if strings.HasPrefix(s, "#") {
		c, err := style.ParseHex(s)
		if err != nil {
			panic(fmt.Errorf("tsx: %w", err))
		}
		return c
	}
	if strings.HasPrefix(s, "rgb(") || strings.HasPrefix(s, "rgba(") {
		body := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(s, "rgba("), "rgb("), ")")
		parts := strings.Split(body, ",")
		if len(parts) == 3 || len(parts) == 4 {
			var vals [4]float64
			vals[3] = 1
			ok := true
			for i, p := range parts {
				if _, err := fmt.Sscanf(strings.TrimSpace(p), "%f", &vals[i]); err != nil {
					ok = false
				}
			}
			if ok {
				return style.RGBA(uint8(vals[0]+0.5), uint8(vals[1]+0.5), uint8(vals[2]+0.5), float32(vals[3]))
			}
		}
	}
	if c, ok := namedColor(strings.ToLower(s)); ok {
		return c
	}
	panic(fmt.Errorf("tsx: unsupported color %q", s))
}

func (r *runtime) boolOf(v engine.Value) bool { return truthy(v) }

func (r *runtime) intOf(v engine.Value) int { return int(r.numOf(v)) }

func (r *runtime) positionOf(v engine.Value) style.PositionMode {
	if v.Type() != engine.TypeString {
		return style.Relative
	}
	switch strings.ToLower(strings.TrimSpace(v.AsString().GoString())) {
	case "absolute":
		return style.Absolute
	case "sticky":
		return style.Sticky
	}
	return style.Relative
}

func (r *runtime) overflowOf(v engine.Value) style.OverflowMode {
	if v.Type() != engine.TypeString {
		return style.Visible
	}
	switch strings.ToLower(strings.TrimSpace(v.AsString().GoString())) {
	case "clip":
		return style.Clip
	case "scroll":
		return style.Scroll
	case "scrollx":
		return style.ScrollX
	case "scrollboth":
		return style.ScrollBoth
	case "clipx":
		return style.ClipX
	case "clipy":
		return style.ClipY
	}
	return style.Visible
}

func (r *runtime) alignOf(v engine.Value) style.Alignment {
	if v.Type() != engine.TypeString {
		return style.Start
	}
	switch strings.ToLower(strings.TrimSpace(v.AsString().GoString())) {
	case "start", "flex-start", "left":
		return style.Start
	case "center":
		return style.Center
	case "end", "flex-end", "right":
		return style.End
	case "stretch":
		return style.Stretch
	case "baseline":
		return style.Baseline
	case "space-between", "spacebetween":
		return style.SpaceBetween
	case "space-around", "spacearound":
		return style.SpaceAround
	case "space-evenly", "spaceevenly":
		return style.SpaceEvenly
	}
	return style.Start
}

func (r *runtime) axisOf(v engine.Value) style.Axis {
	if v.Type() != engine.TypeString {
		return style.Vertical
	}
	switch strings.ToLower(strings.TrimSpace(v.AsString().GoString())) {
	case "row", "horizontal":
		return style.Horizontal
	case "column", "vertical":
		return style.Vertical
	case "stack", "stacked":
		return style.Stacked
	}
	return style.Vertical
}

func (r *runtime) weightOf(v engine.Value) style.Weight {
	switch v.Type() {
	case engine.TypeNumber:
		return style.Weight(v.AsNumber())
	case engine.TypeString:
		switch strings.ToLower(strings.TrimSpace(v.AsString().GoString())) {
		case "light":
			return 300
		case "normal", "regular":
			return 400
		case "medium":
			return 500
		case "semibold":
			return style.Semibold
		case "bold":
			return style.Bold
		case "extrabold":
			return 800
		case "black":
			return 900
		}
		return style.Weight(r.numOf(v))
	}
	return 400
}

func (r *runtime) animationFromProps(props engine.Value) ui.Animation {
	if !props.IsObject() {
		return ui.Smooth
	}
	m, ok := r.toGo(props).(map[string]any)
	if !ok {
		return ui.Smooth
	}
	if resp, hasResp := toFloat(m["response"]); hasResp && resp > 0 {
		df := 1.0
		if v, ok := toFloat(m["dampingFraction"]); ok && v > 0 {
			df = v
		}
		return ui.SpringResponse(resp, df)
	}
	var dur time.Duration
	if ms, ok := toFloat(m["duration"]); ok && ms > 0 {
		dur = time.Duration(ms * float64(time.Millisecond))
	}
	if easeName, ok := m["ease"].(string); ok && easeName != "" {
		if dur == 0 {
			dur = 300 * time.Millisecond
		}
		return ui.Animation{Duration: dur, Ease: easeFromName(easeName)}
	}
	preset, _ := m["preset"].(string)
	extraBounce, hasBounce := toFloat(m["bounce"])
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "snappy":
		if hasBounce {
			return ui.Animation{Spring: ui.SpringOptions{Duration: dur, Bounce: extraBounce}}
		}
		return ui.SnappySpring(dur)
	case "bouncy":
		if hasBounce {
			return ui.Animation{Spring: ui.SpringOptions{Duration: dur, Bounce: extraBounce}}
		}
		return ui.BouncySpring(dur)
	default:
		if hasBounce {
			return ui.Animation{Spring: ui.SpringOptions{Duration: dur, Bounce: extraBounce}}
		}
		return ui.SmoothSpring(dur)
	}
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}

func easeFromName(name string) ui.Easing {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "linear":
		return ui.Linear
	case "easein":
		return ui.EaseIn
	case "easeout":
		return ui.EaseOut
	case "easeinout":
		return ui.EaseInOut
	case "easeoutback":
		return ui.EaseOutBack
	case "easeoutexpo":
		return ui.EaseOutExpo
	case "easeoutcubic":
		return ui.EaseOutCubic
	case "m3standard":
		return ui.EaseM3Standard
	case "m3emphasizeddecelerate":
		return ui.EaseM3EmphasizedDecelerate
	case "m3emphasizedaccelerate":
		return ui.EaseM3EmphasizedAccelerate
	case "carbonproductivestandard":
		return ui.EaseCarbonProductiveStandard
	case "carbonproductiveentrance":
		return ui.EaseCarbonProductiveEntrance
	case "carbonproductiveexit":
		return ui.EaseCarbonProductiveExit
	case "carbonexpressivestandard":
		return ui.EaseCarbonExpressiveStandard
	case "carbonexpressiveentrance":
		return ui.EaseCarbonExpressiveEntrance
	case "carbonexpressiveexit":
		return ui.EaseCarbonExpressiveExit
	default:
		return ui.EaseOut
	}
}
