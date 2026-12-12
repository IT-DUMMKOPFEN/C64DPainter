package app

import (
	"fmt"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Sprite groups (1.2) ----------------------------------------------------------------
//
// Several sprites side by side (1 × 2 up to 4 × 4) are edited as one large
// picture in the middle; strokes run across the sprite borders. The group
// works in hires columns: a multicolor pixel covers two of them.

var sprGroupSizes = [][2]int{{1, 2}, {2, 1}, {2, 2}, {2, 3}, {3, 2}, {4, 4}}

// groupActive: the canvas shows the group.
func (e *sprEditor) groupActive() bool {
	return e.groupView && e.bank.GroupW > 0 && len(e.bank.Group) == e.bank.GroupW*e.bank.GroupH
}

// setGroup chooses a group size; the places are filled with the sprites from
// the current one on (new sprites are added when needed).
func (e *sprEditor) setGroup(w, h int) {
	e.push()
	b := e.bank
	if w*h <= 1 {
		b.GroupW, b.GroupH, b.Group = 0, 0, nil
		e.groupView = false
		return
	}
	b.GroupW, b.GroupH = w, h
	b.Group = nil
	for i := 0; i < w*h; i++ {
		k := e.cur + i
		for k >= len(b.Sprites) && len(b.Sprites) < c64.MaxSprites {
			cur := b.Sprites[e.cur]
			b.Sprites = append(b.Sprites, c64.Sprite{Multi: cur.Multi, Color: cur.Color})
		}
		b.Group = append(b.Group, min(k, len(b.Sprites)-1))
	}
	b.ClampAnim()
	e.groupView = true
	e.pickSlot = -1
}

// groupSize in hires columns and rows.
func (e *sprEditor) groupSize() (int, int) {
	return e.bank.GroupW * c64.SpriteW, e.bank.GroupH * c64.SpriteH
}

// groupAt: the sprite and its pixel at a group position.
func (e *sprEditor) groupAt(gx, gy int) (*c64.Sprite, int, int, bool) {
	w, h := e.groupSize()
	if gx < 0 || gy < 0 || gx >= w || gy >= h {
		return nil, 0, 0, false
	}
	b := e.bank
	si := b.Group[(gy/c64.SpriteH)*b.GroupW+gx/c64.SpriteW]
	s := &b.Sprites[si]
	lx := gx % c64.SpriteW
	if s.Multi {
		lx /= 2
	}
	return s, lx, gy % c64.SpriteH, true
}

func (e *sprEditor) gGet(gx, gy int) int {
	s, x, y, ok := e.groupAt(gx, gy)
	if !ok {
		return -1
	}
	return s.Get(x, y)
}

func (e *sprEditor) gSet(gx, gy, slot int) {
	set := func(gx int) {
		s, x, y, ok := e.groupAt(gx, gy)
		if !ok {
			return
		}
		v := slot
		if !s.Multi && v > 1 {
			v = 1 // hires sprites have one color
		}
		s.Set(x, y, v)
	}
	set(gx)
	if e.mirror {
		w, _ := e.groupSize()
		set(w - 1 - gx)
	}
}

func (e *sprEditor) gShape(x0, y0, x1, y1, slot int, tool int) {
	switch tool {
	case sprLine, sprPencil:
		forLine(x0, y0, x1, y1, func(x, y int) { e.gSet(x, y, slot) })
	case sprRect, sprBox:
		ax, bx := min(x0, x1), max(x0, x1)
		ay, by := min(y0, y1), max(y0, y1)
		for y := ay; y <= by; y++ {
			for x := ax; x <= bx; x++ {
				if tool == sprBox || x == ax || x == bx || y == ay || y == by {
					e.gSet(x, y, slot)
				}
			}
		}
	}
}

func (e *sprEditor) gFill(x, y, slot int) {
	from := e.gGet(x, y)
	if from < 0 || from == slot {
		return
	}
	w, h := e.groupSize()
	// find the area first (a multicolor pixel covers two columns), then paint it
	seen := make([]bool, w*h)
	var area [][2]int
	stack := [][2]int{{x, y}}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if p[0] < 0 || p[1] < 0 || p[0] >= w || p[1] >= h || seen[p[1]*w+p[0]] || e.gGet(p[0], p[1]) != from {
			continue
		}
		seen[p[1]*w+p[0]] = true
		area = append(area, p)
		stack = append(stack, [2]int{p[0] + 1, p[1]}, [2]int{p[0] - 1, p[1]}, [2]int{p[0], p[1] + 1}, [2]int{p[0], p[1] - 1})
	}
	for _, p := range area {
		e.gSet(p[0], p[1], slot)
	}
}

