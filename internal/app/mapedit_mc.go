package app

import (
	"fmt"
	"path/filepath"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/charmap"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Map editor: character editor, multicolour, animations, block names, events -----------------

// mapIconBtn: a small button with an icon.
func (a *App) mapIconBtn(id string, r gfx.Rect, icon, tip string, enabled bool) bool {
	u := &a.ui
	c := u.ButtonEx(id, r, "", false, enabled)
	fg := a.th.Text
	if !enabled {
		fg = a.th.TextDim
	}
	drawIcon(a.img, icon, r.X+(r.W-16)/2, r.Y+(r.H-16)/2, fg, a.th.Accent)
	u.Tip(id, r, tip)
	return c && enabled
}

// mapSwatches: n colours in one row (from colour 0); returns the height.
func (a *App) mapSwatches(id string, x, y, w, n, cur int, pick func(int)) int {
	u := &a.ui
	m := a.img
	sw := w / n
	for i := 0; i < n; i++ {
		br := gfx.Rect{X: x + i*sw, Y: y, W: sw - 2, H: 18}
		m.Fill(br, a.pal.Colors[i])
		m.Frame(br, a.th.BtnBorder)
		if cur == i {
			m.Frame(br.Inset(-1), a.th.Accent)
			m.Frame(br.Inset(-2), a.th.Accent)
		}
		if c, _ := u.press(id+itoa(i), br, 0); c {
			pick(i)
		}
		u.Tip(id+itoa(i), br, c64.ColorNames[i])
	}
	return 24
}

// mapCharSection: the character with its pixel editor, its colour and its animation.
func (a *App) mapCharSection(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	p := e.p
	in := &a.in
	c := e.ch
	mc := p.IsMC(c)
	// title line
	mode := "Hires"
	if mc {
		mode = "Multicolour"
	}
	m.Text(font.UI, x, y+2, fmt.Sprintf("$%s  (%d)  ·  %s", mapHex(p, int(c)), c, T(mode)), th.Text)
	y += 20
	// the pixel editor: 8 × 8 cells (multicolour: 4 wide pixels)
	cs := clampI((w-64)/8, 8, 20)
	gr := gfx.Rect{X: x, Y: y, W: 8 * cs, H: 8 * cs}
	for yy := 0; yy < 8; yy++ {
		for xx := 0; xx < 8; xx++ {
			m.Fill(gfx.Rect{X: x + xx*cs, Y: y + yy*cs, W: cs, H: cs}, pal[p.CharPixel(c, xx, yy)])
		}
	}
	for i := 1; i < 8; i++ {
		al := 50
		if mc && i%2 == 1 {
			al = 0
		}
		if al > 0 {
			for yy := gr.Y; yy < gr.Bottom(); yy++ {
				m.BlendPix(x+i*cs, yy, 0x808080, al)
			}
		}
		for xx := gr.X; xx < gr.Right(); xx++ {
			m.BlendPix(xx, y+i*cs, 0x808080, 50)
		}
	}
	m.Frame(gr.Inset(-1), th.Border)
	e.ceGrid = gr
	if !u.blocked {
		hov := u.hover(gr)
		px, py := (in.MX-x)/cs, (in.MY-y)/cs
		if hov && (in.Pressed[0] || in.Pressed[1]) {
			e.push()
			e.cePaint = true
			e.cePen = 0
			if in.Pressed[0] {
				e.cePen = 1
				if mc {
					e.cePen = e.pen
				}
			}
			e.nameTF.focus = false
		}
		if e.cePaint {
			if !in.Down[0] && !in.Down[1] {
				e.cePaint = false
			} else if hov {
				if in.Pressed[0] || in.Pressed[1] {
					e.ceLX, e.ceLY = px, py
				}
				forLine(e.ceLX, e.ceLY, px, py, func(qx, qy int) { p.SetPen(c, qx, qy, e.cePen) })
				e.ceLX, e.ceLY = px, py
			}
		}
		if hov {
			if mc {
				m.Frame(gfx.Rect{X: x + px&^1*cs, Y: y + py*cs, W: 2 * cs, H: cs}, 0xFFFFFF)
			} else {
				m.Frame(gfx.Rect{X: x + px*cs, Y: y + py*cs, W: cs, H: cs}, 0xFFFFFF)
			}
		}
	}
	// tools beside the editor
	bx := gr.Right() + 8
	bw := w - (bx - x)
	if bw >= 52 {
		b2 := (bw - 4) / 2
		row := func(i int) gfx.Rect { return gfx.Rect{X: bx, Y: y + i*26, W: b2, H: 22} }
		row2 := func(i int) gfx.Rect { return gfx.Rect{X: bx + b2 + 4, Y: y + i*26, W: b2, H: 22} }
		edit := func(f func(ch *[8]byte)) {
			e.push()
			f(&p.Chars[c])
		}
		if a.mapIconBtn("mp_cfx", row(0), "flipx", T("Mirror left ↔ right"), true) {
			edit(func(ch *[8]byte) { charmap.FlipH(ch, mc) })
		}
		if a.mapIconBtn("mp_cfy", row2(0), "flipy", T("Mirror top ↕ bottom"), true) {
			edit(charmap.FlipV)
		}
		if a.mapIconBtn("mp_crot", row(1), "rotate", T("Turn by 90° (hires characters only)"), !mc) {
			edit(charmap.Rotate)
		}
		if a.mapIconBtn("mp_cinv", row2(1), "invert", T("Invert (multicolour: pens 0 ↔ 3 and 1 ↔ 2)"), true) {
			edit(charmap.Invert)
		}
		shifts := []struct {
			id, label string
			dx, dy    int
			r         gfx.Rect
		}{{"mp_csl", "←", -1, 0, row(2)}, {"mp_csr", "→", 1, 0, row2(2)}, {"mp_csu", "↑", 0, -1, row(3)}, {"mp_csd", "↓", 0, 1, row2(3)}}
		for _, s := range shifts {
			if u.Button(s.id, s.r, s.label) {
				edit(func(ch *[8]byte) { charmap.Shift(ch, s.dx, s.dy, mc) })
			}
			u.Tip(s.id, s.r, "Shift the pixels (around the edge)")
		}
	}
	y += max(gr.H, 4*26) + 6
	b3 := (w - 8) / 3
	cr := func(i int) gfx.Rect { return gfx.Rect{X: x + i*(b3+4), Y: y, W: b3, H: 22} }
	if u.Button("mp_ccpy", cr(0), "Copy") {
		cp := p.Chars[c]
		e.charClip, e.charClipC = &cp, p.Colors[c]
	}
	u.Tip("mp_ccpy", cr(0), "Copy the pixels and the colour of the character")
	if u.ButtonEx("mp_cpst", cr(1), "Paste", false, e.charClip != nil) && e.charClip != nil {
		e.push()
		p.Chars[c], p.Colors[c] = *e.charClip, e.charClipC
	}
	if u.Button("mp_cclr", cr(2), "Clear") {
		e.push()
		p.Chars[c] = [8]byte{}
	}
	y += 28
	// colour
	setCol := func(v byte) {
		if p.Colors[c] != v {
			e.push()
			p.Colors[c] = v
		}
	}
	if e.mc {
		on := u.Checkbox("mp_cmc", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Multicolour character", mc)
		u.Tip("mp_cmc", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Colour 8–15 in the colour RAM: pairs of pixels in four colours. Off: a hires character in colour 0–7")
		if on != mc {
			setCol(p.Colors[c] ^ 8)
		}
		y += 24
		y = a.fjText(x, y, w, "Colour of this character (0–7, everywhere on the map):", true)
		y += a.mapSwatches("mp_ccol8", x, y, w, 8, int(p.Colors[c]&7), func(v int) { setCol(p.Colors[c]&8 | byte(v)) })
		if mc {
			y = a.fjText(x, y, w, "Pen for the left button (right button: background):", true)
			pens := []struct {
				label string
				col   byte
				tip   string
			}{{"BG", p.BG, "Background ($D021) – pixel pair 00"}, {"MC1", p.MC1, "Multicolour 1 ($D022) – pixel pair 01"},
				{"MC2", p.MC2, "Multicolour 2 ($D023) – pixel pair 10"}, {"Char", p.Colors[c] & 7, "Colour of the character (colour RAM) – pixel pair 11"}}
			pw := w / 4
			for i, pn := range pens {
				r := gfx.Rect{X: x + i*pw, Y: y, W: pw - 3, H: 34}
				m.Fill(gfx.Rect{X: r.X, Y: r.Y, W: r.W, H: 18}, pal[pn.col&15])
				m.Frame(gfx.Rect{X: r.X, Y: r.Y, W: r.W, H: 18}, th.BtnBorder)
				m.TextC(font.UI, gfx.Rect{X: r.X, Y: r.Y + 18, W: r.W, H: 16}, pn.label, th.Text)
				if e.pen == i {
					m.Frame(r.Inset(-1), th.Accent)
					m.Frame(r.Inset(-2), th.Accent)
				}
				if cl, _ := u.press("mp_pen"+itoa(i), r, 0); cl {
					e.pen = i
				}
				u.Tip("mp_pen"+itoa(i), r, T(pn.tip))
			}
			y += 42
		}
	} else {
		y = a.fjText(x, y, w, "Colour of this character (everywhere on the map):", true)
		y += a.toolPalette("mp_ccol", x, y, w, int(p.Colors[c]&15), func(v int) { setCol(byte(v)) }) + 4
	}
	y = a.mapCharFlags(x, y+2, w)
	// animation
	y += 2
	m.Text(font.UIB, x, y+2, T("Animation"), th.Text)
	y += 20
	if an := p.AnimOf(c); an != nil && an.Base != c {
		y = a.fjText(x, y, w, fmt.Sprintf(T("Frame %d of the animation of character $%s."), int(c-an.Base)+1, mapHex(p, int(an.Base))), true)
		if u.Button("mp_agoto", gfx.Rect{X: x, Y: y, W: w, H: 22}, "To the animated character") {
			e.setChar(int(an.Base))
		}
		y += 28
	} else {
		count, speed := 1, 8
		if an != nil {
			count, speed = an.Count, an.Speed
		}
		r1 := gfx.Rect{X: x + 110, Y: y, W: w - 110, H: 22}
		r2 := gfx.Rect{X: x + 110, Y: y + 26, W: w - 110, H: 22}
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 108, H: 22}, "Frames", th.Text)
		nc := u.Spinner("mp_acount", r1, count, 1, min(64, p.N()-int(c)), 1, "")
		m.TextL(font.UI, gfx.Rect{X: x, Y: y + 26, W: 108, H: 22}, "Speed (1/50 s)", th.Text)
		ns := u.Spinner("mp_aspeed", r2, speed, 1, 100, 1, "")
		u.Tip("mp_acount", r1, "Frames: this character and the following ones take turns; 1 = no animation")
		u.Tip("mp_aspeed", r2, "Frames of 1/50 s for each picture (the C64 viewer animates too)")
		if nc != count || (ns != speed && count > 1) {
			e.push()
			p.SetAnim(c, nc, ns)
		}
		y += 54
		if count > 1 {
			y = a.fjText(x, y, w, fmt.Sprintf(T("Characters $%s–$%s take turns on the map, %d/50 s each."), mapHex(p, int(c)), mapHex(p, int(c)+count-1), speed), true)
		}
	}
	return y + 4
}

// mapBlockInfo: name and flags of the block (saved in CharPad 9 and in the extras file).
func (a *App) mapBlockInfo(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	p := e.p
	k := e.block
	name := p.TileName(k)
	if e.nameBlock != k || (!e.nameTF.focus && e.nameTF.String() != name) {
		e.nameTF.Set(name)
		e.nameBlock = k
	}
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 50, H: 24}, "Name", a.th.Text)
	r := gfx.Rect{X: x + 52, Y: y, W: w - 52, H: 24}
	e.nameTF.Draw(a, "mp_bname", r)
	u.Tip("mp_bname", r, "Name of the block – click and type, Enter ends")
	if s := e.nameTF.String(); s != name {
		if !e.nameDirty {
			e.push()
			e.nameDirty = true
		}
		p.SetTileInfo(k, s, p.TileFlag(k))
	}
	if !e.nameTF.focus {
		e.nameDirty = false
	}
	y += 30
	m.Text(font.UI, x, y+2, T("Flags (for your game):"), a.th.TextDim)
	y += 20
	fl := p.TileFlag(k)
	cw := w / 4
	for b := 0; b < 8; b++ {
		r := gfx.Rect{X: x + (b%4)*cw, Y: y + (b/4)*22, W: cw, H: 20}
		on := fl&(1<<b) != 0
		if v := u.Checkbox("mp_bf"+itoa(b), r, itoa(b), on); v != on {
			e.push()
			p.SetTileInfo(k, p.TileName(k), fl^(1<<b))
		}
		u.Tip("mp_bf"+itoa(b), r, fmt.Sprintf(T("Flag bit %d of the block (e.g. solid, deadly, ladder)"), b))
	}
	y += 48
	r2 := gfx.Rect{X: x, Y: y, W: w, H: 22}
	if u.Button("mp_bf2c", r2, "Block flags → characters") {
		e.push()
		n := p.BlockFlagsToChars()
		a.setStatus(fmt.Sprintf(T("%d characters got the flags of their blocks"), n))
	}
	u.Tip("mp_bf2c", r2, "Every character gets the flags of the blocks it is used in (the level tester reads the flags of the characters)")
	return y + 28
}

