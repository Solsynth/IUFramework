# SidePanel

`iui.SidePanel` wraps a primary content view with a responsive, collapsible side panel:

- **Wide viewports** (`Options.Wide()`, defaulting to window width `>= 960` DIP): docks the panel beside the main view and animates its width smoothly with `iui.PaneMotion` while its content enters/exits with `iui.ContentMotion`.
- **Narrow viewports**: renders the main view full-width and presents the panel as a modal `iui.Drawer` sliding in from the matching edge over a dimmed scrim with Escape and backdrop dismissal.

## Usage

```go
open := ui.NewSignal(false)

iui.SidePanel(open, iui.SidePanelOptions{
    Label: "Room Info",
    Width: 304,
}, func() {
    // Primary content (e.g. conversation timeline)
}, func() {
    // Side panel content (e.g. tabbed inspector)
})
```

## Options

- `Label`: accessible name of the panel/drawer (defaults to `"Details"`).
- `Leading`: docks on the leading (left) edge instead of the trailing (right) edge.
- `Width`: panel width in DIPs while open (defaults to `iui.DrawerWidth`, 304 DIP).
- `Wide`: custom responsiveness predicate; defaults to `c.Size().Get().Width >= iui.DefaultSidePanelBreakpoint`.
- `Background`: docked panel surface colour (defaults to `iui.Base200`).
- `Gap`: horizontal gap between main and docked panel (defaults to `8` DIP).
- `Flush`: docks edge-to-edge with a `1` DIP `iui.LineSoft` divider instead of a spaced rounded card.
- `OnClose`: callback fired when `open` transitions from `true` to `false`.
