package typo

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"io"
	"strconv"
	"strings"
)

// gunzip unpacks gzip data (and passes other data through).
func gunzip(b []byte) []byte {
	if len(b) < 2 || b[0] != 0x1f || b[1] != 0x8b {
		return b
	}
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return b
	}
	out, err := io.ReadAll(r)
	if err != nil {
		return b
	}
	return out
}

// ParseBDF reads a font in the Glyph Bitmap Distribution Format.
func ParseBDF(name string, data []byte) (*Font, error) {
	data = gunzip(data)
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	raws := map[rune]rawBDF{}
	asc, desc := 0, 0
	var bbW, bbH, bbX, bbY int
	var cur rune = -1
	var gw, gh, gx, gy, dw int
	var rows []string
	inBitmap := false
	atoi := func(s string) int { v, _ := strconv.Atoi(s); return v }
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		if inBitmap {
			if f[0] == "ENDCHAR" {
				inBitmap = false
				if cur >= 0 {
					raws[cur] = bdfRaw(rows, gw, gh, gx, gy, dw)
				}
				continue
			}
			rows = append(rows, f[0])
			continue
		}
		switch f[0] {
		case "FONTBOUNDINGBOX":
			if len(f) >= 5 {
				bbW, bbH, bbX, bbY = atoi(f[1]), atoi(f[2]), atoi(f[3]), atoi(f[4])
			}
		case "FONT_ASCENT":
			asc = atoi(f[1])
		case "FONT_DESCENT":
			desc = atoi(f[1])
		case "STARTCHAR":
			cur, gw, gh, gx, gy, dw, rows = -1, bbW, bbH, bbX, bbY, bbW, nil
		case "ENCODING":
			if len(f) >= 2 {
				if v := atoi(f[1]); v >= 0 {
					cur = rune(v)
				}
			}
		case "DWIDTH":
			dw = atoi(f[1])
		case "BBX":
			if len(f) >= 5 {
				gw, gh, gx, gy = atoi(f[1]), atoi(f[2]), atoi(f[3]), atoi(f[4])
			}
		case "BITMAP":
			inBitmap = true
		}
	}
	if asc+desc == 0 {
		asc, desc = bbH+bbY, -bbY
	}
	h := max(1, asc+desc)
	// place every glyph in the line: row 0 = top of the ascent
	glyphs := map[rune]*Glyph{}
	for r, raw := range raws {
		glyphs[r] = placeGlyph(raw, asc, h)
	}
	f := &Font{Name: name, H: h, Space: max(2, bbW/2)}
	if g, ok := glyphs[' ']; ok {
		f.Space = g.Adv
	}
	f.get = func(r rune) *Glyph {
		g := glyphs[r]
		if g == nil || r == ' ' {
			return nil
		}
		return g
	}
	return f, nil
}

// rawBDF is a glyph as the file describes it.
type rawBDF struct {
	w, h, x, y, adv int
	bits            [][]byte
}

func bdfRaw(rows []string, w, h, x, y, dw int) rawBDF {
	var bits [][]byte
	for _, r := range rows {
		b, err := hex.DecodeString(r)
		if err != nil {
			b = nil
		}
		bits = append(bits, b)
	}
	return rawBDF{w, h, x, y, dw, bits}
}

func placeGlyph(raw rawBDF, asc, lineH int) *Glyph {
	x0 := min(0, raw.x)
	w := max(raw.adv, raw.x+raw.w) - x0
	if w <= 0 {
		w = max(1, raw.adv)
	}
	n := newGlyph(w, lineH)
	n.Adv = raw.adv
	n.OffX = x0
	top := asc - (raw.y + raw.h) // row of the box top in the line
	for yy := 0; yy < raw.h && yy < len(raw.bits); yy++ {
		ly := top + yy
		if ly < 0 || ly >= lineH {
			continue
		}
		row := raw.bits[yy]
		for xx := 0; xx < raw.w; xx++ {
			if xx/8 < len(row) && row[xx/8]&(0x80>>(xx%8)) != 0 {
				n.Pix[ly*w+raw.x-x0+xx] = 1
			}
		}
	}
	return n
}

// ParseHex reads a font in the .hex format of Unifont / unscii (8 pixels
// wide, 8 or 16 rows per character).
func ParseHex(name string, data []byte) (*Font, error) {
	data = gunzip(data)
	glyphs := map[rune][]byte{}
	h := 8
	for _, line := range strings.Split(string(data), "\n") {
		k := strings.IndexByte(line, ':')
		if k < 0 {
			continue
		}
		code, err := strconv.ParseInt(line[:k], 16, 32)
		if err != nil {
			continue
		}
		b, err := hex.DecodeString(strings.TrimSpace(line[k+1:]))
		if err != nil || (len(b) != 8 && len(b) != 16) {
			continue // wide characters are left out
		}
		if len(b) == 16 {
			h = 16
		}
		glyphs[rune(code)] = b
	}
	return &Font{Name: name, H: h, Space: 8, get: func(r rune) *Glyph {
		b, ok := glyphs[r]
		if !ok || r == ' ' {
			return nil
		}
		g := newGlyph(8, h)
		rows := len(b)
		for y := 0; y < h; y++ {
			v := b[y*rows/h]
			for x := 0; x < 8; x++ {
				if v&(0x80>>x) != 0 {
					g.Pix[y*8+x] = 1
				}
			}
		}
		return g
	}}, nil
}
