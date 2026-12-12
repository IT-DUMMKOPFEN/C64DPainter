package app

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/gfx"
)

// --- Color cycling editor (1.2) ---------------------------------------------------------
//
// The color cycling app of IT-DUMMKOPFEN inside the paint program: mark
// areas of a multicolor picture, give them a color chain or steps (blink,
// flicker …), watch them move and export a C64 program. The core lives in
// c64/cycling.go.

const (
	ctLasso = iota
	ctRect
	ctWand
	ctCells
	ctBrush
	ctEraser
	ctCount
)

var ctNames = [ctCount]string{"Lasso", "Rectangle", "Magic wand", "Cells", "Mask brush", "Eraser"}
var ctTips = [ctCount]string{
	"Draw around an area (a click marks one pixel) · Alt removes",
	"Drag a rectangle · Alt removes",
	"Click: the area of the animated colors (or of one color) · Alt removes",
	"Mark whole 4 × 8 cells · Alt removes",
	"Paint the mask · Alt removes",
	"Erase the mask",
}

type cycSnap struct {
	img     c64.CycleImage
	regions []c64.CycleRegion
	masks   [][]byte
	sel     int
}

type cycEditor struct {
	open       bool
	p          *c64.CycleProject
	sel        int
	undo, redo []cycSnap
	tool       int
	brush      int
	cellsMode  bool
	// view
	canvas gfx.Rect
	z      int
	hx, hy int
	// dragging
	drag     int // 0 none, 1 lasso, 2 rect, 3 paint, 4 cells
	pts      [][2]float64
	sub      bool
	sx, sy   int
	lu, lv   float64
	lx, ly   int
	dragSnap *cycSnap
	// analysis and program (made again when ver changes)
	ver, anVer, genVer int
	an                 *c64.CycleAnalysis
	gen                *c64.CycleProgram
	genErr             string
	meas               c64.CycleMeasure
	// preview
	playing                          bool
	t0                               int64
	f0, frame                        int
	showOrig, masks, conflicts, grid bool
	path                             string
	dirty                            bool
	chainPreset, stepPreset          int
}

func (a *App) openCycling() {
	a.commitOrCancelForHistory()
	a.menuOpen = -1
	if a.cyc == nil {
		a.cyc = &cycEditor{brush: 4, masks: true, conflicts: true, sel: -1}
	}
	e := a.cyc
	if e.p == nil {
		if a.pic.Mode != c64.ModeMulti {
			a.host.Info(AppName, "Color cycling works with multicolor pictures. Switch the picture to multicolor (File → New, or import as multicolor) – or load a Koala picture in the color cycling window.")
		}
		a.cycTakePicture(false)
	}
	e.open = true
	a.setStatus("Color cycling")
}

func (a *App) closeCycling() {
	a.cyc.open = false
	a.cyc.playing = false
	a.modal = nil
	a.setStatus("Back to the picture")
}

// cycTakePicture starts a project with the paint program's picture (keeps
// the regions when there are some).
func (a *App) cycTakePicture(keep bool) {
	e := a.cyc
	var img c64.CycleImage
	if a.pic.Mode == c64.ModeMulti {
		img = c64.CycleImageFrom(a.pic)
	} else {
		img.BG = 0
	}
	if keep && e.p != nil {
		e.push()
		e.p.Image, e.p.Original = img, img
	} else {
		name := strings.TrimSuffix(filepath.Base(a.filePath[a.page]), filepath.Ext(a.filePath[a.page]))
		if name == "" || name == "." {
			name = "picture"
		}
		e.p = &c64.CycleProject{Name: name, Image: img, Original: img, Border: -1, Compress: true, Video: "PAL"}
		e.sel = -1
		e.undo, e.redo = nil, nil
	}
	e.changed()
}

func (e *cycEditor) changed() {
	e.ver++
	e.dirty = true
}

func (e *cycEditor) cur() *c64.CycleRegion {
	if e.p == nil || e.sel < 0 || e.sel >= len(e.p.Regions) {
		return nil
	}
	return e.p.Regions[e.sel]
}

