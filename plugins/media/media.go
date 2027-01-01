// Package media probes local media files the way Solian's client media
// preparation does before an upload: a video's dimensions, duration and
// rotation, an audio track's parameters, and a JPEG thumbnail of a frame a
// little way into a video.
//
// It is all Go, with a native library that the CLI puts into apps:
// libiufmedia carries a decode-only build of FFmpeg's libavformat,
// libavcodec, libswscale and libavutil, loads with purego (no cgo), and
// `go generate ./plugins/media` builds it from FFmpeg's sources with Zig.
// Programs under go run and go test download the published build when it is
// not next to them.
//
// The plugin only reads metadata and frames; it decodes nothing on the main
// thread unless the caller does, and a probe of a file is independent of
// any other.
//go:generate go run ./internal/libbuild

package media

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Defaults of Options.
const (
	DefaultMaxWidth = 320
	DefaultQuality  = 50
)

// Options select what ProbeFile reads.
type Options struct {
	// Thumbnail asks for a JPEG of a video frame. Audio-only files and
	// files without a decodable video stream have none.
	Thumbnail bool
	// MaxWidth caps the thumbnail's displayed width in pixels; narrower
	// pictures are not enlarged. Zero means DefaultMaxWidth.
	MaxWidth int
	// Quality is the JPEG quality, 1 to 100. Zero means DefaultQuality.
	Quality int
}

// Info is what a media file's headers say about it.
type Info struct {
	// Width and Height are the coded size of the video stream, before
	// Rotation.
	Width, Height int
	// Rotation is the clockwise angle to apply to the video's frames for
	// display: 0, 90, 180 or 270.
	Rotation int
	// Duration is the clip's length, zero when the container does not say.
	Duration time.Duration
	// HasVideo is false for audio files, and for cover art, which MP3
	// players show as a video stream.
	HasVideo bool
	// HasAudio reports an audio stream; SampleRate and Channels describe it.
	HasAudio             bool
	SampleRate, Channels int
}

// DisplaySize returns the picture's upright width and height: Width and
// Height swapped for quarter turns.
func (i Info) DisplaySize() (int, int) {
	if i.Rotation%180 != 0 {
		return i.Height, i.Width
	}
	return i.Width, i.Height
}

// AspectRatio returns the displayed size's ratio reduced by its greatest
// common divisor, as "16:9", or "" when the size is unknown.
func (i Info) AspectRatio() string {
	w, h := i.DisplaySize()
	if w <= 0 || h <= 0 {
		return ""
	}
	d := gcd(w, h)
	return strconv.Itoa(w/d) + ":" + strconv.Itoa(h/d)
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a == 0 {
		return 1
	}
	return a
}

// Result is one probe: the file's metadata and, when asked, its thumbnail.
type Result struct {
	Info
	// Thumbnail is a JPEG of the frame shown a little way into the video,
	// upright and scaled to the options' width; nil when it was not asked
	// for or no frame could be decoded.
	Thumbnail []byte
}

// ProbeFile reads path's metadata and, for a video when Options.Thumbnail
// is set, a JPEG thumbnail. A file with neither a video nor an audio stream
// is an error, as is a file FFmpeg cannot open; a video whose frames all
// fail to decode still returns its metadata, without a thumbnail.
//
// The probe runs on the calling goroutine and can be cancelled between
// frames through ctx.
func ProbeFile(ctx context.Context, path string, o Options) (*Result, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("media: no file to probe")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if o.MaxWidth <= 0 {
		o.MaxWidth = DefaultMaxWidth
	}
	if o.Quality <= 0 {
		o.Quality = DefaultQuality
	}
	if o.Quality > 100 {
		o.Quality = 100
	}

	handle, info, err := openFile(path)
	if err != nil {
		return nil, err
	}
	defer closeFile(handle)

	res := &Result{Info: info}
	if info.HasVideo && o.Thumbnail {
		thumb, err := videoThumbnail(ctx, handle, info.Duration, o.MaxWidth, o.Quality)
		if err != nil {
			return nil, err
		}
		res.Thumbnail = thumb
	}
	return res, nil
}

// durationMillis clamps a duration to whole milliseconds for the library.
func durationMillis(d time.Duration) int64 {
	if d < 0 {
		return 0
	}
	return d.Milliseconds()
}
