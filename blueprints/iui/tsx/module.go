// Package iuix exposes the IslandUI blueprint as a TSX module, "iui".
//
// A TSX app imports it as any package:
//
//	import { Button, EmptyState, IconButton, ScrollView } from "iui";
//
// and uses its components in JSX. Styling props (class, className, style)
// apply to each component's root, and the colors of the blueprint's tokens
// ("base100", "cardBg", "primary", …) are registered for TSX style objects:
//
//	<Box style={{ background: "cardBg", borderRadius: 20 }}>
package iuix

import (
	"strings"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/tsx"
	"src.solsynth.dev/islandui/iuf/ui"
	"src.solsynth.dev/islandui/iuf/ui/markdown"
	"src.solsynth.dev/islandui/iuf/ui/netimage"
)

func init() {
	tsx.Register("iui", map[string]any{
		"Icon":            tsx.Component(iconComponent),
		"Button":          tsx.Component(buttonComponent),
		"IconButton":      tsx.Component(iconButtonComponent),
		"PillButton":      tsx.Component(pillButtonComponent),
		"Fab":             tsx.Component(fabComponent),
		"Chip":            tsx.Component(chipComponent),
		"Note":            tsx.Component(noteComponent),
		"IconTile":        tsx.Component(iconTileComponent),
		"EmptyState":      tsx.Component(emptyStateComponent),
		"LoadingSkeleton": tsx.Component(skeletonComponent),
		"Markdown":        tsx.Component(markdownComponent),
		"Image":           tsx.Component(imageComponent),
		"UserAvatar":      tsx.Component(userAvatarComponent),
		"AppMark":         tsx.Component(appMarkComponent),
		"ScrollView":      tsx.Component(scrollViewComponent),
		"HScroll":         tsx.Component(hScrollComponent),
		"BrandLockup":     tsx.Component(brandLockupComponent),
		"TitleBar":        tsx.Component(titleBarComponent),
		"Frame":           tsx.Component(frameComponent),
		"NavRail":         tsx.Component(navRailComponent),
		"BottomNav":       tsx.Component(bottomNavComponent),
	})
	tsx.RegisterColors(tokens)
}

// tokens are the blueprint's color tokens by the names TSX styles use.
var tokens = map[string]s.Color{
	"base100":        iui.Base100,
	"base200":        iui.Base200,
	"base300":        iui.Base300,
	"base300soft":    iui.Base300.Alpha(0.60),
	"basecontent":    iui.BaseContent,
	"dim":            iui.Dim,
	"faint":          iui.Faint,
	"line":           iui.Line,
	"linesoft":       iui.LineSoft,
	"primary":        iui.Primary,
	"primarycontent": iui.PrimaryContent,
	"secondary":      iui.Secondary,
	"accent":         iui.Accent,
	"neutral":        iui.Neutral,
	"info":           iui.Info,
	"success":        iui.Success,
	"warning":        iui.Warning,
	"error":          iui.Error,
	"errorcontent":   iui.ErrorContent,
	"fieldfill":      iui.FieldFill,
	"raised":         iui.Raised,
	"tint":           iui.Tint,
	"framebg":        iui.FrameBg,
	"frame":          iui.FrameBg,
	"cardbg":         iui.CardBg,
	"card":           iui.CardBg,
	"cardbghover":    iui.CardBgHover,
	"cardhover":      iui.CardBgHover,
	"pillbg":         iui.PillBg,
	"pill":           iui.PillBg,
	"pillsoft":       iui.PillBg.Alpha(0.75),
	"railactivebg":   iui.RailActiveBg,
	"railactiveink":  iui.RailActiveInk,
	"railink":        iui.RailInk,
	"fabbg":          iui.FabBg,
	"fabink":         iui.FabInk,
	"eventbg":        iui.EventBg,
	"eventink":       iui.EventInk,
	"online":         iui.Online,
}

