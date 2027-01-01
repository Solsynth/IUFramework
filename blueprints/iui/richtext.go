package iui

import (
	"strings"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
	"src.solsynth.dev/islandui/iuf/ui/richtext"
)

// RichTextTheme is the IslandUI look for richtext.Editor: console text
// colours, indigo links and caret, tonal code wells, hairlines around tables
// and quotations, and headings that step down from the body size.
func RichTextTheme() *richtext.Theme {
	return &richtext.Theme{
		Text:                  BaseContent,
		Muted:                 Faint,
		Link:                  Primary,
		Caret:                 Primary,
		CaretWidth:            CaretWidth,
		Selection:             Primary.Alpha(0.30),
		CodeFont:              FontMono,
		CodeSize:              0.90,
		Code:                  BaseContent,
		CodeBackground:        Base300.Alpha(0.55),
		CodeBlockBackground:   Base200,
		CodeBlockRadius:       0.40,
		CodeBlockPadding:      [2]float32{0.85, 0.60},
		TableHeaderWeight:     700,
		TableBorder:           LineSoft,
		TableHeaderBackground: Base300.Alpha(0.55),
		TableCellPadding:      [2]float32{0.67, 0.40},
		TableSpacing:          0.6,
		Indent:                1.6,
		Marker:                Dim,
		Checkbox:              Primary,
		Checkmark:             PrimaryContent,
		QuoteBar:              Line,
		QuoteText:             Dim,
		QuoteBarWidth:         3,
		ParagraphSpacing:      0.55,
		Padding:               [2]float32{14, 12},
		Headings: [6]richtext.HeadingStyle{
			{Size: 1.55, Weight: int(s.Bold), Top: 0.55, Bottom: 0.25},
			{Size: 1.32, Weight: int(s.Bold), Top: 0.55, Bottom: 0.25},
			{Size: 1.16, Weight: int(s.Semibold), Top: 0.50, Bottom: 0.20},
			{Size: 1.06, Weight: int(s.Semibold), Top: 0.45, Bottom: 0.20},
			{Size: 1.00, Weight: int(s.Semibold), Top: 0.40, Bottom: 0.20},
			{Size: 0.94, Weight: int(s.Semibold), Top: 0.40, Bottom: 0.20},
		},
	}
}

// RichTextToolbarLabels names the formatting toolbar's controls. An empty
// field takes its English default.
type RichTextToolbarLabels struct {
	Bold, Italic, Underline, Strikethrough, Code      string
	Heading1, Heading2                                string
	Bullets, Numbers, Quote, CodeBlock, Link          string
	LinkPlaceholder, LinkField, LinkApply, LinkRemove string
	Undo, Redo                                        string
}

func (l RichTextToolbarLabels) defaults() RichTextToolbarLabels {
	if l.Bold == "" {
		l.Bold = "Bold"
	}
	if l.Italic == "" {
		l.Italic = "Italic"
	}
	if l.Underline == "" {
		l.Underline = "Underline"
	}
	if l.Strikethrough == "" {
		l.Strikethrough = "Strikethrough"
	}
	if l.Code == "" {
		l.Code = "Inline code"
	}
	if l.Heading1 == "" {
		l.Heading1 = "Heading 1"
	}
	if l.Heading2 == "" {
		l.Heading2 = "Heading 2"
	}
	if l.Bullets == "" {
		l.Bullets = "Bulleted list"
	}
	if l.Numbers == "" {
		l.Numbers = "Numbered list"
	}
	if l.Quote == "" {
		l.Quote = "Quote"
	}
	if l.CodeBlock == "" {
		l.CodeBlock = "Code block"
	}
	if l.Link == "" {
		l.Link = "Link"
	}
	if l.LinkPlaceholder == "" {
		l.LinkPlaceholder = "https://"
	}
	if l.LinkField == "" {
		l.LinkField = "Link URL"
	}
	if l.LinkApply == "" {
		l.LinkApply = "Apply"
	}
	if l.LinkRemove == "" {
		l.LinkRemove = "Remove link"
	}
	if l.Undo == "" {
		l.Undo = "Undo"
	}
	if l.Redo == "" {
		l.Redo = "Redo"
	}
	return l
}

