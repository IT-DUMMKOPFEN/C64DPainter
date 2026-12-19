package app

import (
	"fmt"

	"c64dpainter/internal/charmap"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Map editor: flags of the characters, level tester, scrolling viewer -----------------------

// mapFlagLabel: "2 ladder" – the bit and what the level tester makes of it.
func mapFlagLabel(gs charmap.GameSettings, b int) string {
	if n := gs.FlagName(b); n != "" {
		return itoa(b) + " " + T(n)
	}
	return itoa(b)
}

// mapCharFlags: the 8 flag bits of the character.
func (a *App) mapCharFlags(x, y, w int) int {
	e := a.mp
	u := &a.ui
	p := e.p
	c := e.ch
	a.img.Text(font.UIB, x, y+2, T("Flags (collision)"), a.th.Text)
	y += 20
	fl := p.CharFlag(c)
	cw := w / 2
	for b := 0; b < 8; b++ {
		r := gfx.Rect{X: x + (b%2)*cw, Y: y + (b/2)*22, W: cw, H: 20}
		on := fl&(1<<b) != 0
		if v := u.Checkbox("mp_cf"+itoa(b), r, mapFlagLabel(p.Game, b), on); v != on {
			e.push()
			p.SetCharFlag(c, fl^(1<<b))
		}
		u.Tip("mp_cf"+itoa(b), r, fmt.Sprintf(T("Flag bit %d of the character – the level tester reads it (see Level tester on the right)"), b))
	}
	return y + 4*22 + 4
}

// mapLevelSection: how the level tester plays and the buttons to try it.
func (a *App) mapLevelSection(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	p := e.p
	gs := p.Game
	set := func(g charmap.GameSettings) {
		if g != p.Game {
			e.push()
			e.p.Game = g
		}
	}
	hw := (w - 4) / 2
	if u.Radio("mp_gjr", gfx.Rect{X: x, Y: y, W: hw, H: 20}, "Jump & run", gs.Mode == charmap.GameJumpRun) {
		g := gs
		g.Mode = charmap.GameJumpRun
		set(g)
	}
	if u.Radio("mp_gtv", gfx.Rect{X: x + hw + 4, Y: y, W: hw, H: 20}, "Top view", gs.Mode == charmap.GameTopView) {
		g := gs
		g.Mode = charmap.GameTopView
		set(g)
	}
	y += 26
	y = a.fjText(x, y, w, "Which flag bit means what:", true)
	bits := []struct {
		label string
		v     *int
		tip   string
	}{{"Solid", &gs.Solid, "Walls and floors: the circle cannot go through"},
		{"Deadly", &gs.Deadly, "The circle blinks red and starts again"},
		{"Ladder", &gs.Ladder, "Up and down with the joystick (jump & run)"},
		{"Goal", &gs.Goal, "The circle blinks green and starts again"}}
	lw := 64
	bw := (w - lw) / 9
	for i, b := range bits {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: lw, H: 20}, T(b.label), th.Text)
		for k := -1; k < 8; k++ {
			label := "–"
			if k >= 0 {
				label = itoa(k)
			}
			r := gfx.Rect{X: x + lw + (k+1)*bw, Y: y, W: bw - 1, H: 20}
			id := fmt.Sprintf("mp_gb%d_%d", i, k+1)
			if u.ButtonEx(id, r, label, *b.v == k, true) {
				*b.v = k
				set(gs)
			}
			if k == -1 {
				u.Tip(id, r, "None")
			} else {
				u.Tip(id, r, T(b.tip))
			}
		}
		y += 24
	}
	y += 2
	lab := func(s string) { m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 130, H: 22}, s, th.Text) }
	lab(T("Speed (pixels)"))
	if v := u.Spinner("mp_gwalk", gfx.Rect{X: x + 132, Y: y, W: w - 132, H: 22}, gs.Walk, 1, 3, 1, ""); v != gs.Walk {
		g := gs
		g.Walk = v
		set(g)
	}
	y += 26
	if gs.Mode == charmap.GameJumpRun {
		lab(T("Jump height"))
		r := gfx.Rect{X: x + 132, Y: y, W: w - 132, H: 22}
		if v := u.Spinner("mp_gjump", r, gs.Jump, 1, 5, 1, ""); v != gs.Jump {
			g := gs
			g.Jump = v
			set(g)
		}
		u.Tip("mp_gjump", r, "1 = 2 characters … 5 = 7 characters")
		y += 26
	}
	sx, sy := p.GameStart()
	start := fmt.Sprintf(T("Start: column %d, row %d"), sx/8, sy/8)
	if !mapHasEvent1(p) {
		start += " – " + T("put event 1 where the circle starts")
	}
	y = a.fjText(x, y, w, start, true)
	if u.Button("mp_gplay", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Play the level") {
		a.later(a.mapTryLevel)
	}
	y += 30
	// the scrolling viewer
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 130, H: 22}, T("Scroll speed"), th.Text)
	for i, s := range []int{1, 2, 4} {
		r := gfx.Rect{X: x + 132 + i*((w-132)/3), Y: y, W: (w-132)/3 - 2, H: 22}
		if u.ButtonEx("mp_gss"+itoa(s), r, itoa(s), e.scrollSpeed == s, true) {
			e.scrollSpeed = s
		}
		u.Tip("mp_gss"+itoa(s), r, "Pixels per frame of the scrolling viewer")
	}
	y += 28
	if u.Button("mp_gscroll", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Try the scrolling viewer") {
		a.later(a.mapTryScroll)
	}
	y += 30
	n := mapUsedOnMap(p)
	if n <= 256 {
		y = a.fjText(x, y, w, fmt.Sprintf(T("%d different characters on the map: the map scrolls with the circle."), n), true)
	} else {
		y = a.fjText(x, y, w, fmt.Sprintf(T("%d different characters on the map (more than 256): the level tester changes the screen when the circle leaves it; the scrolling viewer cannot show the map."), n), true)
	}
	return y + 4
}

func mapHasEvent1(p *charmap.Project) bool {
	for _, v := range p.Events {
		if v == 1 {
			return true
		}
	}
	return false
}

// mapUsedOnMap: the number of different characters on the map.
func mapUsedOnMap(p *charmap.Project) int {
	seen := make([]bool, p.N())
	n := 0
	for _, c := range p.Map {
		if int(c) < len(seen) && !seen[c] {
			seen[c] = true
			n++
		}
	}
	return n
}

// mapFlagOverlay tints the cells by their flags: deadly red, goal green, ladder yellow, solid grey.
func (a *App) mapFlagOverlay(cellRect func(x, y, w, h int) gfx.Rect, vw, vh int) {
	e := a.mp
	p := e.p
	gs := p.Game
	m := a.img
	bit := func(b int) byte {
		if b < 0 || b > 7 {
			return 0
		}
		return 1 << b
	}
	for cy := e.sy / 8; cy <= min(p.H-1, (e.sy+vh)/8); cy++ {
		for cx := e.sx / 8; cx <= min(p.W-1, (e.sx+vw)/8); cx++ {
			f := p.CharFlag(p.At(cx, cy))
			if f == 0 {
				continue
			}
			var col uint32
			switch {
			case f&bit(gs.Deadly) != 0:
				col = 0xFF3030
			case f&bit(gs.Goal) != 0:
				col = 0x30E030
			case f&bit(gs.Ladder) != 0:
				col = 0xFFD020
			case f&bit(gs.Solid) != 0:
				col = 0xC0C0C0
			default:
				col = 0x8080FF
			}
			r := cellRect(cx, cy, 1, 1)
			m.FillA(r, col, 110)
			m.Frame(r, col)
		}
	}
}
