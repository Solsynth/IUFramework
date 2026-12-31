// Package fontsubset cuts static TrueType fonts down to a set of Unicode
// codepoints: the glyphs a production build uses.
package fontsubset

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
)

type cmapEntry struct {
	cp       rune
	newGlyph uint16
}

// TTF returns a TrueType font holding the glyphs of font at codepoints and
// .notdef. The font must be a static TrueType font whose glyphs are simple
// (not composite), as Material Symbols' are. Codepoints the font lacks are
// an error.
func TTF(font []byte, codepoints []rune) ([]byte, error) {
	tables, err := readTables(font)
	if err != nil {
		return nil, err
	}
	head, hhea, maxp := tables["head"], tables["hhea"], tables["maxp"]
	hmtx, cmap, loca, glyf := tables["hmtx"], tables["cmap"], tables["loca"], tables["glyf"]
	for name, t := range map[string][]byte{"head": head, "hhea": hhea, "maxp": maxp, "hmtx": hmtx, "cmap": cmap, "loca": loca, "glyf": glyf} {
		if t == nil {
			return nil, fmt.Errorf("fontsubset: missing %s table", name)
		}
	}
	if len(head) < 54 || len(hhea) < 36 || len(maxp) < 6 {
		return nil, errors.New("fontsubset: short font header table")
	}

	numGlyphs := int(be16(maxp[4:]))
	numMetrics := int(be16(hhea[34:]))
	if numGlyphs < 1 || numMetrics < 1 || numMetrics > numGlyphs {
		return nil, errors.New("fontsubset: bad glyph or hmtx count")
	}
	offsets, err := readLoca(loca, numGlyphs, int16(be16(head[50:])))
	if err != nil {
		return nil, err
	}
	lookup, err := readCmap(cmap)
	if err != nil {
		return nil, err
	}

	// Glyphs are numbered from their source, with .notdef first and each
	// used glyph once, in codepoint order.
	glyphs := []uint16{0}
	newID := map[uint16]uint16{0: 0}
	var entries []cmapEntry
	for _, cp := range slices.Sorted(slices.Values(codepoints)) {
		if cp < 0 || cp > 0x10FFFF {
			return nil, fmt.Errorf("fontsubset: invalid codepoint %U", cp)
		}
		gid, ok := lookup(cp)
		if !ok {
			return nil, fmt.Errorf("fontsubset: font has no glyph for %U", cp)
		}
		ng, ok := newID[gid]
		if !ok {
			ng = uint16(len(glyphs))
			newID[gid] = ng
			glyphs = append(glyphs, gid)
		}
		entries = append(entries, cmapEntry{cp, ng})
	}

	// glyf and loca, every glyph starting on a 4-byte boundary.
	var newGlyf []byte
	newLoca := make([]uint32, len(glyphs)+1)
	var bounds [4]int16
	haveBounds := false
	for i, src := range glyphs {
		start, end := offsets[src], offsets[src+1]
		if end < start || int(end) > len(glyf) {
			return nil, fmt.Errorf("fontsubset: glyph %d out of bounds", src)
		}
		raw := glyf[start:end]
		if len(raw) >= 2 && int16(be16(raw)) < 0 {
			return nil, fmt.Errorf("fontsubset: glyph %d is composite", src)
		}
		if len(raw) >= 10 {
			g := [4]int16{int16(be16(raw[2:])), int16(be16(raw[4:])), int16(be16(raw[6:])), int16(be16(raw[8:]))}
			if !haveBounds {
				bounds, haveBounds = g, true
			} else {
				bounds[0], bounds[1] = min(bounds[0], g[0]), min(bounds[1], g[1])
				bounds[2], bounds[3] = max(bounds[2], g[2]), max(bounds[3], g[3])
			}
		}
		newLoca[i] = uint32(len(newGlyf))
		newGlyf = append(newGlyf, raw...)
		for len(newGlyf)%4 != 0 {
			newGlyf = append(newGlyf, 0)
		}
	}
	newLoca[len(glyphs)] = uint32(len(newGlyf))
	locaData := make([]byte, 4*len(newLoca))
	for i, off := range newLoca {
		binary.BigEndian.PutUint32(locaData[4*i:], off)
	}

	// hmtx: every glyph gets its own long horizontal metric.
	metrics := make([]uint16, numGlyphs)
	lsbs := make([]int16, numGlyphs)
	for i := range numMetrics {
		metrics[i] = be16(hmtx[4*i:])
		lsbs[i] = int16(be16(hmtx[4*i+2:]))
	}
	lastAdvance := metrics[numMetrics-1]
	for i := numMetrics; i < numGlyphs; i++ {
		off := 4*numMetrics + 2*(i-numMetrics)
		if off+2 > len(hmtx) {
			return nil, errors.New("fontsubset: short hmtx table")
		}
		metrics[i] = lastAdvance
		lsbs[i] = int16(be16(hmtx[off:]))
	}
	hmtxData := make([]byte, 4*len(glyphs))
	for i, src := range glyphs {
		binary.BigEndian.PutUint16(hmtxData[4*i:], metrics[src])
		binary.BigEndian.PutUint16(hmtxData[4*i+2:], uint16(lsbs[src]))
	}

	cmapData, err := writeCmap(entries)
	if err != nil {
		return nil, err
	}

	headData := slices.Clone(head)
	binary.BigEndian.PutUint32(headData[8:], 0)
	binary.BigEndian.PutUint16(headData[50:], 1)
	if haveBounds {
		for i, v := range bounds {
			binary.BigEndian.PutUint16(headData[36+2*i:], uint16(v))
		}
	}
	hheaData := slices.Clone(hhea)
	binary.BigEndian.PutUint16(hheaData[34:], uint16(len(glyphs)))
	maxpData := slices.Clone(maxp)
	binary.BigEndian.PutUint16(maxpData[4:], uint16(len(glyphs)))
	postData := make([]byte, 32)
	if p := tables["post"]; len(p) >= 32 {
		copy(postData, p[:32])
	}
	binary.BigEndian.PutUint32(postData, 0x00030000)

	out := map[string][]byte{
		"head": headData, "hhea": hheaData, "maxp": maxpData, "hmtx": hmtxData,
		"cmap": cmapData, "loca": locaData, "glyf": newGlyf, "post": postData,
	}
	for tag, data := range tables {
		switch tag {
		case "head", "hhea", "maxp", "hmtx", "cmap", "loca", "glyf", "post",
			"GSUB", "GPOS", "GDEF", "STAT", "DSIG", "fvar", "gvar", "HVAR",
			"MVAR", "VVAR", "avar", "cvar":
			continue
		}
		out[tag] = data
	}
	return writeSFNT(out)
}

