package app

import (
	"fmt"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Magnifier: a second, enlarged view (1.2) ------------------------------------------
//
// A floating window shows the area around the mouse much larger. You can
// paint in it like in the picture; while the mouse is in the window the
// shown area stays where it is.

type magWindow struct {
	open     bool
	dragging bool
	grab     [2]int
	cx, cy   int // picture pixel in the middle
	painting bool
}

const magW, magH, magTitleH = 330, 300, 28

var magZooms = []int{4, 8, 16}

func (a *App) toggleMagnifier() {
	a.mag.open = !a.mag.open
	if a.mag.open && a.mag.cx == 0 && a.mag.cy == 0 {
		a.mag.cx, a.mag.cy = picW/2, c64.H/2
	}
}

func (a *App) magZoom() int {
	z := a.set.Paint.MagZoom
	for _, v := range magZooms {
		if v == z {
			return z
		}
	}
	return 8
}

func (a *App) magRect() gfx.Rect {
	x, y := a.set.Paint.MagX, a.set.Paint.MagY
	if x == 0 && y == 0 {
		x, y = a.rCanvas.X+12, a.rCanvas.Bottom()-magH-magTitleH-12
	}
	w, h := magW, magH+magTitleH
	x = clampI(x, 0, max(0, a.W-w))
	y = clampI(y, 0, max(0, a.H-h))
	return gfx.Rect{X: x, Y: y, W: w, H: h}
}

func (a *App) magContent() gfx.Rect {
	r := a.magRect()
	return gfx.Rect{X: r.X + 1, Y: r.Y + magTitleH, W: r.W - 2, H: r.H - magTitleH - 1}
}

// magHit: the magnifier takes the mouse.
func (a *App) magHit() bool {
	return a.mag.open && (a.mag.dragging || a.mag.painting || a.magRect().Contains(a.in.MX, a.in.MY))
}

// magOrigin: screen position of picture pixel (0, 0) in the magnifier.
func (a *App) magOrigin() (int, int, int) {
	c := a.magContent()
	z := a.magZoom()
	ox := c.X + c.W/2 - a.mag.cx*asp*z - asp*z/2
	oy := c.Y + c.H/2 - a.mag.cy*z - z/2
	return ox, oy, z
}

// magInput: moving the window and painting in it.
func (a *App) magInput() {
	in := &a.in
	u := &a.ui
	r := a.magRect()
	tb := gfx.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: magTitleH - 1}
	if !a.mag.dragging && !a.mag.painting && tb.Contains(in.MX, in.MY) && in.Pressed[0] && in.MX < tb.Right()-150 {
		a.mag.dragging = true
		a.mag.grab = [2]int{in.MX - r.X, in.MY - r.Y}
		in.Pressed[0] = false
	}
	if a.mag.dragging {
		u.active = "magdrag"
		if in.Down[0] {
			a.set.Paint.MagX = clampI(in.MX-a.mag.grab[0], 0, max(0, a.W-r.W))
			a.set.Paint.MagY = clampI(in.MY-a.mag.grab[1], 1, max(1, a.H-r.H))
		} else {
			a.mag.dragging = false
			a.saveSettings()
		}
		return
	}
	c := a.magContent()
	if !a.mag.painting && !c.Contains(in.MX, in.MY) {
		return
	}
	if a.tool == ToolSelect || a.tool == ToolHand {
		return
	}
	if in.Wheel != 0 && !u.wheelUsed {
		zs := magZooms
		k := 0
		for i, v := range zs {
			if v == a.magZoom() {
				k = i
			}
		}
		a.set.Paint.MagZoom = zs[clampI(k+sign(in.Wheel), 0, len(zs)-1)]
		u.wheelUsed = true
	}
	ox, oy, z := a.magOrigin()
	px, py := floorDiv(in.MX-ox, asp*z), floorDiv(in.MY-oy, z)
	inside := px >= 0 && py >= 0 && px < picW && py < c64.H
	a.mouseIn = inside
	if inside {
		a.mpx, a.mpy = px, py
	}
	if in.Mods.Alt && (in.Pressed[0] || in.Pressed[1]) && !a.drag.active {
		a.pickColor(px, py, btnOf(in))
		return
	}
	a.toolInput(px, py, inside || a.drag.active)
	a.mag.painting = a.drag.active || a.curve.stage != 0
}

