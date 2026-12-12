package intro

import (
	"fmt"
	"image"
	"math/bits"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/fli"
)

// Source picture of a logo: 320 × 200 colour indexes and whether it is multicolour (pixel pairs).
type Source struct {
	Px   []int // 320 × 200
	MC   bool
	Name string
	BG   int // background colour if known (-1 = find it)
}

// SourceFromC64 uses a C64 picture file (Koala, Art Studio, …).
func SourceFromC64(name string, data []byte) (*Source, error) {
	p, err := fli.ReadC64(name, data)
	if err != nil {
		return nil, err
	}
	if p.Frame2 != nil {
		return nil, fmt.Errorf("interlace pictures are not supported for logos")
	}
	s := &Source{Px: append([]int(nil), p.Frame1...), MC: p.Multicolor, Name: p.Format, BG: -1}
	for i := range s.Px {
		s.Px[i] &= 15
	}
	// Koala keeps the background colour in its last byte
	if p.Multicolor && (len(data) == 10003 || len(data) == 10001) {
		s.BG = int(data[len(data)-1] & 15)
	}
	return s, nil
}

// SourceFromImage converts a PC picture (320 × 200 or any size, fitted) to multicolour or hires.
func SourceFromImage(img image.Image, pal *c64.Palette, mc bool) *Source {
	o := c64.ConvertOptions{BG: -1, Fit: c64.FitContain, Pair: c64.PairAverage, Dither: c64.DitherNone}
	s := &Source{Px: make([]int, 320*200), MC: mc, Name: "PNG", BG: -1}
	if mc {
		pic := c64.ConvertRGB(c64.ResamplePairs(img, o.Fit, o.Pair), pal, o)
		for y := 0; y < 200; y++ {
			for x := 0; x < 320; x++ {
				s.Px[y*320+x] = int(pic.ColorAt(x/2, y))
			}
		}
		s.BG = int(pic.BG)
	} else {
		pic := c64.ConvertHiresRGB(c64.ResampleScreen(img, o.Fit), pal, o, c64.ModeHires)
		for y := 0; y < 200; y++ {
			for x := 0; x < 320; x++ {
				s.Px[y*320+x] = int(pic.ColorAt(x, y))
			}
		}
	}
	return s
}

// Background: the known one or the most frequent colour.
func (s *Source) Background() int {
	if s.BG >= 0 {
		return s.BG
	}
	var n [16]int
	for _, c := range s.Px {
		n[c&15]++
	}
	best := 0
	for c := range n {
		if n[c] > n[best] {
			best = c
		}
	}
	return best
}

// Bounds: the cells that hold anything but the background (cell rectangle x, y, w, h).
func (s *Source) Bounds(bg int) image.Rectangle {
	x0, y0, x1, y1 := 40, 25, -1, -1
	for cy := 0; cy < 25; cy++ {
		for cx := 0; cx < 40; cx++ {
			used := false
			for y := 0; y < 8 && !used; y++ {
				for x := 0; x < 8; x++ {
					if s.Px[(cy*8+y)*320+cx*8+x] != bg {
						used = true
						break
					}
				}
			}
			if used {
				x0, y0 = min(x0, cx), min(y0, cy)
				x1, y1 = max(x1, cx), max(y1, cy)
			}
		}
	}
	if x1 < 0 {
		return image.Rect(0, 0, 0, 0)
	}
	return image.Rect(x0, y0, x1+1, y1+1)
}

// LogoReport: what the conversion changed.
type LogoReport struct {
	Cells, Changed int // cells in the logo, cells whose colours had to change
	Merged         int // characters merged to fit into 255
	ChangedCells   []int
}