func readTables(font []byte) (map[string][]byte, error) {
	if len(font) < 12 || binary.BigEndian.Uint32(font) != 0x00010000 {
		return nil, errors.New("fontsubset: not a TrueType font")
	}
	n := int(be16(font[4:]))
	if len(font) < 12+16*n {
		return nil, errors.New("fontsubset: short table directory")
	}
	tables := make(map[string][]byte, n)
	for i := range n {
		rec := font[12+16*i:]
		tag := string(rec[:4])
		off, length := int(be32(rec[8:])), int(be32(rec[12:]))
		if off < 0 || length < 0 || off > len(font) || length > len(font)-off {
			return nil, fmt.Errorf("fontsubset: table %q out of bounds", tag)
		}
		tables[tag] = font[off : off+length]
	}
	return tables, nil
}

func readLoca(loca []byte, numGlyphs int, format int16) ([]uint32, error) {
	offsets := make([]uint32, numGlyphs+1)
	switch format {
	case 0:
		if len(loca) < 2*len(offsets) {
			return nil, errors.New("fontsubset: short loca table")
		}
		for i := range offsets {
			offsets[i] = uint32(be16(loca[2*i:])) * 2
		}
	case 1:
		if len(loca) < 4*len(offsets) {
			return nil, errors.New("fontsubset: short loca table")
		}
		for i := range offsets {
			offsets[i] = be32(loca[4*i:])
		}
	default:
		return nil, fmt.Errorf("fontsubset: bad loca format %d", format)
	}
	for i := 1; i < len(offsets); i++ {
		if offsets[i] < offsets[i-1] {
			return nil, errors.New("fontsubset: decreasing loca offsets")
		}
	}
	return offsets, nil
}

