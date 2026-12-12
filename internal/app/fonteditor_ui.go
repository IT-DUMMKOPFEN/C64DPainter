package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Font editor: window in the look of the paint program (1.1) ------------------

var fntToolTips = [fntToolCount]string{
	"left: set (on a set pixel: clear), right: clear, Shift: straight line",
	"drag a line",
	"drag a rectangle",
	"fill an area",
}

func (a *App) fntFrame() {
	e := a.fnt
	a.edBegin(a.fntKeys)
	if !e.open {
		return
	}
	L := a.edLayout()
	a.edCanvasBack(L.area)
	prevH := 150
	ca := gfx.Rect{X: L.area.X + 20, Y: L.area.Y + 20, W: L.area.W - 40, H: L.area.H - prevH - 50}
	w, h := e.tileSize()
	px := 1 // screen width of a pixel in pixel heights
	if e.f.Multi {
		px = 2
	}
	e.z = max(4, min(ca.W/(w*px), ca.H/h))
	e.zx = e.z * px
	e.canvas = gfx.Rect{X: ca.X + (ca.W-w*e.zx)/2, Y: ca.Y + (ca.H-h*e.z)/2, W: w * e.zx, H: h * e.z}
	a.fntCanvasInput()
	a.fntDrawCanvas()
	a.fntDrawTest(gfx.Rect{X: L.area.X + 12, Y: L.area.Bottom() - prevH - 12, W: L.area.W - 24, H: prevH})
	a.edPanel("fnt.left", L.left, true, a.fntLeft)
	a.edPanel("fnt.right", L.right, false, a.fntRight)
	a.edTools(L.tools, a.fntToolBtns(), nil)
	// status
	left := fntToolNames[e.tool] + ": " + fntToolTips[e.tool]
	if e.f.Multi && e.tool == fntPencil {
		left = "Pencil: left: chosen color (0–3), right: background, Shift: straight line"
	}
	if a.status != "" && a.now-a.statusTime < 4000 {
		left = a.status
	}
	mid := ""
	if e.hx >= 0 {
		mid = fmt.Sprintf("X %2d  Y %2d", e.hx, e.hy)
	}
	right := "Character " + charLabel(e.cur, e.f.Ref == 1)
	if tw, th := e.f.TileSize(); tw*th > 1 {
		var cs []string
		for ty := 0; ty < th; ty++ {
			for tx := 0; tx < tw; tx++ {
				cs = append(cs, fmt.Sprintf("$%02X", e.f.TileChar(e.cur, tx, ty)))
			}
		}
		right = "Tile " + strings.Join(cs, " ")
	}
	mode := "hires"
	if e.f.Multi {
		mode = "multicolor"
	}
	right += "   ·   " + mode
	if e.compare {
		right += "   ·   comparing with the ROM"
	}
	a.edStatus(L.status, left, mid, right)
	a.edMenus("Font editor", "fonts", a.fntMenus(), "Close font editor", a.closeFontEditor)
	a.edEnd()
}

func (a *App) fntExportMap() {
	e := a.fnt
	if e.cmap == nil {
		a.setStatus("First use \"Picture → chars\" to make a map")
		return
	}
	cm := *e.cmap
	f := *e.f
	cm.Font = &f // with the edited characters
	a.fntExportCharMap(&cm, e.cmapName)
}

