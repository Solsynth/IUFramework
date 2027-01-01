# Sheet (`blueprints/iui`)

`iui.Sheet` shows a floating action sheet beside an anchor while an
`*ui.Signal[bool]` is true: a 216 DIP rounded card (`iui.RadiusCard`) on
`iui.FrameBg` holding one 40 DIP row per `iui.SheetItem` with its icon and
label. It is the Explore page's overflow menu, and the chat sidebar's
create sheet.

```go
open := ui.NewSignal(false)

more := iui.IconButton("More", iui.MoreVerticalIcon, iui.ButtonOptions{
	Kind:    iui.KindQuiet,
	Size:    iui.SizeXSmall,
	OnClick: func() { open.Set(!open.Peek()) },
})
iui.Sheet(more, open, []iui.SheetItem{
	{Label: "Categories & tags", Icon: iui.CategoryIcon, OnClick: app.openCategories},
	{Label: "Settings", Icon: iui.SlidersIcon, OnClick: app.openSettings},
}, iui.SheetOptions{
	Label: "More",
	Place: ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 8},
})
```

The sheet is a popover over the window, so it is not clipped by the page or
sidebar around its anchor. It opens below the anchor, its end edge aligned
with the anchor's, unless `Place` says otherwise; above a bottom FAB use
`ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 8}`. It enters and
leaves with `iui.FloatMotion`, growing from the anchor's corner: from the top
edge when opening below it, from the bottom edge when opening above.

Choosing a row sets `open` to false and then runs that row's `OnClick`.
Pressing outside the sheet or Escape also sets `open` to false and returns
focus to the anchor. The anchor's own click toggles the sheet, so a button
that sets `open` to `!open.Peek()` opens and closes it.

Each item's `Icon` may be empty, leaving its label flush with the panel's
inset. `Width` overrides the 216 DIP panel width.

## SheetScaffold

`iui.SheetScaffold` is the modal bottom sheet for content that is more than
action rows: a rounded sheet on `iui.Base200` over a dimmed backdrop, with a
drag handle, a title and close button, a scrolling body and an optional pinned
footer. It is Solian's `SheetScaffold`, and the chat call join sheet.

```go
open := ui.NewSignal(false)

iui.SheetScaffold(open, iui.SheetScaffoldOptions{
	Title:        "Join call",
	CloseLabel:   "Close",
	MaxWidth:     520,
	HeightFactor: 0.6,
	Footer: func() {
		iui.ButtonPrimary("Join call", iui.ButtonOptions{
			OnClick: func() { open.Set(false); join() },
		}).Style(s.Width(s.Fill), s.Height(48))
	},
}, func() {
	// scrolling body; it owns its inset, e.g. s.Padding(4, 20, 16, 20)
})
```

It slides up from the bottom edge with `iui.FloatMotion` (opacity and a 24
DIP rise). `HeightFactor` fixes the sheet height as a fraction of the window
height; leave it zero to size the sheet to its body up to `MaxHeight` (80% of
the window height when also zero). `Actions` renders controls before the
close button in the header. Clicking the close button, pressing Escape, or
clicking the backdrop sets `open` to false without clicking through to the
page, and calls `OnClose` when set. The panel's accessible name is `Label`,
defaulting to `Title`.
