//go:build !iuf_noinspector

package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"src.solsynth.dev/islandui/iuf/style"
)

// The inspector's panel: a toolbar with the picker and the tabs, and the
// tabs: Elements (the tree, and the Styles of the element chosen),
// Performance and Issues. It is made with the engine's own elements, in a
// layer of the window (inspector.go).

// pickLabel labels the picker.
const pickLabel = "Select an element in the window to inspect it"

// buildPanel makes the panel.
func (in *inspector) buildPanel() {
	look := inspectorKitOf().Look()
	in.panelEl = Row().Style(look.Panel, style.Height(style.Fill), style.Direction(style.Horizontal), style.Align(style.Stretch), style.Dynamic(func() style.Attr {
		if h := in.dockH.Get(); h > 0 {
			// Along the bottom of a phone, the full width of it.
			return style.Of(style.Width(style.Fill), style.Height(h))
		}
		return style.Width(in.dockW.Get())
	})).Label("Inspector").Direction(LeftToRight).OnKey(func(k KeyEvent) bool {
		if k.Key == KeyF && k.Mods == Cmd {
			in.tab.Set(inspElements)
			in.find.open.Set(true)
			in.find.bar.Focus()
			return true
		}
		return false
	}).Children(func() {
		in.edge()
		Column().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill)).Children(func() {
			Show(func() bool { return in.dockH.Get() > 0 }, func() { Divider() })
			in.toolbar()
			Divider()
			TabPanels(in.tab, func() { in.elementsTab() }, func() { in.networkTab() }, func() { in.perfTab() }, func() { in.issuesTab() })
		})
	})
	// The element chosen shows in the Styles tab and over the content.
	Watch(in.sel.Get, func(inspKey, inspKey) {
		in.editing.Set(inspEditing{})
		in.details = in.describe(in.selected())
		in.detailsVer.Set(in.detailsVer.Peek() + 1)
		in.overlayEl.Repaint()
	})
	// What is typed into a value changes the element as it is typed.
	Watch(in.editValue.Get, func(v, _ string) {
		if ed := in.editing.Peek(); ed.on && ed.field >= 0 && v != in.editFrom {
			if id := in.selected(); id != 0 {
				in.edit(id, ed.sub, ed.field, v, false)
			}
		}
	})
}

// edge is the panel's left edge, which a drag resizes it by.
func (in *inspector) edge() {
	var from, w0 float32
	line := inspectorKitOf().Look().Line
	Box().Style(style.Dynamic(func() style.Attr {
		if in.dockH.Get() > 0 {
			// Along a phone's bottom, the divider above the toolbar.
			return style.Attr{}
		}
		return style.Of(style.Width(5), style.Cursor(style.CursorResizeEW))
	})).Label("Resize the inspector").
		Draw(func(p *Painter, r Rect) { p.Fill(Rect{r.X, r.Y, 1, r.H}, line, 0) }).
		OnPointer(func(ev PointerEvent) {
			if in.dockH.Peek() > 0 {
				return
			}
			switch ev.Kind {
			case PointerPress:
				from, w0 = ev.Window.X, in.e.dock
			case PointerMove:
				in.width = max(w0+from-ev.Window.X, 260)
				in.updateDock()
			}
		})
}

func (in *inspector) toolbar() {
	kit := inspectorKitOf()
	look := kit.Look()
	Column().Children(func() {
		Row().Style(look.TabBar).Children(func() {
			kit.Tabs(in.tab, []string{"Elements", "Network", "Performance", "Issues"})
			Spacer()
			Text(func() string {
				if n := len(in.issues.Get()); n > 0 {
					return fmt.Sprintf("%d ⚠", n)
				}
				return ""
			}).Style(style.TextColor(look.Warning), style.NoWrap(true), style.NoShrink(true))
		})
		Row().Style(look.Toolbar).Children(func() {
			kit.Button(InspectorButton{Label: "Pick", Name: pickLabel, Tooltip: pickLabel,
				Checked: func() bool { return in.picking.Get() },
				OnClick: func() { in.setPicking(!in.picking.Peek()) },
			})
			Spacer()
			// Lays the window out right to left, or back, to try it without
			// translating the app; the panel stays left to right.
			rtl := NewSignal(in.e.rtl)
			kit.Button(InspectorButton{Label: "RTL", Tooltip: "Lay the window out right to left",
				Role:    RoleToggleButton,
				Checked: func() bool { return rtl.Get() },
				OnClick: func() {
					in.e.setDirection(!in.e.rtl)
					rtl.Set(in.e.rtl)
				},
			})
			kit.Button(InspectorButton{Label: "Close", OnClick: in.close})
		})
	})
}

