package netimage

import (
	"container/list"
	"errors"
	"image"
	"math"
	"strings"
	"sync"

	"src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// blurhashAlphabet is BlurHash's base83 alphabet, in value order.
const blurhashAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz#$%*+,-.:;=?@[]^_{|}~"

// blurhashSize is the square the placeholder is decoded at. A BlurHash is a
// field of cosines over normalized coordinates, so the square is stretched to
// the element's box without changing the picture.
const blurhashSize = 32

type blurhashEntry struct {
	hash string
	bm   *ui.Bitmap
}

var (
	blurhashIndex  [256]int8
	blurhashMu     sync.Mutex
	blurhashCache  = map[string]*list.Element{}
	blurhashLRU    = list.New()
	blurhashMaxLen = 256
)

func init() {
	for i := range blurhashIndex {
		blurhashIndex[i] = -1
	}
	for i := 0; i < len(blurhashAlphabet); i++ {
		blurhashIndex[blurhashAlphabet[i]] = int8(i)
	}
}

// DecodeBlurhash paints the BlurHash hash into a small bitmap placeholder.
// The hash is BlurHash's base83 string, as Solian's drive files carry it. A
// malformed hash is an error rather than a blank picture.
func DecodeBlurhash(hash string) (*ui.Bitmap, error) {
	if len(hash) < 6 {
		return nil, errors.New("netimage: blurhash too short")
	}
	sizeFlag, ok := decode83(hash[0:1])
	if !ok {
		return nil, errors.New("netimage: invalid blurhash character")
	}
	numY, numX := sizeFlag/9+1, sizeFlag%9+1
	if numX < 1 || numX > 9 || numY < 1 || numY > 9 {
		return nil, errors.New("netimage: invalid blurhash size")
	}
	if len(hash) != 4+2*numX*numY {
		return nil, errors.New("netimage: blurhash length does not match its size")
	}
	maxAC, ok := decode83(hash[1:2])
	if !ok {
		return nil, errors.New("netimage: invalid blurhash character")
	}
	maximum := (float64(maxAC) + 1) / 166
	colors := make([][3]float64, numX*numY)
	dc, ok := decode83(hash[2:6])
	if !ok {
		return nil, errors.New("netimage: invalid blurhash character")
	}
	colors[0] = decodeDC(dc)
	for i := 1; i < len(colors); i++ {
		at := 4 + 2*(i-1)
		v, ok := decode83(hash[at : at+2])
		if !ok || v > 19*19*19-1 {
			return nil, errors.New("netimage: invalid blurhash colour")
		}
		colors[i] = decodeAC(v, maximum)
	}

	img := image.NewRGBA(image.Rect(0, 0, blurhashSize, blurhashSize))
	xs := make([]float64, blurhashSize)
	for x := range xs {
		xs[x] = float64(x) / float64(blurhashSize)
	}
	ys := make([]float64, blurhashSize)
	for y := range ys {
		ys[y] = float64(y) / float64(blurhashSize)
	}
	cosX := make([][]float64, numX)
	for i := range cosX {
		cosX[i] = make([]float64, blurhashSize)
		for x := range cosX[i] {
			cosX[i][x] = math.Cos(math.Pi * float64(i) * xs[x])
		}
	}
	cosY := make([][]float64, numY)
	for j := range cosY {
		cosY[j] = make([]float64, blurhashSize)
		for y := range cosY[j] {
			cosY[j][y] = math.Cos(math.Pi * float64(j) * ys[y])
		}
	}
	for y := 0; y < blurhashSize; y++ {
		for x := 0; x < blurhashSize; x++ {
			var r, g, b float64
			for j := 0; j < numY; j++ {
				by := cosY[j][y]
				for i := 0; i < numX; i++ {
					basis := cosX[i][x] * by
					c := colors[j*numX+i]
					r += c[0] * basis
					g += c[1] * basis
					b += c[2] * basis
				}
			}
			off := img.PixOffset(x, y)
			img.Pix[off] = linearToSRGB(r)
			img.Pix[off+1] = linearToSRGB(g)
			img.Pix[off+2] = linearToSRGB(b)
			img.Pix[off+3] = 255
		}
	}
	return ui.NewBitmap(img), nil
}

// BlurhashImage shows the BlurHash hash filling its element, stretched to
// the element's box; an empty box for a missing or malformed hash. Use it as
// a picture's backdrop or as a placeholder under a picture that is loading.
func BlurhashImage(hash string) ui.Element {
	box := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip))
	if bm := cachedBlurhash(hash); bm != nil {
		box.Children(func() {
			ui.Image(bm).Fit(ui.FillBox).Style(style.Width(style.Fill), style.Height(style.Fill))
		})
	}
	return box
}

func cachedBlurhash(hash string) *ui.Bitmap {
	hash = strings.TrimSpace(hash)
	if hash == "" {
		return nil
	}
	blurhashMu.Lock()
	defer blurhashMu.Unlock()
	if el, ok := blurhashCache[hash]; ok {
		blurhashLRU.MoveToFront(el)
		return el.Value.(*blurhashEntry).bm
	}
	bm, err := DecodeBlurhash(hash)
	if err != nil {
		bm = nil
	}
	if len(blurhashCache) >= blurhashMaxLen {
		if old := blurhashLRU.Back(); old != nil {
			blurhashLRU.Remove(old)
			delete(blurhashCache, old.Value.(*blurhashEntry).hash)
		}
	}
	el := blurhashLRU.PushFront(&blurhashEntry{hash: hash, bm: bm})
	blurhashCache[hash] = el
	return bm
}

func clearBlurhashCache() {
	blurhashMu.Lock()
	clear(blurhashCache)
	blurhashLRU.Init()
	blurhashMu.Unlock()
}

func decode83(s string) (int, bool) {
	value := 0
	for i := 0; i < len(s); i++ {
		d := blurhashIndex[s[i]]
		if d < 0 {
			return 0, false
		}
		value = value*83 + int(d)
	}
	return value, true
}

// decodeDC turns a 24-bit sRGB colour into its linear components.
func decodeDC(value int) [3]float64 {
	return [3]float64{
		srgbToLinear(float64(value >> 16 & 0xff)),
		srgbToLinear(float64(value >> 8 & 0xff)),
		srgbToLinear(float64(value & 0xff)),
	}
}

func decodeAC(value int, maximum float64) [3]float64 {
	q := value
	quantB := q % 19
	q /= 19
	quantG := q % 19
	quantR := (q / 19) % 19
	return [3]float64{
		signPow((float64(quantR)-9)/9, 2) * maximum,
		signPow((float64(quantG)-9)/9, 2) * maximum,
		signPow((float64(quantB)-9)/9, 2) * maximum,
	}
}

func signPow(v, exp float64) float64 {
	return math.Copysign(math.Pow(math.Abs(v), exp), v)
}

func srgbToLinear(v float64) float64 {
	v /= 255
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func linearToSRGB(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	x := int(math.Round(v * 255))
	if x < 0 {
		return 0
	}
	if x > 255 {
		return 255
	}
	return uint8(x)
}
