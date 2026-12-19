package charmap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

// CharPad project files (.ctm). Versions 4 and 5 come from CharPad 2.x, version 9
// from CharPad Pro / CharPad Free 2.8. The layout follows the loader of VChar64
// (Ricardo Quesada, Apache License 2.0); reading and writing are our own code.
//
// The map of a project is made of characters. A CharPad file with blocks stores
// a map of block numbers; on loading it is expanded into characters, on saving
// it is cut into blocks again (see CutTiles).

// Report tells what happened when a file was read.
type Report struct {
	Version   int
	Multi     bool     // the file is a multicolour project (shown as hires)
	TileMode  bool     // the file uses blocks
	Notes     []string // remarks for the user
	Conflicts int      // characters that had different colours (per block / per cell)
	materials []byte   // CharPad material of each character (4 bits)
}

func (r *Report) note(f string, a ...any) { r.Notes = append(r.Notes, fmt.Sprintf(f, a...)) }

type reader struct {
	b   []byte
	pos int
	err error
}

func (r *reader) take(n int) []byte {
	if r.err != nil {
		return make([]byte, max(n, 0))
	}
	if n < 0 || r.pos+n > len(r.b) {
		r.err = errors.New("the file is shorter than its header says")
		return make([]byte, max(n, 0))
	}
	s := r.b[r.pos : r.pos+n]
	r.pos += n
	return s
}
func (r *reader) u8() byte { return r.take(1)[0] }
func (r *reader) u16() int { return int(binary.LittleEndian.Uint16(r.take(2))) }
func (r *reader) u16s(n int) []int {
	b := r.take(2 * n)
	out := make([]int, n)
	for i := range out {
		out[i] = int(binary.LittleEndian.Uint16(b[2*i:]))
	}
	return out
}

// marker reads a v9 block marker $DA, $B0+index.
func (r *reader) marker(idx *int) {
	m := r.take(2)
	if r.err == nil && (m[0] != 0xDA || m[1] != 0xB0|byte(*idx)) {
		r.err = fmt.Errorf("unexpected block marker $%02X $%02X in the file", m[0], m[1])
	}
	*idx++
}

// ReadCTM reads a CharPad file (versions 4, 5, 7 and 9).
func ReadCTM(data []byte) (*Project, *Report, error) {
	if len(data) < 19 || string(data[:3]) != "CTM" {
		return nil, nil, errors.New("not a CharPad file (CTM)")
	}
	rep := &Report{Version: int(data[3])}
	var p *Project
	var err error
	switch data[3] {
	case 4:
		p, err = readCTM4(data, rep)
	case 5:
		p, err = readCTM5(data, rep)
	case 7:
		p, err = readCTM7(data, rep)
	case 9:
		p, err = readCTM9(data, rep)
	default:
		return nil, nil, fmt.Errorf("CharPad version %d is not supported (4, 5, 7 and 9 are)", data[3])
	}
	if err != nil {
		return nil, nil, err
	}

	p.Empty = p.commonChar()
	if rep.Conflicts > 0 {
		rep.note("%d characters were used with different colours; each keeps its first colour", rep.Conflicts)
	}
	return p, rep, nil
}

