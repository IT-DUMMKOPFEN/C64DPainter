package typo

import "strings"

// Layout are the settings of the text layout.
type Layout struct {
	Spacing int // extra pixels between characters (may be negative)
	LineGap int // extra pixels between lines
	Align   int // 0 left, 1 center, 2 right
	Bold    bool
	Italic  bool
	ScaleX  int // 1 … 4
	ScaleY  int
}

// Raster is rendered text: -1 empty, 1 set (mask fonts) or a C64 color.
type Raster struct {
	W, H    int
	Pix     []int8
	Colored bool
	Lines   [][2]int // first and last row of every line
}

func (r *Raster) At(x, y int) int8 {
	if x < 0 || y < 0 || x >= r.W || y >= r.H {
		return -1
	}
	return r.Pix[y*r.W+x]
}

func newRaster(w, h int) *Raster {
	r := &Raster{W: w, H: h, Pix: make([]int8, w*h)}
	for i := range r.Pix {
		r.Pix[i] = -1
	}
	return r
}

// line renders one line of text in font pixels.
func line(s string, f *Font, spacing int) *Raster {
	type placed struct {
		g *Glyph
		x int
	}
	var ps []placed
	x, minX, maxX := 0, 0, 0
	first := true
	for _, ch := range s {
		if !first {
			x += spacing + f.Gap
		}
		first = false
		if ch == ' ' {
			if g := f.Glyph(' '); g != nil && g.W > 0 && f.Space == 0 {
				x += g.Adv
			} else {
				x += f.Space
			}
			maxX = max(maxX, x)
			continue
		}
		g := f.Glyph(ch)
		if g == nil {
			x += f.Space
			continue
		}
		ps = append(ps, placed{g, x + g.OffX})
		minX = min(minX, x+g.OffX)
		maxX = max(maxX, x+g.OffX+g.W, x+g.Adv)
		x += g.Adv
	}
	r := newRaster(max(0, maxX-minX), f.H)
	for _, p := range ps {
		for y := 0; y < p.g.H && y < r.H; y++ {
			for gx := 0; gx < p.g.W; gx++ {
				if v := p.g.Pix[y*p.g.W+gx]; v >= 0 {
					r.Pix[y*r.W+p.x-minX+gx] = v
				}
			}
		}
	}
	return r
}

func bold(r *Raster) *Raster {
	n := newRaster(r.W+1, r.H)
	for y := 0; y < r.H; y++ {
		for x := 0; x < n.W; x++ {
			v := r.At(x, y)
			if v < 0 {
				v = r.At(x-1, y)
			}
			n.Pix[y*n.W+x] = v
		}
	}
	return n
}

func italic(r *Raster) *Raster {
	step := max(2, r.H/4) // one pixel per quarter of the height
	extra := (r.H - 1) / step
	n := newRaster(r.W+extra, r.H)
	for y := 0; y < r.H; y++ {
		sh := (r.H - 1 - y) / step
		for x := 0; x < r.W; x++ {
			n.Pix[y*n.W+x+sh] = r.Pix[y*r.W+x]
		}
	}
	return n
}

func scale(r *Raster, sx, sy int) *Raster {
	if sx <= 1 && sy <= 1 {
		return r
	}
	sx, sy = max(1, sx), max(1, sy)
	n := newRaster(r.W*sx, r.H*sy)
	for y := 0; y < n.H; y++ {
		for x := 0; x < n.W; x++ {
			n.Pix[y*n.W+x] = r.Pix[(y/sy)*r.W+x/sx]
		}
	}
	return n
}

// Render lays out a text (lines separated by "\n") in font pixels.
func Render(text string, f *Font, o Layout) *Raster {
	lines := strings.Split(text, "\n")
	var rs []*Raster
	w := 0
	for _, l := range lines {
		r := line(l, f, o.Spacing)
		if o.Bold {
			r = bold(r)
		}
		if o.Italic {
			r = italic(r)
		}
		r = scale(r, o.ScaleX, o.ScaleY)
		rs = append(rs, r)
		w = max(w, r.W)
	}
	if w == 0 {
		return &Raster{Colored: f.Colored}
	}
	gap := o.LineGap
	h := 0
	for i, r := range rs {
		if i > 0 {
			h += gap
		}
		h += r.H
	}
	out := newRaster(w, max(0, h))
	out.Colored = f.Colored
	y := 0
	for i, r := range rs {
		if i > 0 {
			y += gap
		}
		x0 := 0
		switch o.Align {
		case 1:
			x0 = (w - r.W) / 2
		case 2:
			x0 = w - r.W
		}
		for yy := 0; yy < r.H; yy++ {
			if y+yy < 0 || y+yy >= out.H {
				continue
			}
			for xx := 0; xx < r.W; xx++ {
				if v := r.Pix[yy*r.W+xx]; v >= 0 {
					out.Pix[(y+yy)*w+x0+xx] = v
				}
			}
		}
		out.Lines = append(out.Lines, [2]int{max(0, y), min(out.H-1, y+r.H-1)})
		y += r.H
	}
	return out
}

// Crop removes empty rows at the top and the bottom (fonts with a
// descender or an empty top row) and keeps the line ranges in step.
func (r *Raster) Crop() *Raster {
	top, bot := r.H, -1
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			if r.Pix[y*r.W+x] >= 0 {
				top = min(top, y)
				bot = max(bot, y)
				break
			}
		}
	}
	if bot < top {
		return r
	}
	n := &Raster{W: r.W, H: bot - top + 1, Colored: r.Colored}
	n.Pix = append([]int8(nil), r.Pix[top*r.W:(bot+1)*r.W]...)
	for _, l := range r.Lines {
		a, b := max(l[0]-top, 0), min(l[1]-top, n.H-1)
		if b >= a {
			n.Lines = append(n.Lines, [2]int{a, b})
		}
	}
	return n
}
