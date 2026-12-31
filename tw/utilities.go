package tw

import (
	"fmt"
	"strconv"
	"strings"

	s "src.solsynth.dev/islandui/iuf/style"
)

// utility parses one class with its variant and sign removed.
func utility(name string, negative bool) ([]s.Attr, error) {
	switch name {
	case "flex", "grid", "block", "inline-block", "inline-flex", "contents":
		// IUF lays out every box as a flex container; these say so or
		// mean nothing more here.
		return nil, nil
	case "flex-row":
		return []s.Attr{s.Direction(s.Horizontal)}, nil
	case "flex-col", "flex-column":
		return []s.Attr{s.Direction(s.Vertical)}, nil
	case "flex-row-reverse":
		return []s.Attr{s.Direction(s.Horizontal), s.Reverse(true)}, nil
	case "flex-col-reverse", "flex-column-reverse":
		return []s.Attr{s.Direction(s.Vertical), s.Reverse(true)}, nil
	case "flex-wrap":
		return []s.Attr{s.Wrap(true)}, nil
	case "flex-nowrap":
		return []s.Attr{s.Wrap(false)}, nil
	case "flex-wrap-reverse":
		return []s.Attr{s.Wrap(true), s.WrapReverse(true)}, nil
	case "flex-1":
		return []s.Attr{s.Grow(1), s.Shrink(1), s.Basis(0)}, nil
	case "flex-auto":
		return []s.Attr{s.Grow(1), s.Shrink(1), s.Basis(s.Auto)}, nil
	case "flex-initial":
		return []s.Attr{s.Grow(0), s.Shrink(1), s.Basis(s.Auto)}, nil
	case "flex-none":
		return []s.Attr{s.Grow(0), s.NoShrink(true), s.Basis(s.Auto)}, nil
	case "grow":
		return []s.Attr{s.Grow(1)}, nil
	case "shrink":
		return []s.Attr{s.NoShrink(false), s.Shrink(1)}, nil
	case "relative":
		return []s.Attr{s.Position(s.Relative)}, nil
	case "absolute":
		return []s.Attr{s.Position(s.Absolute)}, nil
	case "sticky":
		return []s.Attr{s.Position(s.Sticky)}, nil
	case "italic":
		return []s.Attr{s.Italic(true)}, nil
	case "not-italic":
		return []s.Attr{s.Italic(false)}, nil
	case "underline":
		return []s.Attr{s.Underline(true)}, nil
	case "line-through":
		return []s.Attr{s.Strikethrough(true)}, nil
	case "no-underline":
		return []s.Attr{s.Underline(false), s.Strikethrough(false)}, nil
	case "truncate":
		return []s.Attr{s.SingleLine(true)}, nil
	case "whitespace-nowrap":
		return []s.Attr{s.NoWrap(true)}, nil
	case "whitespace-normal":
		return []s.Attr{s.NoWrap(false)}, nil
	case "break-all":
		return []s.Attr{s.BreakAll(true)}, nil
	case "break-words":
		return []s.Attr{s.BreakAll(false)}, nil
	case "aspect-square":
		return []s.Attr{s.AspectRatio(1)}, nil
	case "aspect-video":
		return []s.Attr{s.AspectRatio(16.0 / 9.0)}, nil
	case "border":
		return []s.Attr{s.BorderWidth(1)}, nil
	case "border-solid":
		return []s.Attr{s.BorderStyle(s.Solid)}, nil
	case "border-dashed":
		return []s.Attr{s.BorderStyle(s.Dashed)}, nil
	case "shadow":
		return []s.Attr{s.Shadow(shadows("md"))}, nil
	case "shadow-none":
		return []s.Attr{s.Shadow(s.BoxShadow{})}, nil
	}

	// State variant-free prefixes: longest first where one is a prefix of
	// another (padding before p, max-w before max, justify-items before
	// justify).
	if tok, ok := cut(name, "flex-"); ok {
		n, err := numberTokenStrict(tok)
		if err != nil {
			return nil, fmt.Errorf("unknown flex value %q", tok)
		}
		return []s.Attr{s.Grow(n), s.Shrink(1), s.Basis(0)}, nil
	}
	if tok, ok := cut(name, "grow-"); ok {
		n, err := numberTokenStrict(tok)
		if err != nil {
			return nil, fmt.Errorf("grow: %w", err)
		}
		if negative {
			n = -n
		}
		return []s.Attr{s.Grow(n)}, nil
	}
	if tok, ok := cut(name, "shrink-"); ok {
		n, err := numberTokenStrict(tok)
		if err != nil {
			return nil, fmt.Errorf("shrink: %w", err)
		}
		if n == 0 {
			return []s.Attr{s.NoShrink(true), s.Shrink(0)}, nil
		}
		return []s.Attr{s.NoShrink(false), s.Shrink(n)}, nil
	}
	if tok, ok := cut(name, "basis-"); ok {
		l, err := length(tok, false)
		if err != nil {
			return nil, fmt.Errorf("basis: %w", err)
		}
		return []s.Attr{s.Basis(l)}, nil
	}

	// Alignment.
	if tok, ok := cut(name, "items-"); ok {
		a, err := align(tok, false)
		if err != nil {
			return nil, fmt.Errorf("items: %w", err)
		}
		return []s.Attr{s.Align(a)}, nil
	}
	if tok, ok := cut(name, "justify-items-"); ok {
		a, err := align(tok, false)
		if err != nil {
			return nil, fmt.Errorf("justify-items: %w", err)
		}
		return []s.Attr{s.JustifyItems(a)}, nil
	}
	if tok, ok := cut(name, "justify-self-"); ok {
		a, err := align(tok, false)
		if err != nil {
			return nil, fmt.Errorf("justify-self: %w", err)
		}
		return []s.Attr{s.JustifySelf(a)}, nil
	}
	if tok, ok := cut(name, "justify-"); ok {
		a, err := align(tok, true)
		if err != nil {
			return nil, fmt.Errorf("justify: %w", err)
		}
		return []s.Attr{s.Justify(a)}, nil
	}
	if tok, ok := cut(name, "self-"); ok {
		a, err := align(tok, false)
		if err != nil {
			return nil, fmt.Errorf("self: %w", err)
		}
		return []s.Attr{s.AlignSelf(a)}, nil
	}
	if tok, ok := cut(name, "content-"); ok {
		a, err := align(tok, true)
		if err != nil {
			return nil, fmt.Errorf("content: %w", err)
		}
		return []s.Attr{s.AlignContent(a)}, nil
	}

	// Spacing.
	if tok, ok := cut(name, "p-"); ok {
		v, err := spacing(tok, false)
		if err != nil {
			return nil, err
		}
		if negative {
			return nil, fmt.Errorf("padding cannot be negative")
		}
		return []s.Attr{s.Padding(v)}, nil
	}
	if name == "p" {
		return nil, fmt.Errorf("p needs a value: p-4")
	}
	if v, ok, err := sideSpacing(name, "padding", negative, "px", "py", "pt", "pr", "pb", "pl", "ps", "pe"); ok || err != nil {
		return v, err
	}
	if v, ok, err := sideSpacing(name, "margin", negative, "mx", "my", "mt", "mr", "mb", "ml", "ms", "me"); ok || err != nil {
		return v, err
	}
	if tok, ok := cut(name, "m-"); ok {
		if tok == "auto" {
			return []s.Attr{s.Margin(s.AutoMargin)}, nil
		}
		v, err := spacing(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Margin(v)}, nil
	}
	if tok, ok := cut(name, "gap-x-"); ok {
		v, err := spacing(tok, false)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.GapX(v)}, nil
	}
	if tok, ok := cut(name, "gap-y-"); ok {
		v, err := spacing(tok, false)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.GapY(v)}, nil
	}
	if tok, ok := cut(name, "gap-"); ok {
		v, err := spacing(tok, false)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Gap(v)}, nil
	}

	// Sizing.
	if tok, ok := cut(name, "size-"); ok {
		l, err := length(tok, false)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Width(l), s.Height(l)}, nil
	}
	if tok, ok := cut(name, "w-"); ok {
		l, err := length(tok, false)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Width(l)}, nil
	}
	if tok, ok := cut(name, "h-"); ok {
		l, err := length(tok, false)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Height(l)}, nil
	}
	if tok, ok := cut(name, "min-w-"); ok {
		l, err := length(tok, false)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.MinWidth(l)}, nil
	}
	if tok, ok := cut(name, "min-h-"); ok {
		l, err := length(tok, false)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.MinHeight(l)}, nil
	}
	if tok, ok := cut(name, "max-w-"); ok {
		l, err := containerWidth(tok)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.MaxWidth(l)}, nil
	}
	if tok, ok := cut(name, "max-h-"); ok {
		l, err := length(tok, false)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.MaxHeight(l)}, nil
	}

	// Position and insets.
	if tok, ok := cut(name, "inset-x-"); ok {
		l, err := offset(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Left(l), s.Right(l)}, nil
	}
	if tok, ok := cut(name, "inset-y-"); ok {
		l, err := offset(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Top(l), s.Bottom(l)}, nil
	}
	if tok, ok := cut(name, "inset-"); ok {
		l, err := offset(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Top(l), s.Right(l), s.Bottom(l), s.Left(l)}, nil
	}
	if tok, ok := cut(name, "top-"); ok {
		l, err := offset(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Top(l)}, nil
	}
	if tok, ok := cut(name, "right-"); ok {
		l, err := offset(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Right(l)}, nil
	}
	if tok, ok := cut(name, "bottom-"); ok {
		l, err := offset(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Bottom(l)}, nil
	}
	if tok, ok := cut(name, "left-"); ok {
		l, err := offset(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Left(l)}, nil
	}
	if tok, ok := cut(name, "start-"); ok {
		l, err := offset(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.InsetStart(l)}, nil
	}
	if tok, ok := cut(name, "end-"); ok {
		l, err := offset(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.InsetEnd(l)}, nil
	}
	if tok, ok := cut(name, "overflow-"); ok {
		if a, ok := overflow(tok); ok {
			return []s.Attr{a}, nil
		}
		return nil, fmt.Errorf("unknown overflow %q", tok)
	}

	// Grid.
	if tok, ok := cut(name, "grid-cols-"); ok {
		n, err := intTokenStrict(tok)
		if err != nil {
			return nil, fmt.Errorf("grid-cols: %w", err)
		}
		return []s.Attr{s.Columns(s.Repeat(n, s.Fr(1)))}, nil
	}
	if tok, ok := cut(name, "grid-rows-"); ok {
		n, err := intTokenStrict(tok)
		if err != nil {
			return nil, fmt.Errorf("grid-rows: %w", err)
		}
		return []s.Attr{s.Rows(s.Repeat(n, s.Fr(1)))}, nil
	}
	if tok, ok := cut(name, "col-span-"); ok {
		n, err := intTokenStrict(tok)
		if err != nil {
			return nil, fmt.Errorf("col-span: %w", err)
		}
		return []s.Attr{s.ColumnSpan(n)}, nil
	}
	if tok, ok := cut(name, "row-span-"); ok {
		n, err := intTokenStrict(tok)
		if err != nil {
			return nil, fmt.Errorf("row-span: %w", err)
		}
		return []s.Attr{s.RowSpan(n)}, nil
	}
	if tok, ok := cut(name, "aspect-"); ok {
		a, err := aspectRatio(tok)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.AspectRatio(a)}, nil
	}

	// Borders and radius.
	if name == "rounded" || strings.HasPrefix(name, "rounded-") {
		attrs, ok, err := rounded(name[len("rounded"):], negative)
		if err != nil || ok {
			return attrs, err
		}
	}
	if tok, ok := cut(name, "border-"); ok {
		attrs, handled, err := border(tok, negative)
		if handled || err != nil {
			return attrs, err
		}
	}

	// Typography.
	if tok, ok := cut(name, "text-"); ok {
		if f, ok := fontSizeScale[tok]; ok {
			return []s.Attr{s.FontSize(FontSize * f)}, nil
		}
		if a, ok := textAlign(tok); ok {
			return []s.Attr{s.TextAlign(a)}, nil
		}
		if c, ok, err := colorToken(tok); err != nil {
			return nil, err
		} else if ok {
			return []s.Attr{s.TextColor(c)}, nil
		}
		return nil, fmt.Errorf("unknown text utility %q", tok)
	}
	if tok, ok := cut(name, "font-"); ok {
		if w, ok := fontWeight(tok); ok {
			return []s.Attr{s.FontWeight(w)}, nil
		}
		if tok == "weight" {
			return nil, fmt.Errorf("font weight needs a value: font-bold")
		}
		return nil, fmt.Errorf("unknown font utility %q", tok)
	}
	if tok, ok := cut(name, "leading-"); ok {
		switch tok {
		case "none":
			return []s.Attr{s.LineHeight(1)}, nil
		case "tight":
			return []s.Attr{s.LineHeight(1.25)}, nil
		case "snug":
			return []s.Attr{s.LineHeight(1.375)}, nil
		case "normal":
			return []s.Attr{s.LineHeight(1.5)}, nil
		case "relaxed":
			return []s.Attr{s.LineHeight(1.625)}, nil
		case "loose":
			return []s.Attr{s.LineHeight(2)}, nil
		}
		if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
			n, err := numberTokenStrict(tok[1 : len(tok)-1])
			if err != nil {
				return nil, fmt.Errorf("leading: %w", err)
			}
			return []s.Attr{s.LineHeight(n)}, nil
		}
		if v, err := spacing(tok, false); err == nil {
			return []s.Attr{s.FixedLineHeight(v)}, nil
		}
		return nil, fmt.Errorf("unknown leading value %q", tok)
	}
	if tok, ok := cut(name, "tracking-"); ok {
		v, ok2 := tracking(tok)
		if !ok2 {
			if l, err := length(tok, false); err == nil {
				v = float32(l)
				ok2 = true
			}
		}
		if !ok2 {
			return nil, fmt.Errorf("unknown tracking value %q", tok)
		}
		if negative {
			v = -v
		}
		return []s.Attr{s.LetterSpacing(v)}, nil
	}
	if tok, ok := cut(name, "line-clamp-"); ok {
		n, err := intTokenStrict(tok)
		if err != nil {
			return nil, fmt.Errorf("line-clamp: %w", err)
		}
		return []s.Attr{s.MaxLines(n)}, nil
	}

	// Effects.
	if tok, ok := cut(name, "bg-"); ok {
		c, ok2, err := colorToken(tok)
		if err != nil {
			return nil, err
		}
		if !ok2 {
			return nil, fmt.Errorf("unknown background %q", tok)
		}
		return []s.Attr{s.Background(c)}, nil
	}
	if tok, ok := cut(name, "opacity-"); ok {
		v, ok2 := opacityValue(tok)
		if !ok2 {
			return nil, fmt.Errorf("unknown opacity %q", tok)
		}
		return []s.Attr{s.Opacity(v)}, nil
	}
	if tok, ok := cut(name, "shadow-"); ok {
		if shadowScale[tok] {
			return []s.Attr{s.Shadow(shadows(tok))}, nil
		}
		return nil, fmt.Errorf("unknown shadow %q", tok)
	}
	if tok, ok := cut(name, "cursor-"); ok {
		if c, ok2 := cursors[tok]; ok2 {
			return []s.Attr{s.Cursor(c)}, nil
		}
		return nil, fmt.Errorf("unknown cursor %q", tok)
	}
	if tok, ok := cut(name, "scale-"); ok {
		v, err := numberOrPercent(tok)
		if err != nil {
			return nil, fmt.Errorf("scale: %w", err)
		}
		if negative {
			v = -v
		}
		return []s.Attr{s.Scale(v)}, nil
	}
	if tok, ok := cut(name, "rotate-"); ok {
		v, err := numberOrPercent(tok)
		if err != nil {
			return nil, fmt.Errorf("rotate: %w", err)
		}
		if negative {
			v = -v
		}
		return []s.Attr{s.Rotate(v)}, nil
	}
	if tok, ok := cut(name, "translate-x-"); ok {
		v, err := spacing(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.X(v)}, nil
	}
	if tok, ok := cut(name, "translate-y-"); ok {
		v, err := spacing(tok, negative)
		if err != nil {
			return nil, err
		}
		return []s.Attr{s.Y(v)}, nil
	}

	return nil, fmt.Errorf("unknown utility")
}

