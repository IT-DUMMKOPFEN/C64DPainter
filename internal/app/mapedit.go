package app

import (
	"fmt"

	"c64dpainter/internal/charmap"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Map editor ---------------------------------------------------------------------------------
//
// A hires character set, blocks of characters and a large map made of characters. Blocks are
// stamped freely (or on the block raster); saved as CharPad (.ctm) the map is cut into blocks.
// Exports: binary data, ACME source, PNG and a C64 viewer that walks through the map one screen
// at a time with the joystick in port 2.

const (
	mapDraw = iota
	mapBlock
	mapErase
	mapRect
	mapFill
	mapPick
	mapSelect
	mapHand
	mapEvent
	mapToolCount
)

var mapToolNames = [mapToolCount]string{"Character", "Block", "Eraser", "Rectangle", "Fill", "Pick", "Select", "Move the view", "Events"}
var mapToolTips = [mapToolCount]string{
	"Draw with the character; right button erases (1)",
	"Stamp the block (2)",
	"Erase with the empty character (3)",
	"Drag a rectangle filled with the character (4)",
	"Fill a connected area of equal characters (5)",
	"Click a cell: take its character (6)",
	"Drag a rectangle; then copy, delete or make it a block (7)",
	"Drag the map (also with the middle button or Space) (8)",
	"Put the event number into cells (enemies, doors, triggers …); right button erases (9)",
}
var mapToolIcons = [mapToolCount]string{"draw", "stamp", "eraser", "rectf", "fill", "picker", "select", "hand", "dots"}

type mapClip struct {
	w, h  int
	cells []uint16
}

type mapEditor struct {
	open       bool
	mc         bool // Map-Editor-MC
	p          *charmap.Project
	undo, redo []*charmap.Project
	path       string
	version    int // CharPad version of the last save (5 or 9)
	dirty      bool
	tool       int
	ch         uint16
	page       int // page of the character set shown (256 characters each)
	block      int
	snap       bool // blocks on the block raster
	grid       bool // character grid
	blockGrid  bool
	screenGrid bool
	zoom       int
	sx, sy     int // view position in map pixels
	canvas     gfx.Rect
	// mouse
	hx, hy     int // cell under the mouse
	hover      bool
	stroke     bool
	lx, ly     int // last cell of a stroke
	dragging   bool
	dragX      int
	dragY      int
	dragSX     int
	dragSY     int
	rectStart  bool
	rx, ry     int // start of a rectangle / selection
	sel        bool
	s0x, s0y   int
	s1x, s1y   int
	clip       *mapClip
	pasting    bool
	charScroll int
	blockSel   int // cell of the block editor under the mouse
	// character editor
	pen       int  // multicolour pen 0..3 (background, MC1, MC2, character colour)
	cePaint   bool // a stroke in the character editor
	cePen     int
	ceGrid    gfx.Rect
	ceLX      int
	ceLY      int
	charClip  *[8]byte
	charClipC byte
	// events, animations, block names
	evVal      int
	showEvents bool
	anim       bool // animated characters move on the map
	nameTF     *textField
	nameBlock  int
	nameDirty  bool
	// scrolling viewer and level tester
	scrollSpeed int
	showFlags   bool
}

func (a *App) openMapEditor() { a.openMapEditorMode(false) }

// openMapEditorMode opens Map-Editor-Hires or Map-Editor-MC (each keeps its own project).
func (a *App) openMapEditorMode(mc bool) {
	a.commitOrCancelForHistory()
	a.menuOpen = -1
	slot := &a.mpHires
	if mc {
		slot = &a.mpMC
	}
	if *slot == nil {
		e := &mapEditor{mc: mc, p: charmap.New(120, 50, 4, 4), zoom: 2, snap: true, blockGrid: true, screenGrid: true,
			version: 9, evVal: 1, anim: true, nameBlock: -1, nameTF: &textField{maxLen: 32}, scrollSpeed: 2}
		e.loadROMCharset()
		if mc {
			e.p.Multi, e.p.BG, e.p.MC1, e.p.MC2 = true, 0, 11, 12
			for i := range e.p.Colors {
				e.p.Colors[i] = 8 + 1 // multicolour, pen 3 white
			}
		}
		e.ch = 1
		*slot = e
	}
	if a.mp != nil && a.mp != *slot {
		a.mp.open = false
	}
	a.mp = *slot
	a.mp.open = true
	a.setStatus(a.mp.title())
}

// title: the name of the editor.
func (e *mapEditor) title() string {
	if e.mc {
		return "Map-Editor-MC"
	}
	return "Map-Editor-Hires"
}

func (a *App) closeMapEditor() {
	a.mp.open = false
	a.modal = nil
	a.setStatus("Back to the picture")
}

// loadROMCharset puts the upper case set of the C64 into the project (to start with).
func (e *mapEditor) loadROMCharset() {
	for c := 0; c < charmap.SetChars; c++ {
		copy(e.p.Chars[c][:], romChar(c))
	}
}

// setChar chooses a character and shows its page of the character set.
func (e *mapEditor) setChar(c int) {
	e.ch = uint16(clampI(c, 0, e.p.N()-1))
	e.page = int(e.ch) / charmap.SetChars
}

func (e *mapEditor) push() {
	e.undo = append(e.undo, e.p.Clone())
	if len(e.undo) > 100 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
	e.dirty = true
}

func (e *mapEditor) doUndo() {
	if n := len(e.undo); n > 0 {
		e.redo = append(e.redo, e.p)
		e.p = e.undo[n-1]
		e.undo = e.undo[:n-1]
		e.dirty = true
		e.fixSel()
	}
}

func (e *mapEditor) doRedo() {
	if n := len(e.redo); n > 0 {
		e.undo = append(e.undo, e.p)
		e.p = e.redo[n-1]
		e.redo = e.redo[:n-1]
		e.dirty = true
		e.fixSel()
	}
}

func (e *mapEditor) fixSel() {
	e.block = clampI(e.block, 0, max(0, len(e.p.Tiles)-1))
	if e.sel && (e.s1x >= e.p.W || e.s1y >= e.p.H) {
		e.sel = false
	}
}

// selRect: the selection, ordered.
func (e *mapEditor) selRect() (x0, y0, x1, y1 int) {
	return min(e.s0x, e.s1x), min(e.s0y, e.s1y), max(e.s0x, e.s1x), max(e.s0y, e.s1y)
}

func (e *mapEditor) copySel() {
	if !e.sel {
		return
	}
	x0, y0, x1, y1 := e.selRect()
	c := &mapClip{w: x1 - x0 + 1, h: y1 - y0 + 1}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c.cells = append(c.cells, e.p.At(x, y))
		}
	}
	e.clip = c
}