func (a *App) fntToolBtns() []toolBtn {
	e := a.fnt
	t := func(id, icon string, tool int) toolBtn {
		return edToolBtn(id, icon, fntToolNames[tool]+" ("+fntToolKeys[tool]+")", func() bool { return e.tool == tool }, func() { e.tool = tool })
	}
	return []toolBtn{
		t("fe_t0", "draw", fntPencil), t("fe_t1", "line", fntLine),
		t("fe_t2", "rect", fntRect), t("fe_t3", "fill", fntFill),
		{},
		edToolBtn("fe_grid", "grid", "Grid (G)", func() bool { return e.grid }, func() { e.grid = !e.grid }),
		edToolBtn("fe_cmp", "eye", "Compare with the C64 ROM (B, hires)", func() bool { return e.compare }, func() { e.compare = !e.compare && !e.f.Multi }),
		{},
		edToolBtn("fe_fh", "flipx", "Flip left ↔ right (X)", nil, e.flipH),
		edToolBtn("fe_fv", "flipy", "Flip top ↕ bottom (Y)", nil, e.flipV),
		edToolBtn("fe_rot", "rotate", "Rotate 90° clockwise (T, square hires tiles)", nil, func() {
			if e.canRotate() {
				e.rotate()
			}
		}),
		edToolBtn("fe_inv", "invert", "Invert (I)", nil, e.invert),
		{},
		edToolBtn("fe_undo", "undo", "Undo (Ctrl+Z)", nil, e.doUndo),
		edToolBtn("fe_redo", "redo", "Redo (Ctrl+Y)", nil, e.doRedo),
	}
}

func (a *App) fntMenus() []*Menu {
	e := a.fnt
	f := e.f
	return []*Menu{
		{Title: "File", Items: []MenuItem{
			item("New …", "", func() { a.later(func() { a.modal = &fntNewDialog{} }) }),
			item("Open … (.c64font, .bin, .64c)", "Ctrl+O", func() { a.later(a.fntOpen) }),
			item("Save …", "Ctrl+S", func() { a.later(a.fntSave) }),
			item("Import characters …", "", func() { a.later(a.fntOpenImport) }),
			item("Picture → characters + map …", "", func() { a.later(a.fntOpenPicImport) }),
			sep(),
			head("Export"),
			item("ACME source (.asm) …", "", func() { a.later(func() { a.fntExport("asm") }) }),
			item("Raw character set (.bin, 2048 bytes) …", "", func() { a.later(func() { a.fntExport("bin") }) }),
			item("PNG of all 256 characters …", "", func() { a.later(func() { a.fntExport("png") }) }),
			item("Picture of the characters: PNG (320 × 200) …", "", func() { a.later(func() { a.fntExportPicture("png") }) }),
			item("Picture of the characters: Art Studio / Koala …", "", func() { a.later(func() { a.fntExportPicture("art") }) }),
			{Label: "Picture made of characters (.asm, data, .prg) …", Action: func() { a.later(a.fntExportMap) }, Enabled: func() bool { return e.cmap != nil }},
			sep(),
			item("Close font editor", "", func() { a.later(a.closeFontEditor) }),
		}},
		{Title: "Edit", Items: []MenuItem{
			item("Undo", "Ctrl+Z", e.doUndo),
			item("Redo", "Ctrl+Y", e.doRedo),
			sep(),
			item("Select all characters", "Ctrl+A", e.selectAll),
			{Label: "Select one character", Key: "Esc", Action: func() { e.selA, e.selB = e.cur, e.cur }, Enabled: func() bool { return len(e.selChars()) > 1 }},
			sep(),
			item("Copy", "Ctrl+C", e.copyTile),
			{Label: "Paste", Key: "Ctrl+V", Action: e.pasteTile, Enabled: func() bool { return e.clip != nil }},
			item("Clear", "Del", e.clear),
			item("Back to the ROM character", "", e.restore),
			item("Invert", "I", e.invert),
			sep(),
			item("Flip left ↔ right", "X", e.flipH),
			item("Flip top ↕ bottom", "Y", e.flipV),
			{Label: "Rotate 90° clockwise", Key: "T", Action: e.rotate, Enabled: e.canRotate},
			item("Shift left", "Alt+←", func() { e.shift(-1, 0) }),
			item("Shift right", "Alt+→", func() { e.shift(1, 0) }),
			item("Shift up", "Alt+↑", func() { e.shift(0, -1) }),
			item("Shift down", "Alt+↓", func() { e.shift(0, 1) }),
			sep(),
			item("Inverse half (128–255 = inverted 0–127)", "", func() { e.push(); f.MakeInverse() }),
		}},
		{Title: "Character set", Items: []MenuItem{
			check("Hires", "", func() bool { return !f.Multi }, func() { e.setMulti(false) }),
			check("Multicolor", "C", func() bool { return f.Multi }, func() { e.setMulti(true) }),
			sep(),
			head("Tile size"),
			check("1 × 1", "", func() bool { return f.Tile == 0 }, func() { f.Tile = 0 }),
			check("2 × 1", "", func() bool { return f.Tile == 1 }, func() { f.Tile = 1 }),
			check("1 × 2", "", func() bool { return f.Tile == 2 }, func() { f.Tile = 2 }),
			check("2 × 2", "", func() bool { return f.Tile == 3 }, func() { f.Tile = 3 }),
			sep(),
			head("Reference ROM"),
			check("Upper case", "", func() bool { return f.Ref == 0 }, func() { f.Ref = 0 }),
			check("Lower case", "", func() bool { return f.Ref == 1 }, func() { f.Ref = 1 }),
		}},
		{Title: "View", Items: []MenuItem{
			check("Grid", "G", func() bool { return e.grid }, func() { e.grid = !e.grid }),
			{Label: "Compare with the C64 ROM", Key: "B", Check: func() bool { return e.compare }, Action: func() { e.compare = !e.compare && !f.Multi }, Enabled: func() bool { return !f.Multi }},
		}},
		{Title: "Help", Items: []MenuItem{
			item("Font editor help", "F1", func() { a.openHelp("fonts") }),
		}},
	}
}