// elementsTab shows the tree, and below it the Styles of the element
// chosen.
func (in *inspector) elementsTab() {
	Column().Style(style.Grow(1), style.Height(style.Fill), style.MinHeight(0)).Children(func() {
		in.findBar()
		in.tree = List(in.rows, func(r inspRow) inspKey { return r.key }, in.treeRow).
			Select(in.sel).RowHeight(20).Label("Elements").
			RowWidth(func() float64 { return in.treeWidth() }).
			Style(style.Grow(1), style.MinHeight(80))
		// Left and Right, and Cmd+C, before the list's keys.
		if x := in.e.x(in.tree.id); x.more.onKey != nil {
			keys := x.more.onKey
			x.moreOf().onKey = func(k KeyEvent) bool { return in.treeKey(k) || keys(k) }
		}
		OnCleanup(func() { in.tree = nil })
		Divider()
		ScrollView().Style(style.Height(style.Percent(55))).Label("Styles").Children(func() {
			Dynamic(func() {
				in.detailsVer.Get()
				in.editing.Get()
				Untrack(func() struct{} { in.stylesView(); return struct{}{} })
			})
		})
	})
}

// The indent and room a row of the tree takes.
const (
	inspTreeIndent   = 12
	inspTreePadLeft  = 6
	inspTreePadRight = 8
	inspTreeArrow    = 10
	inspTreeGap      = 4
)

// treeWidth returns how wide the tree's rows are: the widest of them, so
// that the list scrolls sideways when the tree is wider than the panel.
func (in *inspector) treeWidth() float64 {
	rows := in.rows.Get()
	if len(rows) == 0 {
		return 0
	}
	look := inspectorKitOf().Look()
	tagStyle := style.Of(look.Panel, look.Tag)
	var chipW float32
	if rowsHaveBadge(rows) {
		chipStyle := style.Of(look.Panel, look.Chip)
		pad := style.Resolve(chipStyle).Padding()
		chipW = max(in.shapeW("flex", chipStyle), in.shapeW("grid", chipStyle)) + pad.Left + pad.Right
	}
	var w float32
	for _, r := range rows {
		rw := inspTreePadLeft + inspTreeIndent*float32(r.depth) + inspTreePadRight + inspTreeArrow + inspTreeGap + in.shapeW(r.tag, tagStyle)
		if r.badge && !r.key.close {
			rw += inspTreeGap + chipW
		}
		w = max(w, rw)
	}
	return float64(w)
}

// rowsHaveBadge reports whether any row shows a badge.
func rowsHaveBadge(rows []inspRow) bool {
	for i := range rows {
		if r := &rows[i]; r.badge && !r.key.close {
			return true
		}
	}
	return false
}

// shapeW returns how wide s lays out in attrs, remembering it for the tags
// of the tree.
func (in *inspector) shapeW(s string, attrs style.Attr) float32 {
	if w, ok := in.tagW[s]; ok {
		return w
	}
	if in.tagW == nil || len(in.tagW) >= 4096 {
		in.tagW = map[string]float32{}
	}
	w := in.e.ctx.ShapeText(s, attrs, 0).Width
	in.tagW[s] = w
	return w
}

