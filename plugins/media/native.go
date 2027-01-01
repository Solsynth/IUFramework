package media

import (
	_ "embed"
	"fmt"
	"image"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"

	"src.solsynth.dev/islandui/iuf/ffi"
)

// manifest names the native library, its published builds and the tool that
// builds it, as iuf-plugin.json in every package that binds one.
//
//go:embed iuf-plugin.json
var manifest []byte

// library is libiufmedia, the decoder and the frame grabber of the plugin.
// It is told the package's directory so programs in other modules (apps
// under go run and go test) find the builds in this module's .iuf/native.
var library = func() *ffi.Library {
	if _, file, _, ok := runtime.Caller(0); ok {
		return ffi.New("iufmedia", manifest).From(filepath.Dir(file))
	}
	return ffi.New("iufmedia", manifest)
}()

// ABI version and info slots of native/iuf_media.h.
const (
	abiVersion = 1
	infoSlots  = 8
)

var fns struct {
	ABIVersion func() int32                                                                                      `ffi:"iuf_media_abi_version"`
	Open       func(path string, handle *unsafe.Pointer, info *[infoSlots]int64) int32                           `ffi:"iuf_media_open"`
	Frame      func(handle unsafe.Pointer, timeMs int64, maxWidth int32, rgb *unsafe.Pointer, w, h *int32) int32 `ffi:"iuf_media_frame"`
	Close      func(handle unsafe.Pointer)                                                                       `ffi:"iuf_media_close"`
	Free       func(p unsafe.Pointer)                                                                            `ffi:"iuf_media_free"`
}

// bind loads the library and binds its functions, once. The ABI version is
// checked on every call so a library of another build fails to load instead
// of being called through the wrong signature; the check is a register
// compare.
func bind() error {
	if err := library.Bind(&fns); err != nil {
		return err
	}
	if v := fns.ABIVersion(); v != abiVersion {
		return fmt.Errorf("media: libiufmedia speaks ABI %d, not %d: rebuild it with go generate ./plugins/media (or iuf native build -target host)", v, abiVersion)
	}
	return nil
}

// LibraryPath returns the native library the plugin loads, for diagnostics
// and tests.
func LibraryPath() (string, error) { return library.Path() }

// openFile opens a media file and reads its metadata.
func openFile(path string) (unsafe.Pointer, Info, error) {
	var (
		handle unsafe.Pointer
		slots  [infoSlots]int64
	)
	if err := bind(); err != nil {
		return nil, Info{}, err
	}
	if status := fns.Open(path, &handle, &slots); status != 0 {
		return nil, Info{}, openError(path, status)
	}
	if handle == nil {
		return nil, Info{}, fmt.Errorf("media: opening %q: the library returned no handle", path)
	}
	info := Info{
		Width:      int(slots[0]),
		Height:     int(slots[1]),
		Rotation:   int(slots[2]),
		Duration:   durationFromMillis(slots[3]),
		SampleRate: int(slots[4]),
		Channels:   int(slots[5]),
		HasVideo:   slots[6] != 0,
		HasAudio:   slots[7] != 0,
	}
	return handle, info, nil
}

func closeFile(handle unsafe.Pointer) {
	if handle != nil {
		fns.Close(handle)
	}
}

// frameError reports whether grabbing a frame can be skipped for another
// time: every grab failure is skippable, the metadata already landed.
type frameError struct{ status int32 }

func (e *frameError) Error() string {
	return fmt.Sprintf("media: no frame could be decoded (%s)", codeName(e.status))
}

// grabFrame decodes the frame shown at at as an RGB24 picture scaled to at
// most maxWidth wide. The returned slice is a copy owned by the caller.
func grabFrame(handle unsafe.Pointer, at, maxWidth int64) (*image.NRGBA, error) {
	var (
		ptr  unsafe.Pointer
		w, h int32
	)
	status := fns.Frame(handle, at, int32(maxWidth), &ptr, &w, &h)
	if status != 0 {
		return nil, &frameError{status: status}
	}
	if ptr == nil {
		return nil, &frameError{status: -4}
	}
	defer fns.Free(ptr)
	if w <= 0 || h <= 0 {
		return nil, &frameError{status: -4}
	}
	rgb := unsafe.Slice((*byte)(ptr), int(w)*int(h)*3)
	img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	for y := range int(h) {
		src := rgb[y*int(w)*3:]
		dst := img.Pix[y*img.Stride:]
		for x := range int(w) {
			dst[x*4+0] = src[x*3+0]
			dst[x*4+1] = src[x*3+1]
			dst[x*4+2] = src[x*3+2]
			dst[x*4+3] = 0xff
		}
	}
	return img, nil
}

func openError(path string, status int32) error {
	return fmt.Errorf("media: cannot open %q: %s", path, codeName(status))
}

func codeName(status int32) string {
	switch status {
	case -1:
		return "not a media file FFmpeg can open"
	case -2:
		return "no audio or video stream"
	case -3:
		return "no decoder for its codec"
	case -4:
		return "no frame could be decoded"
	case -5:
		return "out of memory"
	}
	return "error " + fmt.Sprint(status)
}

// ensure frameError is an error; the interface assertion is compile-time.
var _ error = (*frameError)(nil)

// durationFromMillis converts a millisecond count out of the library.
func durationFromMillis(ms int64) time.Duration {
	if ms <= 0 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}