// readCmap finds the font's Unicode cmap: format 12 if present, else
// format 4, and returns its lookup.
func readCmap(cmap []byte) (func(rune) (uint16, bool), error) {
	if len(cmap) < 4 {
		return nil, errors.New("fontsubset: short cmap table")
	}
	n := int(be16(cmap[2:]))
	if len(cmap) < 4+8*n {
		return nil, errors.New("fontsubset: short cmap table")
	}
	best, bestRank := -1, 0
	for i := range n {
		rec := cmap[4+8*i:]
		platform, encoding := be16(rec), be16(rec[2:])
		off := int(be32(rec[4:]))
		if off < 0 || off+2 > len(cmap) {
			continue
		}
		rank := 0
		switch be16(cmap[off:]) {
		case 12:
			if platform == 3 && encoding == 10 || platform == 0 && encoding == 4 {
				rank = 2
			}
		case 4:
			if platform == 3 && encoding == 1 || platform == 0 && encoding == 3 {
				rank = 1
			}
		}
		if rank > bestRank {
			best, bestRank = off, rank
		}
	}
	if best < 0 {
		return nil, errors.New("fontsubset: no Unicode cmap")
	}
	sub := cmap[best:]
	switch be16(sub) {
	case 12:
		if len(sub) < 16 {
			return nil, errors.New("fontsubset: short format 12 cmap")
		}
		groups := int(be32(sub[12:]))
		if len(sub) < 16+12*groups {
			return nil, errors.New("fontsubset: short format 12 cmap")
		}
		return func(cp rune) (uint16, bool) {
			lo, hi := 0, groups
			for lo < hi {
				mid := (lo + hi) / 2
				g := sub[16+12*mid:]
				start, end := rune(be32(g)), rune(be32(g[4:]))
				if cp < start {
					hi = mid
				} else if cp > end {
					lo = mid + 1
				} else {
					return uint16(be32(g[8:]) + uint32(cp-start)), true
				}
			}
			return 0, false
		}, nil
	case 4:
		if len(sub) < 14 {
			return nil, errors.New("fontsubset: short format 4 cmap")
		}
		segCount := int(be16(sub[6:])) / 2
		if len(sub) < 16+8*segCount {
			return nil, errors.New("fontsubset: short format 4 cmap")
		}
		endCodes := sub[14:]
		startCodes := sub[16+2*segCount:]
		deltas := sub[16+4*segCount:]
		rangeOffsets := sub[16+6*segCount:]
		return func(cp rune) (uint16, bool) {
			if cp > 0xFFFF {
				return 0, false
			}
			c := uint16(cp)
			for i := range segCount {
				start, end := be16(startCodes[2*i:]), be16(endCodes[2*i:])
				if c < start || c > end {
					continue
				}
				delta := be16(deltas[2*i:])
				ro := int(be16(rangeOffsets[2*i:]))
				if ro == 0 {
					return c + delta, true
				}
				// The offset is from this idRangeOffset entry.
				at := (16 + 6*segCount + 2*i) + ro + 2*int(c-start)
				if at < 0 || at+2 > len(sub) {
					return 0, false
				}
				gid := be16(sub[at:])
				if gid == 0 {
					return 0, false
				}
				return gid + delta, true
			}
			return 0, false
		}, nil
	}
	return nil, errors.New("fontsubset: unsupported cmap format")
}