// magFollow: the magnifier follows the mouse on the picture.
func (a *App) magFollow() {
	if a.mag.open && !a.mag.painting && a.mouseIn && !a.magRect().Contains(a.in.MX, a.in.MY) {
		a.mag.cx, a.mag.cy = a.mpx, a.mpy
	}
}

func (a *App) drawMagnifier() {
	if !a.mag.open {
		return
	}
	u := &a.ui
	m := a.img
	th := a.th
	r := a.magRect()
	m.ResetClip()
	m.FillA(gfx.Rect{X: r.X + 6, Y: r.Y + 6, W: r.W, H: r.H}, th.Shadow, 90)
	m.Fill(r, th.Panel)
	m.Frame(r, th.PopupBorder)
	tb := gfx.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: magTitleH - 1}
	m.Fill(tb, th.MenuBar)
	m.TextL(font.UIB, gfx.Rect{X: tb.X + 10, Y: tb.Y, W: 120, H: tb.H}, "Magnifier", th.MenuText)
	// zoom buttons and close
	bx := tb.Right() - 30 - 3*40
	for i, zv := range []int{4, 8, 16} {
		br := gfx.Rect{X: bx + i*40, Y: tb.Y + 3, W: 38, H: tb.H - 6}
		if u.ButtonEx(fmt.Sprintf("mag_z%d", zv), br, fmt.Sprintf("%d×", zv), a.magZoom() == zv, true) {
			a.set.Paint.MagZoom = zv
			a.saveSettings()
		}
	}
	xr := gfx.Rect{X: tb.Right() - 26, Y: tb.Y + 2, W: 24, H: tb.H - 4}
	if u.hover(xr) {
		m.Fill(xr, th.Danger)
	}
	m.TextC(font.UIB, xr, "✕", th.MenuText)
	if c, _ := u.press("mag_x", xr, 0); c {
		a.mag.open = false
		return
	}
	c := a.magContent()
	old := m.SetClip(c)
	defer m.SetClip(old)
	m.Fill(c, a.pal.Colors[a.pic.Border])
	ox, oy, z := a.magOrigin()
	pw := asp * z
	x0 := max(0, floorDiv(c.X-ox, pw))
	x1 := min(picW-1, floorDiv(c.Right()-ox, pw))
	y0 := max(0, floorDiv(c.Y-oy, z))
	y1 := min(c64.H-1, floorDiv(c.Bottom()-oy, z))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			m.Fill(gfx.Rect{X: ox + x*pw, Y: oy + y*z, W: pw, H: z}, a.pal.Colors[a.pic.ColorAt(x, y)])
		}
	}
	// pixel grid and cell grid
	for x := x0; x <= x1+1; x++ {
		sx := ox + x*pw
		al := 40
		if x%a.pic.CellW() == 0 {
			al = 110
		}
		for sy := c.Y; sy < c.Bottom(); sy++ {
			m.BlendPix(sx, sy, 0x808080, al)
		}
	}
	for y := y0; y <= y1+1; y++ {
		sy := oy + y*z
		al := 40
		if y%8 == 0 {
			al = 110
		}
		for sx := c.X; sx < c.Right(); sx++ {
			m.BlendPix(sx, sy, 0x808080, al)
		}
	}
	// the pixel under the mouse
	if a.mouseIn {
		dashedFrame(m, gfx.Rect{X: ox + a.mpx*pw, Y: oy + a.mpy*z, W: pw, H: z}, 0xFFFFFF, 0x000000, 0)
	}
	a.needAnim = a.needAnim || a.mag.painting
}

// drawMagMark marks the magnified area on the picture.
func (a *App) drawMagMark() {
	if !a.mag.open {
		return
	}
	c := a.magContent()
	z := a.magZoom()
	w := c.W / (asp * z)
	h := c.H / z
	sx, sy := a.picToScreen(a.mag.cx-w/2, a.mag.cy-h/2)
	r := gfx.Rect{X: sx, Y: sy, W: w * asp * a.zoom, H: h * a.zoom}
	old := a.img.SetClip(a.rCanvas)
	a.img.FrameA(r, 0xFFFFFF, 120)
	a.img.SetClip(old)
}