// mapEventsSection: the number for the event tool and the event layer.
func (a *App) mapEventsSection(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	p := e.p
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 70, H: 22}, "Number", a.th.Text)
	sr := gfx.Rect{X: x + 72, Y: y, W: w - 72 - 28, H: 22}
	e.evVal = u.Spinner("mp_ev", sr, e.evVal, 1, 255, 1, "")
	u.Tip("mp_ev", sr, "Number the event tool puts into the cells (1–255, 0 = nothing)")
	sw := gfx.Rect{X: x + w - 22, Y: y, W: 22, H: 22}
	m.Fill(sw, mapEventColor(byte(e.evVal)))
	m.TextC(font.UI, sw, fmt.Sprintf("%02X", e.evVal), 0xFFFFFF)
	y += 28
	if u.Button("mp_evtool", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Event tool (9)") {
		e.tool, e.pasting = mapEvent, false
	}
	y += 28
	y = u.mapCheck(a, "mp_evshow", x, y, w, "Show events on the map", &e.showEvents)
	n := 0
	for _, v := range p.Events {
		if v != 0 {
			n++
		}
	}
	y = a.fjText(x, y, w, fmt.Sprintf(T("%d cells with events · one byte per cell, exported as its own layer"), n), true)
	if u.ButtonEx("mp_evclr", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Clear all events", false, n > 0) && n > 0 {
		e.push()
		p.Events = nil
	}
	return y + 30
}

