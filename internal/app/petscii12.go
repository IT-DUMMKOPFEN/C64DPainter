package app

import (
	"c64dpainter/internal/c64"
	"c64dpainter/internal/gfx"
)

// --- PETSCII editor 1.2: selection and the 2 × 2 block pen --------------------------

// petTables are worked out from the character ROM, so they are right for
// both character sets.
type petTables struct {
	quarter   [16]uint8  // the character of a 2 × 2 block pattern
	quarterOf [256]int8  // the block pattern of a character, -1 = none
	mirrorH   [256]uint8 // the character mirrored left ↔ right (itself if there is none)
	mirrorV   [256]uint8 // the character mirrored top ↔ bottom
}

var petTab [2]*petTables

func petTablesFor(lower bool) *petTables {
	k := 0
	rom := c64.CharsetUpper
	if lower {
		k, rom = 1, c64.CharsetLower
	}
	if petTab[k] != nil {
		return petTab[k]
	}
	t := &petTables{}
	glyph := func(c int) (g [8]byte) {
		copy(g[:], rom[c*8:c*8+8])
		return
	}
	find := func(g [8]byte, prefer int) int {
		best := -1
		for c := 0; c < 256; c++ {
			if glyph(c) == g {
				if best < 0 || (c&0x80 == prefer&0x80 && best&0x80 != prefer&0x80) {
					best = c
				}
			}
		}
		return best
	}
	// the 16 block patterns: bit 0 top left, 1 top right, 2 bottom left, 3 bottom right
	pattern := func(p int) (g [8]byte) {
		for y := 0; y < 8; y++ {
			var b byte
			if p&(1<<((y/4)*2)) != 0 {
				b |= 0xF0
			}
			if p&(1<<((y/4)*2+1)) != 0 {
				b |= 0x0F
			}
			g[y] = b
		}
		return
	}
	for i := range t.quarterOf {
		t.quarterOf[i] = -1
	}
	for p := 0; p < 16; p++ {
		g := pattern(p)
		c := find(g, 0)
		switch p {
		case 0:
			c = 32
		case 15:
			c = 160
		}
		if c < 0 { // not in this set: the nearest pattern with fewer blocks
			c = 32
		}
		t.quarter[p] = uint8(c)
		for k := 0; k < 256; k++ {
			if glyph(k) == g {
				t.quarterOf[k] = int8(p)
			}
		}
	}
	for c := 0; c < 256; c++ {
		g := glyph(c)
		var h, v [8]byte
		for y := 0; y < 8; y++ {
			b := g[y]
			var r byte
			for x := 0; x < 8; x++ {
				if b&(1<<x) != 0 {
					r |= 0x80 >> x
				}
			}
			h[y] = r
			v[7-y] = g[y]
		}
		t.mirrorH[c], t.mirrorV[c] = uint8(c), uint8(c)
		if m := find(h, c); m >= 0 {
			t.mirrorH[c] = uint8(m)
		}
		if m := find(v, c); m >= 0 {
			t.mirrorV[c] = uint8(m)
		}
	}
	petTab[k] = t
	return t
}

// --- selection ------------------------------------------------------------------------

func (e *petEditor) selAll() {
	e.sel, e.selX0, e.selY0, e.selX1, e.selY1 = true, 0, 0, c64.PetCols-1, c64.PetRows-1
}

func (e *petEditor) inSel(cx, cy int) bool {
	return e.sel && cx >= e.selX0 && cx <= e.selX1 && cy >= e.selY0 && cy <= e.selY1
}

func (e *petEditor) selCells(f func(i int)) {
	for y := e.selY0; y <= e.selY1; y++ {
		for x := e.selX0; x <= e.selX1; x++ {
			f(y*c64.PetCols + x)
		}
	}
}

func (e *petEditor) selInvert() {
	if !e.sel {
		return
	}
	e.push()
	e.selCells(func(i int) { e.scr.Chars[i] ^= 0x80 })
}