// build makes the project from the parts of a file: tiles is nil when the file has no
// blocks (the map then holds characters); tileCol/cellCol give per block / per cell colours.
func build(rep *Report, chars []byte, nChars int, charCol []byte, tw, th int, tiles [][]int, tileCol []byte, cellCol [][]byte,
	mw, mh int, mapv []int, bg, border byte, mc1, mc2 byte) (*Project, error) {
	if mw < 1 || mh < 1 {
		return nil, errors.New("the map has no size")
	}
	p := &Project{BG: bg & 15, Border: border & 15, Empty: 32, TileW: 1, TileH: 1, Multi: rep.Multi, MC1: mc1 & 15, MC2: mc2 & 15, Game: DefaultGame()}
	nChars = min(nChars, MaxChars)
	p.SetCount(nChars)
	for i := range p.CharFlags {
		if i < len(rep.materials) {
			p.CharFlags[i] = rep.materials[i] & 15
		}
	}
	for i := 0; i < nChars && (i+1)*8 <= len(chars); i++ {
		copy(p.Chars[i][:], chars[i*8:i*8+8])
	}
	for i := range p.Colors {
		if i < len(charCol) {
			p.Colors[i] = charCol[i] & 15
		}
	}
	clampChar := func(c int) uint16 {
		if c >= p.N() {
			return uint16(p.N() - 1)
		}
		return uint16(c)
	}
	// colours from blocks: the first use of a character decides
	colored := make([]bool, p.N())
	setCol := func(c uint16, col byte) {
		if !colored[c] {
			colored[c] = true
			p.Colors[c] = col & 15
		} else if p.Colors[c] != col&15 {
			rep.Conflicts++
		}
	}
	if tiles == nil {
		p.W, p.H = mw, mh
		p.Map = make([]uint16, mw*mh)
		for i := range p.Map {
			p.Map[i] = clampChar(mapv[i])
		}
		return p, nil
	}
	rep.TileMode = true
	p.TileW, p.TileH = clamp(tw, 1, MaxTileDim), clamp(th, 1, MaxTileDim)
	if tw > MaxTileDim || th > MaxTileDim {
		rep.note("blocks of %d×%d: only the top left %d×%d characters are used", tw, th, p.TileW, p.TileH)
	}
	for k, t := range tiles {
		b := make([]uint16, p.TileW*p.TileH)
		for y := 0; y < p.TileH; y++ {
			for x := 0; x < p.TileW; x++ {
				c := clampChar(t[y*tw+x])
				b[y*p.TileW+x] = c
				switch {
				case cellCol != nil:
					setCol(c, cellCol[k][y*tw+x])
				case tileCol != nil:
					setCol(c, tileCol[k])
				}
			}
		}
		p.Tiles = append(p.Tiles, b)
	}
	p.W, p.H = min(mw*p.TileW, MaxMapDim), min(mh*p.TileH, MaxMapDim)
	p.Map = make([]uint16, p.W*p.H)
	for my := 0; my < mh; my++ {
		for mx := 0; mx < mw; mx++ {
			k := mapv[my*mw+mx]
			if k >= len(tiles) {
				k = len(tiles) - 1
			}
			p.Stamp(k, mx*p.TileW, my*p.TileH)
		}
	}
	return p, nil
}

func readCTM4(data []byte, rep *Report) (*Project, error) {
	r := &reader{b: data}
	h := r.take(24)
	colors := h[4:8]
	colorMode, multi := h[8], h[9] != 0
	nChars := int(binary.LittleEndian.Uint16(h[10:])) + 1
	nTiles := int(h[12]) + 1
	tw, th := int(h[13]), int(h[14])
	mw, mh := int(binary.LittleEndian.Uint16(h[15:])), int(binary.LittleEndian.Uint16(h[17:]))
	rep.Multi = multi
	if tw < 1 || th < 1 {
		return nil, errors.New("blocks without size")
	}
	chars := r.take(nChars * 8)
	attr := r.take(nChars)
	rep.materials = highNibbles(attr)
	cells := r.take(nTiles * tw * th)
	var tileCol []byte
	if colorMode == 1 {
		tileCol = r.take(nTiles)
	}
	m8 := r.take(mw * mh)
	if r.err != nil {
		return nil, r.err
	}
	charCol := colorsFor(colorMode, attr, colors[3], nChars)
	// version 4 stores the blocks expanded: block k uses characters k*w*h onwards
	tiles := make([][]int, nTiles)
	for k := range tiles {
		tiles[k] = make([]int, tw*th)
		for i := range tiles[k] {
			tiles[k][i] = k*tw*th + i
		}
	}
	var cellCol [][]byte
	if colorMode == 2 {
		cellCol = make([][]byte, nTiles)
		for k := range cellCol {
			cellCol[k] = cells[k*tw*th : (k+1)*tw*th]
		}
	}
	mapv := make([]int, len(m8))
	for i, v := range m8 {
		mapv[i] = int(v)
	}
	return build(rep, chars, nChars, charCol, tw, th, tiles, tileCol, cellCol, mw, mh, mapv, colors[0], 14, colors[1], colors[2])
}

// colorsFor: the colour of every character. Mode 0 = one colour for all (ram), 2 = per character
// (low nibble of the attribute), 1 = per block (set later from the blocks).
func colorsFor(mode byte, attr []byte, ram byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		switch mode {
		case 2:
			out[i] = attr[i] & 15
		default:
			out[i] = ram & 15
		}
	}
	return out
}