// treeRow makes a row of the tree.
func (in *inspector) treeRow(r inspRow, lr ListRow) {
	look := inspectorKitOf().Look()
	id := r.key.id
	lr.Element().ContextMenu(func(m *Menu) { in.rowMenu(m, id) })
	lr.Element().OnHover(func(on bool) {
		if on {
			in.hover(id)
		} else if in.hovered == id {
			in.hover(0)
		}
	})
	Row().Style(style.Padding(0, inspTreePadRight, 0, inspTreePadLeft+inspTreeIndent*float32(r.depth)), style.Gap(inspTreeGap), style.Align(style.Center), style.Height(style.Fill)).Children(func() {
		if r.kids && !r.key.close {
			arrow, label := "▸", "Expand"
			if r.open {
				arrow, label = "▾", "Collapse"
			}
			Text(arrow).Style(style.Width(inspTreeArrow), style.Cursor(style.CursorDefault), look.Muted).Label(label).
				OnClick(func() {
					if r.key.comp != "" {
						in.setCompOpen(r.key, !r.open)
						return
					}
					in.setOpen(id, !r.open, in.e.mods&Alt != 0)
				})
		} else {
			Box().Style(style.Width(inspTreeArrow))
		}
		Text(r.tag).Style(look.Tag)
		if r.badge && !r.key.close {
			kind := "flex"
			if r.grid {
				kind = "grid"
			}
			Text(kind).Style(look.Chip).Checked(r.layout).Label("Show the layout of " + in.tagOf(id)).
				OnClick(func() { in.toggleLayout(id) })
		}
	})
}

// setOpen opens or closes id in the tree, and with all what is inside it.
func (in *inspector) setOpen(id nodeID, open, all bool) {
	in.opened[id] = open
	if all {
		var walk func(nodeID)
		walk = func(p nodeID) {
			for k := in.e.n(p).first; k != 0; k = in.e.n(k).next {
				if in.e.n(k).first != 0 {
					in.opened[k] = open
					walk(k)
				}
			}
		}
		walk(id)
	}
	in.refresh()
}

// inspDetails is what the Styles tab shows of the element chosen.
type inspDetails struct {
	id   nodeID
	tag  string
	path []inspCrumb
	// states are the element's states, forced those the inspector
	// forces.
	states string
	forced uint8
	// own are the fields of its style, subs its states' styles, and
	// inherited the text styles it takes from the elements around it.
	own       []inspDecl
	subs      []inspSub
	inherited []inspDecl
	// box is its box in the window, pad and border what of it its padding
	// and border take; flow says it lays out children, layout that their
	// layout shows over the content.
	box          Rect
	pad          style.Edges
	border       float32
	flow, layout bool
	props        []string
	edited       bool
	// source is where the app made it, file:line, or "".
	source string
}

type inspCrumb struct {
	id  nodeID
	tag string
}

// inspSub is a state's style: whether it applies now, and its fields.
type inspSub struct {
	sub    int
	active bool
	decls  []inspDecl
}