func (e *mapEditor) deleteSel() {
	if !e.sel {
		return
	}
	e.push()
	x0, y0, x1, y1 := e.selRect()
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			e.p.Set(x, y, e.p.Empty)
		}
	}
}

// selToBlocks makes blocks from the selection: one block per block-sized part (from its top left).
func (e *mapEditor) selToBlocks() int {
	if !e.sel {
		return 0
	}
	e.push()
	x0, y0, x1, y1 := e.selRect()
	n := 0
	for y := y0; y <= y1; y += e.p.TileH {
		for x := x0; x <= x1; x += e.p.TileW {
			e.block = e.p.NewTile(x, y)
			n++
		}
	}
	return n
}

func (e *mapEditor) pasteAt(x, y int) {
	c := e.clip
	if c == nil {
		return
	}
	for cy := 0; cy < c.h; cy++ {
		for cx := 0; cx < c.w; cx++ {
			e.p.Set(x+cx, y+cy, c.cells[cy*c.w+cx])
		}
	}
}

// flood fills the area of equal characters around (x, y) with c.
func (e *mapEditor) flood(x, y int, c uint16) {
	p := e.p
	old := p.At(x, y)
	if old == c || x < 0 || y < 0 || x >= p.W || y >= p.H {
		return
	}
	stack := [][2]int{{x, y}}
	for len(stack) > 0 {
		q := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		qx, qy := q[0], q[1]
		if qx < 0 || qy < 0 || qx >= p.W || qy >= p.H || p.At(qx, qy) != old {
			continue
		}
		p.Set(qx, qy, c)
		stack = append(stack, [2]int{qx + 1, qy}, [2]int{qx - 1, qy}, [2]int{qx, qy + 1}, [2]int{qx, qy - 1})
	}
}

