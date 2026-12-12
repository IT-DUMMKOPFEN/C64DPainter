package app

import (
	"math"

	"c64dpainter/internal/c64"
)

// --- Antialias (1.2) ---------------------------------------------------------------------------
//
// The tool draws its hard pixels as always. Then the pixels just outside get a coverage from the ideal
// shape (line, circle, polygon …) and a C64 color between the drawing color and the color that was there
// before, chosen from the 16 colors so that no new color clash appears. Everything is measured in screen
// units (a multicolor pixel is asp units wide and 1 high).

type aaState struct {
	on     bool
	bg     *c64.Picture // the picture before the stroke
	col    uint8
	rx, ry float64   // half size of the pen in screen units
	cov    []float32 // coverage per pixel
	wrote  []uint8   // color written by antialias + 1 (0 = nothing)
	list   []int32   // pixels with coverage
}

type aaSaved struct {
	cov   map[int32]float32
	wrote map[int32]uint8
}

// aaTool: the tools with the Antialias option.
func aaTool(t int) bool {
	switch t {
	case ToolDots, ToolDraw, ToolLine, ToolCurve, ToolCircle, ToolCircleF, ToolEllipse, ToolEllipseF,
		ToolTriangle, ToolTriangleF, ToolHexagon, ToolHexagonF, ToolStar, ToolStarF:
		return true
	}
	return false
}

// aaUsable: antialias works for the current tool and brush.
func (a *App) aaUsable() bool {
	if !a.set.Paint.Antialias || !aaTool(a.tool) || a.pattern > 0 {
		return false
	}
	if a.brushShape == BrushCustom && a.custom != nil && a.customOwnColor {
		return false
	}
	return true
}

// aaBegin starts antialiasing on top of bg (nothing happens if the option is off).
func (a *App) aaBegin(bg *c64.Picture, btn int) {
	s := &a.aa
	s.on = false
	if !a.aaUsable() || bg == nil {
		return
	}
	n := picW * c64.H
	if len(s.cov) != n {
		s.cov, s.wrote, s.list = make([]float32, n), make([]uint8, n), nil
	}
	for _, i := range s.list {
		s.cov[i], s.wrote[i] = 0, 0
	}
	s.list = s.list[:0]
	s.on, s.bg, s.col = true, bg, a.colorFor(btn)
	if a.set.Paint.Cycle && btn == 0 && a.paint.cycleCol >= 0 {
		s.col = uint8(a.paint.cycleCol)
	}
	st := a.stamp()
	s.rx, s.ry = float64(st.W)*float64(asp)/2, float64(st.H)/2
}

func (a *App) aaEnd() { a.aa.on = false; a.aa.bg = nil }

// aaSave / aaRestore keep the state for previews that are drawn again (Ctrl straight lines).
func (a *App) aaSave() *aaSaved {
	s := &a.aa
	if !s.on {
		return nil
	}
	v := &aaSaved{cov: map[int32]float32{}, wrote: map[int32]uint8{}}
	for _, i := range s.list {
		v.cov[i], v.wrote[i] = s.cov[i], s.wrote[i]
	}
	return v
}

func (a *App) aaRestore(v *aaSaved) {
	s := &a.aa
	if !s.on || v == nil {
		return
	}
	for _, i := range s.list {
		s.cov[i], s.wrote[i] = 0, 0
	}
	s.list = s.list[:0]
	for i, c := range v.cov {
		s.cov[i], s.wrote[i] = c, v.wrote[i]
		s.list = append(s.list, i)
	}
}

// pixel centre in screen units
func aaCenter(x, y int) (float64, float64) {
	ap := float64(asp)
	return float64(x)*ap + ap/2, float64(y) + 0.5
}