func (e *cycEditor) snap() cycSnap {
	s := cycSnap{img: e.p.Image, sel: e.sel}
	for _, r := range e.p.Regions {
		c := *r
		c.Chain = append([]int(nil), r.Chain...)
		c.Colors = append([]int(nil), r.Colors...)
		c.Steps = nil
		for _, st := range r.Steps {
			c.Steps = append(c.Steps, c64.CycleStep{Frames: st.Frames, Targets: append([]int(nil), st.Targets...)})
		}
		s.regions = append(s.regions, c)
		s.masks = append(s.masks, append([]byte(nil), r.Mask...))
	}
	return s
}

func (e *cycEditor) restore(s cycSnap) {
	e.p.Image = s.img
	e.p.Regions = nil
	for i := range s.regions {
		r := s.regions[i]
		r.Mask = append([]byte(nil), s.masks[i]...)
		e.p.Regions = append(e.p.Regions, &r)
	}
	e.sel = s.sel
	e.changed()
}

func (e *cycEditor) push() {
	e.undo = append(e.undo, e.snap())
	if len(e.undo) > 60 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
}

func (e *cycEditor) doUndo() {
	if n := len(e.undo); n > 0 {
		e.redo = append(e.redo, e.snap())
		e.restore(e.undo[n-1])
		e.undo = e.undo[:n-1]
	}
}

func (e *cycEditor) doRedo() {
	if n := len(e.redo); n > 0 {
		e.undo = append(e.undo, e.snap())
		e.restore(e.redo[n-1])
		e.redo = e.redo[:n-1]
	}
}

// addRegion adds a region (with a chain preset or without).
func (e *cycEditor) addRegion(p *c64.CyclePreset) {
	if len(e.p.Regions) >= c64.MaxCycleRegions {
		return
	}
	e.push()
	r := c64.NewCycleRegion(len(e.p.Regions), p)
	e.p.Regions = append(e.p.Regions, r)
	e.sel = len(e.p.Regions) - 1
	e.changed()
}

func (e *cycEditor) deleteRegion() {
	if e.cur() == nil {
		return
	}
	e.push()
	e.p.Regions = append(e.p.Regions[:e.sel], e.p.Regions[e.sel+1:]...)
	e.sel = min(e.sel, len(e.p.Regions)-1)
	e.changed()
}

// ensureRegion gives the mask tools a region to work on.
func (e *cycEditor) ensureRegion() *c64.CycleRegion {
	if e.cur() == nil {
		if len(e.p.Regions) == 0 {
			e.addRegion(nil)
		} else {
			e.sel = 0
		}
	}
	return e.cur()
}

// update makes the analysis and the program again after changes.
func (a *App) cycUpdate() {
	e := a.cyc
	if e.an == nil || e.anVer != e.ver {
		e.an = e.p.Analyze()
		e.anVer = e.ver
	}
	if e.drag == 0 && e.genVer != e.ver {
		e.genVer = e.ver
		g, err := e.p.Generate(c64.CycleGenOptions{BaseName: e.p.Name, Lang: a.asmLang(), Generator: AppName + " " + AppVersion})
		e.gen, e.genErr = g, ""
		if err != nil {
			e.gen, e.genErr = nil, err.Error()
		} else if m, err := g.Measure(len(e.p.Regions), e.p.Video); err == nil {
			e.meas = m
		}
	}
}

// asmLang: the language of exported sources.
func (a *App) asmLang() string {
	if a.set.Lang == "de" {
		return "de"
	}
	return "en"
}

func (e *cycEditor) hz() int {
	if e.p.Video == "NTSC" {
		return 60
	}
	return 50
}

// --- frame --------------------------------------------------------------------------------