// blockPos: where the block goes for the cell under the mouse.
func (e *mapEditor) blockPos(x, y int) (int, int) {
	if e.snap {
		return x / e.p.TileW * e.p.TileW, y / e.p.TileH * e.p.TileH
	}
	return x, y
}

// --- view ---------------------------------------------------------------------------------------

func (e *mapEditor) clampView() {
	z := max(1, e.zoom)
	vw, vh := e.canvas.W/z, e.canvas.H/z
	e.sx = clampI(e.sx, 0, max(0, e.p.W*8-vw))
	e.sy = clampI(e.sy, 0, max(0, e.p.H*8-vh))
}

func (e *mapEditor) setZoom(z, fx, fy int) {
	z = clampI(z, 1, 8)
	if z == e.zoom {
		return
	}
	// keep the map point under (fx, fy) in place
	mx := e.sx + (fx-e.canvas.X)/e.zoom
	my := e.sy + (fy-e.canvas.Y)/e.zoom
	e.zoom = z
	e.sx = mx - (fx-e.canvas.X)/z
	e.sy = my - (fy-e.canvas.Y)/z
	e.clampView()
}

// cellAt: the map cell under a window position.
func (e *mapEditor) cellAt(x, y int) (int, int) {
	z := max(1, e.zoom)
	mx := e.sx + (x-e.canvas.X)/z
	my := e.sy + (y-e.canvas.Y)/z
	if x < e.canvas.X {
		mx = e.sx - 1
	}
	if y < e.canvas.Y {
		my = e.sy - 1
	}
	return floorDiv(mx, 8), floorDiv(my, 8)
}

// --- input --------------------------------------------------------------------------------------

func (a *App) mapCanvasInput() {
	e := a.mp
	in := &a.in
	r := e.canvas
	e.hx, e.hy = e.cellAt(in.MX, in.MY)
	inside := a.ui.hover(r)
	e.hover = inside && e.hx >= 0 && e.hy >= 0 && e.hx < e.p.W && e.hy < e.p.H
	if a.ui.blocked {
		return
	}
	// view: wheel scrolls (Shift: across, Ctrl: zoom), middle button / Space / hand drags
	if inside && in.Wheel != 0 && !a.ui.wheelUsed {
		a.ui.wheelUsed = true
		switch {
		case in.Mods.Ctrl:
			e.setZoom(e.zoom+in.Wheel, in.MX, in.MY)
		case in.Mods.Shift:
			e.sx -= in.Wheel * 32
		default:
			e.sy -= in.Wheel * 32
		}
		e.clampView()
	}
	pan := in.Pressed[2] || (inside && in.Pressed[0] && (in.Space || e.tool == mapHand))
	if pan && inside {
		e.dragging, e.dragX, e.dragY, e.dragSX, e.dragSY = true, in.MX, in.MY, e.sx, e.sy
		return
	}
	if e.dragging {
		if !in.Down[0] && !in.Down[2] {
			e.dragging = false
		} else {
			e.sx = e.dragSX - (in.MX-e.dragX)/e.zoom
			e.sy = e.dragSY - (in.MY-e.dragY)/e.zoom
			e.clampView()
		}
		return
	}
	pressed := inside && (in.Pressed[0] || in.Pressed[1])
	if pressed {
		e.nameTF.focus = false
	}
	right := in.Pressed[1] || (in.Down[1] && !in.Down[0])
	x, y := e.hx, e.hy
	// Alt+click picks a character on every tool
	if pressed && in.Mods.Alt && e.hover {
		e.setChar(int(e.p.At(x, y)))
		return
	}
	if e.pasting && e.clip != nil {
		if pressed && !right {
			e.push()
			e.pasteAt(x, y)
		} else if pressed && right {
			e.pasting = false
		}
		return
	}
	switch e.tool {
	case mapPick:
		if pressed && e.hover {
			e.setChar(int(e.p.At(x, y)))
		}
		return
	case mapFill:
		if pressed && e.hover {
			e.push()
			c := e.ch
			if right {
				c = e.p.Empty
			}
			e.flood(x, y, c)
		}
		return
	case mapBlock:
		if pressed && len(e.p.Tiles) > 0 {
			e.push()
			e.stroke = true
			e.lx, e.ly = -1<<20, 0
		}
		if e.stroke {
			if !in.Down[0] && !in.Down[1] {
				e.stroke = false
				return
			}
			bx, by := e.blockPos(x, y)
			if bx != e.lx || by != e.ly {
				if right {
					for ty := 0; ty < e.p.TileH; ty++ {
						for tx := 0; tx < e.p.TileW; tx++ {
							e.p.Set(bx+tx, by+ty, e.p.Empty)
						}
					}
				} else {
					e.p.Stamp(e.block, bx, by)
				}
				e.lx, e.ly = bx, by
			}
		}
		return
	case mapRect, mapSelect:
		if pressed && !right {
			e.rectStart, e.rx, e.ry = true, clampI(x, 0, e.p.W-1), clampI(y, 0, e.p.H-1)
			if e.tool == mapSelect {
				e.sel, e.s0x, e.s0y, e.s1x, e.s1y = true, e.rx, e.ry, e.rx, e.ry
			}
		} else if pressed && right && e.tool == mapSelect {
			e.sel = false
		}
		if e.rectStart {
			cx, cy := clampI(x, 0, e.p.W-1), clampI(y, 0, e.p.H-1)
			if e.tool == mapSelect {
				e.s1x, e.s1y = cx, cy
			}
			if !in.Down[0] {
				e.rectStart = false
				if e.tool == mapRect {
					e.push()
					for yy := min(e.ry, cy); yy <= max(e.ry, cy); yy++ {
						for xx := min(e.rx, cx); xx <= max(e.rx, cx); xx++ {
							e.p.Set(xx, yy, e.ch)
						}
					}
				}
			}
		}
		return
	}
	// character, eraser: strokes with lines between the cells
	if pressed && e.hover {
		e.push()
		e.stroke = true
		e.lx, e.ly = x, y
		e.setCell(x, y, right)
		return
	}
	if e.stroke {
		if !in.Down[0] && !in.Down[1] {
			e.stroke = false
			return
		}
		if x != e.lx || y != e.ly {
			forLine(e.lx, e.ly, x, y, func(px, py int) { e.setCell(px, py, in.Down[1] && !in.Down[0]) })
			e.lx, e.ly = x, y
		}
	}
}