// describe returns what the Styles tab shows of id.
func (in *inspector) describe(id nodeID) inspDetails {
	e := in.e
	if id == 0 || !in.open {
		return inspDetails{}
	}
	n := e.n(id)
	d := inspDetails{id: id, tag: in.tagOf(id), forced: in.forced(id), source: in.sourceOf(id)}
	for a := n.parent; a != 0; a = e.n(a).parent {
		if e.n(a).kind != kindGroup {
			d.path = append(d.path, inspCrumb{a, in.tagOf(a)})
		}
	}
	slices.Reverse(d.path)
	var states []string
	for _, s := range [...]struct {
		bit  uint8
		name string
	}{{stateHover, "hovered"}, {statePressed, "pressed"}, {stateFocused, "focused"}, {stateDisabled, "disabled"}, {stateChecked, "checked"}, {stateInvalid, "invalid"}, {stateFocusWithin, "focus within"}} {
		if (n.state|d.forced)&s.bit != 0 {
			states = append(states, s.name)
		}
	}
	d.states = strings.Join(states, ", ")

	orig := n.style
	var edits []inspEdit
	var bad []bool
	if ed := in.edits[id]; ed != nil && ed.gen == n.gen {
		orig, edits, bad = ed.orig, ed.list, ed.bad
		d.edited = len(edits) > 0
	}
	os, cur := e.styles.get(orig), e.styles.get(n.style)
	d.own = in.decls(os, cur, inspOwn, edits, bad)
	active := n.state | d.forced
	for sub := inspHover; sub <= inspExit; sub++ {
		so, sc := *subStyle(os, sub), *subStyle(cur, sub)
		has := slices.ContainsFunc(edits, func(x inspEdit) bool { return x.sub == sub })
		if so == nil && sc == nil && !has {
			continue
		}
		var zero cstyle
		if so == nil {
			so = &zero
		}
		if sc == nil {
			sc = &zero
		}
		s := inspSub{sub: sub, decls: in.decls(so, sc, sub, edits, bad)}
		switch sub {
		case inspHover:
			s.active = active&stateHover != 0
		case inspPressed:
			s.active = active&statePressed != 0
		case inspFocused:
			s.active = active&stateFocused != 0
		case inspFocusVisible:
			s.active = active&stateFocusVisible != 0
		case inspDisabled:
			s.active = active&stateDisabled != 0
		case inspChecked:
			s.active = active&stateChecked != 0
		case inspInvalid:
			s.active = active&stateInvalid != 0
		case inspFocusWithin:
			s.active = active&stateFocusWithin != 0
		case inspGroupHover:
			s.active = n.grp&groupHover != 0
		case inspGroupPressed:
			s.active = n.grp&groupPressed != 0
		case inspGroupFocusWithin:
			s.active = n.grp&groupFocusWithin != 0
		}
		d.subs = append(d.subs, s)
	}
	// What the texts inside inherit, from the nearest element setting it.
	rs := e.style(id)
	for i := range styleFields {
		f := &styleFields[i]
		if !f.text {
			continue
		}
		if _, ok := f.get(rs); ok {
			continue
		}
		for a := n.parent; a != 0; a = e.n(a).parent {
			if v, ok := f.get(e.style(a)); ok {
				d.inherited = append(d.inherited, inspDecl{field: i, name: f.name, value: v, inherited: in.tagOf(a), from: a})
				break
			}
			// Turned off on the element setting it, it stays listed, to
			// turn on again.
			if v, ok := in.turnedOff(a, i); ok {
				d.inherited = append(d.inherited, inspDecl{field: i, name: f.name, value: v, inherited: in.tagOf(a), from: a, off: true})
				break
			}
		}
	}
	if n.kind != kindGroup {
		d.box = e.absRect(id)
		d.pad, d.border = rs.Padding, rs.BorderWidth
	}
	d.flow = in.flowKids(id) >= 2
	d.layout = in.layoutOn[id]
	if k := e.namedKey(id); k != nil {
		d.props = append(d.props, "key: "+fmt.Sprint(k))
	}
	if x := e.ext[id]; x != nil {
		if x.label != "" {
			d.props = append(d.props, "label: "+strconv.Quote(clip(x.label, 60)))
		}
		if r := roleName(x.role); r != "" {
			d.props = append(d.props, "role: "+r)
		}
	}
	if n.flags&(flagFocusable|flagTextInput) != 0 {
		d.props = append(d.props, "keyboard-focusable")
	}
	if n.flags&flagHidden != 0 {
		d.props = append(d.props, "hidden")
	}
	// What assistive technology reads of it.
	switch hidden, off := e.unread(id); {
	case hidden:
		d.props = append(d.props, "hidden from assistive technology")
	case off:
		d.props = append(d.props, "unavailable to assistive technology")
	}
	if n.flags&flagMoving != 0 {
		d.props = append(d.props, "moving (a transition)")
	}
	return d
}

// decls returns the fields of a style as the Styles tab shows them: those
// cur sets, those the edits turned off of orig, and those typed that do
// not parse.
func (in *inspector) decls(orig, cur *cstyle, sub int, edits []inspEdit, bad []bool) []inspDecl {
	var out []inspDecl
	for i := range styleFields {
		f := &styleFields[i]
		at := slices.IndexFunc(edits, func(x inspEdit) bool { return x.sub == sub && x.field == i })
		d := inspDecl{field: i, name: f.name, edited: at >= 0}
		if at >= 0 && at < len(bad) {
			d.bad = bad[at]
		}
		if v, ok := f.get(cur); ok && !d.bad {
			d.value = v
		} else if v, ok := f.get(orig); ok {
			d.value, d.off = v, !d.bad
		} else if at >= 0 && edits[at].value != "" {
			d.value = edits[at].value
		} else {
			continue
		}
		if d.bad {
			d.value = edits[at].value
		}
		out = append(out, d)
	}
	for _, x := range edits {
		if x.sub == sub && x.field < 0 {
			out = append(out, inspDecl{field: -1, name: x.name, value: x.value, edited: true, bad: true})
		}
	}
	return out
}