// writeCmap writes a format 12 map for the given sorted codepoints.
func writeCmap(entries []cmapEntry) ([]byte, error) {
	type group struct{ start, end, glyph uint32 }
	var groups []group
	var prevGlyph, prevEnd uint32
	for i, e := range entries {
		cp, gid := uint32(e.cp), uint32(e.newGlyph)
		if i > 0 && cp <= prevEnd {
			return nil, errors.New("fontsubset: codepoints not ordered")
		}
		if i > 0 && cp == prevEnd+1 && gid == prevGlyph+1 {
			groups[len(groups)-1].end = cp
			prevGlyph, prevEnd = gid, cp
			continue
		}
		groups = append(groups, group{cp, cp, gid})
		prevGlyph, prevEnd = gid, cp
	}
	sub := make([]byte, 16+12*len(groups))
	binary.BigEndian.PutUint16(sub[0:], 12)
	binary.BigEndian.PutUint32(sub[4:], uint32(len(sub)))
	binary.BigEndian.PutUint32(sub[12:], uint32(len(groups)))
	for i, g := range groups {
		rec := sub[16+12*i:]
		binary.BigEndian.PutUint32(rec[0:], g.start)
		binary.BigEndian.PutUint32(rec[4:], g.end)
		binary.BigEndian.PutUint32(rec[8:], g.glyph)
	}
	// Two encoding records point at the one subtable: Unicode full
	// repertoire and Windows full repertoire.
	cmap := make([]byte, 20+len(sub))
	binary.BigEndian.PutUint16(cmap[2:], 2)
	binary.BigEndian.PutUint16(cmap[4:], 0)
	binary.BigEndian.PutUint16(cmap[6:], 4)
	binary.BigEndian.PutUint32(cmap[8:], 20)
	binary.BigEndian.PutUint16(cmap[12:], 3)
	binary.BigEndian.PutUint16(cmap[14:], 10)
	binary.BigEndian.PutUint32(cmap[16:], 20)
	copy(cmap[20:], sub)
	return cmap, nil
}

func writeSFNT(tables map[string][]byte) ([]byte, error) {
	tags := make([]string, 0, len(tables))
	for tag := range tables {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	n := len(tags)
	headerLen := 12 + 16*n
	offset := align4(headerLen)
	records := make([]byte, 16*n)
	body := make([]byte, 0)
	for i, tag := range tags {
		data := tables[tag]
		if offset > headerLen+len(body) { // padding before the table
			body = append(body, make([]byte, offset-(headerLen+len(body)))...)
		}
		rec := records[16*i:]
		copy(rec[0:4], tag)
		binary.BigEndian.PutUint32(rec[4:], checksum(data))
		binary.BigEndian.PutUint32(rec[8:], uint32(offset))
		binary.BigEndian.PutUint32(rec[12:], uint32(len(data)))
		body = append(body, data...)
		offset = align4(headerLen + len(body))
	}
	if pad := offset - (headerLen + len(body)); pad > 0 {
		body = append(body, make([]byte, pad)...)
	}
	out := make([]byte, 0, headerLen+len(body))
	var head [12]byte
	binary.BigEndian.PutUint32(head[0:], 0x00010000)
	binary.BigEndian.PutUint16(head[4:], uint16(n))
	entrySelector := 0
	for (1 << (entrySelector + 1)) <= n {
		entrySelector++
	}
	searchRange := (1 << entrySelector) * 16
	binary.BigEndian.PutUint16(head[6:], uint16(searchRange))
	binary.BigEndian.PutUint16(head[8:], uint16(entrySelector))
	binary.BigEndian.PutUint16(head[10:], uint16(n*16-searchRange))
	out = append(out, head[:]...)
	out = append(out, records...)
	out = append(out, body...)
	// head's checkSumAdjustment is the value making the whole font add up
	// to this constant.
	var headOff int
	for i, tag := range tags {
		if tag == "head" {
			headOff = int(be32(records[16*i+8:]))
			break
		}
	}
	if headOff > 0 && headOff+12 <= len(out) {
		adj := uint32(0xB1B0AFBA) - checksum(out)
		binary.BigEndian.PutUint32(out[headOff+8:], adj)
	}
	return out, nil
}

func align4(n int) int { return (n + 3) &^ 3 }

func checksum(data []byte) uint32 {
	var sum uint32
	for len(data) >= 4 {
		sum += binary.BigEndian.Uint32(data)
		data = data[4:]
	}
	if len(data) > 0 {
		var tail [4]byte
		copy(tail[:], data)
		sum += binary.BigEndian.Uint32(tail[:])
	}
	return sum
}

func be16(b []byte) uint16 { return binary.BigEndian.Uint16(b) }
func be32(b []byte) uint32 { return binary.BigEndian.Uint32(b) }