func (a *App) cycFrame() {
	e := a.cyc
	a.edBegin(a.cycKeys)
	if !e.open {
		return
	}
	a.cycUpdate()
	if e.playing {
		e.frame = e.f0 + int((a.now-e.t0)*int64(e.hz())/1000)
		a.needAnim = true
	}
	L := a.edLayout()
	a.edCanvasBack(L.area)
	area := L.area.Inset(12)
	e.z = max(1, min(area.W/320, area.H/200))
	e.canvas = gfx.Rect{X: area.X + (area.W-320*e.z)/2, Y: area.Y + (area.H-200*e.z)/2, W: 320 * e.z, H: 200 * e.z}
	a.cycCanvasInput()
	a.cycUpdate()
	a.cycDrawCanvas()
	a.edPanel("cyc.left", L.left, true, a.cycLeft)
	a.edPanel("cyc.right", L.right, false, a.cycRight)
	a.edTools(L.tools, a.cycToolBtns(), nil)
	left := ctNames[e.tool] + ": " + ctTips[e.tool]
	if a.status != "" && a.now-a.statusTime < 5000 {
		left = a.status
	}
	mid := ""
	if e.hx >= 0 {
		cell := (e.hy>>3)*40 + e.hx>>2
		bits := e.p.Image.Bits(e.hx, e.hy)
		c := e.p.Image.SlotColor(cell, bits)
		src := []string{"$D021", "screen hi", "screen lo", "color RAM"}[bits]
		mid = fmt.Sprintf("x %3d y %3d  cell %d,%d  %s (%s)", e.hx, e.hy, cell%40, cell/40, c64.ColorNames[c], src)
		if e.an != nil && bits > 0 {
			if r := e.an.Claims[cell*4+bits]; r >= 0 && int(r) < len(e.p.Regions) {
				mid += " → " + e.p.Regions[r].Name
			}
		}
	}
	a.edStatus(L.status, left, mid, fmt.Sprintf("%d regions  ·  frame %d  ·  %s", len(e.p.Regions), e.frame, e.p.Video))
	a.edMenus("Color cycling", "cycling", a.cycMenus(), "Close color cycling", a.closeCycling)
	a.edEnd()
}

func (a *App) cycKeys() {
	e := a.cyc
	for _, k := range a.in.Keys {
		m := k.Mods
		switch {
		case m.Ctrl && k.Key == 'Z' && !m.Shift:
			e.doUndo()
		case m.Ctrl && (k.Key == 'Y' || (k.Key == 'Z' && m.Shift)):
			e.doRedo()
		case m.Ctrl && k.Key == 'S':
			a.later(a.cycSaveProject)
		case m.Ctrl && k.Key == 'O':
			a.later(a.cycOpenProject)
		case k.Key == KeySpace:
			a.cycTogglePlay()
		case k.Key == KeyF1:
			a.openHelp("cycling")
		case k.Key == KeyEsc:
			e.drag = 0
		}
	}
	for _, c := range a.in.Chars {
		if c >= '1' && c <= '6' {
			e.tool = int(c - '1')
		}
	}
}

func (a *App) cycTogglePlay() {
	e := a.cyc
	e.playing = !e.playing
	if e.playing {
		e.t0, e.f0 = a.now, e.frame
	}
}

func (a *App) cycToolBtns() []toolBtn {
	e := a.cyc
	icons := [ctCount]string{"lasso", "rect", "wand", "grid", "draw", "eraser"}
	var b []toolBtn
	for i := 0; i < ctCount; i++ {
		i := i
		b = append(b, edToolBtn("cy_t"+itoa(i), icons[i], fmt.Sprintf("%s (%d): %s", ctNames[i], i+1, ctTips[i]),
			func() bool { return e.tool == i }, func() { e.tool = i }))
	}
	return append(b, toolBtn{},
		edToolBtn("cy_play", "play", "Play / pause (Space)", func() bool { return e.playing }, a.cycTogglePlay),
		edToolBtn("cy_grid", "grid", "Cell grid", func() bool { return e.grid }, func() { e.grid = !e.grid }),
		toolBtn{},
		edToolBtn("cy_undo", "undo", "Undo (Ctrl+Z)", nil, e.doUndo),
		edToolBtn("cy_redo", "redo", "Redo (Ctrl+Y)", nil, e.doRedo),
	)
}

