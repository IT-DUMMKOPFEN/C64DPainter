package typo

import (
	"image"
	"regexp"
	"strconv"
)

// SheetOrders are common character orders of bitmap font sheets.
var SheetOrders = []struct{ Name, Chars string }{
	{"ASCII from space", ` !"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\]^_` + "`" + `abcdefghijklmnopqrstuvwxyz{|}~`},
	{"A–Z first", `ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!?.,:;'"-()/ `},
	{"C64 screen codes", `@ABCDEFGHIJKLMNOPQRSTUVWXYZ[£]↑← !"#$%&'()*+,-./0123456789:;<=>?`},
}

// SheetSpec describes how a font sheet is cut into characters.
type SheetSpec struct {
	CellW, CellH int
	OffX, OffY   int // start of the first cell
	Order        string
	Proportional bool // trim empty columns and put a gap of one pixel
	TransparentX int  // the pixel (TransparentX, TransparentY) has the
	TransparentY int  // transparent color
}

var sizeInName = regexp.MustCompile(`(?i)(\d{1,2})\s*[x_]\s*(\d{1,2})`)

// GuessSheet guesses the cell size from the file name ("32X32-F4") or
// from the picture: the most common font sizes that divide the width.
func GuessSheet(name string, img image.Image) SheetSpec {
	s := SheetSpec{Order: SheetOrders[0].Chars, Proportional: true}
	b := img.Bounds()
	if m := sizeInName.FindStringSubmatch(name); m != nil {
		w, _ := strconv.Atoi(m[1])
		h, _ := strconv.Atoi(m[2])
		if w >= 4 && h >= 4 && b.Dx()%w == 0 {
			s.CellW, s.CellH = w, h
			return s
		}
	}
	// pick the size whose grid lines are the emptiest
	best, bestV := 16, -1.0
	for _, c := range []int{8, 16, 32, 10, 20, 40, 64} {
		if b.Dx()%c != 0 || c > b.Dy() {
			continue
		}
		v := gridEmptiness(img, c)
		if v > bestV+0.02 {
			best, bestV = c, v
		}
	}
	s.CellW, s.CellH = best, best
	return s
}

// gridEmptiness: share of background pixels on the first column and row
// of every cell (glyphs rarely touch them).
func gridEmptiness(img image.Image, c int) float64 {
	b := img.Bounds()
	bg := rgbAt(img, b.Min.X, b.Min.Y)
	n, e := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x += c {
			n++
			if rgbAt(img, x, y) == bg {
				e++
			}
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y += c {
		for x := b.Min.X; x < b.Max.X; x++ {
			n++
			if rgbAt(img, x, y) == bg {
				e++
			}
		}
	}
	return float64(e) / float64(max(n, 1))
}

func rgbAt(img image.Image, x, y int) [3]uint8 {
	r, g, b, a := img.At(x, y).RGBA()
	if a < 0x8000 {
		return [3]uint8{0, 0, 0}
	}
	return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
}

// SheetFont cuts a font sheet. toC64 maps a color to a C64 color. When the
// glyphs use only one color, the font is a mask font (the text tool colors
// it); otherwise it keeps its colors.
func SheetFont(name string, img image.Image, s SheetSpec, toC64 func(r, g, b uint8) int8) *Font {
	b := img.Bounds()
	cw, ch := max(1, s.CellW), max(1, s.CellH)
	cols := max(1, (b.Dx()-s.OffX)/cw)
	rows := max(1, (b.Dy()-s.OffY)/ch)
	bg := rgbAt(img, b.Min.X+s.TransparentX, b.Min.Y+s.TransparentY)
	colors := map[[3]uint8]bool{}
	cells := map[rune]int{}
	i := 0
	for _, r := range s.Order {
		if i >= cols*rows {
			break
		}
		if _, dup := cells[r]; !dup {
			cells[r] = i
		}
		i++
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c := rgbAt(img, x, y); c != bg {
				colors[c] = true
				if len(colors) > 1 {
					break
				}
			}
		}
	}
	colored := len(colors) > 1
	f := &Font{Name: name, H: ch, Space: max(2, cw/2), Colored: colored}
	if s.Proportional {
		f.Gap = 1
	}
	f.get = func(r rune) *Glyph {
		idx, ok := cells[r]
		if !ok {
			return nil
		}
		x0 := b.Min.X + s.OffX + (idx%cols)*cw
		y0 := b.Min.Y + s.OffY + (idx/cols)*ch
		g := newGlyph(cw, ch)
		empty := true
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				c := rgbAt(img, x0+x, y0+y)
				if c == bg {
					continue
				}
				empty = false
				if colored {
					g.Pix[y*cw+x] = toC64(c[0], c[1], c[2])
				} else {
					g.Pix[y*cw+x] = 1
				}
			}
		}
		if empty {
			return nil // a space or a missing character
		}
		if s.Proportional {
			g = trimColumns(g)
		}
		return g
	}
	return f
}

// trimColumns removes empty columns on the left and right.
func trimColumns(g *Glyph) *Glyph {
	l, r := g.W, -1
	for x := 0; x < g.W; x++ {
		for y := 0; y < g.H; y++ {
			if g.Pix[y*g.W+x] >= 0 {
				l = min(l, x)
				r = max(r, x)
			}
		}
	}
	if r < l {
		return g
	}
	w := r - l + 1
	n := newGlyph(w, g.H)
	for y := 0; y < g.H; y++ {
		copy(n.Pix[y*w:y*w+w], g.Pix[y*g.W+l:y*g.W+l+w])
	}
	return n
}

// OrderName returns the name of a known order or "Custom".
func OrderName(chars string) string {
	for _, o := range SheetOrders {
		if o.Chars == chars {
			return o.Name
		}
	}
	return "Custom"
}
