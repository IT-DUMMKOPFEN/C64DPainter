package app

import (
	"fmt"
	"path/filepath"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- PETSCII editor: window in the look of the paint program (1.1) ---------------

func (a *App) petFrame() {
	e := a.pet
	e.dropOpen = false
	a.edBegin(a.petKeys)
	if !e.open {
		return
	}
	L := a.edLayout()
	a.edCanvasBack(L.area)
	// the screen as large as possible; the border shrinks first (at least 8 pixels)
	area := L.area.Inset(10)
	z := max(1, min(area.W/336, area.H/216))
	bx := clampI((area.W/z-320)/2, 0, 32)
	by := clampI((area.H/z-200)/2, 0, 35)
	e.zoom = z
	fw, fh := (320+2*bx)*z, (200+2*by)*z
	fr := gfx.Rect{X: area.X + (area.W-fw)/2, Y: area.Y + (area.H-fh)/2, W: fw, H: fh}
	e.canvas = gfx.Rect{X: fr.X + bx*z, Y: fr.Y + by*z, W: 320 * z, H: 200 * z}
	a.petCanvasInput()
	a.petDrawCanvas(fr)
	a.edPanel("pet.left", L.left, true, a.petLeft)
	a.edPanel("pet.right", L.right, false, a.petRight)
	a.edTools(L.tools, a.petToolBtns(), nil)
	left := petToolNames[e.tool] + ": " + petToolTips[e.tool]
	if a.status != "" && a.now-a.statusTime < 4000 {
		left = a.status
	}
	mid := ""
	if e.hoverCell >= 0 {
		c := e.hoverCell
		mid = fmt.Sprintf("Col %2d  Row %2d   $%02X  %s", c%c64.PetCols, c/c64.PetCols, e.scr.Chars[c], c64.ColorNames[e.scr.Colors[c]])
	}
	set := "upper case"
	if e.scr.Lower {
		set = "lower case"
	}
	a.edStatus(L.status, left, mid, fmt.Sprintf("Character $%02X   ·   %s   ·   %s", e.ch, set, c64.ColorNames[e.color]))
	a.edMenus("PETSCII editor", "petscii", a.petMenus(), "Close PETSCII editor", a.closePetscii)
	a.edEnd()
}

func (a *App) petToolBtns() []toolBtn {
	e := a.pet
	icons := [petToolCount]string{"draw", "colorize", "charonly", "eraser", "stamp", "text", "select", "quarter"}
	var b []toolBtn
	for i := 0; i < petToolCount; i++ {
		i := i
		b = append(b, edToolBtn("pt_t"+itoa(i), icons[i], petToolNames[i]+": "+petToolTips[i],
			func() bool { return e.tool == i }, func() { e.tool = i; e.selecting = false }))
	}
	return append(b,
		toolBtn{},
		edToolBtn("pt_grid", "grid", "Grid (G)", func() bool { return e.grid }, func() { e.grid = !e.grid }),
		edToolBtn("pt_inv", "invert", "Invert the character (F)", nil, func() { e.ch ^= 0x80 }),
		toolBtn{},
		edToolBtn("pt_undo", "undo", "Undo (Ctrl+Z)", nil, e.doUndo),
		edToolBtn("pt_redo", "redo", "Redo (Ctrl+Y)", nil, e.doRedo),
	)
}

func (a *App) petMenus() []*Menu {
	e := a.pet
	tools := []MenuItem{}
	for i := 0; i < petToolCount; i++ {
		i := i
		tools = append(tools, check(petToolNames[i], itoa(i+1), func() bool { return e.tool == i }, func() { e.tool = i; e.selecting = false }))
	}
	arr := []MenuItem{}
	for i, p := range petArrangements {
		i := i
		arr = append(arr, check(p.name, "", func() bool { return e.arrange == i }, func() { e.arrange = i; e.charScroll = 0 }))
	}
	setLower := func(v bool) func() {
		return func() {
			if e.scr.Lower != v {
				e.push()
				e.scr.Lower = v
			}
		}
	}
	return []*Menu{
		{Title: "File", Items: []MenuItem{
			item("New (empty screen)", "", func() { a.later(a.petNew) }),
			item("Convert the picture or an image …", "", func() { a.later(a.petOpenConvert) }),
			item("Open … (.petmate)", "Ctrl+O", func() { a.later(a.petOpen) }),
			item("Save … (.petmate)", "Ctrl+S", func() { a.later(a.petSave) }),
			sep(),
			head("Export"),
			item("C64 program (.prg) …", "", func() { a.later(func() { a.petExport("prg") }) }),
			item("ACME source (.asm) …", "", func() { a.later(func() { a.petExport("asm") }) }),
			item("PNG with border (384 × 272) …", "", func() { a.later(func() { a.petExport("png") }) }),
			sep(),
			item("Close PETSCII editor", "", func() { a.later(a.closePetscii) }),
		}},
		{Title: "Edit", Items: []MenuItem{
			item("Undo", "Ctrl+Z", e.doUndo),
			item("Redo", "Ctrl+Y", e.doRedo),
			sep(),
			item("Shift screen left", "Alt+←", func() { e.shift(-1, 0) }),
			item("Shift screen right", "Alt+→", func() { e.shift(1, 0) }),
			item("Shift screen up", "Alt+↑", func() { e.shift(0, -1) }),
			item("Shift screen down", "Alt+↓", func() { e.shift(0, 1) }),
			sep(),
			{Label: "Drop the brush", Key: "Esc", Action: func() { e.brush, e.selecting = nil, false }, Enabled: func() bool { return e.brush != nil }},
		}},
		{Title: "Tools", Items: tools},
		{Title: "Characters", Items: append([]MenuItem{
			check("Upper case set", "", func() bool { return !e.scr.Lower }, setLower(false)),
			check("Lower case set", "", func() bool { return e.scr.Lower }, setLower(true)),
			sep(),
			item("Invert the character", "F", func() { e.ch ^= 0x80 }),
			item("Previous color", "Q", func() { e.color = (e.color + 15) & 15 }),
			item("Next color", "E", func() { e.color = (e.color + 1) & 15 }),
			sep(),
			head("Arrangement"),
		}, arr...)},
		{Title: "View", Items: []MenuItem{
			check("Grid", "G", func() bool { return e.grid }, func() { e.grid = !e.grid }),
		}},
		{Title: "Help", Items: []MenuItem{
			item("PETSCII editor help", "F1", func() { a.openHelp("petscii") }),
		}},
	}
}

// petLeft: the character and the screen colors.
func (a *App) petLeft(x, y, w int) int {
	e := a.pet
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	var open bool
	if y, open = a.edSection("pet.Char", "Character", y, 0); open {
		big := gfx.Rect{X: x, Y: y, W: 64, H: 64}
		a.petGlyph(big.X, big.Y, 8, e.ch, pal[e.color], pal[e.scr.BG], e.scr.Lower)
		m.Frame(big.Inset(-1), th.Border)
		m.Text(font.UI, x+74, y+4, fmt.Sprintf("$%02X  (%d)", e.ch, e.ch), th.Text)
		if u.Button("pt_invb", gfx.Rect{X: x + 74, Y: y + 26, W: w - 74, H: 22}, "Invert (F)") {
			e.ch ^= 0x80
		}
		y += 74
		if e.tool == petBrush && e.brush != nil {
			if u.Button("pt_bclr", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Drop brush (Esc)") {
				e.brush = nil
			}
			y += 28
		}
		y += 2
	}
	if e.tool == petSelect {
		if y, open = a.edSection("pet.Sel", "Selection", y, 0); open {
			bw := (w - 4) / 2
			btn := func(i int, id, label string, f func()) {
				if u.ButtonEx(id, gfx.Rect{X: x + (i%2)*(bw+4), Y: y + (i/2)*26, W: bw, H: 22}, label, false, e.sel) && e.sel {
					f()
				}
			}
			btn(0, "pt_sinv", "Invert (I)", e.selInvert)
			btn(1, "pt_sdel", "Delete (Del)", e.selClear)
			btn(2, "pt_smx", "Mirror ↔ (X)", func() { e.selMirror(true) })
			btn(3, "pt_smy", "Mirror ↕ (Y)", func() { e.selMirror(false) })
			btn(4, "pt_srot", "Turn 180°", e.selRotate)
			btn(5, "pt_sbr", "Use as brush", e.selBrush)
			y += 3 * 26
			if u.Button("pt_sall", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Select all (Ctrl+A)") {
				e.selAll()
			}
			y += 26
			for _, ln := range wrapText(font.UI, "Drag inside the selection to place a copy elsewhere.", w) {
				m.Text(font.UI, x, y, ln, th.TextDim)
				y += font.UI.Height + 2
			}
			y += 6
		}
	}
	if y, open = a.edSection("pet.Set", "Character set", y, 0); open {
		bw := (w - 4) / 2
		for i, n := range []string{"Upper case", "Lower case"} {
			if u.ButtonEx("pt_cs"+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}, n, e.scr.Lower == (i == 1), true) && e.scr.Lower != (i == 1) {
				e.push()
				e.scr.Lower = i == 1
			}
		}
		y += 30
	}
	colRow := func(key, title string, cur *uint8, id string) {
		var open bool
		if y, open = a.edSection(key, title, y, 0); !open {
			return
		}
		y += a.toolPalette(id, x, y, w, int(*cur), func(c int) {
			if *cur != uint8(c) {
				e.push()
				*cur = uint8(c)
			}
		}) + 8
	}
	colRow("pet.BG", "Background ($D021)", &e.scr.BG, "pt_bg")
	colRow("pet.Border", "Border ($D020)", &e.scr.Border, "pt_bo")
	if e.path != "" {
		y += 4
		for _, ln := range wrapText(font.UI, filepath.Base(e.path), w) {
			m.Text(font.UI, x, y, ln, th.TextDim)
			y += font.UI.Height + 2
		}
	}
	return y
}

