package fli

import "math"

// Dither: dithering method (C64GfxLib Dither).
type Dither int

const (
	DitherNone Dither = iota
	FloydSteinberg
	Atkinson
	Jarvis
	Stucki
	SierraLite
	Bayer2
	Bayer4
	Bayer8
)

// DitherNames: English names in enum order (also the translation keys of the interface).
var DitherNames = []string{"None", "Floyd-Steinberg", "Atkinson", "Jarvis-Judice-Ninke", "Stucki", "Sierra Lite",
	"Bayer 2×2 (ordered)", "Bayer 4×4 (ordered)", "Bayer 8×8 (ordered)"}

// DitherCLINames: short names of the command line.
var DitherCLINames = []string{"none", "fs", "atkinson", "jarvis", "stucki", "sierra", "bayer2", "bayer4", "bayer8"}

var kernels = map[Dither]struct {
	k   [][3]int
	div int
}{
	FloydSteinberg: {[][3]int{{1, 0, 7}, {-1, 1, 3}, {0, 1, 5}, {1, 1, 1}}, 16},
	Atkinson:       {[][3]int{{1, 0, 1}, {2, 0, 1}, {-1, 1, 1}, {0, 1, 1}, {1, 1, 1}, {0, 2, 1}}, 8},
	Jarvis: {[][3]int{{1, 0, 7}, {2, 0, 5}, {-2, 1, 3}, {-1, 1, 5}, {0, 1, 7}, {1, 1, 5}, {2, 1, 3},
		{-2, 2, 1}, {-1, 2, 3}, {0, 2, 5}, {1, 2, 3}, {2, 2, 1}}, 48},
	Stucki: {[][3]int{{1, 0, 8}, {2, 0, 4}, {-2, 1, 2}, {-1, 1, 4}, {0, 1, 8}, {1, 1, 4}, {2, 1, 2},
		{-2, 2, 1}, {-1, 2, 2}, {0, 2, 4}, {1, 2, 2}, {2, 2, 1}}, 42},
	SierraLite: {[][3]int{{1, 0, 2}, {-1, 1, 1}, {0, 1, 1}}, 4},
}

func (d Dither) errorDiffusion() bool { _, ok := kernels[d]; return ok }

func (d Dither) bayerSize() int {
	switch d {
	case Bayer2:
		return 2
	case Bayer4:
		return 4
	case Bayer8:
		return 8
	}
	return 0
}

// bayer: recursive Bayer matrix M(2n) = [[4M, 4M+2], [4M+3, 4M+1]].
func bayer(n int) [][]int {
	m := [][]int{{0}}
	for size := 1; size < n; size *= 2 {
		next := make([][]int, size*2)
		for i := range next {
			next[i] = make([]int, size*2)
		}
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				v := 4 * m[y][x]
				next[y][x] = v
				next[y][x+size] = v + 2
				next[y+size][x] = v + 3
				next[y+size][x+size] = v + 1
			}
		}
		m = next
	}
	return m
}

// threshold for ordered dithering, -0.5..0.5.
func threshold(m [][]int, x, y int) float32 {
	n := len(m)
	return (float32(m[y%n][x%n])+0.5)/float32(n*n) - 0.5
}

// DitherSettings: strength 0..100 %, serpentine scanning, bleeding = the error may cross cell borders.
type DitherSettings struct {
	Dither     Dither
	Strength   int
	Serpentine bool
	Bleeding   bool
}

// Cells: allowed colours per colour cell (cellW×cellH, row by row); the error stays in bleedW×bleedH cells
// without bleeding.
type Cells struct {
	Allowed        [][]int
	CellW, CellH   int
	BleedW, BleedH int
}

var allColours = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

func clampF(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

// RunDither: error diffusion or ordered dithering onto palette indices (C64GfxLib Ditherer).
// seen (optional, w*h*3) receives the colour each pixel wanted.
func RunDither(rgb []float32, w, h int, m *Matcher, pal *Palette, s DitherSettings, cells *Cells, seen []float32) []int {
	strength := float32(s.Strength) / 100
	errs := make([]float32, w*h*3)
	out := make([]int, w*h)
	cols := 1
	if cells != nil {
		cols = w / cells.CellW
	}
	var mat [][]int
	if n := s.Dither.bayerSize(); n > 0 {
		mat = bayer(n)
	}
	kern, diffuse := kernels[s.Dither]
	for y := 0; y < h; y++ {
		dir := 1
		if s.Serpentine && y&1 == 1 {
			dir = -1
		}
		for xi := 0; xi < w; xi++ {
			x := xi
			if dir < 0 {
				x = w - 1 - xi
			}
			i := y*w + x
			al := allColours
			if cells != nil {
				al = cells.Allowed[(y/cells.CellH)*cols+x/cells.CellW]
			}
			r := clampF(rgb[i*3] + errs[i*3])
			g := clampF(rgb[i*3+1] + errs[i*3+1])
			b := clampF(rgb[i*3+2] + errs[i*3+2])
			mr, mg, mb := r, g, b
			if mat != nil {
				t := threshold(mat, x, y) * strength * 96
				mr, mg, mb = clampF(r+t), clampF(g+t), clampF(b+t)
			}
			k := al[0]
			if len(al) != 1 {
				k = m.Nearest(mr, mg, mb, al)
			}
			out[i] = k
			if seen != nil {
				seen[i*3], seen[i*3+1], seen[i*3+2] = r, g, b
			}
			if !diffuse || strength <= 0 {
				continue
			}
			er := (r - float32(pal.R(k))) * strength
			eg := (g - float32(pal.G(k))) * strength
			eb := (b - float32(pal.B(k))) * strength
			for _, kv := range kern.k {
				nx, ny := x+kv[0]*dir, y+kv[1]
				if nx < 0 || nx >= w || ny >= h {
					continue
				}
				if cells != nil && !s.Bleeding &&
					(nx/cells.BleedW != x/cells.BleedW || ny/cells.BleedH != y/cells.BleedH) {
					continue
				}
				wt := float32(kv[2]) / float32(kern.div)
				j := (ny*w + nx) * 3
				errs[j] += er * wt
				errs[j+1] += eg * wt
				errs[j+2] += eb * wt
			}
		}
	}
	return out
}

var _ = math.MaxFloat32
