package app

import (
	"fmt"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Paint modes (1.2): stencil, pixel-perfect, wrap, cycle draw, cell repair -------

// PaintSettings are saved with the settings.
type PaintSettings struct {
	Stencil      bool     `json:"stencil"`
	Locked       [16]bool `json:"locked"` // stencil: these colors are protected
	PixelPerfect bool     `json:"pixelPerfect"`
	Wrap         bool     `json:"wrap"`
	Cycle        bool     `json:"cycle"`
	Antialias    bool     `json:"antialias"`
	CycleRamp    int      `json:"cycleRamp"`
	CycleStep    int      `json:"cycleStep"` // brush dabs per color
	CyclePing    bool     `json:"cyclePing"`
	MagZoom      int      `json:"magZoom"`
	MagX         int      `json:"magX"`
	MagY         int      `json:"magY"`
}

// paintState is the state of the modes while painting.
type paintState struct {
	cycleN   int
	cycleCol int // color of the current dab (-1 = none)
	pp       []pt
	ppBase   *c64.Picture
}

func (a *App) anyMode() bool {
	p := &a.set.Paint
	return p.Stencil || p.PixelPerfect || p.Wrap || p.Cycle
}

// stencilBlocks: the pixel is protected by the stencil.
func (a *App) stencilBlocks(p *c64.Picture, x, y int) bool {
	s := &a.set.Paint
	if !s.Stencil || x < 0 || y < 0 || x >= picW || y >= c64.H {
		return false
	}
	return s.Locked[p.ColorAt(x, y)&15]
}

// wrapXY: tile mode – what leaves one edge comes in at the other.
func (a *App) wrapXY(x, y int) (int, int) {
	if !a.set.Paint.Wrap {
		return x, y
	}
	return ((x % picW) + picW) % picW, ((y % c64.H) + c64.H) % c64.H
}

// cycleRamp: the colors of cycle draw.
func (a *App) cycleRamp() []uint8 {
	rs := shadeRamps()
	i := clampI(a.set.Paint.CycleRamp, 0, len(rs)-1)
	return rs[i].cols
}

// nextCycle: the color of the next dab in cycle draw.
func (a *App) nextCycle() int {
	r := a.cycleRamp()
	if len(r) == 0 {
		return -1
	}
	step := max(1, a.set.Paint.CycleStep)
	k := a.paint.cycleN / step
	a.paint.cycleN++
	n := len(r)
	if a.set.Paint.CyclePing && n > 1 {
		period := 2*n - 2
		k %= period
		if k >= n {
			k = period - k
		}
		return int(r[k])
	}
	return int(r[k%n])
}

// cycleTool: tools that paint with the cycle colors.
func cycleTool(t int) bool {
	switch t {
	case ToolDraw, ToolDots, ToolLine, ToolCurve, ToolRect, ToolCircle, ToolEllipse, ToolSquare, ToolTriangle, ToolHexagon, ToolStar:
		return true
	}
	return false
}

// --- pixel-perfect freehand -------------------------------------------------------------

// ppActive: a one pixel brush in freehand with pixel-perfect on.
func (a *App) ppActive() bool {
	return a.set.Paint.PixelPerfect && a.tool == ToolDraw && len(a.stamp().Offs) == 1 && !a.symActive()
}

// ppStart begins a pixel-perfect stroke.
func (a *App) ppStart(x, y int) {
	a.paint.pp = []pt{{x, y}}
	if u := a.undos[a.page]; len(u) > 0 {
		a.paint.ppBase = u[len(u)-1]
	}
}

// ppLine paints from the last point to (x, y) without "L" corners: a pixel
// that only joins two diagonal neighbors is taken back.
func (a *App) ppLine(x0, y0, x1, y1, btn int) {
	forLine(x0, y0, x1, y1, func(x, y int) {
		if x == x0 && y == y0 {
			return
		}
		n := pt{x, y}
		pp := a.paint.pp
		if len(pp) >= 2 {
			p0, p1 := pp[len(pp)-2], pp[len(pp)-1]
			if absI(n.X-p0.X) == 1 && absI(n.Y-p0.Y) == 1 && (p1.X == p0.X || p1.Y == p0.Y) && (p1.X == n.X || p1.Y == n.Y) {
				a.ppRestore(p1.X, p1.Y)
				pp = pp[:len(pp)-1]
			}
		}
		a.paint.pp = append(pp, n)
		if len(a.paint.pp) > 8 {
			a.paint.pp = a.paint.pp[len(a.paint.pp)-4:]
		}
		a.dab(a.pic, x, y, btn)
	})
}

// ppRestore puts a pixel back as it was before the stroke.
func (a *App) ppRestore(x, y int) {
	b := a.paint.ppBase
	if b == nil {
		return
	}
	x, y = a.wrapXY(x, y)
	if x < 0 || y < 0 || x >= picW || y >= c64.H {
		return
	}
	p := a.pic
	mode := c64.ConflictMode(a.set.Conflict)
	if p.Layered {
		if c, ok := b.LayerColorAt(b.Active, x, y); ok {
			p.Plot(x, y, c, mode, a.pal)
		} else {
			p.Erase(x, y)
		}
		return
	}
	p.Plot(x, y, b.ColorAt(x, y), mode, a.pal)
}

// --- cell repair ---------------------------------------------------------------------------

// repairCell reduces a cell to the colors the C64 allows: the most used stay,
// the others become the nearest of them. It returns whether it changed.
func (a *App) repairCell(p *c64.Picture, cell int) bool {
	cx, cy := p.CellOrigin(cell)
	cw := p.CellW()
	var cnt [16]int
	for y := cy; y < cy+8; y++ {
		for x := cx; x < cx+cw; x++ {
			cnt[p.ColorAt(x, y)&15]++
		}
	}
	lim, bg := 3, int(p.BG)
	if p.Hires() {
		lim, bg = 2, -1
	}
	used := 0
	for i, v := range cnt {
		if v > 0 && i != bg {
			used++
		}
	}
	if used <= lim {
		return false
	}
	var keep []int
	if bg >= 0 {
		keep = append(keep, bg)
	}
	for len(keep) < lim+boolI(bg >= 0) {
		best := -1
		for i, v := range cnt {
			if v > 0 && !containsInt(keep, i) && (best < 0 || v > cnt[best]) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		keep = append(keep, best)
	}
	changed := false
	for y := cy; y < cy+8; y++ {
		for x := cx; x < cx+cw; x++ {
			c := int(p.ColorAt(x, y) & 15)
			if containsInt(keep, c) {
				continue
			}
			n := a.nearestOf(c, keep)
			p.Plot(x, y, uint8(n), c64.ConflictMode(1), a.pal)
			changed = true
		}
	}
	return changed
}

func boolI(b bool) int {
	if b {
		return 1
	}
	return 0
}

// repairAll repairs every cell of the picture.
func (a *App) repairAll() {
	snap := a.pic.Clone()
	n := 0
	for cell := 0; cell < c64.Cols*c64.Rows; cell++ {
		if a.repairCell(a.pic, cell) {
			n++
		}
	}
	if n > 0 {
		a.pushUndo(snap)
	}
	a.setStatus(fmt.Sprintf("Cell repair: %d cells fixed", n))
}

// --- brush outline -------------------------------------------------------------------------

// outlineBrush adds a one pixel outline in color 1 around the custom brush
// (remove = takes the outer ring away again).
func (a *App) outlineBrush(remove bool) {
	b := a.custom
	if a.brushShape != BrushCustom || b == nil {
		a.setStatus("Pick up a brush first")
		return
	}
	at := func(x, y int) int8 {
		if x < 0 || y < 0 || x >= b.W || y >= b.H {
			return -1
		}
		return b.Pix[y*b.W+x]
	}
	if remove {
		n := b.clone()
		for y := 0; y < b.H; y++ {
			for x := 0; x < b.W; x++ {
				if at(x, y) < 0 {
					continue
				}
				if at(x-1, y) < 0 || at(x+1, y) < 0 || at(x, y-1) < 0 || at(x, y+1) < 0 {
					n.Pix[y*b.W+x] = -1
				}
			}
		}
		a.custom = trimBrush(n)
	} else {
		n := &CustomBrush{W: b.W + 2, H: b.H + 2, Pix: make([]int8, (b.W+2)*(b.H+2))}
		for y := 0; y < n.H; y++ {
			for x := 0; x < n.W; x++ {
				v := at(x-1, y-1)
				if v < 0 {
					for _, d := range [8][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
						if at(x-1+d[0], y-1+d[1]) >= 0 {
							v = int8(a.fg)
							break
						}
					}
				}
				n.Pix[y*n.W+x] = v
			}
		}
		a.custom = n
		a.customOwnColor = true
	}
	a.stampCache = nil
	if remove {
		a.setStatus("Outline removed from the brush")
	} else {
		a.setStatus("Outline in color 1 (" + c64.ColorNames[a.fg&15] + ") added to the brush")
	}
}

// --- the modes dialog ------------------------------------------------------------------------

type modesDialog struct{}

func (d *modesDialog) Title() string          { return "Paint modes" }
func (d *modesDialog) Size(a *App) (int, int) { return 560, 480 }

func (d *modesDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	s := &a.set.Paint
	x, y, w := r.X, r.Y, r.W
	sec := func(t string) {
		u.Header(gfx.Rect{X: x, Y: y, W: w, H: 22}, t)
		y += 28
	}
	note := func(t string) {
		for _, ln := range wrapText(font.UI, t, w) {
			m.Text(font.UI, x, y, ln, th.TextDim)
			y += font.UI.Height + 2
		}
		y += 4
	}
	sec("Stencil")
	s.Stencil = u.Checkbox("md_st", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Stencil on: locked colors are not painted over", s.Stencil)
	y += 26
	sw := min(32, (w-8)/16)
	for i := 0; i < 16; i++ {
		br := gfx.Rect{X: x + i*sw, Y: y, W: sw - 2, H: sw - 2}
		m.Fill(br, a.pal.Colors[i])
		m.Frame(br, th.BtnBorder)
		if s.Locked[i] {
			m.Frame(br.Inset(-1), th.Accent)
			m.Frame(br, 0xFFFFFF)
			lr := gfx.Rect{X: br.X + br.W/2 - 5, Y: br.Y + br.H/2 - 5, W: 10, H: 10}
			m.Fill(lr, 0x000000)
			m.Fill(lr.Inset(2), 0xFFFFFF)
		}
		if c, _ := u.press(fmt.Sprintf("md_lk%d", i), br, 0); c {
			s.Locked[i] = !s.Locked[i]
			s.Stencil = true
		}
		u.Tip(fmt.Sprintf("md_lk%d", i), br, c64.ColorNames[i]+": click to lock / unlock")
	}
	y += sw + 6
	bw := (w - 8) / 3
	if u.Button("md_none", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Unlock all") {
		s.Locked = [16]bool{}
	}
	if u.Button("md_inv", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Invert") {
		for i := range s.Locked {
			s.Locked[i] = !s.Locked[i]
		}
	}
	if u.Button("md_used", gfx.Rect{X: x + 2*(bw+4), Y: y, W: bw, H: 22}, "Lock all but BG") {
		for i := range s.Locked {
			s.Locked[i] = uint8(i) != a.pic.BG
		}
		s.Stencil = true
	}
	y += 30
	sec("Freehand")
	s.PixelPerfect = u.Checkbox("md_pp", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Pixel-perfect lines (1 pixel brush, no double corners)", s.PixelPerfect)
	y += 26
	s.Wrap = u.Checkbox("md_wrap", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Tile mode: paint wraps around the picture edges", s.Wrap)
	y += 26
	note("Tile mode helps to paint seamless patterns and backgrounds.")
	sec("Cycle draw")
	s.Cycle = u.Checkbox("md_cy", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Cycle draw: the color steps through a ramp while painting", s.Cycle)
	y += 26
	rs := shadeRamps()
	s.CycleRamp = clampI(s.CycleRamp, 0, len(rs)-1)
	m.Text(font.UI, x, y+4, "Ramp", th.Text)
	if i, ch := selector(a, "md_cr", gfx.Rect{X: x + 70, Y: y, W: w - 70, H: 22}, s.CycleRamp, len(rs), func(i int) string { return rs[i].name }); ch {
		s.CycleRamp = i
		s.Cycle = true
	}
	y += 26
	rc := rs[s.CycleRamp].cols
	cw := (w - 70) / max(1, len(rc))
	for i, c := range rc {
		m.Fill(gfx.Rect{X: x + 70 + i*cw, Y: y, W: cw - 1, H: 12}, a.pal.Colors[c])
	}
	y += 18
	s.CycleStep = clampI(s.CycleStep, 1, 32)
	m.Text(font.UI, x, y+4, "Dabs per color", th.Text)
	s.CycleStep = u.Spinner("md_cs", gfx.Rect{X: x + 120, Y: y, W: 140, H: 22}, s.CycleStep, 1, 32, 1, "")
	s.CyclePing = u.Checkbox("md_cp", gfx.Rect{X: x + 280, Y: y, W: w - 280, H: 22}, "Back and forth", s.CyclePing)
	y += 32
	if u.Button("md_ok", gfx.Rect{X: r.Right() - 120, Y: r.Bottom() - 28, W: 120, H: 28}, "Close") {
		a.saveSettings()
		a.closeModal(false)
	}
}

// panelModes: a short line in the side panel while a mode is on.
func (a *App) panelModes(x, y, w int) int {
	if !a.anyMode() {
		return y
	}
	u := &a.ui
	s := &a.set.Paint
	u.Header(gfx.Rect{X: x - 10, Y: y, W: w + 22, H: 24}, "Paint modes")
	y += 30
	row := func(id, label string, on *bool) {
		*on = u.Checkbox(id, gfx.Rect{X: x, Y: y, W: w, H: 22}, label, *on)
		y += 24
	}
	if s.Stencil {
		row("pm_st", "Stencil", &s.Stencil)
	}
	if s.PixelPerfect {
		row("pm_pp", "Pixel-perfect", &s.PixelPerfect)
	}
	if s.Wrap {
		row("pm_wr", "Tile mode (wrap)", &s.Wrap)
	}
	if s.Cycle {
		row("pm_cy", "Cycle draw", &s.Cycle)
	}
	if u.Button("pm_more", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Paint modes …") {
		a.later(func() { a.modal = &modesDialog{} })
	}
	return y + 32
}

// repairAt repairs the cells under the brush.
func (a *App) repairAt(x, y int) {
	done := map[int]bool{}
	for _, o := range a.stamp().Offs {
		px, py := a.wrapXY(x+o.X, y+o.Y)
		if px < 0 || py < 0 || px >= picW || py >= c64.H {
			continue
		}
		cell := a.pic.Cell(px, py)
		if !done[cell] {
			done[cell] = true
			if a.repairCell(a.pic, cell) {
				a.flash[cell] = a.now
				a.needAnim = true
			}
		}
	}
}