// RichTextToolbarAction is an app-provided button on the editor's toolbar
// (Attach, Stickers, …), shown in a row under the formatting tools so a
// narrow editor wraps nothing into an orphan. Active lights the button when
// the panel it toggles is open; OnClick runs on press. With no Icon the button
// shows Label as its face.
type RichTextToolbarAction struct {
	Label   string
	Icon    Icon
	Active  func() bool
	OnClick func()
}

// RichTextEditorOptions configures a RichTextEditor.
type RichTextEditorOptions struct {
	// Label names the editor to assistive technology; "Rich text" when empty.
	Label string
	// Placeholder shows while the text is empty.
	Placeholder string
	// FontSize is the body size in DIPs; the theme's body size when zero.
	FontSize float32
	// LineHeight is the line height in ems; 1.6 when zero.
	LineHeight float32
	ReadOnly   bool
	// Toolbar shows the formatting toolbar under the text.
	Toolbar bool
	// Labels localizes the toolbar's controls.
	Labels RichTextToolbarLabels
	// Actions are app buttons shown in a row under the formatting tools.
	Actions []RichTextToolbarAction
	// MinHeight is the least height of the text area in DIPs; 120 when zero.
	MinHeight float32
	// OnChange runs after each edit the user makes.
	OnChange func()
	// OnPaste has fn see a paste into the editor before it is inserted:
	// text is the clipboard's text, empty when it holds none, as with an
	// image, which fn reads with ui.Context.Clipboard. fn reports whether
	// it took the paste; a paste taken changes nothing. With fn, Paste is
	// on in the Edit menu whatever the clipboard holds.
	OnPaste func(text string) bool
	// OnLink handles clicked links; the system browser opens them when nil.
	OnLink func(url string)
	// OnLinkCommand handles the toolbar's link button and ⌘K; the editor's
	// own link popover is used when nil.
	OnLinkCommand func()
}

// RichTextEditorElement is a styled rich text editor with its text control
// exposed for focus.
type RichTextEditorElement struct {
	ui.Element
	Body ui.Element
	Doc  *richtext.Document
}

// Focus moves keyboard focus into the text.
func (e *RichTextEditorElement) Focus(opts ...ui.FocusOptions) {
	e.Body.Focus(opts...)
}

// RichTextEditor wraps IUF's headless richtext.Editor in the IslandUI field
// surface: a tonal well with a focus ring, placeholder and an optional
// formatting toolbar. doc owns the text; the toolbar edits its selection and
// shows the formats under it.
func RichTextEditor(doc *richtext.Document, opts ...RichTextEditorOptions) *RichTextEditorElement {
	if doc == nil {
		panic("iui: RichTextEditor requires a non-nil Document")
	}
	var o RichTextEditorOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.FontSize <= 0 {
		o.FontSize = FontBodySize
	}
	if o.LineHeight <= 0 {
		o.LineHeight = 1.6
	}
	if o.MinHeight <= 0 {
		o.MinHeight = 120
	}
	if o.Label == "" {
		o.Label = "Rich text"
	}
	o.Labels = o.Labels.defaults()

	shell := ui.AnimatedView(fieldAnim, fieldViewTransition).BaseStyle(s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Radius(RadiusInput),
		s.Overflow(s.Clip), s.Background(FieldFill),
		s.BorderWidth(1.5), s.BorderColor(s.Transparent),
		s.FocusWithin(s.Background(FieldFillFocus), s.BorderColor(Primary)),
		s.Disabled(s.Background(FieldFill), s.Cursor(s.CursorDefault)),
	))
	el := &RichTextEditorElement{Element: shell, Doc: doc}
	shell.Children(func() {
		ed := richtext.EditorBase(doc, richtext.EditorOptions{
			Label:         o.Label,
			Placeholder:   o.Placeholder,
			Font:          FontSans,
			FontSize:      o.FontSize,
			LineHeight:    o.LineHeight,
			ReadOnly:      o.ReadOnly,
			OnChange:      o.OnChange,
			OnPaste:       o.OnPaste,
			OnLink:        o.OnLink,
			OnLinkCommand: o.OnLinkCommand,
			Theme:         RichTextTheme(),
		})
		ed.FocusRing(false)
		ed.Style(s.Of(
			s.Width(s.Fill), s.Grow(1), s.MinHeight(o.MinHeight),
			s.Padding(12, 14), s.Font(FontSans),
		))
		el.Body = ed
		if o.Toolbar {
			ui.Box().Style(s.Of(
				s.Width(s.Fill), s.Height(1), s.NoShrink(true), s.Background(LineSoft),
			))
			richTextToolbar(doc, o)
		}
	})
	return el
}

