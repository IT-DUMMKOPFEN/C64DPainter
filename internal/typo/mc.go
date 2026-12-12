package typo

// --- Fonts for multicolor (wide pixels) ------------------------------------------
//
// A multicolor pixel is twice as wide as a hires pixel. A font made for
// square pixels needs half the columns. Simply taking every second column or
// joining two columns with "or" breaks thin strokes, closes holes or melts
// letters together. Halve tries a few ways for every glyph and keeps the one
// that looks most like the original: same strokes, same holes, same parts.

// Halve returns the multicolor version of a font for square pixels.
func Halve(f *Font) *Font {
	n := &Font{Name: f.Name, H: f.H, Wide: true, Colored: f.Colored, Space: max(1, (f.Space+1)/2), Gap: f.Gap}
	n.get = func(r rune) *Glyph {
		g := f.Glyph(r)
		if g == nil {
			return nil
		}
		return halveGlyph(g)
	}
	return n
}

// HalveX returns the multicolor version of a font that is first made sx
// times wider: a font at size 3 keeps far more of its shape than the
// multicolor font scaled by 3.
func HalveX(f *Font, sx int) *Font {
	if sx <= 1 {
		return Halve(f)
	}
	n := &Font{Name: f.Name, H: f.H, Wide: true, Colored: f.Colored, Space: max(1, (f.Space*sx+1)/2), Gap: (f.Gap*sx + 1) / 2}
	n.get = func(r rune) *Glyph {
		g := f.Glyph(r)
		if g == nil {
			return nil
		}
		w := &Glyph{W: g.W * sx, H: g.H, Adv: g.Adv * sx, OffX: g.OffX * sx, Pix: make([]int8, g.W*sx*g.H)}
		for y := 0; y < g.H; y++ {
			for x := 0; x < w.W; x++ {
				w.Pix[y*w.W+x] = g.Pix[y*g.W+x/sx]
			}
		}
		return halveGlyph(w)
	}
	return n
}

// MWidth: the width of a wide letter of the font (M), for choosing between
// wide pixels and halving.
func (f *Font) MWidth() int {
	if g := f.Glyph('M'); g != nil {
		return g.W
	}
	return f.H / 2
}

// Stretch returns the font with every pixel becoming one wide pixel.
func Stretch(f *Font) *Font {
	n := *f
	n.Wide = true
	n.cache = nil
	return &n
}

func halveGlyph(g *Glyph) *Glyph {
	type cand struct {
		g     *Glyph
		score int
	}
	var best *cand
	origParts, origHoles := components(g, true), components(g, false)
	for phase := 0; phase < 2; phase++ {
		for rule := 0; rule < 3; rule++ {
			h := halveWith(g, phase, rule)
			up := upsample(h, phase, g.W)
			score := 0
			for i := range g.Pix {
				if (g.Pix[i] >= 0) != (up[i] >= 0) {
					score++
				}
			}
			score += 6 * abs(components(h, true)-origParts)
			score += 6 * abs(components(h, false)-origHoles)
			if best == nil || score < best.score {
				best = &cand{h, score}
			}
		}
	}
	return best.g
}

// halveWith halves the width. phase moves the column pairs by one; rule 0
// sets a wide pixel when any of the two is set, rule 1 only when both are
// set or the single pixel is a stroke of its own (its outer neighbor is
// empty), rule 2 prefers the left pixel of a pair.
func halveWith(g *Glyph, phase, rule int) *Glyph {
	w := (g.W + phase + 1) / 2
	n := newGlyph(w, g.H)
	n.Adv = max(1, (g.Adv+1)/2)
	n.OffX = (g.OffX - phase) / 2
	for y := 0; y < g.H; y++ {
		for x := 0; x < w; x++ {
			ax, bx := 2*x-phase, 2*x+1-phase
			a, b := g.at(ax, y), g.at(bx, y)
			var v int8 = -1
			switch {
			case a >= 0 && b >= 0:
				v = a
			case a < 0 && b < 0:
			case rule == 0:
				v = max(a, b)
			case rule == 1:
				if a >= 0 && g.at(ax-1, y) < 0 {
					v = a
				}
				if b >= 0 && g.at(bx+1, y) < 0 {
					v = b
				}
			case rule == 2:
				if a >= 0 {
					v = a
				} else if g.at(bx+1, y) < 0 {
					v = b
				}
			}
			n.Pix[y*w+x] = v
		}
	}
	return n
}

func upsample(h *Glyph, phase, w int) []int8 {
	out := make([]int8, w*h.H)
	for y := 0; y < h.H; y++ {
		for x := 0; x < w; x++ {
			out[y*w+x] = h.at((x+phase)/2, y)
		}
	}
	return out
}

// components counts the ink parts (ink) or the enclosed holes (!ink).
func components(g *Glyph, ink bool) int {
	w, h := g.W+2, g.H+2 // a frame of empty pixels around
	seen := make([]bool, w*h)
	is := func(x, y int) bool {
		v := g.at(x-1, y-1)
		return (v >= 0) == ink
	}
	n := 0
	var stack [][2]int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if seen[y*w+x] || !is(x, y) {
				continue
			}
			n++
			stack = append(stack[:0], [2]int{x, y})
			seen[y*w+x] = true
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if !ink && dx != 0 && dy != 0 {
							continue // holes: 4-neighbors
						}
						qx, qy := p[0]+dx, p[1]+dy
						if qx < 0 || qy < 0 || qx >= w || qy >= h || seen[qy*w+qx] || !is(qx, qy) {
							continue
						}
						seen[qy*w+qx] = true
						stack = append(stack, [2]int{qx, qy})
					}
				}
			}
		}
	}
	if !ink {
		n-- // the outside
	}
	return n
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