// --- extras file (events, animations, block names) beside the .ctm ------------------------------

func mapHasExtras(p *charmap.Project) bool {
	if p.HasExtras() {
		return true
	}
	for k := range p.Tiles {
		if p.TileName(k) != "" || p.TileFlag(k) != 0 {
			return true
		}
	}
	return false
}

// mapSaveExtras writes "<file>.extras" when there is something to keep (or an old one exists).
func (a *App) mapSaveExtras(path string) string {
	p := a.mp.p
	xp := path + ".extras"
	if !mapHasExtras(p) {
		if _, err := a.host.ReadFile(xp); err != nil {
			return ""
		}
	}
	if err := a.host.WriteFile(xp, p.ExtrasJSON()); err != nil {
		return err.Error()
	}
	return fmt.Sprintf(T("events, animations and block names in %s"), filepath.Base(xp))
}

// mapLoadExtras reads "<file>.extras" if there is one.
func (a *App) mapLoadExtras(p *charmap.Project, path string) string {
	data, err := a.host.ReadFile(path + ".extras")
	if err != nil {
		return ""
	}
	if err := p.ApplyExtras(data); err != nil {
		return filepath.Base(path+".extras") + ": " + T(err.Error())
	}
	return fmt.Sprintf(T("with %s"), filepath.Base(path+".extras"))
}