// ConvertLogo turns the cells r of the source into characters. mc = multicolour characters.
func ConvertLogo(s *Source, r image.Rectangle, bg int, pal *c64.Palette) (*Logo, *LogoReport, error) {
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return nil, nil, fmt.Errorf("the logo area is empty")
	}
	if r.Dx() > 40 || r.Dy() > 24 {
		return nil, nil, fmt.Errorf("the logo area is too large")
	}
	var dist [16][16]int
	for a := 0; a < 16; a++ {
		for b := 0; b < 16; b++ {
			ca, cb := pal.Colors[a], pal.Colors[b]
			dr := int(ca>>16&255) - int(cb>>16&255)
			dg := int(ca>>8&255) - int(cb>>8&255)
			db := int(ca&255) - int(cb&255)
			dist[a][b] = 3*dr*dr + 4*dg*dg + 2*db*db
		}
	}
	w, h := r.Dx(), r.Dy()
	lg := &Logo{W: w, H: h, MC: s.MC, BG: byte(bg), Map: make([]byte, w*h), Color: make([]byte, w*h)}
	rep := &LogoReport{Cells: w * h}
	// pixels of each cell (multicolour: one per pixel pair)
	type cellPx struct {
		px   []int
		hist [16]int
	}
	cells := make([]cellPx, w*h)
	for cy := 0; cy < h; cy++ {
		for cx := 0; cx < w; cx++ {
			c := &cells[cy*w+cx]
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x++ {
					if s.MC && x&1 == 1 {
						continue
					}
					v := s.Px[((r.Min.Y+cy)*8+y)*320+(r.Min.X+cx)*8+x] & 15
					c.px = append(c.px, v)
					c.hist[v]++
				}
			}
		}
	}
	nearest := func(v int, set []int) int {
		best := 0
		for i, sc := range set {
			if dist[v][sc] < dist[v][set[best]] {
				best = i
			}
		}
		return best
	}
	cellErr := func(c *cellPx, set []int) int {
		e := 0
		for v, n := range c.hist {
			if n == 0 {
				continue
			}
			m := dist[v][set[0]]
			for _, sc := range set[1:] {
				m = min(m, dist[v][sc])
			}
			e += n * m
		}
		return e
	}
	var raw [][8]byte
	if s.MC {
		// two colours shared by the whole screen, one of 0..7 per character
		bestE, b1, b2 := -1, 0, 0
		for c1 := 0; c1 < 16; c1++ {
			for c2 := c1 + 1; c2 < 16; c2++ {
				e := 0
				for i := range cells {
					m := -1
					for k := 0; k < 8; k++ {
						ce := cellErr(&cells[i], []int{bg, c1, c2, k})
						if m < 0 || ce < m {
							m = ce
						}
					}
					e += m
				}
				if bestE < 0 || e < bestE {
					bestE, b1, b2 = e, c1, c2
				}
			}
		}
		lg.C1, lg.C2 = byte(b1), byte(b2)
		for i := range cells {
			c := &cells[i]
			bk, be := 0, -1
			for k := 0; k < 8; k++ {
				ce := cellErr(c, []int{bg, b1, b2, k})
				if be < 0 || ce < be {
					bk, be = k, ce
				}
			}
			set := []int{bg, b1, b2, bk}
			var ch [8]byte
			changed := false
			for j, v := range c.px {
				n := nearest(v, set)
				if set[n] != v {
					changed = true
				}
				ch[j/4] |= byte(n) << (6 - 2*(j%4))
			}
			if changed {
				rep.Changed++
				rep.ChangedCells = append(rep.ChangedCells, i)
			}
			raw = append(raw, ch)
			lg.Color[i] = byte(bk) | 8
		}
	} else {
		for i := range cells {
			c := &cells[i]
			bf, be := 1, -1
			for f := 0; f < 16; f++ {
				ce := cellErr(c, []int{bg, f})
				if be < 0 || ce < be || (ce == be && c.hist[f] > c.hist[bf]) {
					bf, be = f, ce
				}
			}
			set := []int{bg, bf}
			var ch [8]byte
			changed := false
			for j, v := range c.px {
				n := nearest(v, set)
				if set[n] != v {
					changed = true
				}
				if n == 1 {
					ch[j/8] |= 0x80 >> (j % 8)
				}
			}
			if changed {
				rep.Changed++
				rep.ChangedCells = append(rep.ChangedCells, i)
			}
			raw = append(raw, ch)
			lg.Color[i] = byte(bf)
		}
	}
	rep.Merged = dedupe(lg, raw)
	return lg, rep, nil
}