// turnedOff returns the value of the field of id's own style the Styles
// tab turned off, and whether it did.
func (in *inspector) turnedOff(id nodeID, field int) (string, bool) {
	ed := in.edits[id]
	if ed == nil || ed.gen != in.e.n(id).gen {
		return "", false
	}
	for _, x := range ed.list {
		if x.sub == inspOwn && x.field == field && x.off {
			return styleFields[field].get(in.e.styles.get(ed.orig))
		}
	}
	return "", false
}

// stylesView makes the Styles of the element chosen.
func (in *inspector) stylesView() {
	kit := inspectorKitOf()
	look := kit.Look()
	d := in.details
	if d.id == 0 {
		Box().Style(style.Padding(10)).Children(func() {
			Text("Choose an element in the tree, or pick one in the window.").Style(look.Muted)
		})
		return
	}
	id := d.id
	Column().Style(style.Padding(8, 10), style.Gap(8)).Children(func() {
		// The path to it, each crumb choosing its element.
		Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
			for _, cr := range d.path {
				Text(cr.tag).Style(look.Chip).OnClick(func() { in.choose(cr.id) })
				Text("›").Style(look.Muted)
			}
			Text(d.tag).Style(style.FontWeight(style.Semibold))
		})
		Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
			if d.flow {
				label := "Show layout"
				if d.layout {
					label = "Hide layout"
				}
				kit.Button(InspectorButton{Label: label, OnClick: func() { in.toggleLayout(id) }})
			}
			if len(in.edits) > 0 {
				kit.Button(InspectorButton{Label: "Copy as Go", OnClick: in.copyGo})
				kit.Button(InspectorButton{Label: "Reset", OnClick: in.resetEdits})
			}
		})
		// The states, which the chips force.
		Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
			Text("Force").Style(look.Muted)
			for _, s := range inspStates {
				on := d.forced&s.state == s.state
				Text(s.name).Style(look.Chip).Checked(on).Label("Force " + s.name).
					OnClick(func() { in.toggleForced(id, s.state) })
			}
		})
		if d.states != "" {
			Text("Now " + d.states).Style(look.Muted)
		}
		if d.source != "" {
			// Where the app made it, which opens in the editor.
			Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				Text("Made at").Style(look.Muted)
				src := Text(shortSource(d.source)).Style(look.Muted).Tooltip(d.source)
				if in.canOpenSource(d.source) {
					src.Style(look.Link).Role(RoleLink).OnClick(func() { in.openSource(d.source) })
				}
			})
		}
		in.rule(id, inspOwn, "Style", d.own)
		for _, s := range d.subs {
			title := valuePkg + subStyleNames[s.sub]
			if s.active {
				title += "  (applies)"
			}
			in.rule(id, s.sub, title, s.decls)
		}
		if len(d.inherited) > 0 {
			Column().Style(look.Section).Children(func() {
				Text("Inherited").Style(look.Muted)
				for _, x := range d.inherited {
					Row().Style(style.Gap(6), style.Padding(0, 0, 0, 12)).Children(func() {
						// Turned off or on on the element setting it.
						box, verb := "☑", "Turn off "
						if x.off {
							box, verb = "☐", "Turn on "
						}
						Text(box).Style(look.Muted, style.Cursor(style.CursorDefault)).Label(verb + x.name).
							OnClick(func() { in.edit(x.from, inspOwn, x.field, x.value, !x.off); in.refresh() })
						Text(x.name + ":").Style(style.Strikethrough(x.off))
						Text(x.value).Style(look.Muted, style.Strikethrough(x.off))
						Text("from " + x.inherited).Style(look.Muted)
					})
				}
			})
		}
		if d.box != (Rect{}) {
			Column().Style(look.Section).Children(func() {
				Text("Box").Style(look.Muted)
				Text(fmt.Sprintf("%s × %s at %s, %s", fmtNum(d.box.W), fmtNum(d.box.H), fmtNum(d.box.X), fmtNum(d.box.Y)))
				if d.pad.IsSet() || d.border != 0 {
					Text(fmt.Sprintf("padding %s %s %s %s, border %s", fmtNum(d.pad.Top), fmtNum(d.pad.Right),
						fmtNum(d.pad.Bottom), fmtNum(d.pad.Left), fmtNum(d.border)))
				}
			})
		}
		if len(d.props) > 0 {
			Column().Style(look.Section).Children(func() {
				Text("Properties").Style(look.Muted)
				for _, p := range d.props {
					Text(p)
				}
			})
		}
	})
}