func readCTM5(data []byte, rep *Report) (*Project, error) {
	r := &reader{b: data}
	h := r.take(20)
	colors := h[4:8]
	colorMode, flags := h[8], h[9]
	nChars := int(binary.LittleEndian.Uint16(h[10:])) + 1
	nTiles := int(binary.LittleEndian.Uint16(h[12:])) + 1
	tw, th := int(h[14]), int(h[15])
	mw, mh := int(binary.LittleEndian.Uint16(h[16:])), int(binary.LittleEndian.Uint16(h[18:]))
	tileSys, expanded := flags&1 != 0, flags&2 != 0
	rep.Multi = flags&4 != 0
	chars := r.take(nChars * 8)
	attr := r.take(nChars)
	rep.materials = highNibbles(attr)
	charCol := colorsFor(colorMode, attr, colors[3], nChars)
	var tiles [][]int
	var tileCol []byte
	switch {
	case tileSys && !expanded:
		if tw < 1 || th < 1 {
			return nil, errors.New("blocks without size")
		}
		all := r.u16s(nTiles * tw * th)
		for k := 0; k < nTiles; k++ {
			tiles = append(tiles, all[k*tw*th:(k+1)*tw*th])
		}
		if colorMode == 1 {
			tileCol = r.take(nTiles)
		}
	case tileSys && expanded:
		for k := 0; k < nTiles; k++ {
			t := make([]int, tw*th)
			for i := range t {
				t[i] = k*tw*th + i
			}
			tiles = append(tiles, t)
		}
		if colorMode == 1 {
			tileCol = r.take(nTiles)
		}
	}
	mapv := r.u16s(mw * mh)
	if r.err != nil {
		return nil, r.err
	}
	return build(rep, chars, nChars, charCol, tw, th, tiles, tileCol, nil, mw, mh, mapv, colors[0], 14, colors[1], colors[2])
}

// readCTM7 reads version 7 (CharPad 2.7): like version 9 in blocks with markers, but with a
// header of 12 bytes and one attribute byte per character (colour in the low nibble).
// Header: "CTM", 7, colours $D021..$D024, colour RAM, colour method, display mode, flags.
func readCTM7(data []byte, rep *Report) (*Project, error) {
	r := &reader{b: data}
	h := r.take(12)
	bgs, ram := h[4:8], h[8]
	colorMethod, mode, flags := h[9], h[10], h[11]
	if mode > 2 {
		return nil, errors.New("bitmap projects are not supported, only character modes")
	}
	rep.Multi = mode == 1
	if mode == 2 {
		rep.note("extended colour project: shown and saved as hires")
	}
	tileSys := flags&1 != 0
	idx := 0
	r.marker(&idx)
	nChars := r.u16() + 1
	chars := r.take(nChars * 8)
	r.marker(&idx)
	attr := r.take(nChars)
	rep.materials = highNibbles(attr)
	charCol := colorsFor(colorMethod, attr, ram, nChars)
	var tiles [][]int
	var tileCol, tags []byte
	var names []string
	tw, th := 1, 1
	if tileSys {
		r.marker(&idx)
		nTiles := r.u16() + 1
		tw, th = int(r.u8()), int(r.u8())
		if tw < 1 || th < 1 {
			return nil, errors.New("blocks without size")
		}
		all := r.u16s(nTiles * tw * th)
		for k := 0; k < nTiles; k++ {
			tiles = append(tiles, all[k*tw*th:(k+1)*tw*th])
		}
		if colorMethod == 1 {
			r.marker(&idx)
			tileCol = r.take(nTiles)
		}
		r.marker(&idx)
		tags = append([]byte(nil), r.take(nTiles)...)
		r.marker(&idx)
		names = readNames(r, nTiles)
	}
	r.marker(&idx)
	mw, mh := r.u16(), r.u16()
	mapv := r.u16s(mw * mh)
	if r.err != nil {
		return nil, r.err
	}
	p, err := build(rep, chars, nChars, charCol, tw, th, tiles, tileCol, nil, mw, mh, mapv, bgs[0], 14, bgs[1], bgs[2])
	if p != nil {
		p.TileFlags, p.TileNames = tags, names
	}
	return p, err
}

// readNames reads n strings that each end with a 0 byte.
func readNames(r *reader, n int) []string {
	var names []string
	for k := 0; k < n && r.err == nil; k++ {
		var b []byte
		for {
			c := r.u8()
			if c == 0 || r.err != nil {
				break
			}
			b = append(b, c)
		}
		names = append(names, string(b))
	}
	return names
}