// cut returns the rest of name after prefix when name starts with prefix.
func cut(name, prefix string) (string, bool) {
	if strings.HasPrefix(name, prefix) {
		return name[len(prefix):], true
	}
	return "", false
}

func sideSpacing(name, family string, negative bool, prefixes ...string) ([]s.Attr, bool, error) {
	// family: "padding" or "margin"; prefixes are the side abbreviations
	// with trailing '-'.
	for _, p := range prefixes {
		tok, ok := cut(name, p+"-")
		if !ok {
			continue
		}
		// The prefixes are px, py, pt, ... and mx, my, mt, ...; their
		// last letter is the side's (x, y, t, r, b, l, s, e).
		key := p[len(p)-1:]
		if family == "padding" && negative {
			return nil, true, fmt.Errorf("padding cannot be negative")
		}
		auto := family == "margin" && tok == "auto"
		var v float32
		var err error
		if auto {
			v = s.AutoMargin
		} else {
			v, err = spacing(tok, negative)
			if err != nil {
				return nil, true, fmt.Errorf("%s%s: %w", family, key, err)
			}
		}
		switch family + key {
		case "paddingx":
			return []s.Attr{s.PaddingX(v)}, true, nil
		case "paddingy":
			return []s.Attr{s.PaddingY(v)}, true, nil
		case "paddingt":
			return []s.Attr{s.PaddingTop(v)}, true, nil
		case "paddingr":
			return []s.Attr{s.PaddingRight(v)}, true, nil
		case "paddingb":
			return []s.Attr{s.PaddingBottom(v)}, true, nil
		case "paddingl":
			return []s.Attr{s.PaddingLeft(v)}, true, nil
		case "paddings":
			return []s.Attr{s.PaddingStart(v)}, true, nil
		case "paddinge":
			return []s.Attr{s.PaddingEnd(v)}, true, nil
		case "marginx":
			return []s.Attr{s.MarginX(v)}, true, nil
		case "marginy":
			return []s.Attr{s.MarginY(v)}, true, nil
		case "margint":
			return []s.Attr{s.MarginTop(v)}, true, nil
		case "marginr":
			return []s.Attr{s.MarginRight(v)}, true, nil
		case "marginb":
			return []s.Attr{s.MarginBottom(v)}, true, nil
		case "marginl":
			return []s.Attr{s.MarginLeft(v)}, true, nil
		case "margins":
			return []s.Attr{s.MarginStart(v)}, true, nil
		case "margine":
			return []s.Attr{s.MarginEnd(v)}, true, nil
		}
	}
	return nil, false, nil
}