// rule makes a style's properties, each of which a click edits, and a +
// that adds one.
func (in *inspector) rule(id nodeID, sub int, title string, decls []inspDecl) {
	look := inspectorKitOf().Look()
	ed := in.editing.Peek()
	Column().Style(look.Section).Children(func() {
		Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
			Text(title)
			Spacer()
			Text("+").Style(look.Chip).Label("Add a field to " + subStyleNames[sub]).
				OnClick(func() { in.startEdit(sub, -1, "") })
		})
		for _, x := range decls {
			if x.field < 0 {
				// A name that is no style property.
				Row().Style(style.Gap(6), style.Padding(0, 0, 0, 12), style.Align(style.Center)).Children(func() {
					Text(x.name+":").Style(style.NoWrap(true), style.NoShrink(true), style.Strikethrough(true), style.TextColor(look.Danger))
					Text(x.value).Style(style.TextColor(look.Danger), style.Strikethrough(true))
					Text("⚠ not a style property").Style(style.TextColor(look.Danger))
				})
				continue
			}
			f := &styleFields[x.field]
			Row().Style(style.Gap(6), style.Padding(0, 0, 0, 12), style.Align(style.Center)).Children(func() {
				if f.set != nil {
					box, verb := "☑", "Turn off "
					if x.off {
						box, verb = "☐", "Turn on "
					}
					Text(box).Style(look.Muted, style.Cursor(style.CursorDefault)).Label(verb + x.name).
						OnClick(func() { in.edit(id, sub, x.field, x.value, !x.off); in.refresh() })
				}
				name := Text(x.name+":").Style(style.NoWrap(true), style.NoShrink(true))
				if x.off {
					name.Style(style.NoWrap(true), style.NoShrink(true), style.Strikethrough(true), look.Muted)
				}
				if ed.on && ed.sub == sub && ed.field == x.field {
					in.valueInput()
					return
				}
				v := Text(x.value)
				switch {
				case x.bad:
					v.Style(style.TextColor(look.Danger), style.Strikethrough(true))
				case x.off:
					v.Style(look.Muted, style.Strikethrough(true))
				case f.set != nil:
					v.Style(look.Value)
				}
				if f.set != nil {
					v.Label(x.name + " value").OnClick(func() { in.startEdit(sub, x.field, x.value) })
				}
				if x.bad {
					Text("⚠ not a value of " + x.name).Style(style.TextColor(look.Danger))
				}
			})
		}
		if ed.on && ed.sub == sub && ed.field < 0 {
			Row().Style(style.Padding(0, 0, 0, 12)).Children(func() { in.valueInput() })
		}
	})
}

// editFrom is the value as the typing began.
func (in *inspector) startEdit(sub, field int, value string) {
	id := in.selected()
	if id == 0 {
		return
	}
	in.editBefore = nil
	if ed := in.edits[id]; ed != nil {
		in.editBefore = slices.Clone(ed.list)
	}
	in.editFrom = value
	in.editValue.Set(value)
	in.editing.Set(inspEditing{on: true, sub: sub, field: field})
}

