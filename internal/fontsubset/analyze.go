package fontsubset

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// Mapping is one codepoint of a font's Unicode cmap, and the glyph it maps
// to.
type Mapping struct {
	Codepoint rune
	Glyph     uint16
}

// Mappings returns every codepoint that the font's Unicode cmap maps, sorted
// by codepoint. It reads the same cmap subtable as TTF: format 12 when the
// font has one, else format 4.
func Mappings(font []byte) ([]Mapping, error) {
	tables, err := readTables(font)
	if err != nil {
		return nil, err
	}
	cmap := tables["cmap"]
	if cmap == nil {
		return nil, errors.New("fontsubset: missing cmap table")
	}
	sub, format, err := cmapSubtable(cmap)
	if err != nil {
		return nil, err
	}
	var out []Mapping
	switch format {
	case 12:
		groups := int(be32(sub[12:]))
		if len(sub) < 16+12*groups {
			return nil, errors.New("fontsubset: short format 12 cmap")
		}
		for i := range groups {
			g := sub[16+12*i:]
			start, end, glyph := be32(g), be32(g[4:]), be32(g[8:])
			if end < start || end > 0x10FFFF {
				return nil, errors.New("fontsubset: bad format 12 cmap group")
			}
			for cp := start; cp <= end; cp++ {
				gid := glyph + cp - start
				if gid != 0 {
					if gid > 0xFFFF {
						return nil, errors.New("fontsubset: codepoint beyond 16-bit glyphs")
					}
					out = append(out, Mapping{Codepoint: rune(cp), Glyph: uint16(gid)})
				}
			}
		}
	case 4:
		segCount := int(be16(sub[6:])) / 2
		if len(sub) < 16+8*segCount {
			return nil, errors.New("fontsubset: short format 4 cmap")
		}
		endCodes := sub[14:]
		startCodes := sub[16+2*segCount:]
		deltas := sub[16+4*segCount:]
		rangeOffsets := sub[16+6*segCount:]
		for i := range segCount {
			start, end := be16(startCodes[2*i:]), be16(endCodes[2*i:])
			if end < start {
				return nil, errors.New("fontsubset: bad format 4 cmap segment")
			}
			delta := be16(deltas[2*i:])
			ro := int(be16(rangeOffsets[2*i:]))
			for c := int(start); c <= int(end); c++ {
				if c == 0xFFFF {
					continue
				}
				var gid uint16
				if ro == 0 {
					gid = uint16(c) + delta
				} else {
					// The offset is from this idRangeOffset entry.
					at := (16 + 6*segCount + 2*i) + ro + 2*(c-int(start))
					if at < 0 || at+2 > len(sub) {
						return nil, errors.New("fontsubset: format 4 cmap offset out of bounds")
					}
					gid = be16(sub[at:])
					if gid != 0 {
						gid += delta
					}
				}
				if gid != 0 {
					out = append(out, Mapping{Codepoint: rune(c), Glyph: gid})
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b Mapping) int { return cmp.Compare(a.Codepoint, b.Codepoint) })
	return out, nil
}

// Ligature is one ligature substitution of a font's GSUB table: the glyphs
// typed in sequence, and the glyph they become.
type Ligature struct {
	Glyphs []uint16
	Result uint16
}

// Ligatures returns the ligature substitutions of the font's GSUB table,
// unwrapping extension lookups. Substitutions of other kinds are left out.
func Ligatures(font []byte) ([]Ligature, error) {
	tables, err := readTables(font)
	if err != nil {
		return nil, err
	}
	gsub := tables["GSUB"]
	if gsub == nil {
		return nil, nil
	}
	if len(gsub) < 10 {
		return nil, errors.New("fontsubset: short GSUB table")
	}
	lookupListOffset := int(be16(gsub[8:]))
	if lookupListOffset <= 0 || lookupListOffset > len(gsub) {
		return nil, errors.New("fontsubset: GSUB lookup list out of bounds")
	}
	list := gsub[lookupListOffset:]
	if len(list) < 2 {
		return nil, errors.New("fontsubset: short GSUB lookup list")
	}
	count := int(be16(list))
	if len(list) < 2+2*count {
		return nil, errors.New("fontsubset: short GSUB lookup list")
	}
	var out []Ligature
	for i := range count {
		off := int(be16(list[2+2*i:]))
		if off <= 0 || off > len(list) {
			return nil, fmt.Errorf("fontsubset: GSUB lookup %d out of bounds", i)
		}
		ligs, err := gsubLookup(list[off:])
		if err != nil {
			return nil, err
		}
		out = append(out, ligs...)
	}
	return out, nil
}

func gsubLookup(lookup []byte) ([]Ligature, error) {
	if len(lookup) < 6 {
		return nil, errors.New("fontsubset: short GSUB lookup")
	}
	lookupType := be16(lookup)
	subCount := int(be16(lookup[4:]))
	if len(lookup) < 6+2*subCount {
		return nil, errors.New("fontsubset: short GSUB lookup")
	}
	var out []Ligature
	for i := range subCount {
		off := int(be16(lookup[6+2*i:]))
		if off <= 0 || off > len(lookup) {
			return nil, fmt.Errorf("fontsubset: GSUB subtable %d out of bounds", i)
		}
		sub := lookup[off:]
		typ := lookupType
		if typ == 7 {
			if len(sub) < 8 || be16(sub) != 1 {
				return nil, errors.New("fontsubset: bad GSUB extension subtable")
			}
			typ = be16(sub[2:])
			extOff := int(be32(sub[4:]))
			if extOff <= 0 || extOff > len(sub) {
				return nil, errors.New("fontsubset: GSUB extension offset out of bounds")
			}
			sub = sub[extOff:]
		}
		if typ != 4 {
			continue
		}
		ligs, err := ligatureSubst(sub)
		if err != nil {
			return nil, err
		}
		out = append(out, ligs...)
	}
	return out, nil
}

func ligatureSubst(sub []byte) ([]Ligature, error) {
	if len(sub) < 6 || be16(sub) != 1 {
		return nil, errors.New("fontsubset: bad ligature substitution subtable")
	}
	covOff := int(be16(sub[2:]))
	setCount := int(be16(sub[4:]))
	if covOff <= 0 || covOff > len(sub) || len(sub) < 6+2*setCount {
		return nil, errors.New("fontsubset: short ligature substitution subtable")
	}
	firsts, err := coverageGlyphs(sub[covOff:])
	if err != nil {
		return nil, err
	}
	if len(firsts) != setCount {
		return nil, errors.New("fontsubset: ligature coverage does not match sets")
	}
	var out []Ligature
	for i, first := range firsts {
		off := int(be16(sub[6+2*i:]))
		if off <= 0 || off > len(sub) {
			return nil, errors.New("fontsubset: ligature set out of bounds")
		}
		set := sub[off:]
		if len(set) < 2 {
			return nil, errors.New("fontsubset: short ligature set")
		}
		n := int(be16(set))
		if len(set) < 2+2*n {
			return nil, errors.New("fontsubset: short ligature set")
		}
		for j := range n {
			ligOff := int(be16(set[2+2*j:]))
			if ligOff <= 0 || ligOff > len(set) {
				return nil, errors.New("fontsubset: ligature out of bounds")
			}
			lig := set[ligOff:]
			if len(lig) < 4 {
				return nil, errors.New("fontsubset: short ligature")
			}
			glyph := be16(lig)
			compCount := int(be16(lig[2:]))
			if compCount < 1 || len(lig) < 4+2*(compCount-1) {
				return nil, errors.New("fontsubset: bad ligature component count")
			}
			glyphs := make([]uint16, 1, compCount)
			glyphs[0] = first
			for k := range compCount - 1 {
				glyphs = append(glyphs, be16(lig[4+2*k:]))
			}
			out = append(out, Ligature{Glyphs: glyphs, Result: glyph})
		}
	}
	return out, nil
}

func coverageGlyphs(cov []byte) ([]uint16, error) {
	if len(cov) < 4 {
		return nil, errors.New("fontsubset: short coverage table")
	}
	format := be16(cov)
	count := int(be16(cov[2:]))
	switch format {
	case 1:
		if len(cov) < 4+2*count {
			return nil, errors.New("fontsubset: short coverage table")
		}
		out := make([]uint16, count)
		for i := range count {
			out[i] = be16(cov[4+2*i:])
		}
		return out, nil
	case 2:
		if len(cov) < 4+6*count {
			return nil, errors.New("fontsubset: short coverage table")
		}
		var out []uint16
		for i := range count {
			r := cov[4+6*i:]
			start, end, startIdx := be16(r), be16(r[2:]), be16(r[4:])
			if end < start {
				return nil, errors.New("fontsubset: bad coverage range")
			}
			for g := int(start); g <= int(end); g++ {
				if int(startIdx)+g-int(start) != len(out) {
					return nil, errors.New("fontsubset: bad coverage range index")
				}
				out = append(out, uint16(g))
			}
		}
		return out, nil
	default:
		return nil, fmt.Errorf("fontsubset: bad coverage table format %d", format)
	}
}

// cmapSubtable finds the font's Unicode cmap subtable—format 12 if present,
// else format 4—and returns it and its format.
func cmapSubtable(cmap []byte) ([]byte, int, error) {
	if len(cmap) < 4 {
		return nil, 0, errors.New("fontsubset: short cmap table")
	}
	n := int(be16(cmap[2:]))
	if len(cmap) < 4+8*n {
		return nil, 0, errors.New("fontsubset: short cmap table")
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
		return nil, 0, errors.New("fontsubset: no Unicode cmap")
	}
	sub := cmap[best:]
	switch format := int(be16(sub)); format {
	case 12:
		if len(sub) < 16 {
			return nil, 0, errors.New("fontsubset: short format 12 cmap")
		}
		return sub, 12, nil
	case 4:
		if len(sub) < 14 {
			return nil, 0, errors.New("fontsubset: short format 4 cmap")
		}
		return sub, 4, nil
	default:
		return nil, 0, errors.New("fontsubset: unsupported cmap format")
	}
}
