# sfsymbols

Apple's [SF Symbols](https://developer.apple.com/sf-symbols/) for
[IUF](https://src.solsynth.dev/islandui/iuf) apps of native UI on macOS: the
symbols the running system has, drawn by AppKit and handed over as an
image.

```go
import (
	"src.solsynth.dev/islandui/iuf/plugins/sfsymbols"
	s "src.solsynth.dev/islandui/iuf/style"
)

sfsymbols.Symbol("gearshape")
sfsymbols.Symbol("trash").Size(20).Color(s.Palette.Accent).Weight(sfsymbols.Semibold).Fill()
```

See [the documentation](../../docs/plugins/sfsymbols.md), and
`examples/sf-symbols`. Nothing of
Apple's artwork is in the plugin: the symbols come from the system.