// aaAccum adds the coverage of a shape. sdf gives the signed distance (screen units, negative inside)
// and the outward normal; pen adds the half size of the brush along the normal.
func (a *App) aaAccum(x0, y0, x1, y1 int, pen bool, sdf func(X, Y float64) (d, nx, ny float64)) {
	s := &a.aa
	if !s.on {
		return
	}
	x0, y0 = max(x0, 0), max(y0, 0)
	x1, y1 = min(x1, picW-1), min(y1, c64.H-1)
	ap := float64(asp)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			X, Y := aaCenter(x, y)
			d, nx, ny := sdf(X, Y)
			if pen {
				d -= math.Hypot(nx*s.rx, ny*s.ry)
			}
			fw := math.Abs(nx)*ap + math.Abs(ny)
			if fw <= 0 {
				fw = 1
			}
			c := 0.5 - d/fw
			if c <= 0.02 {
				continue
			}
			if c > 1 {
				c = 1
			}
			a.aaAdd(x, y, float32(c))
			if a.symActive() {
				for _, q := range a.symMirrors(x, y) {
					a.aaAdd(q.X, q.Y, float32(c))
				}
			}
		}
	}
}

func (a *App) aaAdd(x, y int, c float32) {
	s := &a.aa
	x, y = a.wrapXY(x, y)
	if x < 0 || y < 0 || x >= picW || y >= c64.H {
		return
	}
	i := int32(y*picW + x)
	if s.cov[i] == 0 && s.wrote[i] == 0 {
		s.list = append(s.list, i)
	}
	if c > s.cov[i] {
		s.cov[i] = c
	}
}

// --- shapes ----------------------------------------------------------------------------------

// segment distance in screen units
func aaSegDist(X, Y, ax, ay, bx, by float64) (d, nx, ny float64) {
	dx, dy := bx-ax, by-ay
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = math.Max(0, math.Min(1, ((X-ax)*dx+(Y-ay)*dy)/l))
	}
	px, py := X-(ax+t*dx), Y-(ay+t*dy)
	d = math.Hypot(px, py)
	if d > 1e-9 {
		return d, px / d, py / d
	}
	// on the line: normal across it
	if l := math.Hypot(dx, dy); l > 0 {
		return 0, -dy / l, dx / l
	}
	return 0, 0, 1
}

// aaSeg: a brush stroke from pixel (x0, y0) to (x1, y1) (one pixel for a dab).
func (a *App) aaSeg(x0, y0, x1, y1 int) {
	s := &a.aa
	if !s.on {
		return
	}
	ax, ay := aaCenter(x0, y0)
	bx, by := aaCenter(x1, y1)
	mx := int(math.Ceil(s.rx/float64(asp))) + 2
	my := int(math.Ceil(s.ry)) + 2
	a.aaAccum(min(x0, x1)-mx, min(y0, y1)-my, max(x0, x1)+mx, max(y0, y1)+my, true, func(X, Y float64) (float64, float64, float64) {
		return aaSegDist(X, Y, ax, ay, bx, by)
	})
}

// aaEllipse: the ellipse tool around pixel (cx, cy) with the radii of App.ellipse.
func (a *App) aaEllipse(cx, cy int, ex, ey float64, filled bool) {
	s := &a.aa
	if !s.on {
		return
	}
	ap := float64(asp)
	ox, oy := aaCenter(cx, cy)
	A, B := ex*ap, ey
	if !filled {
		// the outline pixels lie half a pixel inside
		A, B = math.Max(A-ap/2, 0.01), math.Max(B-0.5, 0.01)
	}
	sdf := func(X, Y float64) (float64, float64, float64) {
		u, v := X-ox, Y-oy
		k := math.Sqrt(u*u/(A*A) + v*v/(B*B))
		d, nx, ny := -math.Min(A, B), 0.0, 1.0
		if k > 1e-9 {
			gx, gy := u/(A*A*k), v/(B*B*k)
			g := math.Hypot(gx, gy)
			d, nx, ny = (k-1)/g, gx/g, gy/g
		}
		if !filled && d < 0 {
			d, nx, ny = -d, -nx, -ny
		}
		return d, nx, ny
	}
	mx := int(ex) + int(math.Ceil(s.rx/ap)) + 3
	my := int(ey) + int(math.Ceil(s.ry)) + 3
	a.aaAccum(cx-mx, cy-my, cx+mx, cy+my, !filled, sdf)
}