// gPixel: the hovered group column / row (clamped) and whether it is inside.
func (e *sprEditor) gPixel(mx, my int) (int, int, bool) {
	w, h := e.groupSize()
	x := floorDiv(mx-e.canvas.X, e.z)
	y := floorDiv(my-e.canvas.Y, e.z)
	in := x >= 0 && y >= 0 && x < w && y < h
	return clampI(x, 0, w-1), clampI(y, 0, h-1), in
}

func (a *App) sprGroupInput() {
	e := a.spr
	in := &a.in
	x, y, inside := e.gPixel(in.MX, in.MY)
	e.hx, e.hy = -1, -1
	if inside {
		e.hx, e.hy = x, y
	}
	if a.ui.blocked {
		return
	}
	pressed := inside && (in.Pressed[0] || in.Pressed[1])
	if pressed && in.Mods.Alt {
		if v := e.gGet(x, y); v >= 0 && (v < 2 || e.sp().Multi) {
			e.slot = v
		}
		return
	}
	if pressed {
		e.push()
		e.drawing = true
		e.btnSlot = e.slot
		if in.Pressed[1] {
			e.btnSlot = 0
		}
		e.sx, e.sy, e.lx, e.ly = x, y, x, y
		e.groupBefore = e.bank.Clone()
		switch e.tool {
		case sprPencil:
			e.gSet(x, y, e.btnSlot)
		case sprFill:
			e.gFill(x, y, e.btnSlot)
			e.drawing = false
		default:
			e.gShape(x, y, x, y, e.btnSlot, e.tool)
		}
		return
	}
	if !e.drawing {
		return
	}
	if !in.Down[0] && !in.Down[1] {
		e.drawing = false
		return
	}
	restore := func() {
		copy(e.bank.Sprites, e.groupBefore.Sprites)
	}
	switch e.tool {
	case sprPencil:
		if in.Mods.Shift {
			restore()
			e.gShape(e.sx, e.sy, x, y, e.btnSlot, sprLine)
			return
		}
		if x != e.lx || y != e.ly {
			e.gShape(e.lx, e.ly, x, y, e.btnSlot, sprLine)
			e.lx, e.ly = x, y
		}
	default:
		restore()
		e.gShape(e.sx, e.sy, x, y, e.btnSlot, e.tool)
	}
}

func (a *App) sprGroupDraw() {
	e := a.spr
	m := a.img
	b := e.bank
	cr := e.canvas
	z := e.z
	m.FillA(gfx.Rect{X: cr.Right(), Y: cr.Y + 6, W: 6, H: cr.H}, a.th.Shadow, 80)
	m.FillA(gfx.Rect{X: cr.X + 6, Y: cr.Bottom(), W: cr.W, H: 6}, a.th.Shadow, 80)
	m.Fill(cr, a.pal.Colors[b.BG])
	for i, si := range b.Group {
		ox := cr.X + (i%b.GroupW)*c64.SpriteW*z
		oy := cr.Y + (i/b.GroupW)*c64.SpriteH*z
		s := &b.Sprites[si]
		a.drawSprite(b, s, ox, oy, z, z, 255)
		if e.grid {
			pw := s.PixelW()
			sz := z * c64.SpriteW / pw
			for px := 1; px < pw; px++ {
				x := ox + px*sz
				for y := oy; y < oy+c64.SpriteH*z; y++ {
					m.BlendPix(x, y, 0x808080, 50)
				}
			}
			for py := 1; py < c64.SpriteH; py++ {
				y := oy + py*z
				for x := ox; x < ox+c64.SpriteW*z; x++ {
					m.BlendPix(x, y, 0x808080, 50)
				}
			}
		}
		// the sprite number in the corner
		m.Text(font.UI, ox+3, oy+2, itoa(si), 0xA0A0A0)
	}
	// the sprite borders
	for gx := 1; gx < b.GroupW; gx++ {
		x := cr.X + gx*c64.SpriteW*z
		for y := cr.Y; y < cr.Bottom(); y += 2 {
			m.Fill(gfx.Rect{X: x - 1, Y: y, W: 2, H: 1}, 0xE0E0E0)
		}
	}
	for gy := 1; gy < b.GroupH; gy++ {
		y := cr.Y + gy*c64.SpriteH*z
		for x := cr.X; x < cr.Right(); x += 2 {
			m.Fill(gfx.Rect{X: x, Y: y - 1, W: 1, H: 2}, 0xE0E0E0)
		}
	}
	if e.mirror {
		x := cr.X + cr.W/2
		for y := cr.Y; y < cr.Bottom(); y += 3 {
			m.Fill(gfx.Rect{X: x - 1, Y: y, W: 2, H: 2}, 0xFFFFFF)
		}
	}
	m.Frame(cr.Inset(-1), a.th.Border)
	if e.hx >= 0 && a.modal == nil {
		w := 1
		if s, _, _, ok := e.groupAt(e.hx, e.hy); ok && s.Multi {
			w = 2
			e.hx &^= 1
		}
		dashedFrame(m, gfx.Rect{X: cr.X + e.hx*z, Y: cr.Y + e.hy*z, W: w * z, H: z}, 0xFFFFFF, 0, 0)
	}
}

