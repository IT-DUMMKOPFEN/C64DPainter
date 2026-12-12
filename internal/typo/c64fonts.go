package typo

import (
	"c64dpainter/internal/c64"
)

// ROMFont is the C64 character ROM (upper or lower case set); tall doubles
// the height.
func ROMFont(lower, tall bool) *Font {
	rom := c64.CharsetUpper
	name := "C64 ROM"
	if lower {
		rom = c64.CharsetLower
	}
	h := 8
	if tall {
		h = 16
		name += " tall"
	}
	return &Font{Name: name, H: h, Space: 8, get: func(r rune) *Glyph {
		code := int(c64.ScreenCode(r, lower))
		if code == 32 && r != ' ' {
			return nil
		}
		g := newGlyph(8, h)
		for y := 0; y < h; y++ {
			b := rom[code*8+y*8/h]
			for x := 0; x < 8; x++ {
				if b&(0x80>>x) != 0 {
					g.Pix[y*8+x] = 1
				}
			}
		}
		return g
	}}
}

// NarrowFont is the 3 × 7 font of one multicolor cell.
func NarrowFont() *Font {
	return &Font{Name: "Narrow", H: 8, Space: 3, Gap: 1, get: func(r rune) *Glyph {
		rows, ok := c64.NarrowGlyph(r)
		if !ok {
			return nil
		}
		return fromRows(rows[:], 8)
	}}
}

// CharsetFont uses a C64 character set (2048 bytes). Multicolor sets give
// colored glyphs of 4 double wide pixels: bit pairs 01, 10, 11 take
// cols[1], cols[2], cols[3]; 00 is empty.
func CharsetFont(name string, data []byte, multi, lower bool, cols [4]int8) *Font {
	f := &Font{Name: name, H: 8, Space: 8, Wide: multi, Colored: multi}
	if multi {
		f.Space = 4
	}
	f.get = func(r rune) *Glyph {
		code := int(c64.ScreenCode(r, lower))
		if code == 32 && r != ' ' || code*8+8 > len(data) {
			return nil
		}
		if !multi {
			g := newGlyph(8, 8)
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x++ {
					if data[code*8+y]&(0x80>>x) != 0 {
						g.Pix[y*8+x] = 1
					}
				}
			}
			return g
		}
		g := newGlyph(4, 8)
		for y := 0; y < 8; y++ {
			b := data[code*8+y]
			for x := 0; x < 4; x++ {
				if v := (b >> (6 - 2*x)) & 3; v != 0 {
					g.Pix[y*4+x] = cols[v]
				}
			}
		}
		return g
	}
	return f
}