// valueInput makes the field the value is typed into: Enter or leaving
// it keeps the value, Escape goes back, Up and Down step its number.
func (in *inspector) valueInput() {
	ph := "Name: value"
	if in.editing.Peek().field >= 0 {
		ph = "value"
	}
	inspectorKitOf().Input(InspectorInput{
		Value:       in.editValue,
		Placeholder: ph,
		OnSubmit:    in.commitEdit,
		OnBlur:      in.commitEdit,
		OnKey: func(k KeyEvent) bool {
			switch {
			case k.Key == KeyEscape && k.Mods == 0:
				in.cancelEdit()
				return true
			case (k.Key == KeyUp || k.Key == KeyDown) && k.Mods&^(Shift|Alt) == 0:
				step := float64(1)
				switch {
				case k.Mods&Shift != 0:
					step = 10
				case k.Mods&Alt != 0:
					step = 0.1
				}
				if k.Key == KeyDown {
					step = -step
				}
				if v, ok := stepNumber(in.editValue.Peek(), step); ok {
					in.editValue.Set(v)
				}
				return true
			}
			return false
		},
	})
}

// commitEdit keeps the value typed.
func (in *inspector) commitEdit() {
	ed := in.editing.Peek()
	if !ed.on {
		return
	}
	if id := in.selected(); id != 0 && ed.field < 0 {
		// Fields added, as a literal's are written: "Name: value", comma
		// separated. One Style has not shows, marked.
		for _, part := range splitFields(in.editValue.Peek()) {
			name, value, _ := strings.Cut(part, ":")
			name, value = strings.TrimSpace(name), strings.TrimSpace(value)
			if name == "" {
				continue
			}
			if i := fieldIndex(name); i >= 0 {
				if value != "" {
					in.edit(id, ed.sub, i, value, false)
				}
			} else {
				in.addUnknown(id, ed.sub, name, value)
			}
		}
	}
	in.editing.Set(inspEditing{})
	in.refresh()
}

// splitFields splits what was typed into the fields of a literal: at its
// commas and semicolons outside brackets and strings.
func splitFields(s string) []string {
	var out []string
	depth, start := 0, 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			quote = c
		case c == '(' || c == '{' || c == '[':
			depth++
		case c == ')' || c == '}' || c == ']':
			depth--
		case (c == ',' || c == ';') && depth == 0:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// cancelEdit goes back to the value as the typing began.
func (in *inspector) cancelEdit() {
	if !in.editing.Peek().on {
		return
	}
	in.editing.Set(inspEditing{})
	if id := in.selected(); id != 0 {
		in.setEdits(id, in.editBefore)
	}
	in.refresh()
}

// stepNumber adds step to the first number of s: not a digit of a
// string, as a color's hex, nor of a name, as P3.
func stepNumber(s string, step float64) (string, bool) {
	digit := func(i int) bool { return i < len(s) && '0' <= s[i] && s[i] <= '9' }
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '"' || c == '\'' || c == '`':
			// A string, to its end.
			j := strings.IndexByte(s[i+1:], c)
			if j < 0 {
				return s, false
			}
			i += j + 2
			continue
		case c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z':
			// A name, digits and all.
			for i < len(s) && (s[i] == '_' || 'a' <= s[i] && s[i] <= 'z' || 'A' <= s[i] && s[i] <= 'Z' || digit(i)) {
				i++
			}
			continue
		case digit(i), c == '.' && digit(i+1), c == '-' && (digit(i+1) || i+2 < len(s) && s[i+1] == '.' && digit(i+2)):
			j := i + 1
			for j < len(s) && (s[j] == '.' || digit(j)) {
				j++
			}
			v, err := strconv.ParseFloat(s[i:j], 64)
			if err != nil {
				return s, false
			}
			return s[:i] + fmtNum(float32(v+step)) + s[j:], true
		}
		i++
	}
	return s, false
}

// perfTab shows the work of the view's last frames.
func (in *inspector) perfTab() {
	kit := inspectorKitOf()
	look := kit.Look()
	Column().Style(style.Padding(8, 10), style.Gap(8), style.Grow(1)).Children(func() {
		Row().Style(style.Gap(6), style.Align(style.Start)).Children(func() {
			Text("What each frame of the view did: a change costs what it changed, not the size of the window.").Style(look.Muted, style.Grow(1))
			kit.Button(InspectorButton{Label: "Copy", Name: "Copy the counts", OnClick: func() { in.copyText(in.perfText()) }})
		})
		Dynamic(func() {
			in.perfVer.Get()
			Untrack(func() struct{} { in.perfView(); return struct{}{} })
		})
	})
}