// fntLeft: mode, tiles, editing and the reference ROM.
func (a *App) fntLeft(x, y, w int) int {
	e := a.fnt
	u := &a.ui
	m := a.img
	th := a.th
	f := e.f
	bw := (w - 4) / 2
	var open bool
	if y, open = a.edSection("fnt.Mode", "Mode", y, 0); open {
		for i, n := range []string{"Hires", "Multicolor"} {
			br := gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}
			if u.ButtonEx("fe_mode"+itoa(i), br, n, f.Multi == (i == 1), true) {
				e.setMulti(i == 1)
			}
			u.Tip("fe_mode"+itoa(i), br, []string{"8 × 8 pixels in the character color", "4 × 8 double wide pixels in four colors (the bits stay, as on the C64) – C switches"}[i])
		}
		y += 28
		if e.compare {
			m.Fill(gfx.Rect{X: x, Y: y + 3, W: 10, H: 10}, 0x40C040)
			m.Text(font.UI, x+14, y, "new", th.TextDim)
			m.Fill(gfx.Rect{X: x + 54, Y: y + 3, W: 10, H: 10}, 0xD04040)
			m.Text(font.UI, x+68, y, "removed (ROM compare)", th.TextDim)
			y += 22
		}
		y += 2
	}
	if y, open = a.edSection("fnt.Tile", "Tile size", y, 0); open {
		qw := (w - 12) / 4
		for i, n := range c64.TileNames {
			if u.ButtonEx("fe_ts"+itoa(i), gfx.Rect{X: x + i*(qw+4), Y: y, W: qw, H: 22}, n, f.Tile == i, true) {
				f.Tile = i
			}
		}
		y += 26
		if f.Tile > 0 {
			for i, n := range []string{"Neighbors", "Quarters"} {
				br := gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}
				if u.ButtonEx("fe_tl"+itoa(i), br, n, f.TileLayout == i, true) {
					f.TileLayout = i
				}
				u.Tip("fe_tl"+itoa(i), br, []string{"Next character to the right (+1) and below (+16) in the grid", "Right +64, below +128 (classic 2×2 fonts)"}[i])
			}
			y += 26
		}
		y += 4
	}
	if y, open = a.edSection("fnt.Edit", "Edit", y, 0); open {
		ops := []struct {
			id, label, tip string
			f              func()
			ok             bool
		}{
			{"fe_sl", "Shift ←", "Alt+←", func() { e.shift(-1, 0) }, true},
			{"fe_sr", "Shift →", "Alt+→", func() { e.shift(1, 0) }, true},
			{"fe_su", "Shift ↑", "Alt+↑", func() { e.shift(0, -1) }, true},
			{"fe_sd", "Shift ↓", "Alt+↓", func() { e.shift(0, 1) }, true},
			{"fe_cp", "Copy", "Ctrl+C", e.copyTile, true},
			{"fe_pa", "Paste", "Ctrl+V", e.pasteTile, e.clip != nil},
			{"fe_clr", "Clear", "Del", e.clear, true},
			{"fe_org", "Original", "Back to the character of the C64 ROM", e.restore, true},
		}
		for i, o := range ops {
			br := gfx.Rect{X: x + (i%2)*(bw+4), Y: y + (i/2)*26, W: bw, H: 22}
			if u.ButtonEx(o.id, br, o.label, false, o.ok) {
				o.f()
			}
			u.Tip(o.id, br, o.tip)
		}
		y += (len(ops)+1)/2*26 + 2
		br := gfx.Rect{X: x, Y: y, W: w, H: 24}
		if u.Button("fe_mkinv", br, "Inverse half (128–255)") {
			e.push()
			f.MakeInverse()
		}
		u.Tip("fe_mkinv", br, "Characters 128–255 become the inverted characters 0–127")
		y += 32
	}
	if y, open = a.edSection("fnt.Ref", "Reference ROM", y, 0); open {
		for i, n := range []string{"Upper case", "Lower case"} {
			if u.ButtonEx("fe_ref"+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}, n, f.Ref == i, true) {
				f.Ref = i
			}
		}
		y += 30
	}
	if y, open = a.edSection("fnt.Picture", "Picture → characters", y, 0); open {
		br := gfx.Rect{X: x, Y: y, W: w, H: 24}
		if u.Button("fe_pic", br, "Picture → chars …") {
			a.later(a.fntOpenPicImport)
		}
		u.Tip("fe_pic", br, "Turn a 320 × 200 picture into a character set plus a 40 × 25 map (equal characters only once)")
		y += 28
		br = gfx.Rect{X: x, Y: y, W: w, H: 24}
		if u.ButtonEx("fe_map", br, "Export map (.asm, PRG) …", false, e.cmap != nil) {
			a.later(a.fntExportMap)
		}
		u.Tip("fe_map", br, "The picture made of characters: program .asm, data .asm and PRG")
		y += 30
	}
	if y, open = a.edSection("fnt.ExpPic", "Export picture", y, 0); open {
		bkind := ".art (Art Studio) …"
		if f.Multi {
			bkind = ".kla (Koala) …"
		}
		bw2 := (w - 4) / 2
		br := gfx.Rect{X: x, Y: y, W: bw2, H: 24}
		if u.Button("fe_xpng", br, "PNG …") {
			a.later(func() { a.fntExportPicture("png") })
		}
		u.Tip("fe_xpng", br, "All 256 characters one after another, 40 per row, as a 320 × 200 picture")
		br.X += bw2 + 4
		if u.Button("fe_xart", br, bkind) {
			a.later(func() { a.fntExportPicture("art") })
		}
		u.Tip("fe_xart", br, "All 256 characters one after another, 40 per row, as a C64 bitmap (hires: Art Studio, multicolor: Koala)")
		y += 30
		if e.cmap != nil {
			m.Text(font.UI, x, y, gfx.Elide(font.UI, "Map: "+e.cmapName, w), th.TextDim)
			y += 20
		}
	}
	if e.path != "" {
		y += 4
		for _, ln := range wrapText(font.UI, filepath.Base(e.path), w) {
			m.Text(font.UI, x, y, ln, th.TextDim)
			y += font.UI.Height + 2
		}
	}
	return y
}

