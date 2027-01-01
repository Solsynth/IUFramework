package media

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"slices"
	"time"
	"unsafe"
)

// minimumFrameLuma is the mean brightness below which a frame is treated as
// black, as Solian's video_probe.dart treats it: clips often fade in from
// black, and a black thumbnail is worse than no thumbnail.
const minimumFrameLuma = 10

// thumbnailTimes returns when to sample a clip for its thumbnail, earliest
// first: 10%, 25% and 50% into it, clamped to 0.2 to 3 seconds and kept
// 100 ms clear of the end, as Solian's video_probe.dart does.
func thumbnailTimes(duration time.Duration) []time.Duration {
	if duration <= 100*time.Millisecond {
		return []time.Duration{0}
	}
	latest := duration - 100*time.Millisecond
	minimum, maximum := 200*time.Millisecond, 3*time.Second
	var times []time.Duration
	for _, fraction := range []float64{0.1, 0.25, 0.5} {
		t := min(min(max(time.Duration(float64(duration.Milliseconds())*fraction)*time.Millisecond, minimum), maximum), latest)
		if !slices.Contains(times, t) {
			times = append(times, t)
		}
	}
	return times
}

// frameLuma is a picture's mean luma on the 0-255 scale, weighted as the
// image package's pixel luminance is.
func frameLuma(img *image.NRGBA) float64 {
	if img == nil || len(img.Pix) == 0 {
		return 0
	}
	var sum float64
	count := 0
	for i := 0; i+3 < len(img.Pix); i += 4 {
		sum += 0.299*float64(img.Pix[i]) + 0.587*float64(img.Pix[i+1]) + 0.114*float64(img.Pix[i+2])
		count++
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func encodeThumbnail(img *image.NRGBA, quality int) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// videoThumbnail samples the clip for a frame that is not black, falling
// back to the last frame it could decode when every sample is dark. It
// returns nil (and no error) when no frame decoded; a cancelled context is
// the only error.
func videoThumbnail(ctx context.Context, handle unsafe.Pointer, duration time.Duration, maxWidth, quality int) ([]byte, error) {
	var fallback *image.NRGBA
	for _, at := range thumbnailTimes(duration) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		img, err := grabFrame(handle, durationMillis(at), int64(maxWidth))
		if err != nil {
			continue
		}
		if frameLuma(img) >= minimumFrameLuma {
			return encodeThumbnail(img, quality)
		}
		fallback = img
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if fallback == nil {
		return nil, nil
	}
	return encodeThumbnail(fallback, quality)
}
