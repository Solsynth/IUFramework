# media

Probes local media files for [IUF](https://src.solsynth.dev/islandui/iuf)
apps: a video's dimensions, duration and rotation, an audio track's
parameters, and a JPEG thumbnail of a frame a little way into a video,
for uploads. It is all Go, with a decode-only build of FFmpeg in a native
library loaded at run time with no cgo. See
[docs/plugins/media.md](../../docs/plugins/media.md).

```go
import "src.solsynth.dev/islandui/iuf/plugins/media"

res, err := media.ProbeFile(ctx, "/path/to/clip.mp4", media.Options{Thumbnail: true})
```

## Building

```sh
go generate ./plugins/media             # this machine, from FFmpeg's sources
go run ./plugins/media/internal/libbuild --targets all   # every platform: Zig, Xcode and the NDK
```

`go generate` downloads the pinned FFmpeg tarball into the user's cache,
builds its decode libraries, links `native/iuf_media.c` against them,
writes `plugins/media/build/` and `plugins/media/iuf-plugin.json`, and
puts the host build into the module's `.iuf/native` for `go run` and
`go test` and into the user's library cache for `iuf build` and `iuf dev`.
In a checkout of IUF, `iuf dev` and `iuf build` run the builder themselves
when the sources changed, through the manifest's `generator`.
