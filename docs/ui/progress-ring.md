# Progress ring

`iui.ProgressRing` draws a Material 3 circular progress indicator: a track
circle and a rounded arc starting at the top. A negative value from `Value`
shows the indeterminate indicator: the arc grows to 270° over the first half
of a 1.333 s cycle, shrinks again over the second, and the ring turns a full
turn every 2.222 s while the work's extent is unknown.

```go
iui.Stack().Children(func() {
    iui.ProgressRing(iui.ProgressRingOptions{
        Size: 36, Stroke: 3, Color: iui.Primary,
        Value: upload.Progress, // func() float32; < 0 turns
        Label: "Upload progress",
    })
    iui.UploadIcon.Element(16).Style(s.Of(s.Width(16), s.Height(16)))
})
```

- `Size` / `Stroke` — diameter and ring thickness in DIPs (24 / 3 default);
- `Color` / `Track` — arc and track colors (`Primary` / `LineSoft` default);
- `Value func() float32` — fraction 0..1, or negative for indeterminate;
- `Label string` — accessible name.

The ring paints in its box; stack a glyph over it for a status indicator. It
exposes itself to assistive technology as a progress indicator.