func readCTM9(data []byte, rep *Report) (*Project, error) {
	r := &reader{b: data}
	h := r.take(19)
	mode, colorMethod, flags := h[4], h[5], h[6]
	bgs, proj := h[12:16], h[16:19]
	if mode > 2 {
		return nil, errors.New("bitmap projects are not supported, only character modes")
	}
	rep.Multi = mode == 1
	if mode == 2 {
		rep.note("extended colour project: shown and saved as hires")
	}
	tileSys := flags&1 != 0
	idx := 0
	r.marker(&idx)
	nChars := r.u16() + 1
	chars := r.take(nChars * 8)
	r.marker(&idx)
	rep.materials = append([]byte(nil), r.take(nChars)...)
	charCol := make([]byte, nChars)
	for i := range charCol {
		charCol[i] = proj[0] & 15
	}
	if colorMethod == 2 {
		r.marker(&idx)
		copy(charCol, r.take(nChars))
	}
	var tiles [][]int
	var tileCol, tags []byte
	var names []string
	tw, th := 1, 1
	if tileSys {
		r.marker(&idx)
		nTiles := r.u16() + 1
		tw, th = int(r.u8()), int(r.u8())
		if tw < 1 || th < 1 {
			return nil, errors.New("blocks without size")
		}
		all := r.u16s(nTiles * tw * th)
		for k := 0; k < nTiles; k++ {
			tiles = append(tiles, all[k*tw*th:(k+1)*tw*th])
		}
		if colorMethod == 1 {
			r.marker(&idx)
			tileCol = r.take(nTiles)
		}
		r.marker(&idx)
		tags = append([]byte(nil), r.take(nTiles)...)
		r.marker(&idx)
		names = readNames(r, nTiles)
	}
	r.marker(&idx)
	mw, mh := r.u16(), r.u16()
	mapv := r.u16s(mw * mh)
	if r.err != nil {
		return nil, r.err
	}
	p, err := build(rep, chars, nChars, charCol, tw, th, tiles, tileCol, nil, mw, mh, mapv, bgs[0], 14, bgs[1], bgs[2])
	if p != nil {
		p.TileFlags, p.TileNames = tags, names
	}
	return p, err
}

// CutTiles cuts the map into blocks of the block size: the blocks of the project are used
// where they fit, other parts become new blocks (appended). The map is padded with empty
// cells to whole blocks. It returns the blocks, the map of block numbers (mw × mh) and the
// number of new blocks.
func (p *Project) CutTiles() (tiles [][]uint16, mapv []int, mw, mh, added int) {
	tw, th := p.TileW, p.TileH
	mw, mh = (p.W+tw-1)/tw, (p.H+th-1)/th
	index := map[string]int{}
	key := func(t []uint16) string {
		b := make([]byte, 2*len(t))
		for i, c := range t {
			b[2*i], b[2*i+1] = byte(c), byte(c>>8)
		}
		return string(b)
	}
	for k, t := range p.Tiles {
		tiles = append(tiles, append([]uint16(nil), t...))
		if _, ok := index[key(t)]; !ok {
			index[key(t)] = k
		}
	}
	mapv = make([]int, mw*mh)
	cell := make([]uint16, tw*th)
	for my := 0; my < mh; my++ {
		for mx := 0; mx < mw; mx++ {
			for y := 0; y < th; y++ {
				for x := 0; x < tw; x++ {
					cell[y*tw+x] = p.At(mx*tw+x, my*th+y)
				}
			}
			ck := key(cell)
			k, ok := index[ck]
			if !ok {
				k = len(tiles)
				tiles = append(tiles, append([]uint16(nil), cell...))
				index[ck] = k
				added++
			}
			mapv[my*mw+mx] = k
		}
	}
	return
}