func (e *petEditor) selClear() {
	if !e.sel {
		return
	}
	e.push()
	e.selCells(func(i int) { e.scr.Chars[i] = 32 })
}

// selMirror mirrors the selection left ↔ right (h) or top ↔ bottom; the
// characters are mirrored too where the set has the mirrored character.
func (e *petEditor) selMirror(h bool) {
	if !e.sel {
		return
	}
	e.push()
	t := petTablesFor(e.scr.Lower)
	old := e.scr
	for y := e.selY0; y <= e.selY1; y++ {
		for x := e.selX0; x <= e.selX1; x++ {
			sx, sy := x, y
			if h {
				sx = e.selX0 + e.selX1 - x
			} else {
				sy = e.selY0 + e.selY1 - y
			}
			si := sy*c64.PetCols + sx
			c := old.Chars[si]
			if h {
				c = t.mirrorH[c]
			} else {
				c = t.mirrorV[c]
			}
			e.scr.Chars[y*c64.PetCols+x] = c
			e.scr.Colors[y*c64.PetCols+x] = old.Colors[si]
		}
	}
}

// selRotate turns the selection by 180°.
func (e *petEditor) selRotate() {
	if !e.sel {
		return
	}
	e.selMirror(true)
	e.undo = e.undo[:len(e.undo)-1] // one undo step for both
	e.selMirror(false)
}

// selBrush copies the selection to the brush.
func (e *petEditor) selBrush() {
	if !e.sel {
		return
	}
	b := &petBrushData{w: e.selX1 - e.selX0 + 1, h: e.selY1 - e.selY0 + 1}
	e.selCells(func(i int) {
		b.chars = append(b.chars, e.scr.Chars[i])
		b.colors = append(b.colors, e.scr.Colors[i])
	})
	e.brush = b
	e.tool = petBrush
}

// selCopyTo places a copy of the selection dx / dy cells away; the
// selection moves with it.
func (e *petEditor) selCopyTo(dx, dy int) {
	if !e.sel || (dx == 0 && dy == 0) {
		return
	}
	e.push()
	old := e.scr
	for y := e.selY0; y <= e.selY1; y++ {
		for x := e.selX0; x <= e.selX1; x++ {
			tx, ty := x+dx, y+dy
			if tx < 0 || ty < 0 || tx >= c64.PetCols || ty >= c64.PetRows {
				continue
			}
			e.scr.Chars[ty*c64.PetCols+tx] = old.Chars[y*c64.PetCols+x]
			e.scr.Colors[ty*c64.PetCols+tx] = old.Colors[y*c64.PetCols+x]
		}
	}
	e.selX0 = clampI(e.selX0+dx, 0, c64.PetCols-1)
	e.selX1 = clampI(e.selX1+dx, 0, c64.PetCols-1)
	e.selY0 = clampI(e.selY0+dy, 0, c64.PetRows-1)
	e.selY1 = clampI(e.selY1+dy, 0, c64.PetRows-1)
}

func (a *App) petSelectInput(cell int, ok, pressed bool, btn int) {
	e := a.pet
	in := &a.in
	hx, hy := e.hoverCellXY(in.MX, in.MY)
	if pressed && btn == 1 {
		e.sel, e.selecting, e.moving = false, false, false
		return
	}
	if pressed && btn == 0 && ok {
		cx, cy := cell%c64.PetCols, cell/c64.PetCols
		if e.inSel(cx, cy) {
			e.moving, e.moveFX, e.moveFY, e.moveDX, e.moveDY = true, cx, cy, 0, 0
		} else {
			e.selecting, e.sx, e.sy = true, cx, cy
		}
	}
	switch {
	case e.selecting:
		e.sel = true
		e.selX0, e.selX1 = min(e.sx, hx), max(e.sx, hx)
		e.selY0, e.selY1 = min(e.sy, hy), max(e.sy, hy)
		if !in.Down[0] {
			e.selecting = false
		}
	case e.moving:
		e.moveDX, e.moveDY = hx-e.moveFX, hy-e.moveFY
		if !in.Down[0] {
			e.moving = false
			e.selCopyTo(e.moveDX, e.moveDY)
			e.moveDX, e.moveDY = 0, 0
		}
	}
}

