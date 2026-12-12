package intro

// Colours of the scroller: a colour sequence over the 40 columns (repeated), darkened
// towards the left and right edge, optionally moving each few frames.

// ScrollSources: colour sequences for the scroller. The raster bar colours and the
// gradients are added by the program (see GradientScroll and BarScroll).
var ScrollSources = []Preset{
	{"White", []byte{1}},
	{"Light grey", []byte{15}},
	{"Yellow", []byte{7}},
	{"Light green", []byte{13}},
	{"Cyan", []byte{3}},
	{"Light blue", []byte{14}},
	{"Light red", []byte{10}},
	{"Orange", []byte{8}},
	{"Rainbow", []byte{2, 2, 2, 2, 2, 8, 8, 8, 8, 8, 7, 7, 7, 7, 7, 5, 5, 5, 5, 5, 3, 3, 3, 3, 3, 14, 14, 14, 14, 14, 6, 6, 6, 6, 6, 4, 4, 4, 4, 4}},
	{"Rainbow, light", []byte{10, 10, 10, 10, 7, 7, 7, 7, 13, 13, 13, 13, 3, 3, 3, 3, 14, 14, 14, 14, 15, 15, 15, 15}},
	{"Fire", []byte{2, 2, 8, 8, 10, 10, 7, 7, 1, 1, 7, 7, 10, 10, 8, 8}},
	{"Ice", []byte{6, 6, 14, 14, 3, 3, 1, 1, 3, 3, 14, 14}},
	{"Grey shine", []byte{11, 11, 12, 12, 15, 15, 1, 1, 15, 15, 12, 12}},
}

// GradientScroll: a Krajzewicz gradient as a scroller colour sequence (up and down, 2 columns each).
func GradientScroll(g []byte) []byte {
	var out []byte
	for _, c := range barPlain(g) {
		out = append(out, c, c)
	}
	return out
}

// BarScroll: the colour sequence of the raster bars without black/background lines
// (letters in the background colour would be invisible).
func BarScroll(bars []byte, bg byte) []byte {
	var out []byte
	for _, c := range bars {
		if c&15 != 0 && c&15 != bg&15 {
			out = append(out, c&15)
		}
	}
	return out
}

// lumOrder: the 16 colours from dark to bright.
var lumOrder = []byte{0, 6, 9, 11, 2, 4, 8, 12, 14, 10, 5, 15, 3, 7, 13, 1}

// darker: the next darker colour of the same hue family.
var darker = [16]byte{
	0: 0, 1: 15, 2: 9, 3: 14, 4: 6, 5: 11, 6: 0, 7: 10,
	8: 2, 9: 0, 10: 8, 11: 0, 12: 11, 13: 5, 14: 4, 15: 12,
}

func chainLen(c byte) int {
	n := 0
	for c != 0 && n < 16 {
		c = darker[c]
		n++
	}
	return n
}

// FadeTable: rows 0..width; row 0 keeps the colours, row r darkens by r/width (row width is black).
// lum: through all brightness levels; otherwise the hue is kept.
func FadeTable(width int, lum bool) [][16]byte {
	rows := make([][16]byte, width+1)
	var pos [16]int
	for i, c := range lumOrder {
		pos[c] = i
	}
	for r := range rows {
		for c := byte(0); c < 16; c++ {
			out := c
			if r > 0 {
				if lum {
					p := pos[c] * (width - r)
					out = lumOrder[(p+width/2)/width]
				} else {
					d := (chainLen(c)*r + width/2) / width // rounded: dark colours stay until the middle of the edge
					for range d {
						out = darker[out]
					}
				}
			}
			rows[r][c] = out
		}
	}
	return rows
}

// FadeRow: the fade row of column x for an edge of width columns.
func FadeRow(x, width int) int {
	e := min(x, 39-x)
	if e < width {
		return width - e
	}
	return 0
}

// ScrollColumns: the colours of the 40 columns, the sequence starting at phase.
func ScrollColumns(seq []byte, phase, width int, lum bool) [40]byte {
	var out [40]byte
	if len(seq) == 0 {
		seq = []byte{1}
	}
	t := FadeTable(width, lum)
	for x := range out {
		out[x] = t[FadeRow(x, width)][seq[(phase+x)%len(seq)]&15]
	}
	return out
}