func (e *mapEditor) setCell(x, y int, erase bool) {
	if e.tool == mapEvent {
		v := byte(e.evVal)
		if erase {
			v = 0
		}
		e.p.SetEvent(x, y, v)
		return
	}
	if erase || e.tool == mapErase {
		e.p.Set(x, y, e.p.Empty)
		return
	}
	e.p.Set(x, y, e.ch)
}

func (a *App) mapKeys() {
	e := a.mp
	if e.nameTF.focus {
		for _, k := range a.in.Keys {
			switch k.Key {
			case KeyEsc, KeyEnter:
				e.nameTF.focus = false
			default:
				e.nameTF.Key(k)
			}
		}
		for _, c := range a.in.Chars {
			e.nameTF.Char(c)
		}
		return
	}
	for _, k := range a.in.Keys {
		m := k.Mods
		switch {
		case m.Ctrl && k.Key == 'Z' && !m.Shift:
			e.doUndo()
		case m.Ctrl && (k.Key == 'Y' || (k.Key == 'Z' && m.Shift)):
			e.doRedo()
		case m.Ctrl && k.Key == 'S':
			a.later(func() { a.mapSave(false) })
		case m.Ctrl && k.Key == 'O':
			a.later(a.mapOpen)
		case m.Ctrl && k.Key == 'C':
			e.copySel()
		case m.Ctrl && k.Key == 'X':
			e.copySel()
			e.deleteSel()
		case m.Ctrl && k.Key == 'V':
			if e.clip != nil {
				e.pasting = true
			}
		case m.Ctrl && k.Key == 'A':
			e.tool = mapSelect
			e.sel, e.s0x, e.s0y, e.s1x, e.s1y = true, 0, 0, e.p.W-1, e.p.H-1
		case m.Ctrl && k.Key == 'B':
			if n := e.selToBlocks(); n > 0 {
				a.setStatus(fmt.Sprintf(T("%d new blocks"), n))
			}
		case k.Key == KeyDelete || k.Key == KeyBackspace:
			e.deleteSel()
		case k.Key == KeyEsc:
			e.pasting, e.sel, e.rectStart = false, false, false
		case k.Key == KeyF1:
			a.openHelp("mapeditor")
		case !m.Ctrl && !m.Alt && k.Key >= '1' && k.Key <= '9':
			e.tool = int(k.Key - '1')
			e.pasting = false
		case !m.Ctrl && k.Key == 'G':
			e.grid = !e.grid
		case !m.Ctrl && (k.Key == KeyPlus || k.Key == '+'):
			e.setZoom(e.zoom+1, e.canvas.X+e.canvas.W/2, e.canvas.Y+e.canvas.H/2)
		case !m.Ctrl && (k.Key == KeyMinus || k.Key == '-'):
			e.setZoom(e.zoom-1, e.canvas.X+e.canvas.W/2, e.canvas.Y+e.canvas.H/2)
		case k.Key == KeyLeft:
			e.sx -= mapStep(m, 320)
		case k.Key == KeyRight:
			e.sx += mapStep(m, 320)
		case k.Key == KeyUp:
			e.sy -= mapStep(m, 200)
		case k.Key == KeyDown:
			e.sy += mapStep(m, 200)
		case k.Key == KeyHome:
			e.sx, e.sy = 0, 0
		case !m.Ctrl && k.Key == 'Q':
			e.setChar((int(e.ch) + e.p.N() - 1) % e.p.N())
		case !m.Ctrl && k.Key == 'W':
			e.setChar((int(e.ch) + 1) % e.p.N())
		}
	}
	e.clampView()
}