var icons = map[string]*ui.SVG{
	"search":       iui.SearchIcon,
	"close":        iui.CloseIcon,
	"copy":         iui.CopyIcon,
	"check":        iui.CheckIcon,
	"sun":          iui.SunIcon,
	"moon":         iui.MoonIcon,
	"user":         iui.UserIcon,
	"plug":         iui.PlugIcon,
	"warning":      iui.WarningIcon,
	"chevron":      iui.ChevronIcon,
	"chevronLeft":  iui.ChevronLeftIcon,
	"chevronRight": iui.ChevronRightIcon,
	"reply":        iui.ReplyIcon,
	"boost":        iui.BoostIcon,
	"upvote":       iui.UpvoteIcon,
	"view":         iui.ViewIcon,
	"refresh":      iui.RefreshIcon,
	"external":     iui.ExternalIcon,
	"grid":         iui.GridIcon,
	"compass":      iui.CompassIcon,
	"chat":         iui.ChatListIcon,
	"users":        iui.UsersIcon,
	"wallet":       iui.WalletIcon,
	"tools":        iui.ToolsIcon,
	"menu":         iui.MenuIcon,
	"moreVertical": iui.MoreVerticalIcon,
	"moreHoriz":    iui.MoreHorizIcon,
	"more":         iui.MoreHorizIcon,
	"sliders":      iui.SlidersIcon,
	"tag":          iui.TagIcon,
	"category":     iui.CategoryIcon,
	"highlight":    iui.HighlightIcon,
	"construction": iui.ConstructionIcon,
	"arrowBack":    iui.ArrowBackIcon,
	"back":         iui.ArrowBackIcon,
	"shuffle":      iui.ShuffleIcon,
	"edit":         iui.EditIcon,
	"smilePlus":    iui.SmilePlusIcon,
	"party":        iui.PartyIcon,
	"filter":       iui.FilterIcon,
}

func iconOf(name string) *ui.SVG {
	if ic, ok := icons[name]; ok {
		return ic
	}
	return iui.PlugIcon
}

func colorOr(name string, fallback s.Color) s.Color {
	if c, ok := tsx.NamedColor(name); ok {
		return c
	}
	return fallback
}

func toneOf(name string) iui.Tone {
	switch strings.ToLower(name) {
	case "primary":
		return iui.TonePrimary
	case "danger", "error":
		return iui.ToneDanger
	case "success":
		return iui.ToneSuccess
	case "warning":
		return iui.ToneWarning
	case "info":
		return iui.ToneInfo
	}
	return iui.ToneNeutral
}

func kindOf(name string) iui.ButtonKind {
	switch strings.ToLower(name) {
	case "primary":
		return iui.KindPrimary
	case "danger":
		return iui.KindDanger
	case "quiet":
		return iui.KindQuiet
	case "ghost":
		return iui.KindGhost
	case "outline":
		return iui.KindOutline
	}
	return iui.KindNeutral
}

func buttonSizeOf(name string) iui.ButtonSize {
	switch strings.ToLower(name) {
	case "small":
		return iui.SizeSmall
	case "xsmall", "xs":
		return iui.SizeXSmall
	}
	return iui.SizeMedium
}

func avatarSizeOf(name string) iui.AvatarSize {
	switch strings.ToLower(name) {
	case "xs":
		return iui.AvatarXs
	case "sm", "small":
		return iui.AvatarSm
	case "lg", "large":
		return iui.AvatarLg
	}
	return iui.AvatarMd
}

func iconComponent(p *tsx.Props) ui.Element {
	el := ui.Icon(iconOf(p.String("name")))
	var attrs []s.Attr
	if size := p.Float("size"); size > 0 {
		attrs = append(attrs, s.Width(float32(size)), s.Height(float32(size)))
	}
	attrs = append(attrs, p.Style()...)
	return el.Style(attrs...)
}

func buttonComponent(p *tsx.Props) ui.Element {
	label := p.String("label")
	if label == "" {
		label = p.TrimmedText("children")
	}
	opts := iui.ButtonOptions{
		Kind:     kindOf(p.String("variant")),
		Size:     buttonSizeOf(p.String("size")),
		Disabled: p.Bool("disabled"),
		Tooltip:  p.String("tooltip"),
		OnClick:  p.Func("onClick"),
	}
	return iui.Button(label, opts).Style(p.Style()...)
}

func iconButtonComponent(p *tsx.Props) ui.Element {
	opts := iui.ButtonOptions{
		Kind:     kindOf(p.String("variant")),
		Size:     buttonSizeOf(p.String("size")),
		Disabled: p.Bool("disabled"),
		Tooltip:  p.String("tooltip"),
		OnClick:  p.Func("onClick"),
	}
	label := p.String("label")
	return iui.IconButton(label, iconOf(p.String("icon")), opts).Style(p.Style()...)
}

