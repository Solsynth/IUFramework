package media

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// requireLibrary skips when the native library is not built for this host,
// as on a fresh checkout before `go generate ./plugins/media`.
func requireLibrary(t *testing.T) {
	t.Helper()
	if _, err := LibraryPath(); err != nil {
		t.Skipf("libiufmedia is not available: %v", err)
	}
	if err := bind(); err != nil {
		t.Skipf("libiufmedia is not loadable: %v", err)
	}
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func decodeThumb(t *testing.T, thumb []byte) *image.NRGBA {
	t.Helper()
	if len(thumb) == 0 {
		t.Fatal("thumbnail is empty")
	}
	img, err := jpeg.Decode(bytes.NewReader(thumb))
	if err != nil {
		t.Fatalf("thumbnail is not JPEG: %v", err)
	}
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := range b.Dy() {
		for x := range b.Dx() {
			out.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}

func meanChannel(img *image.NRGBA, channel int) float64 {
	var sum float64
	n := 0
	for i := channel; i+3 < len(img.Pix); i += 4 {
		sum += float64(img.Pix[i])
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

func near(t *testing.T, what string, got, want int) {
	t.Helper()
	diff := got - want
	if diff < 0 {
		diff = -diff
	}
	if diff > 1 {
		t.Errorf("%s = %d, want %d (±1)", what, got, want)
	}
}

func TestProbeVideoMetadataAndThumbnail(t *testing.T) {
	requireLibrary(t)
	res, err := ProbeFile(context.Background(), fixture(t, "clip.mp4"), Options{Thumbnail: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.HasVideo || !res.HasAudio {
		t.Errorf("has video=%v audio=%v, want both", res.HasVideo, res.HasAudio)
	}
	if res.Width != 160 || res.Height != 120 {
		t.Errorf("coded size = %dx%d, want 160x120", res.Width, res.Height)
	}
	if res.Rotation != 0 {
		t.Errorf("rotation = %d, want 0", res.Rotation)
	}
	if got := res.Duration; got < 1800*time.Millisecond || got > 2200*time.Millisecond {
		t.Errorf("duration = %v, want about 2s", got)
	}
	if res.SampleRate != 44100 || res.Channels != 1 {
		t.Errorf("audio = %d Hz x%d, want 44100 x1", res.SampleRate, res.Channels)
	}
	if got := res.AspectRatio(); got != "4:3" {
		t.Errorf("aspect ratio = %q, want 4:3", got)
	}
	img := decodeThumb(t, res.Thumbnail)
	if img.Bounds().Dx() != 160 || img.Bounds().Dy() != 120 {
		t.Errorf("thumbnail = %v, want 160x120 (not enlarged)", img.Bounds().Size())
	}
	if luma := frameLuma(img); luma < minimumFrameLuma {
		t.Errorf("thumbnail luma = %.1f, want a bright test pattern", luma)
	}
}

func TestProbeScalesThumbnailToMaxWidth(t *testing.T) {
	requireLibrary(t)
	res, err := ProbeFile(context.Background(), fixture(t, "clip.mp4"), Options{Thumbnail: true, MaxWidth: 80})
	if err != nil {
		t.Fatal(err)
	}
	img := decodeThumb(t, res.Thumbnail)
	if img.Bounds().Dx() != 80 {
		t.Errorf("thumbnail width = %d, want 80", img.Bounds().Dx())
	}
	near(t, "thumbnail height", img.Bounds().Dy(), 60)
	if res.Width != 160 || res.Height != 120 {
		t.Errorf("metadata size changed by scaling: %dx%d", res.Width, res.Height)
	}
}

func TestThumbnailSkipsBlackStart(t *testing.T) {
	requireLibrary(t)
	// Black for the first 0.4s, then red: the first sample (0.2s) is black,
	// the second (0.5s) is not.
	res, err := ProbeFile(context.Background(), fixture(t, "black_start.mp4"), Options{Thumbnail: true})
	if err != nil {
		t.Fatal(err)
	}
	img := decodeThumb(t, res.Thumbnail)
	if luma := frameLuma(img); luma < minimumFrameLuma {
		t.Fatalf("thumbnail luma = %.1f: the black opening frame was used", luma)
	}
	if red, blue := meanChannel(img, 0), meanChannel(img, 2); red < 150 || blue > 100 {
		t.Errorf("thumbnail colour R=%.0f B=%.0f, want the red part of the clip", red, blue)
	}
}

func TestThumbnailFallsBackToDarkFrame(t *testing.T) {
	requireLibrary(t)
	res, err := ProbeFile(context.Background(), fixture(t, "black.mp4"), Options{Thumbnail: true})
	if err != nil {
		t.Fatal(err)
	}
	img := decodeThumb(t, res.Thumbnail)
	if luma := frameLuma(img); luma >= minimumFrameLuma {
		t.Errorf("thumbnail luma = %.1f, want the near-black fallback", luma)
	}
}

func TestProbeRotationAndUprightThumbnail(t *testing.T) {
	requireLibrary(t)
	// Stored 160x120, red left and blue right, with a display matrix that
	// turns it counterclockwise by 90 degrees: 270 clockwise to display.
	res, err := ProbeFile(context.Background(), fixture(t, "rotated.mp4"), Options{Thumbnail: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Rotation != 270 {
		t.Errorf("rotation = %d, want 270 (clockwise for display)", res.Rotation)
	}
	w, h := res.DisplaySize()
	if w != 120 || h != 160 {
		t.Errorf("display size = %dx%d, want 120x160", w, h)
	}
	if got := res.AspectRatio(); got != "3:4" {
		t.Errorf("aspect ratio = %q, want 3:4", got)
	}
	img := decodeThumb(t, res.Thumbnail)
	if img.Bounds().Dx() != 120 || img.Bounds().Dy() != 160 {
		t.Fatalf("thumbnail = %v, want upright 120x160", img.Bounds().Size())
	}
	top := img.NRGBAAt(60, 20)
	bottom := img.NRGBAAt(60, 140)
	if !(top.B > 150 && top.R < 100) {
		t.Errorf("top pixel = %+v, want blue (the stored right half, turned up)", top)
	}
	if !(bottom.R > 150 && bottom.B < 100) {
		t.Errorf("bottom pixel = %+v, want red (the stored left half, turned down)", bottom)
	}
}

func TestProbeAudioOnly(t *testing.T) {
	requireLibrary(t)
	res, err := ProbeFile(context.Background(), fixture(t, "sound.m4a"), Options{Thumbnail: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.HasVideo {
		t.Errorf("HasVideo = true for an audio file")
	}
	if !res.HasAudio {
		t.Errorf("HasAudio = false for an audio file")
	}
	if res.Width != 0 || res.Height != 0 || res.Rotation != 0 {
		t.Errorf("video metadata on audio: %dx%d rot %d", res.Width, res.Height, res.Rotation)
	}
	if res.SampleRate != 44100 || res.Channels != 1 {
		t.Errorf("audio = %d Hz x%d, want 44100 x1", res.SampleRate, res.Channels)
	}
	if got := res.Duration; got < 400*time.Millisecond || got > 600*time.Millisecond {
		t.Errorf("duration = %v, want about 500ms", got)
	}
	if len(res.Thumbnail) != 0 {
		t.Errorf("thumbnail = %d bytes for an audio file", len(res.Thumbnail))
	}
}

func TestProbeWebM(t *testing.T) {
	requireLibrary(t)
	res, err := ProbeFile(context.Background(), fixture(t, "clip.webm"), Options{Thumbnail: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.HasVideo || res.Width != 160 || res.Height != 120 {
		t.Errorf("webm = %v %dx%d, want video 160x120", res.HasVideo, res.Width, res.Height)
	}
	if got := res.Duration; got < 800*time.Millisecond || got > 1200*time.Millisecond {
		t.Errorf("duration = %v, want about 1s", got)
	}
	img := decodeThumb(t, res.Thumbnail)
	if img.Bounds().Dx() != 160 || img.Bounds().Dy() != 120 {
		t.Errorf("thumbnail = %v, want 160x120", img.Bounds().Size())
	}
}

func TestProbeNoThumbnailUnlessAsked(t *testing.T) {
	requireLibrary(t)
	res, err := ProbeFile(context.Background(), fixture(t, "clip.mp4"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Thumbnail) != 0 {
		t.Errorf("thumbnail = %d bytes, want none by default", len(res.Thumbnail))
	}
	if res.Width != 160 || res.Duration < time.Second {
		t.Errorf("metadata missing: %+v", res.Info)
	}
}

func TestProbeRejectsNonMedia(t *testing.T) {
	requireLibrary(t)
	if _, err := ProbeFile(context.Background(), fixture(t, "notes.txt"), Options{Thumbnail: true}); err == nil {
		t.Error("text file probed without error")
	}
	if _, err := ProbeFile(context.Background(), filepath.Join(t.TempDir(), "missing.mp4"), Options{}); err == nil {
		t.Error("missing file probed without error")
	}
	if _, err := ProbeFile(context.Background(), "", Options{}); err == nil {
		t.Error("empty path probed without error")
	}
}

func TestProbeCancelledContext(t *testing.T) {
	requireLibrary(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ProbeFile(ctx, fixture(t, "clip.mp4"), Options{Thumbnail: true}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled probe error = %v, want context.Canceled", err)
	}
}

func TestProbeConcurrent(t *testing.T) {
	requireLibrary(t)
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for range 4 {
		wg.Go(func() {
			res, err := ProbeFile(context.Background(), fixture(t, "clip.mp4"), Options{Thumbnail: true, MaxWidth: 64})
			if err != nil {
				errs <- err
				return
			}
			if res.Width != 160 || len(res.Thumbnail) == 0 {
				errs <- errors.New("incomplete concurrent probe")
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestThumbnailTimes(t *testing.T) {
	cases := []struct {
		duration time.Duration
		want     []time.Duration
	}{
		{0, []time.Duration{0}},
		{50 * time.Millisecond, []time.Duration{0}},
		{500 * time.Millisecond, []time.Duration{200 * time.Millisecond, 250 * time.Millisecond}},
		{2 * time.Second, []time.Duration{200 * time.Millisecond, 500 * time.Millisecond, time.Second}},
		{10 * time.Second, []time.Duration{time.Second, 2500 * time.Millisecond, 3 * time.Second}},
		{30 * time.Second, []time.Duration{3 * time.Second}},
	}
	for _, c := range cases {
		got := thumbnailTimes(c.duration)
		if len(got) != len(c.want) {
			t.Errorf("thumbnailTimes(%v) = %v, want %v", c.duration, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("thumbnailTimes(%v) = %v, want %v", c.duration, got, c.want)
				break
			}
		}
	}
}

func TestAspectRatio(t *testing.T) {
	cases := []struct {
		info Info
		want string
	}{
		{Info{Width: 1920, Height: 1080, HasVideo: true}, "16:9"},
		{Info{Width: 1080, Height: 1920, Rotation: 270, HasVideo: true}, "16:9"},
		{Info{Width: 1080, Height: 1920, Rotation: 180, HasVideo: true}, "9:16"},
		{Info{}, ""},
		{Info{Width: 160, Height: 0}, ""},
	}
	for _, c := range cases {
		if got := c.info.AspectRatio(); got != c.want {
			t.Errorf("AspectRatio(%+v) = %q, want %q", c.info, got, c.want)
		}
	}
}
