// Package typo renders text for the text tool: fonts from many sources
// (the C64 character ROM, own pixel fonts, TrueType / OpenType files, C64
// character sets, bitmap font sheets) and the layout of lines.
package typo

import (
	"unicode"
)

// Glyph is one character. Pix holds -1 for empty pixels; mask fonts use 1
// for set pixels, colored fonts a C64 color (0–15).
type Glyph struct {
	W, H int
	Adv  int // advance to the next character
	OffX int // where the bitmap starts relative to the pen (may be < 0)
	Pix  []int8
}

func (g *Glyph) at(x, y int) int8 {
	if x < 0 || y < 0 || x >= g.W || y >= g.H {
		return -1
	}
	return g.Pix[y*g.W+x]
}

func newGlyph(w, h int) *Glyph {
	g := &Glyph{W: w, H: h, Adv: w, Pix: make([]int8, w*h)}
	for i := range g.Pix {
		g.Pix[i] = -1
	}
	return g
}

// Font is a source of glyphs with one line height.
type Font struct {
	Name    string
	H       int  // line height in font pixels
	Wide    bool // the pixels are double wide (multicolor character sets)
	Colored bool // the glyphs carry their own colors
	Space   int  // width of a space
	Gap     int  // empty columns after every character (bitmap fonts)
	get     func(r rune) *Glyph
	cache   map[rune]*Glyph
}

// Glyph returns the glyph of r; missing characters fall back to the other
// case, then to "?".
func (f *Font) Glyph(r rune) *Glyph {
	if f.cache == nil {
		f.cache = map[rune]*Glyph{}
	}
	if g, ok := f.cache[r]; ok {
		return g
	}
	g := f.get(r)
	if g == nil && unicode.IsLower(r) {
		g = f.get(unicode.ToUpper(r))
	} else if g == nil && unicode.IsUpper(r) {
		g = f.get(unicode.ToLower(r))
	}
	if g == nil && r != '?' && r != ' ' {
		g = f.Glyph('?')
	}
	f.cache[r] = g
	return g
}

// fromRows makes a mask glyph from text rows ("#" set).
func fromRows(rows []string, h int) *Glyph {
	w := 0
	for _, r := range rows {
		w = max(w, len(r))
	}
	g := newGlyph(w, h)
	for y, r := range rows {
		for x, c := range r {
			if c == '#' && y < h {
				g.Pix[y*w+x] = 1
			}
		}
	}
	return g
}

// PatternFont makes a font from glyphs drawn as text rows.
func PatternFont(name string, h, space, gap int, glyphs map[rune][]string) *Font {
	return &Font{Name: name, H: h, Space: space, Gap: gap, get: func(r rune) *Glyph {
		rows, ok := glyphs[r]
		if !ok {
			return nil
		}
		return fromRows(rows, h)
	}}
}