// petRight: the characters and the color.
func (a *App) petRight(x, y, w int) int {
	e := a.pet
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	var open bool
	if y, open = a.edSection("pet.Chars", "Characters", y, 0); open {
		// arrangement: < name >
		n := len(petArrangements)
		e.arrange = clampI(e.arrange, 0, n-1)
		ab := 28
		if u.Button("pt_arl", gfx.Rect{X: x, Y: y, W: ab, H: 24}, "<") {
			e.arrange = (e.arrange + n - 1) % n
			e.charScroll = 0
		}
		mid := gfx.Rect{X: x + ab + 4, Y: y, W: w - 2*ab - 8, H: 24}
		m.Fill(mid, th.Btn)
		m.Frame(mid, th.BtnBorder)
		m.TextC(font.UI, mid, gfx.Elide(font.UI, petArrangements[e.arrange].name, mid.W-8), th.Text)
		u.Tip("pt_arm", mid, "Arrangement of the characters (also in the Characters menu)")
		if c, _ := u.press("pt_arm", mid, 0); c {
			e.arrange = (e.arrange + 1) % n
			e.charScroll = 0
		}
		if u.Button("pt_arr", gfx.Rect{X: mid.Right() + 4, Y: y, W: ab, H: 24}, ">") {
			e.arrange = (e.arrange + 1) % n
			e.charScroll = 0
		}
		y += 32
		// character grid: 16 columns
		codes := e.codes()
		cs := 2
		cell := min(8*cs+2, w/16)
		cols := 16
		rows := (len(codes) + cols - 1) / cols
		gh := min(rows, 16) * cell
		gr := gfx.Rect{X: x, Y: y, W: cols * cell, H: gh}
		maxScroll := max(0, rows*cell-gh)
		if u.hover(gr) && a.in.Wheel != 0 && !u.wheelUsed {
			e.charScroll -= a.in.Wheel * cell * 2
			u.wheelUsed = true
		}
		e.charScroll = clampI(e.charScroll, 0, maxScroll)
		m.Fill(gr, pal[e.scr.BG])
		old := m.SetClip(gr.Intersect(m.Clip))
		for i, code := range codes {
			cx := gr.X + (i%cols)*cell
			cy := gr.Y + (i/cols)*cell - e.charScroll
			if cy+cell < gr.Y || cy > gr.Bottom() {
				continue
			}
			a.petGlyph(cx+1, cy+1, cs, uint8(code), pal[e.color], 0xFFFFFFFF, e.scr.Lower)
			br := gfx.Rect{X: cx, Y: cy, W: cell, H: cell}
			if uint8(code) == e.ch {
				m.Frame(br, 0xFFFFFF)
				m.Frame(br.Inset(-1), 0x000000)
			}
			if gr.Contains(a.in.MX, a.in.MY) {
				if c, _ := u.press(fmt.Sprintf("pt_c%d", i), br, 0); c {
					e.ch = uint8(code)
					if e.tool == petErase || e.tool == petColorize || e.tool == petBrush {
						e.tool = petDraw
					}
				}
			}
		}
		m.SetClip(old)
		m.Frame(gr.Inset(-1), th.Border)
		y += gh + 8
		m.Text(font.UI, x, y, "W A S D: move in the characters", th.TextDim)
		y += 26
	}
	if y, open = a.edSection("pet.Color", "Color", y, 0); open {
		m.Text(font.UI, x, y, "Q / E: previous / next", th.TextDim)
		y += 20
		y += a.toolPalette("pt_col", x, y, w, int(e.color), func(c int) { e.color = uint8(c) }) + 8
	}
	return y
}