// WriteCTM writes the project as a CharPad file of version 5 or 9 (hires, one colour per
// character). With blocks larger than 1×1 the map is saved as blocks (see CutTiles), otherwise
// as characters. added is the number of blocks that were made from the map.
func (p *Project) WriteCTM(version int) (data []byte, added int, err error) {
	n := p.UsedChars()
	if version == 5 && n > SetChars {
		if p.Wide() {
			return nil, 0, fmt.Errorf("CharPad 5 holds at most 256 characters, the map uses %d: save as CharPad 9", p.HighChar()+1)
		}
		n = SetChars // the characters above 255 are not used: CharPad 2.x gets one set
	}
	useTiles := p.TileW*p.TileH > 1
	var tiles [][]uint16
	var mapv []int
	mw, mh := p.W, p.H
	if useTiles {
		tiles, mapv, mw, mh, added = p.CutTiles()
		if len(tiles) > 65536 {
			return nil, 0, errors.New("more than 65536 blocks")
		}
	} else {
		mapv = make([]int, len(p.Map))
		for i, c := range p.Map {
			mapv[i] = int(c)
		}
	}
	var b bytes.Buffer
	u16 := func(v int) { binary.Write(&b, binary.LittleEndian, uint16(v)) }
	if n > p.N() { // characters used on the map beyond the set: grow the set of a copy
		q := p.Clone()
		q.SetCount(n)
		p = q
	}
	chars := func() {
		for i := 0; i < n; i++ {
			b.Write(p.Chars[i][:])
		}
	}
	tileData := func() {
		for _, t := range tiles {
			for _, c := range t {
				u16(int(c))
			}
		}
	}
	mapData := func() {
		for _, v := range mapv {
			u16(v)
		}
	}
	switch version {
	case 5:
		b.WriteString("CTM")
		b.WriteByte(5)
		b.Write([]byte{p.BG & 15, p.MC1 & 15, p.MC2 & 15, 14}) // background, MC1, MC2, colour RAM
		b.WriteByte(2)                                         // colour per character
		flags := byte(0)
		if useTiles {
			flags = 1 // tile system, not expanded
		}
		if p.Multi {
			flags |= 4
		}
		b.WriteByte(flags)
		u16(n - 1)
		if useTiles {
			u16(len(tiles) - 1)
			b.Write([]byte{byte(p.TileW), byte(p.TileH)})
		} else {
			u16(0)
			b.Write([]byte{0, 0})
		}
		u16(mw)
		u16(mh)
		chars()
		for i := 0; i < n; i++ {
			b.WriteByte(p.Colors[i]&15 | p.CharFlag(uint16(i))<<4) // attribute: material, colour
		}
		if useTiles {
			tileData()
		}
		mapData()
	case 9:
		b.WriteString("CTM")
		b.WriteByte(9)
		mode := byte(0) // hires text mode
		if p.Multi {
			mode = 1 // multicolour text mode
		}
		b.WriteByte(mode)
		b.WriteByte(2) // colour per character
		flags := byte(0)
		if useTiles {
			flags = 1
		}
		b.WriteByte(flags)
		u16(max(p.TileW, 1)) // flexi grid
		u16(max(p.TileH, 1))
		b.WriteByte(0)
		b.Write([]byte{p.BG & 15, p.MC1 & 15, p.MC2 & 15, 0}) // $D021..$D024
		b.Write([]byte{14, 0, 0})                             // project colours (not used with colour per character)
		idx := 0
		mark := func() { b.Write([]byte{0xDA, 0xB0 | byte(idx)}); idx++ }
		mark()
		u16(n - 1)
		chars()
		mark()
		for i := 0; i < n; i++ {
			b.WriteByte(p.CharFlag(uint16(i)) & 15) // materials
		}
		mark()
		for i := 0; i < n; i++ {
			b.WriteByte(p.Colors[i] & 15)
		}
		if useTiles {
			mark()
			u16(len(tiles) - 1)
			b.Write([]byte{byte(p.TileW), byte(p.TileH)})
			tileData()
			mark()
			for k := range tiles { // tags: the 8 flags of each block
				b.WriteByte(p.TileFlag(k))
			}
			mark()
			for k := range tiles { // names, each ends with 0
				b.WriteString(strings.ReplaceAll(p.TileName(k), "\x00", ""))
				b.WriteByte(0)
			}
		}
		mark()
		u16(mw)
		u16(mh)
		mapData()
	default:
		return nil, 0, fmt.Errorf("CharPad version %d cannot be written (5 and 9 can)", version)
	}
	return b.Bytes(), added, nil
}

// highNibbles: the materials of CharPad 2.x attribute bytes.
func highNibbles(attr []byte) []byte {
	out := make([]byte, len(attr))
	for i, a := range attr {
		out[i] = a >> 4
	}
	return out
}