func richTextToolbar(doc *richtext.Document, o RichTextEditorOptions) {
	labels := o.Labels
	linkOpen := ui.NewSignal(false)
	linkURL := ui.NewSignal("")
	openLink := func() {
		if o.OnLinkCommand != nil {
			o.OnLinkCommand()
			return
		}
		linkURL.Set(doc.Formatting().Link)
		linkOpen.Set(!linkOpen.Peek())
	}
	bar := ui.Row().Style(s.Of(
		s.Direction(s.Horizontal), s.Width(s.Fill), s.NoShrink(true),
		s.Align(s.Center), s.Gap(1), s.Padding(6, 6), s.Wrap(true),
		s.Background(s.Transparent),
	))
	tool := func(label string, icon Icon, text string, active func(richtext.Formatting) bool, run func()) ui.Element {
		btn := ui.ButtonBase().Label(label).Tooltip(label).Style(s.Of(
			s.Width(28), s.Height(30), s.NoShrink(true), s.Radius(10),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.Transparent), s.TextColor(Dim),
			s.Font(FontSans), s.FontSize(11.5), s.FontWeight(s.Semibold),
			s.Hover(s.Background(PillBg.Alpha(0.80)), s.TextColor(BaseContent)),
			s.Pressed(s.Background(Base300)),
			buttonMotion,
			s.Dynamic(func() s.Attr {
				if active != nil && active(doc.Formatting()) {
					return s.Of(s.Background(PrimarySoft), s.TextColor(Primary))
				}
				return s.Of(s.TextColor(Dim))
			}),
		))
		addRipple(btn, 10, BaseContent, ripplePressed)
		btn.OnClick(run)
		btn.Children(func() {
			if !icon.empty() {
				icon.Element(17)
			} else {
				ui.Text(text)
			}
		})
		return btn
	}
	sep := func() {
		ui.Box().Style(s.Of(
			s.Width(1), s.Height(18), s.NoShrink(true),
			s.MarginX(2), s.Background(LineSoft),
		))
	}
	bar.Children(func() {
		tool(labels.Bold, BoldIcon, "B", func(f richtext.Formatting) bool {
			return f.Bold == richtext.FormatOn
		}, doc.ToggleBold)
		tool(labels.Italic, ItalicIcon, "I", func(f richtext.Formatting) bool {
			return f.Italic == richtext.FormatOn
		}, doc.ToggleItalic)
		tool(labels.Underline, UnderlineIcon, "U", func(f richtext.Formatting) bool {
			return f.Underline == richtext.FormatOn
		}, doc.ToggleUnderline)
		tool(labels.Strikethrough, StrikethroughIcon, "S", func(f richtext.Formatting) bool {
			return f.Strikethrough == richtext.FormatOn
		}, doc.ToggleStrikethrough)
		tool(labels.Code, CodeIcon, "`", func(f richtext.Formatting) bool {
			return f.Code == richtext.FormatOn
		}, doc.ToggleCode)
		sep()
		tool(labels.Heading1, Icon{}, "H1", func(f richtext.Formatting) bool {
			return f.Paragraph.Heading == 1
		}, func() { doc.SetHeading(1) })
		tool(labels.Heading2, Icon{}, "H2", func(f richtext.Formatting) bool {
			return f.Paragraph.Heading == 2
		}, func() { doc.SetHeading(2) })
		tool(labels.Bullets, BulletsIcon, "•", func(f richtext.Formatting) bool {
			return f.Paragraph.List == richtext.Bullets
		}, func() { doc.ToggleList(richtext.Bullets) })
		tool(labels.Numbers, NumbersIcon, "1.", func(f richtext.Formatting) bool {
			return f.Paragraph.List == richtext.Numbers
		}, func() { doc.ToggleList(richtext.Numbers) })
		sep()
		tool(labels.Quote, FormatQuoteIcon, "❝", func(f richtext.Formatting) bool {
			return f.Paragraph.Quote
		}, doc.ToggleQuote)
		tool(labels.CodeBlock, CodeIcon, "{}", func(f richtext.Formatting) bool {
			return f.Paragraph.CodeBlock
		}, doc.ToggleCodeBlock)
		link := tool(labels.Link, LinkIcon, "link", func(f richtext.Formatting) bool {
			return f.Link != ""
		}, openLink)
		sep()
		tool(labels.Undo, UndoIcon, "↶", func(richtext.Formatting) bool { return false }, doc.Undo)
		tool(labels.Redo, RedoIcon, "↷", func(richtext.Formatting) bool { return false }, doc.Redo)
		if o.OnLinkCommand == nil {
			ui.PopoverBase(link, linkOpen, func(panel ui.Element) {
				panel.Style(s.Of(
					s.Padding(10), s.Radius(RadiusCard), s.Background(Base200),
					s.BorderWidth(1), s.BorderColor(Line), s.Font(FontSans),
					s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Spread: -12, Color: s.RGBA(0, 0, 0, 0.45)}),
					menuMotion,
					s.Enter(s.Opacity(0), s.Y(4), s.Scale(0.96)),
					s.Exit(s.Opacity(0), s.Y(4), s.Scale(0.96)),
				))
				panel.Children(func() {
					ui.Column().Style(s.Of(s.Gap(8), s.Width(280))).Children(func() {
						field := TextField(linkURL, FieldOptions{
							Placeholder: labels.LinkPlaceholder,
							Label:       labels.LinkField,
							Size:        FieldSmall,
						})
						apply := func() {
							url := strings.TrimSpace(linkURL.Peek())
							doc.SetLink(url)
							linkOpen.Set(false)
						}
						field.Input.OnSubmit(apply)
						ui.Row().Style(s.Of(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.End),
							s.Gap(6),
						)).Children(func() {
							ui.Dynamic(func() {
								if doc.Formatting().Link != "" {
									Button(labels.LinkRemove, ButtonOptions{
										Kind: KindQuiet, Size: SizeXSmall,
										OnClick: func() {
											doc.SetLink("")
											linkOpen.Set(false)
										},
									})
								}
							})
							ButtonPrimary(labels.LinkApply, ButtonOptions{
								Size:    SizeXSmall,
								OnClick: apply,
							})
						})
					})
				})
			}, ui.Placement{Side: ui.SideTop, Offset: 6})
		}
	})
	if len(o.Actions) > 0 {
		ui.Box().Style(s.Of(
			s.Width(s.Fill), s.Height(1), s.NoShrink(true), s.Background(LineSoft),
		))
		actions := ui.Row().Style(s.Of(
			s.Direction(s.Horizontal), s.Width(s.Fill), s.NoShrink(true),
			s.Align(s.Center), s.Gap(1), s.Padding(4, 6), s.Wrap(true),
		))
		actions.Children(func() {
			for _, action := range o.Actions {
				act := action
				face := act.Label
				if face == "" {
					face = "Action"
				}
				run := act.OnClick
				if run == nil {
					run = func() {}
				}
				var active func(richtext.Formatting) bool
				if act.Active != nil {
					active = func(richtext.Formatting) bool { return act.Active() }
				}
				tool(face, act.Icon, face, active, run)
			}
		})
	}
	return
}
