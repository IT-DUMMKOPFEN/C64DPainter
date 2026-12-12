package intro

// Colour gradients and bar patterns after Daniel Krajzewicz,
// "Stretching the c64 Palette" (Dilettante Habits, 14.08.2017),
// https://www.krajzewicz.de/blog/stretching-the-c64-palette.php — CC BY 4.0.
// The gradients run from dark to bright (half a bar); the styles turn them into
// a full raster bar. The patterns were read from the figures of the article.

// Gradients: half bars, dark to bright.
var Gradients = []Preset{
	{"Grey", []byte{11, 12, 15}},
	{"Red", []byte{2, 10, 15}},
	{"Blue", []byte{6, 14, 15}},
	{"Gold", []byte{9, 8, 7}},
	{"Grey 2", []byte{11, 12, 15, 1}},
	{"Gold 2", []byte{9, 8, 7, 1}},
	{"Green 2", []byte{11, 5, 15, 13, 1}},
	{"Blue 2", []byte{6, 14, 15, 13, 1}},
	{"Grey 3", []byte{11, 12, 15, 7, 1}},
	{"Multicolour red", []byte{9, 2, 8, 10, 15, 7, 1}},
	{"Multicolour blue", []byte{6, 11, 4, 14, 3, 13, 1}},
	{"Multicolour green", []byte{9, 11, 8, 5, 15, 13, 1}},
	{"Multicolour purple", []byte{6, 11, 4, 10, 3, 7, 1}},
}

// BarStyle turns a gradient into one full bar.
type BarStyle struct {
	Name  string
	Build func(g []byte) []byte
}

var BarStyles = []BarStyle{
	{"Plain", barPlain},
	{"Simple split", barSimpleSplit},
	{"Scaled split", barScaledSplit},
	{"Dithering ×2", func(g []byte) []byte { return barDither(g, 2) }},
	{"Dithering ×3", func(g []byte) []byte { return barDither(g, 3) }},
	{"Dithering ×4", func(g []byte) []byte { return barDither(g, 4) }},
	{"Full stacked", barFullStacked},
	{"Half stacked", barHalfStacked},
}

func reversed(b []byte) []byte {
	out := make([]byte, len(b))
	for i, c := range b {
		out[len(b)-1-i] = c
	}
	return out
}

// mirror: left half, then the left half backwards.
func mirror(left []byte) []byte { return append(append([]byte{}, left...), reversed(left)...) }

// barPlain: the gradient up and down again (the brightest colour twice).
func barPlain(g []byte) []byte { return mirror(g) }

// barSimpleSplit: a black line after every colour, the brightest colour once in the middle.
func barSimpleSplit(g []byte) []byte {
	var left []byte
	for _, c := range g[:len(g)-1] {
		left = append(left, c, 0)
	}
	return append(append(left, g[len(g)-1]), reversed(left)...)
}

// barScaledSplit: every colour two lines, black between them.
func barScaledSplit(g []byte) []byte {
	left := []byte{g[0]}
	for _, c := range g {
		left = append(left, 0, c, c)
	}
	r := reversed(left)
	return append(left, r[2:]...)
}

// barDither: "poor man's dithering": each colour fades in from the darker one
// over n lines (1 of n, 2 of n, …), starting from black.
func barDither(g []byte, n int) []byte {
	var left []byte
	prev := byte(0)
	for _, c := range g {
		for k := 1; k <= n; k++ {
			for j := 0; j < n; j++ {
				if j < k {
					left = append(left, c)
				} else {
					left = append(left, prev)
				}
			}
		}
		prev = c
	}
	return mirror(left)
}

// barFullStacked: smaller copies of the bar on both sides, each without the brightest colour.
func barFullStacked(g []byte) []byte {
	left := []byte{g[0], 0}
	for k := 1; k < len(g); k++ {
		left = append(append(left, mirror(g[:k])...), 0)
	}
	return append(append(left, mirror(g)...), reversed(left)...)
}

// barHalfStacked: only the rising half of the smaller copies, which looks like depth.
func barHalfStacked(g []byte) []byte {
	var left []byte
	for k := 1; k < len(g); k++ {
		left = append(append(left, g[:k]...), 0)
	}
	return append(append(left, mirror(g)...), reversed(left)...)
}

// GradientBars: the repeated pattern of a gradient bar with gap black lines after it.
func GradientBars(g []byte, style, gap int) []byte {
	if len(g) == 0 {
		return nil
	}
	style = max(0, min(len(BarStyles)-1, style))
	out := BarStyles[style].Build(g)
	for range max(0, gap) {
		out = append(out, 0)
	}
	return out
}