// spacing turns a spacing token into DIPs: a number times Spacing, px as
// one DIP, or [Npx]/[N] as DIPs.
func spacing(tok string, negative bool) (float32, error) {
	if tok == "px" {
		if negative {
			return 0, fmt.Errorf("cannot be negative")
		}
		return 1, nil
	}
	if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
		v, err := arbitraryDIP(tok)
		if err != nil {
			return 0, err
		}
		if v < 0 {
			return 0, fmt.Errorf("length cannot be negative: %q", tok)
		}
		if negative {
			v = -v
		}
		return v, nil
	}
	n, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		return 0, fmt.Errorf("unknown spacing %q", tok)
	}
	v := float32(n) * Spacing
	if negative {
		v = -v
	}
	return v, nil
}

// length turns a size token into an IUF Length: numbers on the spacing
// scale, fractions as percentages, full/auto/fit/min/max as IUF's
// intrinsic sizes, px as one DIP, [Npx]/[N%]/[N] arbitrary, and the
// max-w container names in multiples of FontSize.
func length(tok string, negative bool) (s.Length, error) {
	switch tok {
	case "full":
		if negative {
			return 0, fmt.Errorf("full cannot be negative")
		}
		return s.Fill, nil
	case "auto":
		if negative {
			return 0, fmt.Errorf("auto cannot be negative")
		}
		return s.Auto, nil
	case "fit":
		if negative {
			return 0, fmt.Errorf("fit cannot be negative")
		}
		return s.Fit, nil
	case "min":
		if negative {
			return 0, fmt.Errorf("min cannot be negative")
		}
		return s.MinContent, nil
	case "max":
		if negative {
			return 0, fmt.Errorf("max cannot be negative")
		}
		return s.MaxContent, nil
	case "px":
		if negative {
			return 0, fmt.Errorf("px cannot be negative")
		}
		return s.Px(1), nil
	}
	if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
		inner := tok[1 : len(tok)-1]
		if before, ok := strings.CutSuffix(inner, "%"); ok {
			n, err := strconv.ParseFloat(before, 64)
			if err != nil || negative {
				return 0, fmt.Errorf("bad length %q", tok)
			}
			return s.Percent(float32(n)), nil
		}
		v, err := arbitraryDIP(tok)
		if err != nil {
			return 0, err
		}
		if v < 0 {
			return 0, fmt.Errorf("length cannot be negative: %q", tok)
		}
		if negative {
			return s.Offset(-v), nil
		}
		return s.Px(v), nil
	}
	if i := strings.IndexByte(tok, '/'); i > 0 {
		a, err1 := strconv.ParseFloat(tok[:i], 64)
		b, err2 := strconv.ParseFloat(tok[i+1:], 64)
		if err1 != nil || err2 != nil || b == 0 || negative {
			return 0, fmt.Errorf("bad fraction %q", tok)
		}
		return s.Percent(float32(a / b * 100)), nil
	}
	n, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		return 0, fmt.Errorf("unknown length %q", tok)
	}
	v := float32(n) * Spacing
	if negative {
		return s.Offset(-v), nil
	}
	return s.Px(v), nil
}