// mapStep: arrow keys move by one character, with Shift by one screen.
func mapStep(m Mods, screen int) int {
	if m.Shift {
		return screen
	}
	return 8
}

// --- drawing ------------------------------------------------------------------------------------

// mapDrawCanvas draws the visible part of the map straight into the window picture.
func (a *App) mapDrawCanvas() {
	e := a.mp
	m := a.img
	r := e.canvas
	p := e.p
	pal := a.pal.Colors
	z := e.zoom
	old := m.SetClip(r)
	defer m.SetClip(old)
	m.Fill(r, a.th.Bg)
	mapW, mapH := p.W*8, p.H*8
	vw, vh := min(r.W/z, mapW-e.sx), min(r.H/z, mapH-e.sy)
	frames := a.mapFrames()
	for vy := 0; vy < vh; vy++ {
		my := e.sy + vy
		cy := my >> 3
		row := p.Map[cy*p.W:]
		bitRow := my & 7
		for dy := 0; dy < z; dy++ {
			py := r.Y + vy*z + dy
			if py < m.Clip.Y || py >= m.Clip.Bottom() {
				continue
			}
			line := m.Pix[py*m.W:]
			for vx := 0; vx < vw; vx++ {
				mx := e.sx + vx
				c := row[mx>>3]
				f := c
				if frames != nil && int(c) < len(frames) {
					f = frames[c]
				}
				col := pal[p.FramePixel(c, f, mx&7, bitRow)]
				px := r.X + vx*z
				for dx := 0; dx < z; dx++ {
					line[px+dx] = col
				}
			}
		}
	}
	view := gfx.Rect{X: r.X, Y: r.Y, W: vw * z, H: vh * z}
	// grids: characters, blocks, C64 screens
	lines := func(step int, color uint32, alpha int, dash bool) {
		for gx := (e.sx/step + 1) * step; gx < e.sx+vw; gx += step {
			x := r.X + (gx-e.sx)*z
			for y := view.Y; y < view.Bottom(); y++ {
				if !dash || (y/2)%2 == 0 {
					m.BlendPix(x, y, color, alpha)
				}
			}
		}
		for gy := (e.sy/step + 1) * step; gy < e.sy+vh; gy += step {
			y := r.Y + (gy-e.sy)*z
			for x := view.X; x < view.Right(); x++ {
				if !dash || (x/2)%2 == 0 {
					m.BlendPix(x, y, color, alpha)
				}
			}
		}
	}
	if e.grid && z >= 2 {
		lines(8, 0x808080, 90, false)
	}
	if e.blockGrid && p.TileW*p.TileH > 1 {
		bw, bh := p.TileW*8, p.TileH*8
		if bw == bh {
			lines(bw, 0xFFFFFF, 70, true)
		} else { // different steps across and down
			for gx := (e.sx/bw + 1) * bw; gx < e.sx+vw; gx += bw {
				x := r.X + (gx-e.sx)*z
				for y := view.Y; y < view.Bottom(); y += 4 {
					m.BlendPix(x, y, 0xFFFFFF, 70)
				}
			}
			for gy := (e.sy/bh + 1) * bh; gy < e.sy+vh; gy += bh {
				y := r.Y + (gy-e.sy)*z
				for x := view.X; x < view.Right(); x += 4 {
					m.BlendPix(x, y, 0xFFFFFF, 70)
				}
			}
		}
	}
	if e.screenGrid {
		for gx := (e.sx/320 + 1) * 320; gx < e.sx+vw; gx += 320 {
			m.VLine(r.X+(gx-e.sx)*z, view.Y, view.Bottom()-1, 0xFFD040)
		}
		for gy := (e.sy/200 + 1) * 200; gy < e.sy+vh; gy += 200 {
			m.HLine(view.X, view.Right()-1, r.Y+(gy-e.sy)*z, 0xFFD040)
		}
	}
	cellRect := func(x, y, w, h int) gfx.Rect {
		return gfx.Rect{X: r.X + (x*8-e.sx)*z, Y: r.Y + (y*8-e.sy)*z, W: w * 8 * z, H: h * 8 * z}
	}
	// the flags of the characters (collision of the level tester)
	if e.showFlags {
		a.mapFlagOverlay(cellRect, vw, vh)
	}
	// the event layer
	if (e.showEvents || e.tool == mapEvent) && p.Events != nil {
		for cy := e.sy / 8; cy <= min(p.H-1, (e.sy+vh)/8); cy++ {
			for cx := e.sx / 8; cx <= min(p.W-1, (e.sx+vw)/8); cx++ {
				v := p.Event(cx, cy)
				if v == 0 {
					continue
				}
				cr := cellRect(cx, cy, 1, 1)
				m.FillA(cr, mapEventColor(v), 150)
				m.Frame(cr, mapEventColor(v))
				if cr.W >= 20 {
					m.TextC(font.UI, cr, fmt.Sprintf("%02X", v), 0xFFFFFF)
				}
			}
		}
	}
	// selection
	if e.sel {
		x0, y0, x1, y1 := e.selRect()
		dashedFrame(m, cellRect(x0, y0, x1-x0+1, y1-y0+1), 0xFFFFFF, 0, int(a.now/80)%8)
		a.needAnim = true
	}
	// previews under the mouse
	if e.hover && a.modal == nil && !e.dragging {
		switch {
		case e.pasting && e.clip != nil:
			a.mapGhost(e.clip.cells, e.clip.w, e.clip.h, e.hx, e.hy)
			dashedFrame(m, cellRect(e.hx, e.hy, e.clip.w, e.clip.h), 0xFFFFFF, 0, 0)
		case e.tool == mapBlock && len(p.Tiles) > 0 && e.block < len(p.Tiles):
			bx, by := e.blockPos(e.hx, e.hy)
			if !e.stroke {
				a.mapGhost(p.Tiles[e.block], p.TileW, p.TileH, bx, by)
			}
			dashedFrame(m, cellRect(bx, by, p.TileW, p.TileH), 0xFFFFFF, 0, 0)
		case e.tool == mapEvent:
			cr := cellRect(e.hx, e.hy, 1, 1)
			m.FillA(cr, mapEventColor(byte(e.evVal)), 120)
			dashedFrame(m, cr, 0xFFFFFF, 0, 0)
		case e.tool == mapDraw && !e.stroke:
			a.mapGhost([]uint16{e.ch}, 1, 1, e.hx, e.hy)
			dashedFrame(m, cellRect(e.hx, e.hy, 1, 1), 0xFFFFFF, 0, 0)
		case e.rectStart && e.tool == mapRect:
			x0, x1 := min(e.rx, e.hx), max(e.rx, e.hx)
			y0, y1 := min(e.ry, e.hy), max(e.ry, e.hy)
			dashedFrame(m, cellRect(x0, y0, x1-x0+1, y1-y0+1), 0xFFFFFF, 0, int(a.now/80)%8)
			a.needAnim = true
		default:
			dashedFrame(m, cellRect(e.hx, e.hy, 1, 1), 0xFFFFFF, 0, 0)
		}
	}
	a.mapScrollbars()
}