// --- 2 × 2 block pen -------------------------------------------------------------------

// quarter sets (or clears) one block of the 80 × 50 block grid.
func (e *petEditor) quarter(qx, qy int, erase bool) {
	if qx < 0 || qy < 0 || qx >= 2*c64.PetCols || qy >= 2*c64.PetRows {
		return
	}
	t := petTablesFor(e.scr.Lower)
	i := (qy/2)*c64.PetCols + qx/2
	cur := int(t.quarterOf[e.scr.Chars[i]])
	if cur < 0 {
		cur = 0 // another character is replaced
	}
	bit := 1 << ((qy%2)*2 + qx%2)
	if erase {
		cur &^= bit
	} else {
		cur |= bit
		e.scr.Colors[i] = e.color
	}
	e.scr.Chars[i] = t.quarter[cur]
}

func (a *App) petQuarterInput(pressed bool, btn int) {
	e := a.pet
	in := &a.in
	r := e.canvas
	z := e.zoom
	qx, qy := floorDiv(in.MX-r.X, 4*z), floorDiv(in.MY-r.Y, 4*z)
	e.hoverQX, e.hoverQY = -1, -1
	if qx >= 0 && qy >= 0 && qx < 2*c64.PetCols && qy < 2*c64.PetRows {
		e.hoverQX, e.hoverQY = qx, qy
	} else if pressed {
		return
	}
	if pressed {
		e.push()
		e.stroke = true
		e.lastQX, e.lastQY = qx, qy
		e.quarter(qx, qy, btn == 1)
		return
	}
	if e.stroke {
		if !in.Down[0] && !in.Down[1] {
			e.stroke = false
			return
		}
		erase := in.Down[1] && !in.Down[0]
		if qx != e.lastQX || qy != e.lastQY {
			forLine(e.lastQX, e.lastQY, qx, qy, func(x, y int) { e.quarter(x, y, erase) })
			e.lastQX, e.lastQY = qx, qy
		}
	}
}

// petDrawSelection draws the selection, the dragged copy and the block pen.
func (a *App) petDrawSelection() {
	e := a.pet
	m := a.img
	z := e.zoom
	cr := e.canvas
	pal := a.pal.Colors
	cellRect := func(cx, cy, w, h int) gfx.Rect {
		return gfx.Rect{X: cr.X + cx*8*z, Y: cr.Y + cy*8*z, W: w * 8 * z, H: h * 8 * z}
	}
	if e.tool == petSelect && e.sel {
		if e.moving && (e.moveDX != 0 || e.moveDY != 0) {
			old := m.SetClip(cr.Intersect(m.Clip))
			for y := e.selY0; y <= e.selY1; y++ {
				for x := e.selX0; x <= e.selX1; x++ {
					i := y*c64.PetCols + x
					a.petGlyph(cr.X+(x+e.moveDX)*8*z, cr.Y+(y+e.moveDY)*8*z, z, e.scr.Chars[i], pal[e.scr.Colors[i]], pal[e.scr.BG], e.scr.Lower)
				}
			}
			dashedFrame(m, cellRect(e.selX0+e.moveDX, e.selY0+e.moveDY, e.selX1-e.selX0+1, e.selY1-e.selY0+1), 0xFFFFFF, 0, 0)
			m.SetClip(old)
		}
		dashedFrame(m, cellRect(e.selX0, e.selY0, e.selX1-e.selX0+1, e.selY1-e.selY0+1), 0xFFFFFF, 0, int(a.now/80)%8)
		a.needAnim = true
	}
	if e.tool == petQuarter && e.hoverQX >= 0 && a.modal == nil {
		q := gfx.Rect{X: cr.X + e.hoverQX*4*z, Y: cr.Y + e.hoverQY*4*z, W: 4 * z, H: 4 * z}
		m.FillA(q, pal[e.color], 200)
		m.Frame(q, 0xFFFFFF)
	}
}
