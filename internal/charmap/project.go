// Package charmap holds a character map project for the map editor: a hires
// character set (256 characters, one colour per character), blocks of
// characters ("tiles", all of the same size) and a map made of characters.
// Blocks are stamped onto the map freely; when the project is saved as a
// CharPad file (.ctm) the map is cut into blocks again.
package charmap

import "fmt"

// Limits of a project.
const (
	MaxChars   = 256
	MaxTileDim = 16
	MaxMapDim  = 4096
)

// Project: one map with its character set and blocks.
type Project struct {
	Chars  [MaxChars][8]byte // hires: a set bit is the character colour
	NChars int               // characters in use (1..256); more are kept but not saved
	Colors [MaxChars]byte    // colour of each character (colour RAM, 0..15)
	BG     byte              // $D021
	Border byte              // $D020

	TileW, TileH int      // size of a block in characters
	Tiles        [][]byte // block k: TileW*TileH characters, row by row

	W, H  int    // map size in characters
	Map   []byte // character of each map cell, row by row
	Empty byte   // character of empty cells (for new rows and padding)
}

// New makes an empty project: the characters are empty, all colours light blue on blue.
func New(w, h, tw, th int) *Project {
	p := &Project{NChars: MaxChars, BG: 6, Border: 14, TileW: clamp(tw, 1, MaxTileDim), TileH: clamp(th, 1, MaxTileDim), Empty: 32}
	for i := range p.Colors {
		p.Colors[i] = 14
	}
	p.W, p.H = clamp(w, 1, MaxMapDim), clamp(h, 1, MaxMapDim)
	p.Map = make([]byte, p.W*p.H)
	for i := range p.Map {
		p.Map[i] = p.Empty
	}
	return p
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

// Clone makes a deep copy (for undo).
func (p *Project) Clone() *Project {
	q := *p
	q.Map = append([]byte(nil), p.Map...)
	q.Tiles = make([][]byte, len(p.Tiles))
	for i, t := range p.Tiles {
		q.Tiles[i] = append([]byte(nil), t...)
	}
	return &q
}

// At returns the character of a map cell (Empty outside the map).
func (p *Project) At(x, y int) byte {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return p.Empty
	}
	return p.Map[y*p.W+x]
}

// Set changes a map cell (cells outside the map are ignored).
func (p *Project) Set(x, y int, c byte) {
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
	m := make([]byte, w*h)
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
		n := make([]byte, tw*th)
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
	t := make([]byte, p.TileW*p.TileH)
	for ty := 0; ty < p.TileH; ty++ {
		for tx := 0; tx < p.TileW; tx++ {
			t[ty*p.TileW+tx] = p.At(x+tx, y+ty)
		}
	}
	p.Tiles = append(p.Tiles, t)
	return len(p.Tiles) - 1
}

// UsedChars: the number of characters to save: the highest used character + 1 (at least NChars
// when that is smaller only by unused characters at the end).
func (p *Project) UsedChars() int {
	hi := 0
	for _, c := range p.Map {
		hi = max(hi, int(c))
	}
	for _, t := range p.Tiles {
		for _, c := range t {
			hi = max(hi, int(c))
		}
	}
	return max(hi+1, min(p.NChars, MaxChars), 1)
}

// Pixel returns the colour (0..15) of map pixel (x, y).
func (p *Project) Pixel(x, y int) byte {
	c := p.At(x/8, y/8)
	if p.Chars[c][y&7]&(0x80>>(x&7)) != 0 {
		return p.Colors[c] & 15
	}
	return p.BG & 15
}

func (p *Project) String() string {
	return fmt.Sprintf("map %d×%d, %d characters, %d blocks of %d×%d", p.W, p.H, p.UsedChars(), len(p.Tiles), p.TileW, p.TileH)
}

// commonChar: the character used most often on the map (the usual "empty" character).
func (p *Project) commonChar() byte {
	var n [MaxChars]int
	for _, c := range p.Map {
		n[c]++
	}
	best := 0
	for c := range n {
		if n[c] > n[best] {
			best = c
		}
	}
	return byte(best)
}