func pillButtonComponent(p *tsx.Props) ui.Element {
	opts := iui.ButtonOptions{
		Disabled: p.Bool("disabled"),
		Tooltip:  p.String("tooltip"),
		OnClick:  p.Func("onClick"),
	}
	var icon *ui.SVG
	if name := p.String("icon"); name != "" {
		icon = iconOf(name)
	}
	return iui.PillButton(p.String("label"), icon, opts).Style(p.Style()...)
}

func fabComponent(p *tsx.Props) ui.Element {
	var icon *ui.SVG
	if name := p.String("icon"); name != "" {
		icon = iconOf(name)
	}
	return iui.Fab(p.String("label"), icon, p.Func("onClick")).Style(p.Style()...)
}

func chipComponent(p *tsx.Props) ui.Element {
	label := p.String("label")
	if label == "" {
		label = p.TrimmedText("children")
	}
	return iui.Chip(label).Style(p.Style()...)
}

func noteComponent(p *tsx.Props) ui.Element {
	return iui.Note(toneOf(p.String("tone")), p.String("text")).Style(p.Style()...)
}

func iconTileComponent(p *tsx.Props) ui.Element {
	return iui.IconTile(iconOf(p.String("icon")), toneOf(p.String("tone"))).Style(p.Style()...)
}

func emptyStateComponent(p *tsx.Props) ui.Element {
	o := iui.EmptyStateOptions{
		Title: p.String("title"),
		Body:  p.String("body"),
	}
	if name := p.String("icon"); name != "" {
		o.Icon = iconOf(name)
	}
	if action := p.Func("onAction"); action != nil {
		label := p.String("actionLabel")
		o.Action = func() {
			iui.ButtonPrimary(label, iui.ButtonOptions{Size: iui.SizeSmall, OnClick: action})
		}
	}
	return iui.EmptyState(o).Style(p.Style()...)
}

func skeletonComponent(p *tsx.Props) ui.Element {
	o := iui.SkeletonOptions{Rows: p.Int("rows")}
	switch strings.ToLower(p.String("variant")) {
	case "rows":
		o.Variant = iui.SkeletonRows
	case "columns":
		o.Variant = iui.SkeletonColumns
	default:
		o.Variant = iui.SkeletonFeed
	}
	if p.Bool("compact") {
		o.Compact = true
	}
	return iui.LoadingSkeleton(o).Style(p.Style()...)
}

func markdownComponent(p *tsx.Props) ui.Element {
	theme := *iui.MarkdownTheme
	if v := p.Float("fontSize"); v > 0 {
		theme.FontSize = float32(v)
	}
	if v := p.Float("lineHeight"); v > 0 {
		theme.LineHeight = float32(v)
	}
	if v := p.Float("codeLineHeight"); v > 0 {
		theme.CodeLineHeight = float32(v)
	}
	if v := p.Float("blockSpacing"); v > 0 {
		theme.BlockSpacing = float32(v)
	}
	o := &markdown.Options{
		Theme:              &theme,
		PreserveLineBreaks: p.Bool("preserveLineBreaks"),
	}
	if p.Bool("loadImages") {
		o.LoadImage = netimage.Resolver(1600)
	}
	return iui.MarkdownContent(p.String("content"), o).Style(p.Style()...)
}

func imageComponent(p *tsx.Props) ui.Element {
	fit := ui.Cover
	if strings.EqualFold(p.String("fit"), "contain") {
		fit = ui.Contain
	}
	opt := netimage.Options{
		Placeholder: colorOr(p.String("placeholder"), iui.Base300),
		Fit:         fit,
		MaxSide:     p.Int("maxSide"),
	}
	if opt.MaxSide <= 0 {
		opt.MaxSide = 900
	}
	return netimage.Image(p.String("src"), opt).Style(p.Style()...)
}

func userAvatarComponent(p *tsx.Props) ui.Element {
	opts := iui.AvatarOptions{
		Size:   avatarSizeOf(p.String("size")),
		Square: p.Bool("square"),
	}
	name := p.String("name")
	src := p.String("src")
	if src == "" {
		return iui.UserAvatar(name, nil, opts).Style(p.Style()...)
	}
	img := netimage.Load(src, netimage.Options{MaxSide: 160})
	holder := ui.Box()
	holder.Children(func() {
		ui.Dynamic(func() {
			var bm *ui.Bitmap
			if v := img.Get(); v != nil {
				if b, ok := v.(*ui.Bitmap); ok {
					bm = b
				}
			}
			iui.UserAvatar(name, bm, opts).Style(p.Style()...)
		})
	})
	return holder
}