// aaPolygon: a polygon in screen units, filled or as outline between the pixels of its corners.
func (a *App) aaPolygon(v []fpt, filled bool) {
	s := &a.aa
	if !s.on || len(v) < 3 {
		return
	}
	if !filled {
		for i := range v {
			x0, y0 := toPixel(v[i])
			x1, y1 := toPixel(v[(i+1)%len(v)])
			a.aaSeg(x0, y0, x1, y1)
		}
		return
	}
	minX, minY, maxX, maxY := v[0].x, v[0].y, v[0].x, v[0].y
	for _, p := range v {
		minX, maxX = math.Min(minX, p.x), math.Max(maxX, p.x)
		minY, maxY = math.Min(minY, p.y), math.Max(maxY, p.y)
	}
	ap := float64(asp)
	a.aaAccum(int(minX/ap)-2, int(minY)-2, int(maxX/ap)+2, int(maxY)+2, false, func(X, Y float64) (float64, float64, float64) {
		best, bnx, bny := math.Inf(1), 0.0, 1.0
		inside := false
		for i := range v {
			p, q := v[i], v[(i+1)%len(v)]
			if (p.y <= Y && q.y > Y) || (q.y <= Y && p.y > Y) {
				if X < p.x+(Y-p.y)*(q.x-p.x)/(q.y-p.y) {
					inside = !inside
				}
			}
			if d, nx, ny := aaSegDist(X, Y, p.x, p.y, q.x, q.y); d < best {
				best, bnx, bny = d, nx, ny
			}
		}
		if inside {
			return -best, -bnx, -bny
		}
		return best, bnx, bny
	})
}

// --- colors ----------------------------------------------------------------------------------

// aaApply gives every pixel with coverage the fitting in-between color.
func (a *App) aaApply() {
	s := &a.aa
	if !s.on {
		return
	}
	p := a.pic
	a.noSym = true
	defer func() { a.noSym = false }()
	for _, i := range s.list {
		x, y := int(i)%picW, int(i)/picW
		cur := p.ColorAt(x, y)
		if s.wrote[i] != 0 {
			if cur != s.wrote[i]-1 {
				continue // painted by the tool since
			}
		} else if cur != s.bg.ColorAt(x, y) {
			continue // a hard pixel of the tool
		}
		bg := s.bg.ColorAt(x, y)
		if a.stencilBlocks(s.bg, x, y) {
			continue
		}
		c := a.aaColor(p, x, y, bg, s.col, float64(s.cov[i]))
		if c != cur {
			p.Plot(x, y, c, c64.ConflictBlock, a.pal)
		}
		s.wrote[i] = p.ColorAt(x, y) + 1
	}
}

// aaColor: the C64 color closest to the mix of fg (share cov) and bg that fits into the cell.
func (a *App) aaColor(p *c64.Picture, x, y int, bg, fg uint8, cov float64) uint8 {
	if bg == fg || cov <= 0 {
		return bg
	}
	rgb := func(c uint8) (float64, float64, float64) {
		v := a.pal.Colors[c&15]
		return float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)
	}
	br, bgg, bb := rgb(bg)
	fr, fg2, fb := rgb(fg)
	tr, tg, tb := br+(fr-br)*cov, bgg+(fg2-bgg)*cov, bb+(fb-bb)*cov
	dist := func(r1, g1, b1, r2, g2, b2 float64) float64 {
		return float64(c64.ColorDist(int(r1), int(g1), int(b1), int(r2), int(g2), int(b2)))
	}
	sr, sg, sb := fr-br, fg2-bgg, fb-bb
	sl := sr*sr + sg*sg + sb*sb
	best, bd := bg, math.Inf(1)
	for k := uint8(0); k < 16; k++ {
		r, g, b := rgb(k)
		d := dist(tr, tg, tb, r, g, b)
		if k != bg && k != fg {
			// in-between colors must lie on the way from bg to fg
			t := ((r-br)*sr + (g-bgg)*sg + (b-bb)*sb) / sl
			if t <= 0.05 || t >= 0.95 {
				continue
			}
			t = math.Max(0, math.Min(1, t))
			d += dist(br+sr*t, bgg+sg*t, bb+sb*t, r, g, b)
		}
		if d < bd && (k == bg || p.Fits(x, y, k)) {
			best, bd = k, d
		}
	}
	return best
}