// mapGhost draws characters half transparent over the map at cell (x, y).
func (a *App) mapGhost(cells []uint16, w, h, x, y int) {
	e := a.mp
	m := a.img
	z := e.zoom
	p := e.p
	pal := a.pal.Colors
	for cy := 0; cy < h; cy++ {
		for cx := 0; cx < w; cx++ {
			c := int(cells[cy*w+cx])
			X, Y := x+cx, y+cy
			if X >= p.W || Y >= p.H || c >= len(p.Chars) {
				continue
			}
			for yy := 0; yy < 8; yy++ {
				for xx := 0; xx < 8; xx++ {
					col := pal[p.CharPixel(uint16(c), xx, yy)]
					m.FillA(gfx.Rect{X: e.canvas.X + ((X*8+xx)-e.sx)*z, Y: e.canvas.Y + ((Y*8+yy)-e.sy)*z, W: z, H: z}, col, 190)
				}
			}
		}
	}
}

// mapScrollbars: thin bars at the right and bottom edge; a click or drag moves the view.
func (a *App) mapScrollbars() {
	e := a.mp
	m := a.img
	r := e.canvas
	th := a.th
	z := e.zoom
	mapW, mapH := e.p.W*8, e.p.H*8
	if mapW*z > r.W {
		tr := gfx.Rect{X: r.X, Y: r.Bottom() - 8, W: r.W - 8, H: 8}
		m.FillA(tr, th.Panel, 200)
		kw := max(20, tr.W*r.W/(mapW*z))
		kx := tr.X + (tr.W-kw)*e.sx/max(1, mapW-r.W/z)
		m.Fill(gfx.Rect{X: kx, Y: tr.Y + 1, W: kw, H: 6}, th.Track)
		if _, held := a.ui.press("mp_hbar", tr, 0); held {
			e.sx = (a.in.MX - tr.X - kw/2) * max(1, mapW-r.W/z) / max(1, tr.W-kw)
			e.clampView()
		}
	}
	if mapH*z > r.H {
		tr := gfx.Rect{X: r.Right() - 8, Y: r.Y, W: 8, H: r.H - 8}
		m.FillA(tr, th.Panel, 200)
		kh := max(20, tr.H*r.H/(mapH*z))
		ky := tr.Y + (tr.H-kh)*e.sy/max(1, mapH-r.H/z)
		m.Fill(gfx.Rect{X: tr.X + 1, Y: ky, W: 6, H: kh}, th.Track)
		if _, held := a.ui.press("mp_vbar", tr, 0); held {
			e.sy = (a.in.MY - tr.Y - kh/2) * max(1, mapH-r.H/z) / max(1, tr.H-kh)
			e.clampView()
		}
	}
}