// offset is length for insets, where negative values go past the edge.
func offset(tok string, negative bool) (s.Length, error) {
	if tok == "auto" {
		if negative {
			return 0, fmt.Errorf("auto cannot be negative")
		}
		return s.Auto, nil
	}
	return length(tok, negative)
}

func arbitraryDIP(tok string) (float32, error) {
	if !strings.HasPrefix(tok, "[") || !strings.HasSuffix(tok, "]") {
		return 0, fmt.Errorf("bad length %q", tok)
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(tok, "["), "]")
	inner = strings.TrimSuffix(inner, "px")
	n, err := strconv.ParseFloat(strings.TrimSpace(inner), 64)
	if err != nil {
		return 0, fmt.Errorf("bad length %q", tok)
	}
	return float32(n), nil
}

func containerWidth(tok string) (s.Length, error) {
	switch tok {
	case "none":
		return s.Length(s.Unbounded), nil
	case "xs":
		return s.Px(20 * FontSize), nil
	case "sm":
		return s.Px(24 * FontSize), nil
	case "md":
		return s.Px(28 * FontSize), nil
	case "lg":
		return s.Px(32 * FontSize), nil
	case "xl":
		return s.Px(36 * FontSize), nil
	case "2xl":
		return s.Px(42 * FontSize), nil
	case "3xl":
		return s.Px(48 * FontSize), nil
	case "4xl":
		return s.Px(56 * FontSize), nil
	case "5xl":
		return s.Px(64 * FontSize), nil
	case "6xl":
		return s.Px(72 * FontSize), nil
	case "7xl":
		return s.Px(80 * FontSize), nil
	}
	return length(tok, false)
}

