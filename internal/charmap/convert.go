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
	p.fillFromCells(cells, rep)
	return p, rep
}

// fillFromCells makes the character set and the map from the characters of the cells: the
// empty character first, then the characters by how often they are used; with more than 256,
// rare ones are replaced by the most similar kept one.
func (p *Project) fillFromCells(cells []charKey, rep *ConvertReport) {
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

// FromPictureMC makes a multicolour project from a picture: px holds the colour of each pixel
// (w × h, wide pixels as two equal pixels; the left one of each pair counts). bg is the
// background; the two colours most cells use become multicolour 1 and 2; every cell gets its
// most common other colour as the character colour (0..7). pal (the 16 colours as RGB) is used
// to replace colours that do not fit by the nearest one.
func FromPictureMC(px []int, w, h int, bg byte, pal []uint32, tw, th int) (*Project, *ConvertReport) {
	cw, ch := max(1, w/8), max(1, h/8)
	p := New(cw, ch, tw, th)
	p.Multi, p.BG = true, bg&15
	rep := &ConvertReport{Cells: cw * ch}
	at := func(X, Y int) int {
		if X < w && Y < h {
			return px[Y*w+X] & 15
		}
		return int(bg)
	}
	// multicolour 1 and 2: the colours found in the most cells
	var inCells [16]int
	for cy := 0; cy < ch; cy++ {
		for cx := 0; cx < cw; cx++ {
			var seen [16]bool
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x += 2 {
					seen[at(cx*8+x, cy*8+y)] = true
				}
			}
			for c, s := range seen {
				if s && c != int(bg) {
					inCells[c]++
				}
			}
		}
	}
	first, second := -1, -1
	for c := 0; c < 16; c++ {
		if c == int(bg) || inCells[c] == 0 {
			continue
		}
		if first < 0 || inCells[c] > inCells[first] {
			first, second = c, first
		} else if second < 0 || inCells[c] > inCells[second] {
			second = c
		}
	}
	if first < 0 {
		first = 11
	}
	if second < 0 {
		second = 12
	}
	p.MC1, p.MC2 = byte(first), byte(second)
	dist := func(a, b int) int {
		if len(pal) < 16 {
			if a == b {
				return 0
			}
			return 1
		}
		ca, cb := pal[a], pal[b]
		dr, dg, db := int(ca>>16&255)-int(cb>>16&255), int(ca>>8&255)-int(cb>>8&255), int(ca&255)-int(cb&255)
		return 3*dr*dr + 4*dg*dg + 2*db*db
	}
	cells := make([]charKey, cw*ch)
	for cy := 0; cy < ch; cy++ {
		for cx := 0; cx < cw; cx++ {
			var n [16]int
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x += 2 {
					n[at(cx*8+x, cy*8+y)]++
				}
			}
			// the character colour: the most common colour that is not bg, MC1 or MC2
			col := -1
			for c := 0; c < 16; c++ {
				if c != int(bg) && c != first && c != second && n[c] > 0 && (col < 0 || n[c] > n[col]) {
					col = c
				}
			}
			changed := false
			if col >= 8 { // the character colour must be 0..7
				best := 0
				for c := 1; c < 8; c++ {
					if dist(col, c) < dist(col, best) {
						best = c
					}
				}
				col, changed = best, true
			}
			pens := [4]int{int(bg), first, second, col}
			k := charKey{col: 8}
			if col >= 0 {
				k.col = byte(8 | col)
			}
			uses3 := false
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x += 2 {
					c := at(cx*8+x, cy*8+y)
					pen := -1
					for i, pc := range pens {
						if pc == c {
							pen = i
							break
						}
					}
					if pen < 0 { // a colour that does not fit: the nearest pen
						changed = true
						pen = 0
						for i := 1; i < 4; i++ {
							if pens[i] >= 0 && dist(c, pens[i]) < dist(c, pens[pen]) {
								pen = i
							}
						}
					}
					if pen == 3 {
						uses3 = true
					}
					k.bits[y] |= byte(pen) << (6 - uint(x&6))
				}
			}
			if !uses3 {
				k.col = 8 // the character colour is not visible: one character for all colours
			}
			if changed {
				rep.Changed++
			}
			cells[cy*cw+cx] = k
		}
	}
	p.fillFromCells(cells, rep)
	return p, rep
}