// dedupe builds the character set: equal cells share a character, empty cells are character 32; with
// more than 255 different characters the most similar ones are merged. Returns the number of merges.
func dedupe(lg *Logo, raw [][8]byte) int {
	index := map[[8]byte]int{}
	var uniq [][8]byte
	var uses []int
	cellChar := make([]int, len(raw))
	for i, ch := range raw {
		if ch == ([8]byte{}) {
			cellChar[i] = -1
			continue
		}
		k, ok := index[ch]
		if !ok {
			k = len(uniq)
			index[ch] = k
			uniq = append(uniq, ch)
			uses = append(uses, 0)
		}
		uses[k]++
		cellChar[i] = k
	}
	merged := 0
	alive := make([]bool, len(uniq))
	repl := make([]int, len(uniq))
	for i := range alive {
		alive[i], repl[i] = true, i
	}
	count := len(uniq)
	diff := func(a, b [8]byte) int {
		d := 0
		for i := range a {
			x := a[i] ^ b[i]
			if lg.MC {
				x = (x | x>>1) & 0x55
			}
			d += bits.OnesCount8(x)
		}
		return d
	}
	for count > 255 {
		bi, bj, bd := -1, -1, 1<<30
		for i := range uniq {
			if !alive[i] {
				continue
			}
			for j := i + 1; j < len(uniq); j++ {
				if !alive[j] {
					continue
				}
				d := diff(uniq[i], uniq[j]) * min(uses[i], uses[j])
				if d < bd {
					bi, bj, bd = i, j, d
				}
			}
		}
		// keep the more used one
		if uses[bj] > uses[bi] {
			bi, bj = bj, bi
		}
		alive[bj] = false
		uses[bi] += uses[bj]
		for k := range repl {
			if repl[k] == bj {
				repl[k] = bi
			}
		}
		count--
		merged++
	}
	// character numbers: 0, 1, … without 32
	num := make([]int, len(uniq))
	next := 0
	for i := range uniq {
		if !alive[i] {
			continue
		}
		if next == 32 {
			next++
		}
		num[i] = next
		copy(lg.Chars[next*8:], uniq[i][:])
		next++
	}
	for i := range lg.Chars[32*8 : 33*8] {
		lg.Chars[32*8+i] = 0
	}
	for i, k := range cellChar {
		if k < 0 {
			lg.Map[i] = 32
			continue
		}
		lg.Map[i] = byte(num[repl[k]])
	}
	lg.Used = count
	return merged
}

// Render: the logo as 320 × 200 colour indexes on its background (for the preview of the conversion).
func (lg *Logo) Render(px []int, x0, y0 int) {
	for cy := 0; cy < lg.H; cy++ {
		for cx := 0; cx < lg.W; cx++ {
			ch := int(lg.Map[cy*lg.W+cx])
			col := int(lg.Color[cy*lg.W+cx])
			for y := 0; y < 8; y++ {
				b := lg.Chars[ch*8+y]
				for x := 0; x < 8; x++ {
					var v int
					if lg.MC && col&8 != 0 {
						switch b >> (6 - (x & 6)) & 3 {
						case 0:
							v = int(lg.BG)
						case 1:
							v = int(lg.C1)
						case 2:
							v = int(lg.C2)
						default:
							v = col & 7
						}
					} else if b&(0x80>>x) != 0 {
						v = col & 15
					} else {
						v = int(lg.BG)
					}
					X, Y := (x0+cx)*8+x, (y0+cy)*8+y
					if X < 320 && Y < 200 {
						px[Y*320+X] = v
					}
				}
			}
		}
	}
}