func align(tok string, spaces bool) (s.Alignment, error) {
	switch tok {
	case "start", "left":
		return s.Start, nil
	case "end", "right":
		return s.End, nil
	case "center":
		return s.Center, nil
	case "stretch":
		return s.Stretch, nil
	case "baseline":
		return s.Baseline, nil
	case "between":
		if spaces {
			return s.SpaceBetween, nil
		}
	case "around":
		if spaces {
			return s.SpaceAround, nil
		}
	case "evenly":
		if spaces {
			return s.SpaceEvenly, nil
		}
	}
	return 0, fmt.Errorf("unknown alignment %q", tok)
}

func overflow(tok string) (s.Attr, bool) {
	switch tok {
	case "visible":
		return s.Overflow(s.Visible), true
	case "hidden", "clip":
		return s.Overflow(s.Clip), true
	case "auto", "scroll", "y-auto", "y-scroll":
		return s.Overflow(s.Scroll), true
	case "x-auto", "x-scroll":
		return s.Overflow(s.ScrollX), true
	case "both-auto", "both-scroll":
		return s.Overflow(s.ScrollBoth), true
	case "x-hidden", "x-clip":
		return s.Overflow(s.ClipX), true
	case "y-hidden", "y-clip":
		return s.Overflow(s.ClipY), true
	}
	return s.Attr{}, false
}

