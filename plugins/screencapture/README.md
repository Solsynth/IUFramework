# screencapture

Screenshots of displays and windows, and recordings of them as frames,
for [IUF](https://src.solsynth.dev/islandui/iuf) apps: ScreenCaptureKit on
macOS, Windows.Graphics.Capture on Windows, and xdg-desktop-portal with
PipeWire on Linux. It is all Go.

```go
import "src.solsynth.dev/islandui/iuf/plugins/screencapture"

img, err := screencapture.Capture(ctx, screencapture.Source{}, screencapture.Options{})

rec, err := screencapture.Record(ctx, screencapture.DisplaySource(display.ID), screencapture.Options{FrameRate: 30})
for f := range rec.Frames() {
	encode(f.Image, f.Time)
}
```

`go test ./plugins/screencapture` with `IUF_SCREENCAPTURE=1` captures
the real screen, and writes what it took to `IUF_SCREENCAPTURE_OUT`.

See [the documentation](../../docs/plugins/screencapture.md), and
`examples/screencapture`.