// --- canvas ---------------------------------------------------------------------------------

func (a *App) cycDrawCanvas() {
	e := a.cyc
	m := a.img
	p := e.p
	z := e.z
	cr := e.canvas
	pal := a.pal.Colors
	border := int(p.Image.BG)
	if p.Border >= 0 {
		border = p.Border
	}
	m.Fill(cr.Inset(-8*z), pal[border])
	img := &p.Image
	screen, color := img.Screen, img.Color
	if e.showOrig {
		img = &p.Original
		screen, color = img.Screen, img.Color
	} else if (e.playing || e.frame > 0) && e.an != nil {
		screen, color, _ = p.FrameState(e.an, e.frame)
	}
	st := c64.CycleImage{Screen: screen, Color: color, BG: img.BG}
	for y := 0; y < 200; y++ {
		for x := 0; x < 160; x++ {
			cell := (y>>3)*40 + x>>2
			c := st.SlotColor(cell, img.Bits(x, y))
			m.Fill(gfx.Rect{X: cr.X + x*2*z, Y: cr.Y + y*z, W: 2 * z, H: z}, pal[c])
		}
	}
	// masks
	if e.masks && !e.playing {
		for ri, r := range p.Regions {
			col := hexRGB(r.Overlay)
			al := 70
			if ri == e.sel {
				al = 120
			}
			for y := 0; y < 200; y++ {
				for x := 0; x < 160; x++ {
					if r.Mask[y*160+x] != 0 {
						m.FillA(gfx.Rect{X: cr.X + x*2*z, Y: cr.Y + y*z, W: 2 * z, H: z}, col, al)
					}
				}
			}
		}
	}
	if e.grid {
		for cx := 1; cx < 40; cx++ {
			for y := cr.Y; y < cr.Bottom(); y += 2 {
				m.BlendPix(cr.X+cx*8*z, y, 0x808080, 120)
			}
		}
		for cy := 1; cy < 25; cy++ {
			for x := cr.X; x < cr.Right(); x += 2 {
				m.BlendPix(x, cr.Y+cy*8*z, 0x808080, 120)
			}
		}
	}
	if e.conflicts && e.an != nil && !e.playing {
		for cell := range e.an.ConflictCells {
			r := gfx.Rect{X: cr.X + (cell%40)*8*z, Y: cr.Y + (cell/40)*8*z, W: 8 * z, H: 8 * z}
			m.Frame(r, 0xFF3030)
		}
	}
	// tool previews
	switch e.drag {
	case 1:
		k := 0
		for i := 1; i < len(e.pts); i++ {
			ax, ay := cr.X+int(e.pts[i-1][0]*float64(2*z)), cr.Y+int(e.pts[i-1][1]*float64(z))
			bx, by := cr.X+int(e.pts[i][0]*float64(2*z)), cr.Y+int(e.pts[i][1]*float64(z))
			forLine(ax, ay, bx, by, func(x, y int) {
				c := uint32(0xFFFFFF)
				if (k/4)%2 == 0 {
					c = 0
				}
				m.Set(x, y, c)
				k++
			})
		}
	case 2:
		x0, x1 := min(e.sx, e.hx), max(e.sx, e.hx)
		y0, y1 := min(e.sy, e.hy), max(e.sy, e.hy)
		dashedFrame(m, gfx.Rect{X: cr.X + x0*2*z, Y: cr.Y + y0*z, W: (x1 - x0 + 1) * 2 * z, H: (y1 - y0 + 1) * z}, 0xFFFFFF, 0, int(a.now/80)%8)
		a.needAnim = true
	}
	if e.hx >= 0 && e.drag == 0 && a.modal == nil {
		switch e.tool {
		case ctBrush, ctEraser:
			for _, pp := range cycBrushPixels(float64(e.hx)+0.5, float64(e.hy)+0.5, e.brush) {
				m.FrameA(gfx.Rect{X: cr.X + pp[0]*2*z, Y: cr.Y + pp[1]*z, W: 2 * z, H: z}, 0xFFFFFF, 140)
			}
		case ctCells:
			dashedFrame(m, gfx.Rect{X: cr.X + (e.hx>>2)*8*z, Y: cr.Y + (e.hy>>3)*8*z, W: 8 * z, H: 8 * z}, 0xFFFFFF, 0, 0)
		}
	}
	m.Frame(cr.Inset(-1), a.th.Border)
}

