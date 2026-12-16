// Package charmap holds a character map project for the map editor: a hires
// character set (256 characters like one C64 set, or more like CharPad Pro,
// one colour per character), blocks of characters ("tiles", all of the same
// size) and a map made of characters. Blocks are stamped onto the map freely;
// when the project is saved as a CharPad file (.ctm) the map is cut into
// blocks again.
package charmap

import "fmt"

// Limits of a project.
const (
	SetChars   = 256   // characters of one C64 character set
	MaxChars   = 65536 // characters of a project (as in CharPad files)
	MaxTileDim = 16
	MaxMapDim  = 4096
)

// Project: one map with its character set and blocks.
type Project struct {
	Chars  [][8]byte // hires: a set bit is the character colour; at least 256
	Colors []byte    // colour of each character (colour RAM, 0..15)
	BG     byte      // $D021
	Border byte      // $D020

	TileW, TileH int        // size of a block in characters
	Tiles        [][]uint16 // block k: TileW*TileH characters, row by row

	W, H  int      // map size in characters
	Map   []uint16 // character of each map cell, row by row
	Empty uint16   // character of empty cells (for new rows and padding)
}

// New makes an empty project: 256 empty characters, light blue on blue.
func New(w, h, tw, th int) *Project {
	p := &Project{BG: 6, Border: 14, TileW: clamp(tw, 1, MaxTileDim), TileH: clamp(th, 1, MaxTileDim), Empty: 32}
	p.SetCount(SetChars)
	p.W, p.H = clamp(w, 1, MaxMapDim), clamp(h, 1, MaxMapDim)
	p.Map = make([]uint16, p.W*p.H)
	for i := range p.Map {
		p.Map[i] = p.Empty
	}
	return p
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

// N: the number of characters of the set.
func (p *Project) N() int { return len(p.Chars) }

// SetCount changes the size of the character set (at least 256); new characters are empty
// and light blue.
func (p *Project) SetCount(n int) {
	n = clamp(n, SetChars, MaxChars)
	for len(p.Chars) < n {
		p.Chars = append(p.Chars, [8]byte{})
		p.Colors = append(p.Colors, 14)
	}
	p.Chars, p.Colors = p.Chars[:n], p.Colors[:n]
}

// Clone makes a deep copy (for undo).
func (p *Project) Clone() *Project {
	q := *p
	q.Chars = append([][8]byte(nil), p.Chars...)
	q.Colors = append([]byte(nil), p.Colors...)
	q.Map = append([]uint16(nil), p.Map...)
	q.Tiles = make([][]uint16, len(p.Tiles))
	for i, t := range p.Tiles {
		q.Tiles[i] = append([]uint16(nil), t...)
	}
	return &q
}

// At returns the character of a map cell (Empty outside the map).
func (p *Project) At(x, y int) uint16 {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return p.Empty
	}
	return p.Map[y*p.W+x]
}

// Set changes a map cell (cells outside the map are ignored).
func (p *Project) Set(x, y int, c uint16) {
	if x >= 0 && y >= 0 && x < p.W && y < p.H {
		p.Map[y*p.W+x] = c
	}
}

// Stamp puts block k with its top left corner at (x, y).
func (p *Project) Stamp(k, x, y int) {
	if k < 0 || k >= len(p.Tiles) {
		return
	}
	t := p.Tiles[k]
	for ty := 0; ty < p.TileH; ty++ {
		for tx := 0; tx < p.TileW; tx++ {
			p.Set(x+tx, y+ty, t[ty*p.TileW+tx])
		}
	}
}

// Resize changes the map size; the map keeps its top left part, new cells are empty.
func (p *Project) Resize(w, h int) {
	w, h = clamp(w, 1, MaxMapDim), clamp(h, 1, MaxMapDim)
	m := make([]uint16, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m[y*w+x] = p.At(x, y)
		}
	}
	p.W, p.H, p.Map = w, h, m
}

// SetTileSize changes the block size; blocks keep their top left part.
func (p *Project) SetTileSize(tw, th int) {
	tw, th = clamp(tw, 1, MaxTileDim), clamp(th, 1, MaxTileDim)
	for k, t := range p.Tiles {
		n := make([]uint16, tw*th)
		for y := 0; y < th; y++ {
			for x := 0; x < tw; x++ {
				c := p.Empty
				if x < p.TileW && y < p.TileH {
					c = t[y*p.TileW+x]
				}
				n[y*tw+x] = c
			}
		}
		p.Tiles[k] = n
	}
	p.TileW, p.TileH = tw, th
}

// NewTile adds a block from the map area at (x, y) (outside: empty) and returns its number.
func (p *Project) NewTile(x, y int) int {
	t := make([]uint16, p.TileW*p.TileH)
	for ty := 0; ty < p.TileH; ty++ {
		for tx := 0; tx < p.TileW; tx++ {
			t[ty*p.TileW+tx] = p.At(x+tx, y+ty)
		}
	}
	p.Tiles = append(p.Tiles, t)
	return len(p.Tiles) - 1
}

// HighChar: the highest character used on the map or in a block.
func (p *Project) HighChar() int {
	hi := int(p.Empty)
	for _, c := range p.Map {
		hi = max(hi, int(c))
	}
	for _, t := range p.Tiles {
		for _, c := range t {
			hi = max(hi, int(c))
		}
	}
	return hi
}

// UsedChars: the number of characters to save: the whole set (256 or more).
func (p *Project) UsedChars() int { return max(p.N(), p.HighChar()+1) }

// Wide: the project needs 16 bit character numbers (more than 256 characters in use).
func (p *Project) Wide() bool { return p.HighChar() >= SetChars }

// Pixel returns the colour (0..15) of map pixel (x, y).
func (p *Project) Pixel(x, y int) byte {
	c := int(p.At(x/8, y/8))
	if c >= len(p.Chars) {
		return p.BG & 15
	}
	if p.Chars[c][y&7]&(0x80>>(x&7)) != 0 {
		return p.Colors[c] & 15
	}
	return p.BG & 15
}

func (p *Project) String() string {
	return fmt.Sprintf("map %d×%d, %d characters, %d blocks of %d×%d", p.W, p.H, p.UsedChars(), len(p.Tiles), p.TileW, p.TileH)
}

// commonChar: the character used most often on the map (the usual "empty" character).
func (p *Project) commonChar() uint16 {
	n := map[uint16]int{}
	best := uint16(0)
	for _, c := range p.Map {
		n[c]++
		if n[c] > n[best] {
			best = c
		}
	}
	return best
}