func aspectRatio(tok string) (float32, error) {
	if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
		inner := tok[1 : len(tok)-1]
		if i := strings.IndexByte(inner, '/'); i > 0 {
			a, err1 := strconv.ParseFloat(inner[:i], 64)
			b, err2 := strconv.ParseFloat(inner[i+1:], 64)
			if err1 == nil && err2 == nil && b != 0 {
				return float32(a / b), nil
			}
		}
		if n, err := strconv.ParseFloat(inner, 64); err == nil && n != 0 {
			return float32(n), nil
		}
	}
	return 0, fmt.Errorf("unknown aspect ratio %q", tok)
}

var textAlignMap = map[string]s.Alignment{
	"left":   s.Start,
	"start":  s.Start,
	"center": s.Center,
	"right":  s.End,
	"end":    s.End,
}

func textAlign(tok string) (s.Alignment, bool) {
	a, ok := textAlignMap[tok]
	return a, ok
}

var fontSizeScale = map[string]float32{
	"xs": 0.75, "sm": 0.875, "base": 1, "lg": 1.125, "xl": 1.25,
	"2xl": 1.5, "3xl": 1.875, "4xl": 2.25, "5xl": 3, "6xl": 3.75,
	"7xl": 4.5, "8xl": 6, "9xl": 8,
}

func fontWeight(tok string) (s.Weight, bool) {
	switch tok {
	case "thin", "hairline":
		return 100, true
	case "extralight":
		return 200, true
	case "light":
		return 300, true
	case "normal", "regular":
		return s.Regular, true
	case "medium":
		return s.Medium, true
	case "semibold":
		return s.Semibold, true
	case "bold":
		return s.Bold, true
	case "extrabold":
		return 800, true
	case "black":
		return s.Black, true
	}
	if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
		if n, err := strconv.Atoi(tok[1 : len(tok)-1]); err == nil {
			return s.Weight(n), true
		}
	}
	return 0, false
}

func tracking(tok string) (float32, bool) {
	switch tok {
	case "tighter":
		return -0.05 * FontSize, true
	case "tight":
		return -0.025 * FontSize, true
	case "normal":
		return 0, true
	case "wide":
		return 0.025 * FontSize, true
	case "wider":
		return 0.05 * FontSize, true
	case "widest":
		return 0.1 * FontSize, true
	}
	return 0, false
}

func opacityValue(tok string) (float32, bool) {
	if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
		if v, err := strconv.ParseFloat(tok[1:len(tok)-1], 64); err == nil {
			return float32(v), true
		}
		return 0, false
	}
	n, err := strconv.Atoi(tok)
	if err != nil || n < 0 || n > 100 {
		return 0, false
	}
	return float32(n) / 100, true
}

func numberOrPercent(tok string) (float32, error) {
	if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
		inner := tok[1 : len(tok)-1]
		if before, ok := strings.CutSuffix(inner, "%"); ok {
			n, err := strconv.ParseFloat(before, 64)
			if err != nil {
				return 0, fmt.Errorf("bad value %q", tok)
			}
			return float32(n) / 100, nil
		}
		n, err := strconv.ParseFloat(inner, 64)
		if err != nil {
			return 0, fmt.Errorf("bad value %q", tok)
		}
		return float32(n), nil
	}
	n, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		return 0, fmt.Errorf("unknown value %q", tok)
	}
	return float32(n), nil
}

func intTokenStrict(tok string) (int, error) {
	n, err := strconv.Atoi(tok)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("bad number %q", tok)
	}
	return n, nil
}

func numberToken(tok string) (float32, bool) {
	n, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		return 0, false
	}
	return float32(n), false
}

func numberTokenStrict(tok string) (float32, error) {
	n, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		return 0, fmt.Errorf("bad number %q", tok)
	}
	return float32(n), nil
}