func hexRGB(s string) uint32 {
	s = strings.TrimPrefix(s, "#")
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0xFF4D6D
	}
	return uint32(v)
}

// cycBrushPixels: a round brush in multicolor pixels (as the original).
func cycBrushPixels(cx, cy float64, size int) [][2]int {
	if size <= 1 {
		return [][2]int{{int(math.Floor(cx)), int(math.Floor(cy))}}
	}
	var out [][2]int
	R := float64(size) / 2
	for y := int(math.Floor(cy - R)); y <= int(math.Ceil(cy+R)); y++ {
		for x := int(math.Floor(cx - R/2 - 1)); x <= int(math.Ceil(cx+R/2+1)); x++ {
			dx, dy := (float64(x)+0.5-cx)*2, float64(y)+0.5-cy
			if dx*dx+dy*dy <= R*R {
				out = append(out, [2]int{x, y})
			}
		}
	}
	return out
}

func (a *App) cycCanvasInput() {
	e := a.cyc
	in := &a.in
	cr := e.canvas
	z := e.z
	u := float64(in.MX-cr.X) / float64(2*z)
	v := float64(in.MY-cr.Y) / float64(z)
	x, y := int(math.Floor(u)), int(math.Floor(v))
	inside := x >= 0 && y >= 0 && x < 160 && y < 200
	e.hx, e.hy = -1, -1
	if inside {
		e.hx, e.hy = x, y
	}
	if a.ui.blocked {
		return
	}
	cx, cy := clampI(x, 0, 159), clampI(y, 0, 199)
	if in.Pressed[0] && inside && e.drag == 0 {
		r := e.ensureRegion()
		if r == nil {
			return
		}
		e.sub = in.Mods.Alt
		snap := e.snap()
		e.dragSnap = &snap
		val := byte(1)
		if e.sub {
			val = 0
		}
		switch e.tool {
		case ctLasso:
			e.drag, e.pts = 1, [][2]float64{{u, v}}
		case ctRect:
			e.drag, e.sx, e.sy = 2, x, y
		case ctWand:
			e.push()
			a.cycWand(r, x, y, val)
			e.changed()
			e.dragSnap = nil
		case ctCells:
			e.push()
			e.drag, e.lx, e.ly = 4, x, y
			c64.SetMaskCell(r.Mask, x>>2, y>>3, val)
			e.ver++
		case ctBrush, ctEraser:
			e.push()
			if e.tool == ctEraser {
				val = 0
			}
			e.drag, e.lu, e.lv = 3, u, v
			e.paintMask(r, u, v, val)
			e.ver++
		}
		return
	}
	if e.drag == 0 {
		return
	}
	r := e.cur()
	if r == nil {
		e.drag = 0
		return
	}
	val := byte(1)
	if e.sub || e.tool == ctEraser {
		val = 0
	}
	if in.Down[0] {
		switch e.drag {
		case 1:
			l := e.pts[len(e.pts)-1]
			if math.Abs(l[0]-u)+math.Abs(l[1]-v) > 0.3 {
				e.pts = append(e.pts, [2]float64{u, v})
			}
		case 2:
			e.hx, e.hy = cx, cy
		case 3:
			steps := int(math.Ceil(math.Hypot((u-e.lu)*2, v-e.lv) / math.Max(1, float64(e.brush)/2)))
			for k := 1; k <= steps; k++ {
				t := float64(k) / float64(steps)
				e.paintMask(r, e.lu+(u-e.lu)*t, e.lv+(v-e.lv)*t, val)
			}
			e.lu, e.lv = u, v
			e.ver++
		case 4:
			forLine(e.lx, e.ly, cx, cy, func(px, py int) { c64.SetMaskCell(r.Mask, px>>2, py>>3, val) })
			e.lx, e.ly = cx, cy
			e.ver++
		}
		return
	}
	// released
	switch e.drag {
	case 1:
		if len(e.pts) <= 2 {
			px, py := int(math.Floor(e.pts[0][0])), int(math.Floor(e.pts[0][1]))
			if px >= 0 && py >= 0 && px < 160 && py < 200 {
				e.undo = append(e.undo, *e.dragSnap)
				r.Mask[py*160+px] = val
			}
		} else {
			e.undo = append(e.undo, *e.dragSnap)
			cycFillPolygon(r.Mask, e.pts, val)
		}
	case 2:
		e.undo = append(e.undo, *e.dragSnap)
		for yy := min(e.sy, cy); yy <= max(e.sy, cy); yy++ {
			for xx := min(e.sx, cx); xx <= max(e.sx, cx); xx++ {
				r.Mask[yy*160+xx] = val
			}
		}
	}
	e.drag, e.pts, e.dragSnap = 0, nil, nil
	e.redo = nil
	e.changed()
}