// mapGlyph draws a character of the project at (x, y) with pixel size s (multicolour aware).
func (a *App) mapGlyph(x, y, s int, c uint16) {
	m := a.img
	p := a.mp.p
	pal := a.pal.Colors
	for yy := 0; yy < 8; yy++ {
		for xx := 0; xx < 8; xx++ {
			m.Fill(gfx.Rect{X: x + xx*s, Y: y + yy*s, W: s, H: s}, pal[p.CharPixel(c, xx, yy)])
		}
	}
}

// mapFrames: for each character the character whose pixels it shows now (nil: no animation).
func (a *App) mapFrames() []uint16 {
	e := a.mp
	p := e.p
	if !e.anim || len(p.Anims) == 0 {
		return nil
	}
	f := make([]uint16, p.N())
	for i := range f {
		f[i] = uint16(i)
	}
	t := int(a.now / 20)
	for _, an := range p.Anims {
		if int(an.Base) < len(f) {
			f[an.Base] = p.AnimFrame(an.Base, t)
		}
	}
	a.needAnim = true
	return f
}

// mapEventColor: a colour for each event number.
func mapEventColor(v byte) uint32 {
	cols := [...]uint32{0xE04040, 0x40C040, 0x4080FF, 0xE0C020, 0xC040E0, 0x20C0C0, 0xFF8020, 0xA0A0A0}
	return cols[int(v-1)%len(cols)]
}
