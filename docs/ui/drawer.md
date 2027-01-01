# Drawer (`blueprints/iui`)

`iui.NavigationDrawer` and `iui.Drawer` present a Material 3 modal
navigation drawer over a dimmed scrim using `ui.DialogBase`. The drawer
slides in from the start (left) or end (right) edge along `iui.DrawerMotion`
on `iui.Base200` (`surfaceContainerLow`) with 24 DIP rounded inner corners
(`iui.DrawerRadius`) and a default width of 304 DIP (`iui.DrawerWidth`),
clamped on narrow windows so at least 56 DIP of scrim remains tappable.
Clicking the scrim or pressing Escape sets `open` to false and blocks
clicks underneath.

## NavigationDrawer

`iui.NavigationDrawer` renders a scrollable list of `iui.RailItem`
destinations as 56 DIP full-capsule Material 3 rows (`iui.DrawerDestination`)
with `iui.SecondaryContainer` active highlights, filled `ActiveIcon`
variants, and trailing unread badges. Pass a function returning the current
items so active highlights and badges stay reactive while the drawer is open:

```go
open := ui.NewSignal(false)

iui.NavigationDrawer(open, func() []iui.RailItem {
	return []iui.RailItem{
		{Key: "explore", Label: "Explore", Icon: iui.CompassIcon, Active: true},
		{Key: "chat", Label: "Messages", Icon: iui.ChatListIcon, Badge: 3},
	}
}, func(it iui.RailItem) {
	navigate(it.Key)
}, iui.DrawerOptions{
	Header: func() { /* optional account banner or brand header */ },
	Footer: func() { /* optional pinned footer */ },
})
```

Selecting a destination closes the drawer automatically unless
`KeepOpenOnSelect` is set.

## Custom drawers

`iui.Drawer` provides the modal drawer shell (scrim, slide-in panel, safe-area
insets, scroll view, and optional `Header`/`Footer`) for arbitrary content,
alongside `iui.DrawerDestination`, `iui.DrawerSection`, and `iui.DrawerDivider` (a quiet section gap):

```go
iui.Drawer(open, iui.DrawerOptions{
	Label: "Room details",
	Side:  iui.DrawerEnd,
}, func() {
	iui.DrawerSection("Members")
	iui.DrawerDivider()
	// ...
})
```

## Options

| Field | What it does |
|---|---|
| `Label` | Accessible name of the drawer panel (defaults to `"Navigation"`). |
| `Side` | `iui.DrawerStart` (left, default) or `iui.DrawerEnd` (right). |
| `Width` | Panel width in DIPs (defaults to `iui.DrawerWidth` = 304, clamped to `windowWidth - 56`). |
| `Header` | Optional content at the top of the drawer's scroll view. |
| `Footer` | Optional content pinned to the bottom edge of the drawer. |
| `OnClose` | Runs whenever `open` transitions from true to false. |
| `KeepOpenOnSelect` | Keeps `NavigationDrawer` open after clicking a destination. |