// inspCounters are the counts the Performance tab shows.
var inspCounters = [...]struct {
	name string
	get  func(s *Stats) int
}{
	{"Bindings run", func(s *Stats) int { return s.Bindings }},
	{"Nodes made", func(s *Stats) int { return s.Made }},
	{"Measured", func(s *Stats) int { return s.Measured }},
	{"Arranged", func(s *Stats) int { return s.Arranged }},
	{"Texts shaped", func(s *Stats) int { return s.Shaped }},
	{"Painted", func(s *Stats) int { return s.Painted }},
	{"Reused", func(s *Stats) int { return s.Reused }},
	{"Moved", func(s *Stats) int { return s.Moved }},
}

// recent returns the frames the Performance tab shows, oldest first.
func (in *inspector) recent() []Stats {
	n := min(in.frames, inspHistory)
	out := make([]Stats, 0, n)
	for i := in.frames - n; i < in.frames; i++ {
		out = append(out, in.history[i%inspHistory])
	}
	return out
}

func (in *inspector) perfView() {
	look := inspectorKitOf().Look()
	frames := in.recent()
	if len(frames) == 0 {
		Text("No frame of the view yet: change something in the window.").Style(look.Muted)
		return
	}
	Text(fmt.Sprintf("%d frames of the view", in.frames))
	col := func(s string, w float32) Element {
		return Text(s).Style(style.Width(w), style.TextAlign(style.End))
	}
	Column().Style(style.Gap(2)).Children(func() {
		Row().Style(look.Muted, style.Direction(style.Horizontal)).Children(func() {
			Text("").Style(style.Grow(1))
			col("Last", 60)
			col("Average", 70)
			col("Most", 60)
		})
		last := frames[len(frames)-1]
		for _, k := range inspCounters {
			sum, most := 0, 0
			for i := range frames {
				v := k.get(&frames[i])
				sum += v
				most = max(most, v)
			}
			Row().Children(func() {
				Text(k.name).Style(style.Grow(1))
				col(strconv.Itoa(k.get(&last)), 60)
				col(fmtNum(float32(sum)/float32(len(frames))), 70)
				col(strconv.Itoa(most), 60)
			})
		}
	})
	// The nodes each frame measured (below) and painted (above).
	Text("Nodes painted (up) and measured (down) per frame").Style(look.Muted)
	Box().Style(style.Height(80), look.Chart).Label("Frames").
		Draw(func(p *Painter, r Rect) {
			most := 1
			for i := range frames {
				most = max(most, frames[i].Painted, frames[i].Measured)
			}
			mid := r.Y + r.H/2
			w := r.W / inspHistory
			for i := range frames {
				x := r.X + float32(inspHistory-len(frames)+i)*w
				hp := (r.H/2 - 2) * float32(frames[i].Painted) / float32(most)
				hm := (r.H/2 - 2) * float32(frames[i].Measured) / float32(most)
				p.Fill(Rect{x, mid - hp, max(w-1, 1), hp}, look.Accent, 0)
				p.Fill(Rect{x, mid, max(w-1, 1), hm}, look.Warning, 0)
			}
		})
}

// issuesTab lists the issues.
func (in *inspector) issuesTab() {
	kit := inspectorKitOf()
	look := kit.Look()
	ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Padding(8, 10), style.Gap(6)).Children(func() {
		Show(func() bool { return len(in.issues.Get()) == 0 }, func() {
			Text("No issues.").Style(look.Muted)
		}, func() {
			kit.Button(InspectorButton{Label: "Copy", Name: "Copy the issues", OnClick: func() { in.copyText(in.issuesText()) }}).
				Style(style.AlignSelf(style.End))
		})
		For(in.issues, func(s string) string { return s }, func(s string) {
			Row().Style(style.Gap(6)).Children(func() {
				Text("⚠").Style(style.TextColor(look.Warning))
				Text(s).Style(style.Grow(1), style.MinWidth(0))
			})
		})
	})
}
