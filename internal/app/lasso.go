package app

import (
	"fmt"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/gfx"
)

// --- Lasso and magic wand (1.2) --------------------------------------------------------
//
// Both make a mask over the selected rectangle. Lifting, copying, deleting
// and "as brush" only take the pixels inside the mask.

// inMask: the picture pixel is part of the selection.
func (a *App) inMask(x, y int) bool {
	s := &a.sel
	if s.mask == nil {
		return true
	}
	x0, y0, x1, y1 := a.selRect()
	if x < x0 || y < y0 || x > x1 || y > y1 {
		return false
	}
	return s.mask[(y-y0)*(x1-x0+1)+x-x0]
}

// maskBrush makes the pixels outside the mask transparent.
func (a *App) maskBrush(b *CustomBrush) *CustomBrush {
	if a.sel.mask == nil || b == nil {
		return b
	}
	x0, y0, _, _ := a.selRect()
	for y := 0; y < b.H; y++ {
		for x := 0; x < b.W; x++ {
			if !a.inMask(x0+x, y0+y) {
				b.Pix[y*b.W+x] = -1
			}
		}
	}
	return b
}

// setMask sets the selection from a full picture mask (cropped to its box).
func (a *App) setMask(full []bool) bool {
	s := &a.sel
	x0, y0, x1, y1 := picW, c64.H, -1, -1
	for y := 0; y < c64.H; y++ {
		for x := 0; x < picW; x++ {
			if full[y*picW+x] {
				x0, y0 = min(x0, x), min(y0, y)
				x1, y1 = max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		s.state, s.mask = selNone, nil
		return false
	}
	s.x0, s.y0, s.x1, s.y1 = x0, y0, x1, y1
	w := x1 - x0 + 1
	s.mask = make([]bool, w*(y1-y0+1))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			s.mask[(y-y0)*w+x-x0] = full[y*picW+x]
		}
	}
	s.state = selSelected
	return true
}

// lassoDone closes the lasso and fills it (even-odd rule, plus its outline).
func (a *App) lassoDone() {
	s := &a.sel
	pts := s.lasso
	s.lasso = nil
	if len(pts) < 3 {
		s.state = selNone
		return
	}
	full := make([]bool, picW*c64.H)
	n := len(pts)
	for y := 0; y < c64.H; y++ {
		fy := float64(y) + 0.5
		var xs []float64
		for i := 0; i < n; i++ {
			p, q := pts[i], pts[(i+1)%n]
			py, qy := float64(p.Y)+0.5, float64(q.Y)+0.5
			if (py <= fy) != (qy <= fy) {
				t := (fy - py) / (qy - py)
				xs = append(xs, float64(p.X)+0.5+t*float64(q.X-p.X))
			}
		}
		for i := 1; i < len(xs); i++ { // insertion sort, few crossings
			for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
				xs[j], xs[j-1] = xs[j-1], xs[j]
			}
		}
		for i := 0; i+1 < len(xs); i += 2 {
			for x := max(0, int(xs[i])); x < min(picW, int(xs[i+1]+0.5)); x++ {
				if float64(x)+0.5 >= xs[i] && float64(x)+0.5 <= xs[i+1] {
					full[y*picW+x] = true
				}
			}
		}
	}
	for i := 0; i < n; i++ {
		p, q := pts[i], pts[(i+1)%n]
		forLine(p.X, p.Y, q.X, q.Y, func(x, y int) {
			if x >= 0 && y >= 0 && x < picW && y < c64.H {
				full[y*picW+x] = true
			}
		})
	}
	if a.setMask(full) {
		a.setStatus(fmt.Sprintf("Lasso: %d pixels selected", a.maskCount()))
	}
}

// magicWand selects the area of one color under (x, y); all = every pixel
// of that color in the picture.
func (a *App) magicWand(x, y int, all bool) {
	p := a.pic
	c := p.ColorAt(x, y)
	full := make([]bool, picW*c64.H)
	if all {
		for yy := 0; yy < c64.H; yy++ {
			for xx := 0; xx < picW; xx++ {
				full[yy*picW+xx] = p.ColorAt(xx, yy) == c
			}
		}
	} else {
		stack := []pt{{x, y}}
		for len(stack) > 0 {
			q := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if q.X < 0 || q.Y < 0 || q.X >= picW || q.Y >= c64.H || full[q.Y*picW+q.X] || p.ColorAt(q.X, q.Y) != c {
				continue
			}
			full[q.Y*picW+q.X] = true
			stack = append(stack, pt{q.X + 1, q.Y}, pt{q.X - 1, q.Y}, pt{q.X, q.Y + 1}, pt{q.X, q.Y - 1})
		}
	}
	if a.setMask(full) {
		a.setStatus(fmt.Sprintf("Magic wand: %d pixels of %s selected", a.maskCount(), c64.ColorNames[c&15]))
	}
}

func (a *App) maskCount() int {
	n := 0
	for _, v := range a.sel.mask {
		if v {
			n++
		}
	}
	return n
}

// drawMaskOutline draws marching ants around the mask or along the lasso.
func (a *App) drawMaskOutline() {
	s := &a.sel
	m := a.img
	z := a.zoom
	phase := int(a.now / 80)
	a.needAnim = true
	ant := func(sx, sy, k int) {
		c := uint32(0xFFFFFF)
		if (k+phase)%8 < 4 {
			c = 0x000000
		}
		m.Set(sx, sy, c)
	}
	if s.dragMode == 6 && len(s.lasso) > 0 {
		k := 0
		for i := 1; i < len(s.lasso); i++ {
			p, q := s.lasso[i-1], s.lasso[i]
			ax, ay := a.picToScreen(p.X, p.Y)
			bx, by := a.picToScreen(q.X, q.Y)
			hz := asp * z / 2
			forLine(ax+hz, ay+z/2, bx+hz, by+z/2, func(x, y int) {
				ant(x, y, k)
				k++
			})
		}
		return
	}
	x0, y0, x1, y1 := a.selRect()
	pw := asp * z
	k := 0
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if !a.inMask(x, y) {
				continue
			}
			sx, sy := a.picToScreen(x, y)
			r := gfx.Rect{X: sx, Y: sy, W: pw, H: z}
			if !a.inMask(x, y-1) || y == y0 {
				for i := 0; i < r.W; i++ {
					ant(r.X+i, r.Y, k+i)
				}
			}
			if !a.inMask(x, y+1) || y == y1 {
				for i := 0; i < r.W; i++ {
					ant(r.X+i, r.Bottom()-1, k+i)
				}
			}
			if !a.inMask(x-1, y) || x == x0 {
				for i := 0; i < r.H; i++ {
					ant(r.X, r.Y+i, k+i)
				}
			}
			if !a.inMask(x+1, y) || x == x1 {
				for i := 0; i < r.H; i++ {
					ant(r.Right()-1, r.Y+i, k+i)
				}
			}
			k++
		}
	}
}
