# Media

The media plugin (`plugins/media`) probes local media files, as an app
does before uploading one: a video's dimensions, duration and rotation, an
audio track's parameters, and a JPEG thumbnail of a frame a little way
into a video. It is all Go, with no JavaScript package and nothing to
`iuf.Use`. The decoding is done by a native library that the CLI puts into
apps, `libiufmedia`, which carries a decode-only build of FFmpeg.

```go
import "src.solsynth.dev/islandui/iuf/plugins/media"

res, err := media.ProbeFile(ctx, "/path/to/clip.mp4", media.Options{
	Thumbnail: true, // ask for a JPEG of one frame
})
// res.Width, res.Height: the coded size, before Rotation
// res.Rotation: clockwise degrees to apply for display (0, 90, 180, 270)
// res.Duration: the clip's length
// res.SampleRate, res.Channels: the audio track
// res.AspectRatio(): "16:9", computed from the upright size
// res.Thumbnail: the JPEG, upright and scaled to at most 320 px wide
```

`Options` selects the thumbnail: `Thumbnail` asks for one, `MaxWidth`
caps its width (320 by default; narrower pictures are not enlarged) and
`Quality` is its JPEG quality (50 by default). Without `Thumbnail` a
probe only reads headers, which takes milliseconds.

A video's thumbnail is sampled at 10%, 25% and 50% into the clip, clamped
to 0.2–3 seconds and kept 100 ms clear of the end; frames whose mean luma
is below 10 are skipped as fade-in blacks, and when every sample is dark
the last one is used anyway. `HasVideo` is false for audio files and for
cover art, which MP3 players show as a video stream.

`ProbeFile` returns an error for a file FFmpeg cannot open or one with
neither an audio nor a video stream, and `context.Canceled` when the
context is cancelled between frames. A video whose frames all fail to
decode still returns its metadata, without a thumbnail. On platforms
without the library it returns `errors.ErrUnsupported`. A probe of one
file is independent of any other.

## Formats

The library demuxes mov/mp4/m4a, matroska/webm, mp3, flac, ogg, wav and
raw aac, and decodes h264, hevc, vp8, vp9, av1, mpeg4, mjpeg, mp3, aac,
flac, vorbis, opus, alac and pcm_s16le. Network protocols are compiled
out: a crafted file can make the library read itself, not fetch anything.

## The native library

`libiufmedia` is built from a pinned FFmpeg release with
`plugins/media/native/iuf_media.c` on top, which exposes a flat C ABI of
scalars and pointers; the Go side binds it through purego, with no cgo
and no mirrored structs.

It is built for the platforms ffi supports: macOS, Linux and Windows on
amd64 and arm64, iOS 17 and later on arm64 (devices and Apple Silicon
simulators), and Android 26 and later on arm64 and amd64. Build it for
this machine from FFmpeg's sources, which downloads the tarball into the
user's cache, configures and builds it with the machine's C compiler, and
puts the result into the module's `.iuf/native` for `go run` and `go
test`:

```sh
go generate ./plugins/media
```

`go generate` writes `plugins/media/build/<goos>-<goarch>/` and
`plugins/media/iuf-plugin.json`. Build every platform with `--targets
all` (or a list as `ios-simulator-arm64`): desktop targets need
[Zig](https://ziglang.org) (`zig cc` compiles FFmpeg for the target), iOS
targets need Xcode, and Android targets need the Android NDK
(`ANDROID_NDK_HOME` or the newest NDK in the Android SDK).
`-ffmpeg <prefix>` links a host FFmpeg prefix with static libraries and
headers instead of building one.

```sh
go run ./plugins/media/internal/libbuild --targets all
gh release create libiufmedia-ffmpeg9.1 plugins/media/build/* --latest=false
```

The manifest also names the builder as the library's `generator`
(`"go": "./internal/libbuild"` with `sources` of `./native` and
`./internal/libbuild`): in a checkout of IUF, `iuf dev` and `iuf build` run
`go run ./internal/libbuild --target <goos>-<goarch> --out <file>` when no
local build of the current sources is there, and put the result into the
module's `.iuf/native`, so an app packages before a release exists.
Packages of a released IUF download the published file of each platform
instead, checked against its SHA-256; local builds are also copied into
the user's cache (`<cache>/iuf/natives/<sha256>/`), where `iuf build` and
`iuf dev` take them from. The files of `plugins/media/build` belong in the
release named by the manifest.