// fntRight: the 256 characters and the colors.
func (a *App) fntRight(x, y, w int) int {
	e := a.fnt
	u := &a.ui
	m := a.img
	th := a.th
	f := e.f
	pal := a.pal.Colors
	var open bool
	if y, open = a.edSection("fnt.Chars", "Characters", y, 0); open {
		cell := min(18, w/16)
		gr := gfx.Rect{X: x, Y: y, W: 16 * cell, H: 16 * cell}
		m.Fill(gr, pal[f.BG])
		tw, thh := f.TileSize()
		inTile := map[int]bool{}
		for ty := 0; ty < thh; ty++ {
			for tx := 0; tx < tw; tx++ {
				inTile[f.TileChar(e.cur, tx, ty)] = true
			}
		}
		a.fntGridInput(gr, cell)
		multi := len(e.selChars()) > 1
		for c := 0; c < 256; c++ {
			cx, cy := gr.X+(c%16)*cell, gr.Y+(c/16)*cell
			a.fntGlyph(f, c, cx+1, cy+1, 2)
			br := gfx.Rect{X: cx, Y: cy, W: cell, H: cell}
			if multi && e.inSel(c) {
				m.FillA(br, 0xFFFFFF, 70)
			}
			if inTile[c] {
				m.Frame(br, 0xFFFFFF)
				if c == e.cur {
					m.Frame(br.Inset(-1), 0x000000)
				}
			}
		}
		if multi {
			x0, y0, x1, y1 := e.selRect()
			dashedFrame(m, gfx.Rect{X: gr.X + x0*cell, Y: gr.Y + y0*cell, W: (x1 - x0 + 1) * cell, H: (y1 - y0 + 1) * cell}, 0xFFFFFF, 0, int(a.now/80)%8)
			a.needAnim = true
		}
		m.Frame(gr.Inset(-1), th.Border)
		y += gr.H + 8
		if multi {
			m.Text(font.UI, x, y, fmt.Sprintf("%d characters selected", len(e.selChars())), th.Text)
		} else {
			m.Text(font.UI, x, y, charLabel(e.cur, f.Ref == 1), th.Text)
		}
		m.TextR(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 16}, "drag: select", th.TextDim)
		y += 20
		for _, ln := range wrapText(font.UI, "Clear, invert, flip, copy and paste work on all selected characters.", w) {
			m.Text(font.UI, x, y, ln, th.TextDim)
			y += font.UI.Height + 2
		}
		y += 6
	}
	if y, open = a.edSection("fnt.Colors", "Colors", y, 0); open {
		type slotInfo struct {
			v         int
			name, reg string
			col       *uint8
		}
		slots := []slotInfo{{0, "Background", "$D021", &f.BG}, {1, "Character color", "color RAM", &f.FG}}
		if f.Multi {
			slots = []slotInfo{{0, "Background", "$D021", &f.BG}, {1, "Multicolor 1", "$D022", &f.MC1},
				{2, "Multicolor 2", "$D023", &f.MC2}, {3, "Character color (0–7)", "color RAM", &f.FG}}
		}
		var cur *uint8
		curIsChar := false
		for _, sl := range slots {
			br := gfx.Rect{X: x, Y: y, W: w, H: 23}
			if u.ButtonEx("fe_slot"+itoa(sl.v), br, "", e.slot == sl.v, true) {
				e.slot = sl.v
			}
			u.Tip("fe_slot"+itoa(sl.v), br, "Key "+itoa(sl.v))
			tc := th.Text
			if e.slot == sl.v {
				cur = sl.col
				curIsChar = sl.col == &f.FG
				tc = th.AccentText
			}
			sw := gfx.Rect{X: br.X + 4, Y: br.Y + 4, W: 26, H: br.H - 8}
			m.Fill(sw, pal[f.SlotColor(sl.v)])
			m.Frame(sw, th.BtnBorder)
			m.TextL(font.UI, gfx.Rect{X: br.X + 38, Y: br.Y, W: br.W - 40, H: br.H}, itoa(sl.v)+"  "+sl.name, tc)
			m.TextR(font.UI, gfx.Rect{X: br.X, Y: br.Y, W: br.W - 6, H: br.H}, sl.reg, tc)
			y += 26
		}
		if cur == nil {
			cur = &f.FG
			curIsChar = true
		}
		y += 4
		limit := 16
		if f.Multi && curIsChar {
			limit = 8 // the character color of a multicolor character is 0–7
		}
		target := cur
		ph := a.toolPalette("fe_pal", x, y, w, int(*cur), func(c int) {
			if c < limit {
				*target = uint8(c)
			}
		})
		if limit < 16 {
			sw := w / 8
			m.FillA(gfx.Rect{X: x, Y: y + sw - 4, W: w, H: sw - 6}, th.Panel, 170)
		}
		y += ph + 8
	}
	return y
}