func (e *cycEditor) paintMask(r *c64.CycleRegion, u, v float64, val byte) {
	px := cycBrushPixels(u, v, e.brush)
	if e.cellsMode {
		for _, p := range px {
			if p[0] >= 0 && p[1] >= 0 && p[0] < 160 && p[1] < 200 {
				c64.SetMaskCell(r.Mask, p[0]>>2, p[1]>>3, val)
			}
		}
		return
	}
	for _, p := range px {
		if p[0] >= 0 && p[1] >= 0 && p[0] < 160 && p[1] < 200 {
			r.Mask[p[1]*160+p[0]] = val
		}
	}
}

// cycFillPolygon fills a lasso (as the original).
func cycFillPolygon(mask []byte, pts [][2]float64, val byte) {
	minY, maxY := 200.0, -1.0
	for _, p := range pts {
		minY, maxY = math.Min(minY, p[1]), math.Max(maxY, p[1])
	}
	y0, y1 := max(0, int(math.Floor(minY))), min(199, int(math.Ceil(maxY)))
	for y := y0; y <= y1; y++ {
		yc := float64(y) + 0.5
		var xs []float64
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			ui, vi, uj, vj := pts[i][0], pts[i][1], pts[j][0], pts[j][1]
			if (vi > yc) != (vj > yc) {
				xs = append(xs, ui+(yc-vi)*(uj-ui)/(vj-vi))
			}
		}
		for i := 1; i < len(xs); i++ {
			for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
				xs[j], xs[j-1] = xs[j-1], xs[j]
			}
		}
		for k := 0; k+1 < len(xs); k += 2 {
			xa, xb := max(0, int(math.Ceil(xs[k]-0.5))), min(159, int(math.Floor(xs[k+1]-0.5)))
			for x := xa; x <= xb; x++ {
				mask[y*160+x] = val
			}
		}
	}
}

// cycWand: the connected area of the region's colors (or of the clicked
// color when it is not one of them).
func (a *App) cycWand(r *c64.CycleRegion, x, y int, val byte) {
	img := &a.cyc.p.Image
	start := img.PixelColor(x, y)
	src := map[int]bool{}
	list := r.Chain
	if r.Mode == "steps" {
		list = r.Colors
	}
	for _, c := range list {
		src[c] = true
	}
	if !src[start] {
		src = map[int]bool{start: true}
	}
	seen := make([]bool, 160*200)
	stack := []int{y*160 + x}
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[i] {
			continue
		}
		seen[i] = true
		px, py := i%160, i/160
		if !src[img.PixelColor(px, py)] {
			continue
		}
		r.Mask[i] = val
		if px > 0 {
			stack = append(stack, i-1)
		}
		if px < 159 {
			stack = append(stack, i+1)
		}
		if py > 0 {
			stack = append(stack, i-160)
		}
		if py < 199 {
			stack = append(stack, i+160)
		}
	}
}