func appMarkComponent(p *tsx.Props) ui.Element {
	o := iui.AppMarkOptions{
		Name:  p.String("name"),
		Size:  float32(p.Float("size")),
		Shape: iui.MarkChip,
	}
	switch strings.ToLower(p.String("shape")) {
	case "square":
		o.Shape = iui.MarkSquare
	case "round":
		o.Shape = iui.MarkRound
	}
	if src := p.String("src"); src != "" {
		// A remote mark loads through the netimage cache like an avatar.
		var bm *ui.Bitmap
		img := netimage.Load(src, netimage.Options{MaxSide: 128})
		if v := img.Get(); v != nil {
			if b, ok := v.(*ui.Bitmap); ok {
				bm = b
			}
		}
		o.Image = bm
	}
	return iui.AppMark(o).Style(p.Style()...)
}

func scrollViewComponent(p *tsx.Props) ui.Element {
	o := iui.ScrollOptions{
		Extent: float32(p.Float("extent")),
		Color:  colorOr(p.String("color"), s.Color{}),
	}
	return iui.ScrollView(o, p.Children()).Style(p.Style()...)
}

func hScrollComponent(p *tsx.Props) ui.Element {
	o := iui.HScrollOptions{
		Extent:          float32(p.Float("extent")),
		Color:           colorOr(p.String("color"), s.Color{}),
		Gap:             float32(p.Float("gap")),
		PaddingX:        float32(p.Float("paddingX")),
		PaddingY:        float32(p.Float("paddingY")),
		Step:            float32(p.Float("step")),
		NoScrollButtons: p.Bool("noScrollButtons"),
		Scrollbars:      p.Bool("scrollbars"),
		PrevLabel:       p.String("prevLabel"),
		NextLabel:       p.String("nextLabel"),
		Content:         p.Children(),
	}
	return iui.HScroll(o).Style(p.Style()...)
}

func brandLockupComponent(p *tsx.Props) ui.Element {
	o := iui.BrandLockupOptions{
		Name:    p.String("name"),
		Tagline: p.String("tagline"),
	}
	if name := p.String("icon"); name != "" {
		o.Icon = iconOf(name)
	}
	return iui.BrandLockup(o).Style(p.Style()...)
}

func titleBarComponent(p *tsx.Props) ui.Element {
	return iui.TitleBar(p.String("title")).Style(p.Style()...)
}

func frameComponent(p *tsx.Props) ui.Element {
	o := iui.FrameOptions{
		Title:   p.String("title"),
		Rail:    p.Render("rail"),
		Content: p.Render("content"),
	}
	if p.Has("wide") {
		o.Wide = p.BoolFunc("wide")
	}
	return iui.Frame(o).Style(p.Style()...)
}

func railItems(p *tsx.Props, key string) []iui.RailItem {
	list, _ := p.Go(key).([]any)
	out := make([]iui.RailItem, 0, len(list))
	for _, raw := range list {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		it := iui.RailItem{
			Key:    mapString(m, "key"),
			Label:  mapString(m, "label"),
			Active: mapBool(m, "active"),
			Invert: mapBool(m, "invert"),
			Badge:  mapInt(m, "badge"),
		}
		if name := mapString(m, "icon"); name != "" {
			it.Icon = iconOf(name)
		}
		out = append(out, it)
	}
	return out
}

func navRailComponent(p *tsx.Props) ui.Element {
	items := railItems(p, "items")
	var opts []iui.NavRailOptions
	if p.Has("footer") {
		opts = append(opts, iui.NavRailOptions{Footer: p.Render("footer")})
	}
	return iui.NavRail(items, func(it iui.RailItem) {
		p.Call("onSelect", map[string]any{"key": it.Key, "label": it.Label})
	}, opts...).Style(p.Style()...)
}

func bottomNavComponent(p *tsx.Props) ui.Element {
	items := railItems(p, "items")
	return iui.BottomNav(items, func(it iui.RailItem) {
		p.Call("onSelect", map[string]any{"key": it.Key, "label": it.Label})
	}, iui.BottomNavOptions{Label: p.String("label")}).Style(p.Style()...)
}

func mapString(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func mapBool(m map[string]any, key string) bool {
	b, _ := m[key].(bool)
	return b
}

func mapInt(m map[string]any, key string) int {
	switch n := m[key].(type) {
	case float64:
		return int(n)
	case int64:
		return int(n)
	case int:
		return n
	}
	return 0
}
