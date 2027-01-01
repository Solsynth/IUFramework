# Outline spinner

`iui.OutlineSpinner` paints an arc that laps its own box's outline: a
loading ring that follows the shape of the surface it sits on, as a pill
header's capsule edge rather than a separate round spinner. One lap takes
1.1 seconds and the arc covers about a quarter of the perimeter.

```go
ui.Show(syncing, func() {
    ring := iui.OutlineSpinner(iui.OutlineSpinnerOptions{
        Label: "Syncing",
    })
    ring.Style(s.Of(
        s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
    ))
})
```

Place it over the surface it laps: the spinner fills its box and insets
the stroke by half its width so the outer edge lands on the box's outline.

- `Radius float32` — the box's corner radius (`RadiusCapsule` default, a
  capsule following the box's own height);
- `Stroke float32` — arc thickness in DIPs (2 default);
- `Color style.Color` — arc color (`Primary` default);
- `Label string` — accessible name.

Animations that fade the ring in and out belong to the caller, as a
`ui.Show` with `s.Enter`/`s.Exit` opacity and an `ui.Animate` transition.
