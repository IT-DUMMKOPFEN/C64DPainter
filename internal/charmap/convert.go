package charmap

import "math/bits"

// ConvertReport tells how a picture became a character map.
type ConvertReport struct {
	Cells   int // cells of the map
	Changed int // cells with more than two colours (extra colours became the character colour)
	Unique  int // different characters in the picture
	Merged  int // characters replaced by a similar one (more than 256 were needed)
}

type charKey struct {
	bits [8]byte
	col  byte
}

// FromPicture makes a project from a hires picture: px holds the colour (0..15) of each pixel,
// w × h pixels (cut to whole characters). bg is the background colour; every cell gets its most
// common other colour as the character colour. Equal characters of the same colour become one
// character; when more than 256 are needed, rare characters are replaced by the most similar
// of the 256 most common ones.
func FromPicture(px []int, w, h int, bg byte, tw, th int) (*Project, *ConvertReport) {
	cw, ch := max(1, w/8), max(1, h/8)
	p := New(cw, ch, tw, th)
	p.BG = bg & 15
	rep := &ConvertReport{Cells: cw * ch}
	cells := make([]charKey, cw*ch)
	for cy := 0; cy < ch; cy++ {
		for cx := 0; cx < cw; cx++ {
			var n [16]int
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x++ {
					if X, Y := cx*8+x, cy*8+y; X < w && Y < h {
						n[px[Y*w+X]&15]++
					}
				}
			}
			fg, used := -1, 0
			for c := 0; c < 16; c++ {
				if n[c] > 0 {
					used++
				}
				if c != int(bg) && n[c] > 0 && (fg < 0 || n[c] > n[fg]) {
					fg = c
				}
			}
			if used > 2 || (used == 2 && n[bg] == 0) {
				rep.Changed++
			}
			var k charKey
			if fg >= 0 {
				k.col = byte(fg)
				for y := 0; y < 8; y++ {
					for x := 0; x < 8; x++ {
						if X, Y := cx*8+x, cy*8+y; X < w && Y < h && px[Y*w+X]&15 != int(bg) {
							k.bits[y] |= 0x80 >> x
						}
					}
				}
			}
			cells[cy*cw+cx] = k
		}
	}
	// the empty character first, then the characters by how often they are used
	count := map[charKey]int{}
	var order []charKey
	empty := charKey{}
	count[empty] = 0
	order = append(order, empty)
	for _, k := range cells {
		if k.bits == empty.bits {
			continue
		}
		if _, ok := count[k]; !ok {
			order = append(order, k)
		}
		count[k]++
	}
	rep.Unique = len(order)
	keep := order
	if len(order) > SetChars { // one C64 character set
		rest := order[1:]
		sortByCount(rest, count)
		keep = append([]charKey{empty}, rest[:SetChars-1]...)
	}
	index := map[charKey]uint16{}
	for i, k := range keep {
		index[k] = uint16(i)
		p.Chars[i] = k.bits
		p.Colors[i] = k.col
	}
	p.Empty = 0
	for i, k := range cells {
		if k.bits == empty.bits {
			p.Map[i] = 0
			continue
		}
		c, ok := index[k]
		if !ok {
			c = nearest(k, keep)
			index[k] = c
			rep.Merged++
		}
		p.Map[i] = c
	}
	return p, rep
}

func sortByCount(ks []charKey, count map[charKey]int) {
	// insertion sort is too slow for big pictures; a simple merge sort keeps the order stable
	if len(ks) < 2 {
		return
	}
	mid := len(ks) / 2
	a := append([]charKey(nil), ks[:mid]...)
	b := append([]charKey(nil), ks[mid:]...)
	sortByCount(a, count)
	sortByCount(b, count)
	i, j := 0, 0
	for k := range ks {
		if j >= len(b) || (i < len(a) && count[a[i]] >= count[b[j]]) {
			ks[k] = a[i]
			i++
		} else {
			ks[k] = b[j]
			j++
		}
	}
}

// nearest: the most similar kept character (different pixels; another colour counts as 16 pixels).
func nearest(k charKey, keep []charKey) uint16 {
	best, bestD := 0, 1<<30
	for i, c := range keep {
		d := 0
		for y := 0; y < 8; y++ {
			d += bits.OnesCount8(k.bits[y] ^ c.bits[y])
		}
		if c.col != k.col && i != 0 {
			d += 16
		}
		if d < bestD {
			best, bestD = i, d
		}
	}
	return uint16(best)
}
