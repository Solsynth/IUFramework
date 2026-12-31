// Package vorbis decodes Ogg Vorbis files for package audio, with
// github.com/jfreymuth/oggvorbis. Import it for its side effect:
//
//	import _ "src.solsynth.dev/islandui/iuf/audio/vorbis"
package vorbis

import (
	"io"

	"github.com/jfreymuth/oggvorbis"
	"src.solsynth.dev/islandui/iuf/audio"
	"src.solsynth.dev/islandui/iuf/audio/internal/ogg"
)

func init() {
	ogg.Register("vorbis", "\x01vorbis", NewDecoder)
}

// NewDecoder returns a decoder of the Ogg Vorbis file r.
func NewDecoder(r io.ReadSeeker) (audio.Decoder, error) {
	v, err := oggvorbis.NewReader(r)
	if err != nil {
		return nil, err
	}
	return decoder{v}, nil
}

type decoder struct{ *oggvorbis.Reader }

func (d decoder) Len() int64 {
	if n := d.Length(); n > 0 {
		return n
	}
	return -1
}
