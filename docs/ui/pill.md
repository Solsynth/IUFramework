# Pill header

IslandUI's floating headers are pills: tonal capsules over the page content
with a soft elevation shadow. Matching Solian's header chrome, the split
header is a 64 DIP band — a 12 DIP top gutter, 48 DIP capsules and a 4 DIP
foot — with the leading and trailing controls in capsules of their own
instead of one full-width bar.

```go
iui.PillHeader(iui.PillHeaderOptions{
    Title: "Explore",
    Icon:  iui.GlyphIcon(icons.MaterialExplore),
    Leading: func() {
        iui.PillNavButton("Open navigation", iui.GlyphIcon(icons.MaterialMenu), toggleMenu)
    },
    Trailing: func() {
        iui.PillHeaderAction("More", iui.GlyphIcon(icons.MaterialMoreVert), openMore)
    },
})
```

- `Title string` and `Icon Icon` fill the content-hugging middle capsule;
  the capsule shrinks and ellipsizes when the title is long.
- `Content func()` replaces that mid capsule's title with custom content,
  such as an avatar, name and subtitle, inside the 48 DIP height.
- `Leading func()` and `ShowLeading func() bool` draw the standalone 48 DIP
  leading circle (a back button or the drawer's hamburger). The circle
  enters and leaves with a fade and scale.
- `Trailing func()` draws the actions inside the trailing capsule; omit it
  to drop the capsule. `PillHeaderAction` is a 40 DIP icon action sized for
  it.
- `Surfaced func() bool` morphs the surfaces flat ↔ elevated with fill and
  shadow while geometry stays fixed, for headers that surface as content
  scrolls under them; nil keeps them always surfaced.
- `Floating bool` pins the header over scrolling content (absolute band,
  z-index 40, pointer pass-through) instead of taking its band in the flow.

`PillNavButton(label, icon, onClick)` fills the leading circle and
`PillHeaderAction(label, icon, onClick)` is the trailing icon action.

## Pill surface and bars

- `PillSurface(iui.PillSurfaceOptions, content)` is the capsule itself:
  `Radius`, `Background`, `PaddingY`/`PaddingX`, `Surfaced` (morphs fill and
  shadow), `Loading` with `LoadingLabel` (an `OutlineSpinner` lapping the
  capsule edge), and `Highlight`.
- `PillBar(iui.PillBarOptions, content)` is a full-width single capsule
  (`PillBarHeight` 60 DIP) with horizontal inset wide enough for its end
  caps, for pages like chat rooms whose header is one bar.
- `PillSplitBar(iui.PillSplitBarOptions, content)` is the lower-level split
  layout: an optional leading control, a content-hugging capsule, and an
  optional trailing control pinned to the far edge.