// sprGroupPanel: the group in the right panel (under the sprites).
func (a *App) sprGroupPanel(x, y, w int) int {
	e := a.spr
	u := &a.ui
	m := a.img
	th := a.th
	b := e.bank
	m.Text(font.UIB, x, y+3, "Sprite group", th.Text)
	y += 22
	n := len(sprGroupSizes) + 1
	bw := (w - (n-1)*3) / n
	if u.ButtonEx("sp_g_off", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Off", b.GroupW == 0, true) && b.GroupW != 0 {
		e.setGroup(1, 1)
	}
	for i, sz := range sprGroupSizes {
		r := gfx.Rect{X: x + (i+1)*(bw+3), Y: y, W: bw, H: 22}
		on := b.GroupW == sz[0] && b.GroupH == sz[1]
		if u.ButtonEx(fmt.Sprintf("sp_g%d", i), r, fmt.Sprintf("%d×%d", sz[0], sz[1]), on, true) && !on {
			e.setGroup(sz[0], sz[1])
		}
		u.Tip(fmt.Sprintf("sp_g%d", i), r, fmt.Sprintf("%d sprites across, %d down", sz[0], sz[1]))
	}
	y += 28
	if b.GroupW == 0 {
		for _, ln := range wrapText(font.UI, "Edit several sprites as one large picture.", w) {
			m.Text(font.UI, x, y, ln, th.TextDim)
			y += font.UI.Height + 2
		}
		return y + 6
	}
	e.groupView = u.Checkbox("sp_gview", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Edit the group in the middle", e.groupView)
	y += 28
	// the places: click one, then a sprite in the list above
	cell := min(56, (w-4)/b.GroupW)
	ch := cell * c64.SpriteH / c64.SpriteW
	gr := gfx.Rect{X: x + (w-cell*b.GroupW)/2, Y: y, W: cell * b.GroupW, H: ch * b.GroupH}
	m.Fill(gr, a.pal.Colors[b.BG])
	for i, si := range b.Group {
		r := gfx.Rect{X: gr.X + (i%b.GroupW)*cell, Y: gr.Y + (i/b.GroupW)*ch, W: cell, H: ch}
		zz := max(1, cell/c64.SpriteW)
		a.drawSprite(b, &b.Sprites[si], r.X+(cell-zz*c64.SpriteW)/2, r.Y+(ch-zz*c64.SpriteH)/2, zz, zz, 255)
		m.FrameA(r, 0x808080, 120)
		m.Text(font.UI, r.X+2, r.Y+1, itoa(si), 0xFFFFFF)
		if e.pickSlot == i {
			m.Frame(r, th.Accent)
			m.Frame(r.Inset(1), th.Accent)
		}
		if c, _ := u.press(fmt.Sprintf("sp_gs%d", i), r, 0); c {
			if e.pickSlot == i {
				e.pickSlot = -1
			} else {
				e.pickSlot = i
			}
			e.selectSprite(si)
		}
		u.Tip(fmt.Sprintf("sp_gs%d", i), r, "Click, then click the sprite for this place in the list above")
	}
	m.Frame(gr.Inset(-1), th.Border)
	y += gr.H + 6
	msg := "Click a place to choose its sprite."
	if e.pickSlot >= 0 {
		msg = fmt.Sprintf("Place %d: click a sprite in the list above.", e.pickSlot+1)
	}
	for _, ln := range wrapText(font.UI, msg, w) {
		m.Text(font.UI, x, y, ln, th.TextDim)
		y += font.UI.Height + 2
	}
	y += 4
	if u.Button("sp_gfill", gfx.Rect{X: x, Y: y, W: w, H: 22}, fmt.Sprintf("Sprites %d … in order", e.cur)) {
		e.setGroup(b.GroupW, b.GroupH)
	}
	u.Tip("sp_gfill", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Fill the places with the current sprite and the ones after it")
	return y + 30
}

// groupPick assigns sprite i to the chosen place (thumbnail click).
func (e *sprEditor) groupPick(i int) bool {
	b := e.bank
	if e.pickSlot < 0 || e.pickSlot >= len(b.Group) {
		return false
	}
	e.push()
	b.Group[e.pickSlot] = i
	e.pickSlot++
	if e.pickSlot >= len(b.Group) {
		e.pickSlot = -1
	}
	return true
}