// radiusSize maps rounded's suffixes to DIPs, anchored at IUF's
// Theme.Radius (6): none 0, sm R-4, default R-2, md R, lg R+2, xl R+6,
// 2xl R+10, 3xl R+18, full.
func radiusSize(tok string) (float32, bool) {
	r := Radius
	switch tok {
	case "none":
		return 0, true
	case "":
		return max(r-2, 0), true
	case "sm":
		return max(r-4, 0), true
	case "md":
		return r, true
	case "lg":
		return r + 2, true
	case "xl":
		return r + 6, true
	case "2xl":
		return r + 10, true
	case "3xl":
		return r + 18, true
	case "full":
		return 9999, true
	}
	if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
		if v, err := arbitraryDIP(tok); err == nil {
			return v, true
		}
	}
	return 0, false
}

// rounded parses the rest of a rounded-* class: an optional side or
// corner list (t, r, b, l, tl, tr, br, bl) and a size.
func rounded(rest string, negative bool) ([]s.Attr, bool, error) {
	if negative {
		return nil, true, fmt.Errorf("radius cannot be negative")
	}
	side := ""
	tok := rest
	if strings.HasPrefix(rest, "-") {
		parts := strings.SplitN(rest[1:], "-", 2)
		switch parts[0] {
		case "t", "r", "b", "l", "tl", "tr", "br", "bl":
			side = parts[0]
			if len(parts) == 2 {
				tok = parts[1]
			} else {
				tok = ""
			}
		default:
			tok = rest[1:]
		}
	}
	r, ok := radiusSize(tok)
	if !ok {
		return nil, true, fmt.Errorf("unknown radius %q", tok)
	}
	if side == "" {
		return []s.Attr{s.Radius(r)}, true, nil
	}
	var tl, tr, br, bl float32
	switch side {
	case "t":
		tl, tr = r, r
	case "r":
		tr, br = r, r
	case "b":
		br, bl = r, r
	case "l":
		tl, bl = r, r
	case "tl":
		tl = r
	case "tr":
		tr = r
	case "br":
		br = r
	case "bl":
		bl = r
	default:
		return nil, true, fmt.Errorf("unknown rounded side %q", side)
	}
	return []s.Attr{s.Radius(tl, tr, br, bl)}, true, nil
}

// border parses border-<token>: a width, a side width, or a color. A
// color token that is none of these is reported unhandled so the caller
// can try other prefixes.
func border(tok string, negative bool) ([]s.Attr, bool, error) {
	if tok == "" || negative {
		return nil, false, nil
	}
	// Widths: 0, 1, 2, 4, 8 or arbitrary [Npx].
	if n, ok := borderWidth(tok); ok {
		return []s.Attr{s.BorderWidth(n)}, true, nil
	}
	// Side widths: t, r, b, l, x, y with an optional width.
	if side, width, ok := borderSide(tok); ok {
		if width < 0 {
			return nil, true, fmt.Errorf("border width cannot be negative")
		}
		var t, r, b, l float32
		switch side {
		case "t":
			t = width
		case "r":
			r = width
		case "b":
			b = width
		case "l":
			l = width
		case "x":
			r, l = width, width
		case "y":
			t, b = width, width
		}
		return []s.Attr{s.BorderWidth(t, r, b, l)}, true, nil
	}
	// Color.
	c, ok, err := colorToken(tok)
	if err != nil {
		return nil, true, err
	}
	if ok {
		return []s.Attr{s.BorderColor(c)}, true, nil
	}
	return nil, false, nil
}

func borderWidth(tok string) (float32, bool) {
	if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
		if v, err := arbitraryDIP(tok); err == nil {
			return v, true
		}
		return 0, false
	}
	switch tok {
	case "0", "1", "2", "4", "8":
		n, _ := strconv.ParseFloat(tok, 64)
		return float32(n), true
	}
	return 0, false
}

func borderSide(tok string) (side string, width float32, ok bool) {
	side = tok
	width = 1
	if i := strings.IndexByte(tok, '-'); i > 0 {
		side, tok = tok[:i], tok[i+1:]
		var okw bool
		width, okw = borderWidth(tok)
		if !okw {
			return "", 0, false
		}
	}
	switch side {
	case "t", "r", "b", "l", "x", "y":
		return side, width, true
	}
	return "", 0, false
}

func colorToken(tok string) (s.Color, bool, error) {
	name := tok
	alpha := float32(1)
	if i := strings.LastIndexByte(tok, '/'); i > 0 {
		suffix := tok[i+1:]
		if n, err := strconv.Atoi(suffix); err == nil && n >= 0 && n <= 100 {
			name = tok[:i]
			alpha = float32(n) / 100
		}
	}
	if strings.HasPrefix(name, "[") && strings.HasSuffix(name, "]") {
		inner := name[1 : len(name)-1]
		c, err := parseColorLiteral(inner)
		if err != nil {
			return s.Color{}, false, err
		}
		return applyAlpha(c, alpha), true, nil
	}
	c, ok := colors[name]
	if !ok {
		return s.Color{}, false, nil
	}
	return applyAlpha(c, alpha), true, nil
}

