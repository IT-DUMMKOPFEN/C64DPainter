package fli

import (
	"math"
	"runtime"
	"sync"
)

// Space: colour space for matching. Euclid = plain euclidean RGB, RGB = luma-weighted RGB.
type Space int

const (
	Euclid Space = iota
	RGB
	YUV
	HSL
)

// Matcher: colour distance between RGB values and the 16 palette colours (C64GfxLib ColorMatcher).
type Matcher struct {
	space      Space
	w0, w1, w2 float32
	lumaWeight float32
	pal        [16][3]float32
	palLuma    [16]float32
}

// NewMatcher: weightU/weightV 0..100 (50 = 1.0, YUV only); respectLuma penalises brightness deviations.
func NewMatcher(p *Palette, space Space, weightU, weightV int, respectLuma bool) *Matcher {
	m := &Matcher{space: space}
	switch space {
	case YUV:
		m.w0, m.w1, m.w2 = 1, float32(weightU)/50, float32(weightV)/50
	case HSL:
		m.w0, m.w1, m.w2 = 1, 0.7, 0.7
	case Euclid:
		m.w0, m.w1, m.w2 = 1, 1, 1
	default:
		m.w0, m.w1, m.w2 = float32(0.299)*3, float32(0.587)*3, float32(0.114)*3
	}
	if respectLuma {
		m.lumaWeight = 2
	}
	for i := 0; i < 16; i++ {
		r, g, b := float32(p.R(i)), float32(p.G(i)), float32(p.B(i))
		m.pal[i] = m.convert(r, g, b)
		m.palLuma[i] = luma(r, g, b)
	}
	return m
}

func luma(r, g, b float32) float32 {
	x := float32(0.299) * r
	y := float32(0.587) * g
	z := float32(0.114) * b
	return x + y + z
}

func (m *Matcher) convert(r, g, b float32) [3]float32 {
	switch m.space {
	case YUV:
		y := luma(r, g, b)
		u1, u2, u3 := float32(-0.14713)*r, float32(0.28886)*g, float32(0.436)*b
		u := u1 - u2 + u3
		v1, v2, v3 := float32(0.615)*r, float32(0.51499)*g, float32(0.10001)*b
		v := v1 - v2 - v3
		return [3]float32{y, u, v}
	case HSL:
		rf, gf, bf := r/255, g/255, b/255
		max := float32(math.Max(float64(rf), math.Max(float64(gf), float64(bf))))
		min := float32(math.Min(float64(rf), math.Min(float64(gf), float64(bf))))
		l := (max + min) / 2
		var s, h float32
		d := max - min
		if d > 1e-6 {
			if l > 0.5 {
				s = d / (2 - max - min)
			} else {
				s = d / (max + min)
			}
			switch {
			case max == rf:
				h = (gf - bf) / d
				if gf < bf {
					h += 6
				}
			case max == gf:
				h = (bf-rf)/d + 2
			default:
				h = (rf-gf)/d + 4
			}
			h /= 6
		}
		ang := float64(h*2) * math.Pi
		chroma := s * (1 - float32(math.Abs(float64(2*l-1))))
		return [3]float32{l * 255, float32(math.Cos(ang) * float64(chroma) * 255), float32(math.Sin(ang) * float64(chroma) * 255)}
	}
	return [3]float32{r, g, b}
}

func (m *Matcher) distConverted(c [3]float32, l float32, idx int) float32 {
	p := &m.pal[idx]
	d0, d1, d2 := c[0]-p[0], c[1]-p[1], c[2]-p[2]
	a := m.w0 * d0 * d0
	b := m.w1 * d1 * d1
	e := m.w2 * d2 * d2
	d := a + b + e
	if m.lumaWeight > 0 {
		dl := l - m.palLuma[idx]
		t := m.lumaWeight * dl * dl
		d += t
	}
	return d
}

// Dist: squared distance of an RGB value to palette colour idx.
func (m *Matcher) Dist(r, g, b float32, idx int) float32 {
	return m.distConverted(m.convert(r, g, b), luma(r, g, b), idx)
}

// Nearest colour out of the allowed indices.
func (m *Matcher) Nearest(r, g, b float32, allowed []int) int {
	c := m.convert(r, g, b)
	l := luma(r, g, b)
	best := allowed[0]
	bd := float32(math.MaxFloat32)
	for _, k := range allowed {
		if d := m.distConverted(c, l, k); d < bd {
			bd, best = d, k
		}
	}
	return best
}

// ErrorTable: for every pixel the distance to all 16 colours (pixel*16 + colour); rgb = float[n*3].
func (m *Matcher) ErrorTable(rgb []float32) []float32 {
	n := len(rgb) / 3
	t := make([]float32, n*16)
	parallel(n, func(i int) {
		r, g, b := rgb[i*3], rgb[i*3+1], rgb[i*3+2]
		c := m.convert(r, g, b)
		l := luma(r, g, b)
		for k := 0; k < 16; k++ {
			t[i*16+k] = m.distConverted(c, l, k)
		}
	})
	return t
}

// parallel runs f(0..n-1) on all CPUs (the results must not depend on the order).
func parallel(n int, f func(i int)) {
	w := runtime.NumCPU()
	if w > n {
		w = n
	}
	if w <= 1 {
		for i := 0; i < n; i++ {
			f(i)
		}
		return
	}
	var wg sync.WaitGroup
	chunk := (n + w - 1) / w
	for s := 0; s < n; s += chunk {
		e := s + chunk
		if e > n {
			e = n
		}
		wg.Add(1)
		go func(s, e int) {
			defer wg.Done()
			for i := s; i < e; i++ {
				f(i)
			}
		}(s, e)
	}
	wg.Wait()
}