func applyAlpha(c s.Color, a float32) s.Color {
	if a >= 1 {
		return c
	}
	return c.Alpha(a)
}

func parseColorLiteral(lit string) (s.Color, error) {
	lit = strings.TrimSpace(lit)
	if strings.EqualFold(lit, "transparent") {
		return s.Transparent, nil
	}
	if strings.HasPrefix(lit, "#") {
		c, err := s.ParseHex(lit)
		if err != nil {
			return s.Color{}, err
		}
		return c, nil
	}
	if strings.HasPrefix(lit, "rgb(") || strings.HasPrefix(lit, "rgba(") {
		body := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(lit, "rgba("), "rgb("), ")")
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
				return s.RGBA(uint8(vals[0]+0.5), uint8(vals[1]+0.5), uint8(vals[2]+0.5), float32(vals[3])), nil
			}
		}
	}
	return s.Color{}, fmt.Errorf("unsupported color %q", lit)
}

var colors = map[string]s.Color{
	"transparent":         s.Transparent,
	"white":               s.RGB(255, 255, 255),
	"black":               s.RGB(0, 0, 0),
	"background":          s.Palette.Background,
	"surface":             s.Palette.Surface,
	"surface-hover":       s.Palette.SurfaceHover,
	"surface-pressed":     s.Palette.SurfacePressed,
	"border":              s.Palette.Border,
	"border-strong":       s.Palette.BorderStrong,
	"text":                s.Palette.Text,
	"fg":                  s.Palette.Text,
	"muted":               s.Palette.TextMuted,
	"text-muted":          s.Palette.TextMuted,
	"accent":              s.Palette.Accent,
	"accent-hover":        s.Palette.AccentHover,
	"accent-pressed":      s.Palette.AccentPressed,
	"accent-text":         s.Palette.AccentText,
	"primary":             s.Palette.Accent,
	"primary-hover":       s.Palette.AccentHover,
	"primary-pressed":     s.Palette.AccentPressed,
	"on-primary":          s.Palette.AccentText,
	"on-accent":           s.Palette.AccentText,
	"danger":              s.Palette.Danger,
	"destructive":         s.Palette.Danger,
	"warning":             s.Palette.Warning,
	"success":             s.Palette.Success,
	"selection":           s.Palette.Selection,
	"focus":               s.Palette.Focus,
	"scrollbar":           s.Palette.Scrollbar,
	"inverse":             s.Palette.Inverse,
	"inverse-text":        s.Palette.InverseText,
	"menu-highlight":      s.Palette.MenuHighlight,
	"menu-highlight-text": s.Palette.MenuHighlightText,
}

var cursors = map[string]s.CursorShape{
	"default":       s.CursorDefault,
	"pointer":       s.CursorPointer,
	"text":          s.CursorText,
	"move":          s.CursorMove,
	"grab":          s.CursorGrab,
	"grabbing":      s.CursorGrabbing,
	"not-allowed":   s.CursorNotAllowed,
	"crosshair":     s.CursorCrosshair,
	"none":          s.CursorNone,
	"copy":          s.CursorCopy,
	"alias":         s.CursorAlias,
	"context-menu":  s.CursorContextMenu,
	"ew-resize":     s.CursorResizeEW,
	"ns-resize":     s.CursorResizeNS,
	"nwse-resize":   s.CursorResizeNWSE,
	"nesw-resize":   s.CursorResizeNESW,
	"col-resize":    s.CursorResizeColumn,
	"row-resize":    s.CursorResizeRow,
	"resize-n":      s.CursorResizeN,
	"resize-e":      s.CursorResizeE,
	"resize-s":      s.CursorResizeS,
	"resize-w":      s.CursorResizeW,
	"vertical-text": s.CursorVerticalText,
	"progress":      s.CursorProgress,
	"wait":          s.CursorWait,
}

var shadowScale = map[string]bool{
	"sm": true, "md": true, "lg": true, "xl": true, "2xl": true, "inner": true,
}

func shadows(name string) s.BoxShadow {
	black := func(a float32) s.Color { return s.RGBA(0, 0, 0, a) }
	switch name {
	case "sm":
		return s.BoxShadow{Y: 1, Blur: 2, Color: black(0.06)}
	case "lg":
		return s.BoxShadow{Y: 4, Blur: 12, Spread: -1, Color: black(0.12)}
	case "xl":
		return s.BoxShadow{Y: 8, Blur: 20, Spread: -2, Color: black(0.14)}
	case "2xl":
		return s.BoxShadow{Y: 16, Blur: 32, Spread: -4, Color: black(0.16)}
	case "inner":
		return s.BoxShadow{Y: 2, Blur: 4, Color: black(0.08), Inset: true}
	default:
		return s.BoxShadow{Y: 2, Blur: 6, Spread: -1, Color: black(0.1)}
	}
}
