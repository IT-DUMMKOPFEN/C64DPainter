package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"
	"time"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/c64emu"
	"c64dpainter/internal/charmap"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
	"c64dpainter/internal/intro"
)

// --- Map editor: window, panels, menus, files ----------------------------------------------------

func romChar(c int) []byte { return c64.CharsetUpper[c*8 : c*8+8] }

func (a *App) mapFrame() {
	e := a.mp
	a.edBegin(a.mapKeys)
	if !e.open {
		return
	}
	L := a.edLayout()
	a.edCanvasBack(L.area)
	e.canvas = L.area.Inset(6)
	e.clampView()
	a.mapCanvasInput()
	a.mapDrawCanvas()
	a.edPanel("mp.left", L.left, true, a.mapLeft)
	a.edPanel("mp.right", L.right, false, a.mapRight)
	a.edTools(L.tools, a.mapToolBtns(), nil)
	left := T(mapToolNames[e.tool]) + ": " + T(mapToolTips[e.tool])
	if e.pasting {
		left = T("Click to paste the copy; right button or Esc stops")
	}
	if a.status != "" && a.now-a.statusTime < 5000 {
		left = a.status
	}
	mid := ""
	if e.hover {
		c := e.p.At(e.hx, e.hy)
		mid = fmt.Sprintf(T("X %d  Y %d  ·  screen %d/%d  ·  $%02X"), e.hx, e.hy, e.hx/40, e.hy/25, c)
		if v := e.p.Event(e.hx, e.hy); v != 0 {
			mid += fmt.Sprintf(T("  ·  event %d"), v)
		}
	}
	right := fmt.Sprintf(T("%d × %d characters  ·  %d blocks  ·  zoom %d×"), e.p.W, e.p.H, len(e.p.Tiles), e.zoom)
	a.edStatus(L.status, left, mid, right)
	a.edMenus(e.title(), "mapeditor", a.mapMenus(), "Close the map editor", a.closeMapEditor)
	a.edEnd()
}

func (a *App) mapToolBtns() []toolBtn {
	e := a.mp
	var b []toolBtn
	for i := 0; i < mapToolCount; i++ {
		i := i
		b = append(b, edToolBtn("mp_t"+itoa(i), mapToolIcons[i], T(mapToolNames[i])+": "+T(mapToolTips[i]),
			func() bool { return e.tool == i }, func() { e.tool = i; e.pasting = false }))
	}
	z := func(d int) func() {
		return func() { e.setZoom(e.zoom+d, e.canvas.X+e.canvas.W/2, e.canvas.Y+e.canvas.H/2) }
	}
	return append(b,
		toolBtn{},
		edToolBtn("mp_zin", "zoomin", "Zoom in (+)", nil, z(1)),
		edToolBtn("mp_zout", "zoomout", "Zoom out (−)", nil, z(-1)),
		edToolBtn("mp_grid", "grid", "Character grid (G)", func() bool { return e.grid }, func() { e.grid = !e.grid }),
		edToolBtn("mp_play", "play", "Try the viewer (joystick: cursor keys)", nil, func() { a.later(a.mapTryViewer) }),
		edToolBtn("mp_level", "eye", "Play the level (level tester)", nil, func() { a.later(a.mapTryLevel) }),
		toolBtn{},
		edToolBtn("mp_undo", "undo", "Undo (Ctrl+Z)", nil, e.doUndo),
		edToolBtn("mp_redo", "redo", "Redo (Ctrl+Y)", nil, e.doRedo),
		toolBtn{},
		edToolBtn("mp_help", "help", "Map editor help (F1)", nil, func() { a.openHelp("mapeditor") }),
	)
}

func (a *App) mapMenus() []*Menu {
	e := a.mp
	hasSel := func() bool { return e.sel }
	exp := func(kind string) func() { return func() { a.later(func() { a.mapExport(kind) }) } }
	return []*Menu{
		{Title: "File", Items: []MenuItem{
			item("New map …", "", func() { a.modal = &mapNewDialog{w: e.p.W, h: e.p.H, tw: e.p.TileW, th: e.p.TileH} }),
			item("Open CharPad project (.ctm) …", "Ctrl+O", func() { a.later(a.mapOpen) }),
			item("Save", "Ctrl+S", func() { a.later(func() { a.mapSave(false) }) }),
			item("Save as CharPad 9 (CharPad Pro / Free 2.8) …", "", func() { a.later(func() { e.version = 9; a.mapSave(true) }) }),
			item("Save as CharPad 5 (older CharPad 2.x) …", "", func() { a.later(func() { e.version = 5; a.mapSave(true) }) }),
			sep(),
			item("Load character set …", "", func() { a.later(a.mapLoadCharset) }),
			item("Picture → map: open a picture …", "", func() { a.later(a.mapOpenPicture) }),
			{Label: "Picture → map: the current picture", Action: func() { a.later(a.mapFromCurrentPicture) }, Enabled: func() bool { return a.pic != nil }},
			sep(),
			head("Export"),
			item("Viewer for the C64 (.prg) …", "", exp("prg")),
			item("Scrolling viewer (.prg) …", "", exp("scroll")),
			item("Level tester (.prg) …", "", exp("level")),
			item("ACME source with everything (.asm) …", "", exp("asm")),
			item("Map as picture (.png) …", "", exp("png")),
			item("Character set (.bin) …", "", exp("chars")),
			item("Character colours (.bin) …", "", exp("colors")),
			item("Map of characters (.bin) …", "", exp("map")),
			item("Blocks and map of blocks (.bin) …", "", exp("tiles")),
			{Label: "Event layer (.bin) …", Action: exp("events"), Enabled: func() bool { return e.p.HasEvents() }},
			sep(),
			item("Close the map editor", "", func() { a.later(a.closeMapEditor) }),
		}},
		{Title: "Edit", Items: []MenuItem{
			item("Undo", "Ctrl+Z", e.doUndo),
			item("Redo", "Ctrl+Y", e.doRedo),
			sep(),
			item("Select all", "Ctrl+A", func() { e.tool = mapSelect; e.sel, e.s0x, e.s0y, e.s1x, e.s1y = true, 0, 0, e.p.W-1, e.p.H-1 }),
			{Label: "Copy", Key: "Ctrl+C", Action: e.copySel, Enabled: hasSel},
			{Label: "Cut", Key: "Ctrl+X", Action: func() { e.copySel(); e.deleteSel() }, Enabled: hasSel},
			{Label: "Paste", Key: "Ctrl+V", Action: func() { e.pasting = true }, Enabled: func() bool { return e.clip != nil }},
			{Label: "Delete", Key: "Del", Action: e.deleteSel, Enabled: hasSel},
			sep(),
			{Label: "Selection → new blocks", Key: "Ctrl+B", Action: func() {
				if n := e.selToBlocks(); n > 0 {
					a.setStatus(fmt.Sprintf(T("%d new blocks"), n))
				}
			}, Enabled: hasSel},
		}},
		{Title: "View", Items: []MenuItem{
			check("Character grid", "G", func() bool { return e.grid }, func() { e.grid = !e.grid }),
			check("Block grid", "", func() bool { return e.blockGrid }, func() { e.blockGrid = !e.blockGrid }),
			check("C64 screens (40 × 25)", "", func() bool { return e.screenGrid }, func() { e.screenGrid = !e.screenGrid }),
			check("Show events", "", func() bool { return e.showEvents }, func() { e.showEvents = !e.showEvents }),
			check("Animate characters", "", func() bool { return e.anim }, func() { e.anim = !e.anim }),
			check("Show collision flags", "", func() bool { return e.showFlags }, func() { e.showFlags = !e.showFlags }),
			sep(),
			item("Try the viewer", "", func() { a.later(a.mapTryViewer) }),
			item("Try the scrolling viewer", "", func() { a.later(a.mapTryScroll) }),
			item("Play the level", "", func() { a.later(a.mapTryLevel) }),
			sep(),
			item("Zoom in", "+", func() { e.setZoom(e.zoom+1, e.canvas.X+e.canvas.W/2, e.canvas.Y+e.canvas.H/2) }),
			item("Zoom out", "−", func() { e.setZoom(e.zoom-1, e.canvas.X+e.canvas.W/2, e.canvas.Y+e.canvas.H/2) }),
			item("To the start of the map", "Home", func() { e.sx, e.sy = 0, 0 }),
		}},
		{Title: "Help", Items: []MenuItem{
			item("Map editor help", "F1", func() { a.openHelp("mapeditor") }),
		}},
	}
}

// mapLeft: the character, its colour, the character set and the screen colours.
func (a *App) mapLeft(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	p := e.p
	var open bool
	if y, open = a.edSection("mp.Char", "Character", y, 0); open {
		y = a.mapCharSection(x, y, w)
	}
	if y, open = a.edSection("mp.Set", "Character set", y, 0); open {
		// pages of 256 characters (more than one page as in CharPad Pro)
		pages := (p.N() + charmap.SetChars - 1) / charmap.SetChars
		e.page = clampI(e.page, 0, pages-1)
		base := e.page * charmap.SetChars
		if pages > 1 {
			if u.Button("mp_pprev", gfx.Rect{X: x, Y: y, W: 26, H: 22}, "◂") {
				e.page = (e.page + pages - 1) % pages
			}
			mid := gfx.Rect{X: x + 30, Y: y, W: w - 60, H: 22}
			m.TextC(font.UI, mid, fmt.Sprintf(T("Page %d/%d · $%03X–$%03X"), e.page+1, pages, base, min(p.N(), base+256)-1), th.Text)
			if u.Button("mp_pnext", gfx.Rect{X: x + w - 26, Y: y, W: 26, H: 22}, "▸") {
				e.page = (e.page + 1) % pages
			}
			base = e.page * charmap.SetChars
			y += 26
		}
		// 16 × 16 characters, each 8 × 8 pixels in a cell of 13
		cell := w / 16
		grid := gfx.Rect{X: x, Y: y, W: cell * 16, H: cell * 16}
		m.Fill(grid, pal[p.BG&15])
		for i := 0; i < charmap.SetChars && base+i < p.N(); i++ {
			c := base + i
			cx, cy := x+(i%16)*cell, y+(i/16)*cell
			a.mapGlyph(cx+(cell-8)/2, cy+(cell-8)/2, 1, uint16(c))
			if uint16(c) == e.ch {
				m.Frame(gfx.Rect{X: cx, Y: cy, W: cell, H: cell}, 0xFFFFFF)
			}
		}
		if u.hover(grid) {
			c := base + ((a.in.MY-y)/cell)*16 + (a.in.MX-x)/cell
			if c >= base && c < min(p.N(), base+256) {
				u.Tip("mp_cs", grid, fmt.Sprintf("$%s (%d)", mapHex(p, c), c))
				if a.in.Pressed[0] && !u.blocked {
					e.ch = uint16(c)
					if e.tool != mapFill && e.tool != mapRect {
						e.tool = mapDraw
					}
					e.pasting = false
				}
			}
		}
		y += grid.H + 6
		bw := (w - 4) / 2
		if u.Button("mp_lcs", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Load …") {
			a.later(a.mapLoadCharset)
		}
		if u.Button("mp_rom", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "C64 set") {
			e.push()
			e.loadROMCharset()
		}
		u.Tip("mp_lcs", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "A font made with C64 DPainter (.c64font), a CharPad project or a C64 character set (.64c, .bin, .chr)")
		u.Tip("mp_rom", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "The upper case set of the C64")
		y += 28
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 120, H: 22}, "Characters", th.Text)
		if n := u.Spinner("mp_nchars", gfx.Rect{X: x + 122, Y: y, W: w - 122, H: 22}, p.N(), charmap.SetChars, 4096, charmap.SetChars, ""); n != p.N() {
			n = max(n, p.HighChar()+1) // used characters stay
			e.push()
			e.p.SetCount((n + charmap.SetChars - 1) / charmap.SetChars * charmap.SetChars)
		}
		u.Tip("mp_nchars", gfx.Rect{X: x + 122, Y: y, W: w - 122, H: 22}, "Characters in the set, in pages of 256: a C64 screen shows 256 at a time; bigger sets are for CharPad Pro projects")
		y += 28
		y = a.fjText(x, y, w, "Q / W: previous / next character · Alt+click on the map takes a character", true)
		y += 4
	}
	colRow := func(key, title, id string, cur *byte) {
		var open bool
		if y, open = a.edSection(key, title, y, 0); !open {
			return
		}
		y += a.toolPalette(id, x, y, w, int(*cur&15), func(c int) {
			if *cur != byte(c) {
				e.push()
				*cur = byte(c)
			}
		}) + 8
	}
	colRow("mp.BG", "Background ($D021)", "mp_bg", &e.p.BG)
	if e.mc {
		colRow("mp.MC1", "Multicolour 1 ($D022)", "mp_mc1", &e.p.MC1)
		colRow("mp.MC2", "Multicolour 2 ($D023)", "mp_mc2", &e.p.MC2)
	}
	colRow("mp.Border", "Border ($D020)", "mp_bo", &e.p.Border)
	return y
}

// mapRight: the blocks, the block editor and the map size.
func (a *App) mapRight(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	p := e.p
	var open bool
	if y, open = a.edSection("mp.Blocks", "Blocks", y, 0); open {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 90, H: 22}, "Size", th.Text)
		tw := u.Spinner("mp_tw", gfx.Rect{X: x + 92, Y: y, W: (w - 100) / 2, H: 22}, p.TileW, 1, charmap.MaxTileDim, 1, "")
		th2 := u.Spinner("mp_th", gfx.Rect{X: x + 96 + (w-100)/2, Y: y, W: (w - 100) / 2, H: 22}, p.TileH, 1, charmap.MaxTileDim, 1, "")
		if tw != p.TileW || th2 != p.TileH {
			e.push()
			e.p.SetTileSize(tw, th2)
		}
		y += 28
		// the blocks as small pictures
		bwPx, bhPx := p.TileW*8, p.TileH*8
		s := 1
		if bwPx <= 32 && bhPx <= 32 {
			s = 2
		}
		cw, chh := bwPx*s+6, bhPx*s+6
		cols := max(1, w/cw)
		for k, t := range p.Tiles {
			cx, cy := x+(k%cols)*cw, y+(k/cols)*chh
			r := gfx.Rect{X: cx, Y: cy, W: cw - 2, H: chh - 2}
			m.Fill(r, pal[p.BG&15])
			for ty := 0; ty < p.TileH; ty++ {
				for tx := 0; tx < p.TileW; tx++ {
					c := t[ty*p.TileW+tx]
					a.mapGlyph(cx+2+tx*8*s, cy+2+ty*8*s, s, c)
				}
			}
			if k == e.block {
				m.Frame(r, 0xFFFFFF)
				m.Frame(r.Inset(1), th.Accent)
			}
			if c, _ := u.press("mp_blk"+itoa(k), r, 0); c {
				e.block = k
				e.tool = mapBlock
				e.pasting = false
			}
			tip := fmt.Sprintf(T("Block %d"), k)
			if n := p.TileName(k); n != "" {
				tip += ": " + n
			}
			u.Tip("mp_blk"+itoa(k), r, tip)
		}
		if len(p.Tiles) > 0 {
			y += ((len(p.Tiles)+cols-1)/cols)*chh + 4
		} else {
			y = a.fjText(x, y, w, "No blocks yet. Make one with “New block” or from a selection on the map (Ctrl+B).", true)
		}
		bw := (w - 4) / 2
		if u.Button("mp_bnew", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "New block") {
			e.push()
			t := make([]uint16, p.TileW*p.TileH)
			for i := range t {
				t[i] = p.Empty
			}
			e.block = e.p.AddTile(t)
		}
		if u.ButtonEx("mp_bsel", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "From selection", false, e.sel) && e.sel {
			if n := e.selToBlocks(); n > 0 {
				a.setStatus(fmt.Sprintf(T("%d new blocks"), n))
			}
		}
		y += 26
		has := len(p.Tiles) > 0
		if u.ButtonEx("mp_bdup", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Duplicate", false, has) && has {
			e.push()
			k := e.p.AddTile(append([]uint16(nil), e.p.Tiles[e.block]...))
			e.p.SetTileInfo(k, e.p.TileName(e.block), e.p.TileFlag(e.block))
			e.block = k
		}
		if u.ButtonEx("mp_bdel", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Delete", false, has) && has {
			e.push()
			e.p.DeleteTile(e.block)
			e.block = clampI(e.block, 0, max(0, len(e.p.Tiles)-1))
		}
		y += 28
		y = u.mapCheck(a, "mp_snap", x, y, w, "Blocks on the block raster", &e.snap)
		y += 4
	}
	if len(p.Tiles) > 0 && e.block < len(p.Tiles) {
		if y, open = a.edSection("mp.BlockEd", fmt.Sprintf(T("Block %d"), e.block), y, 0); open {
			t := p.Tiles[e.block]
			s := clampI(w/(p.TileW*8), 1, 6)
			s = min(s, max(1, 240/(p.TileH*8)))
			r := gfx.Rect{X: x, Y: y, W: p.TileW * 8 * s, H: p.TileH * 8 * s}
			m.Fill(r, pal[p.BG&15])
			for ty := 0; ty < p.TileH; ty++ {
				for tx := 0; tx < p.TileW; tx++ {
					c := t[ty*p.TileW+tx]
					a.mapGlyph(x+tx*8*s, y+ty*8*s, s, c)
				}
			}
			m.Frame(r.Inset(-1), th.Border)
			if u.hover(r) && !u.blocked {
				cx, cy := (a.in.MX-x)/(8*s), (a.in.MY-y)/(8*s)
				m.Frame(gfx.Rect{X: x + cx*8*s, Y: y + cy*8*s, W: 8 * s, H: 8 * s}, 0xFFFFFF)
				i := cy*p.TileW + cx
				if i >= 0 && i < len(t) {
					switch {
					case a.in.Down[0] && a.in.Mods.Alt:
						e.setChar(int(t[i]))
					case a.in.Pressed[0] || (a.in.Down[0] && t[i] != e.ch):
						if a.in.Pressed[0] {
							e.push()
						}
						t[i] = e.ch
					case a.in.Pressed[1] || (a.in.Down[1] && t[i] != p.Empty):
						if a.in.Pressed[1] {
							e.push()
						}
						t[i] = p.Empty
					}
				}
			}
			y += r.H + 6
			y = a.fjText(x, y, w, "Click puts the character into the block, right click empties a cell, Alt+click takes it.", true)
			y += 4
			y = a.mapBlockInfo(x, y, w)
		}
	}
	if y, open = a.edSection("mp.Events", "Events", y, 0); open {
		y = a.mapEventsSection(x, y, w)
	}
	if y, open = a.edSection("mp.Level", "Level tester", y, 0); open {
		y = a.mapLevelSection(x, y, w)
	}
	if y, open = a.edSection("mp.Map", "Map", y, 0); open {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 90, H: 22}, "Size", th.Text)
		mw := u.Spinner("mp_mw", gfx.Rect{X: x + 92, Y: y, W: (w - 100) / 2, H: 22}, p.W, 1, charmap.MaxMapDim, 1, "")
		mh := u.Spinner("mp_mh", gfx.Rect{X: x + 96 + (w-100)/2, Y: y, W: (w - 100) / 2, H: 22}, p.H, 1, charmap.MaxMapDim, 1, "")
		if mw != p.W || mh != p.H {
			e.push()
			e.p.Resize(mw, mh)
			e.fixSel()
			e.clampView()
		}
		y += 28
		sw, sh := p.ViewerScreens()
		y = a.fjText(x, y, w, fmt.Sprintf(T("%d × %d C64 screens · %d characters used"), sw, sh, p.UsedChars()), true)
		y += 4
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 160, H: 22}, "Empty character", th.Text)
		ec := u.Spinner("mp_empty", gfx.Rect{X: x + 162, Y: y, W: w - 162, H: 22}, int(p.Empty), 0, p.N()-1, 1, "")
		if uint16(ec) != p.Empty {
			e.p.Empty = uint16(ec)
		}
		u.Tip("mp_empty", gfx.Rect{X: x + 162, Y: y, W: w - 162, H: 22}, "The character of empty cells: eraser, new rows and padding")
		y += 30
	}
	return y
}

// mapCheck: a checkbox in a panel.
func (u *UI) mapCheck(a *App, id string, x, y, w int, label string, v *bool) int {
	*v = u.Checkbox(id, gfx.Rect{X: x, Y: y, W: w, H: 20}, label, *v)
	return y + 24
}

// --- dialogs ------------------------------------------------------------------------------------

type mapNewDialog struct{ w, h, tw, th int }

func (d *mapNewDialog) Title() string          { return T("New map") }
func (d *mapNewDialog) Size(a *App) (int, int) { return 440, 250 }
func (d *mapNewDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	x, y, w := r.X+16, r.Y+10, r.W-32
	row := func(label, id1, id2 string, v1, v2 *int, hi int) {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 170, H: 24}, label, th.Text)
		*v1 = u.Spinner(id1, gfx.Rect{X: x + 172, Y: y, W: (w - 180) / 2, H: 24}, *v1, 1, hi, 1, "")
		*v2 = u.Spinner(id2, gfx.Rect{X: x + 176 + (w-180)/2, Y: y, W: (w - 180) / 2, H: 24}, *v2, 1, hi, 1, "")
		y += 32
	}
	row(T("Map size (characters)"), "mpn_w", "mpn_h", &d.w, &d.h, charmap.MaxMapDim)
	row(T("Block size (characters)"), "mpn_tw", "mpn_th", &d.tw, &d.th, charmap.MaxTileDim)
	for _, ln := range wrapText(font.UI, T("The character set, the colours and the blocks stay; the map becomes empty. 40 × 25 characters are one C64 screen."), w) {
		m.Text(font.UI, x, y, ln, th.TextDim)
		y += font.UI.Height + 2
	}
	by := r.Bottom() - 36
	if u.ButtonEx("mpn_ok", gfx.Rect{X: r.Right() - 220, Y: by, W: 100, H: 28}, "New map", true, true) {
		e := a.mp
		e.push()
		p := e.p.Clone()
		np := charmap.New(d.w, d.h, d.tw, d.th)
		np.Chars, np.Colors, np.BG, np.Border, np.Empty = p.Chars, p.Colors, p.BG, p.Border, p.Empty
		np.Multi, np.MC1, np.MC2, np.Anims = p.Multi, p.MC1, p.MC2, p.Anims
		np.Tiles, np.TileNames, np.TileFlags = p.Tiles, p.TileNames, p.TileFlags
		np.SetTileSize(d.tw, d.th) // (blocks keep their top left part)
		np.TileW, np.TileH = d.tw, d.th
		for i := range np.Map {
			np.Map[i] = np.Empty
		}
		e.p = np
		e.path, e.sel, e.sx, e.sy = "", false, 0, 0
		e.fixSel()
		a.closeModal(false)
	}
	if u.Button("mpn_cancel", gfx.Rect{X: r.Right() - 112, Y: by, W: 96, H: 28}, "Cancel") {
		a.closeModal(true)
	}
}

// --- files --------------------------------------------------------------------------------------

var mapCTMFilter = []Filter{{Name: "CharPad project (*.ctm)", Pattern: "*.ctm"}}

func (a *App) mapDir() string {
	if a.mp.path != "" {
		return filepath.Dir(a.mp.path)
	}
	return a.workDir()
}

func (a *App) mapOpen() {
	p, ok := a.host.OpenFile("Open CharPad project", append(mapCTMFilter, Filter{Name: "All files", Pattern: "*"}), a.mapDir())
	if !ok {
		return
	}
	a.mapOpenPath(p)
}

func (a *App) mapOpenPath(path string) {
	data, err := a.host.ReadFile(path)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	p, rep, err := charmap.ReadCTM(data)
	if err != nil {
		a.host.Info(AppName, filepath.Base(path)+": "+T(err.Error()))
		return
	}
	extra := a.mapLoadExtras(p, path)
	switched := ""
	if p.Multi != a.mp.mc { // multicolour projects go to Map-Editor-MC, hires ones to Map-Editor-Hires
		a.openMapEditorMode(p.Multi)
		switched = fmt.Sprintf(T("opened in %s"), a.mp.title())
	}
	e := a.mp
	e.push()
	e.p, e.path, e.sel, e.sx, e.sy, e.block = p, path, false, 0, 0, 0
	e.nameBlock = -1
	e.setChar(int(e.ch))
	if rep.Version == 5 || rep.Version == 9 {
		e.version = rep.Version
	}
	e.dirty = false
	msg := fmt.Sprintf(T("%s: CharPad %d, %d × %d characters, %d blocks"), filepath.Base(path), rep.Version, p.W, p.H, len(p.Tiles))
	for _, n := range append(rep.Notes, extra, switched) {
		if n != "" {
			msg += " · " + T(n)
		}
	}
	a.setStatus(msg)
}

// mapSave writes the project as CharPad file; as = ask for the file name.
func (a *App) mapSave(as bool) {
	e := a.mp
	path := e.path
	if as || path == "" {
		name := "map.ctm"
		if path != "" {
			name = filepath.Base(path)
		}
		p, ok := a.host.SaveFile(fmt.Sprintf(T("Save as CharPad %d"), e.version), mapCTMFilter, a.mapDir(), name, "ctm")
		if !ok {
			return
		}
		path = p
	}
	data, added, err := e.p.WriteCTM(e.version)
	if err == nil {
		err = a.host.WriteFile(path, data)
	}
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	e.path, e.dirty = path, false
	msg := fmt.Sprintf(T("Saved as CharPad %d: %s"), e.version, filepath.Base(path))
	if x := a.mapSaveExtras(path); x != "" {
		msg += " · " + x
	}
	if added > 0 {
		msg += " · " + fmt.Sprintf(T("%d blocks were made from the map"), added)
	}
	a.setStatus(msg)
}

func (a *App) mapLoadCharset() {
	p, ok := a.host.OpenFile("Load character set", []Filter{
		{Name: "Character sets (*.c64font, *.ctm, *.64c, *.bin, *.chr)", Pattern: "*.c64font;*.ctm;*.64c;*.bin;*.chr"},
		{Name: "All files", Pattern: "*"},
	}, a.mapDir())
	if ok {
		a.mapLoadCharsetPath(p)
	}
}

func (a *App) mapLoadCharsetPath(path string) {
	data, err := a.host.ReadFile(path)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	e := a.mp
	var chars []byte
	var colors []byte
	switch strings.ToLower(filepath.Ext(path)) {
	case ".c64font":
		f, err := c64.LoadFont(data)
		if err != nil {
			a.host.Info(AppName, filepath.Base(path)+": "+T(err.Error()))
			return
		}
		chars = f.Data[:]
	case ".ctm":
		q, _, err := charmap.ReadCTM(data)
		if err != nil {
			a.host.Info(AppName, filepath.Base(path)+": "+T(err.Error()))
			return
		}
		for i := 0; i < q.N(); i++ {
			chars = append(chars, q.Chars[i][:]...)
		}
		colors = q.Colors
	default:
		switch len(data) {
		case 2050, 1026, 4098, 514:
			data = data[2:]
		case 2048, 1024, 4096, 512:
		default:
			a.host.Info(AppName, T("A character set has 2048 bytes (or 1024 for 128 characters), with or without load address."))
			return
		}
		chars = data
	}
	e.push()
	n := min(len(chars)/8, charmap.MaxChars)
	e.p.SetCount(max(e.p.N(), n))
	for c := 0; c < n; c++ {
		copy(e.p.Chars[c][:], chars[c*8:c*8+8])
	}
	for i, c := range colors {
		e.p.Colors[i] = c & 15
	}
	a.setStatus(fmt.Sprintf(T("%s: %d characters loaded"), filepath.Base(path), n))
}

// --- picture → map ------------------------------------------------------------------------------

func (a *App) mapOpenPicture() {
	pats := []string{"*.png", "*.gif", "*.bmp", "*.jpg", "*.jpeg"}
	for _, x := range []string{"art", "ocp", "aas", "hpi", "kla", "koa", "dd", "ddl"} {
		pats = append(pats, "*."+x)
	}
	p, ok := a.host.OpenFile("Picture → map", []Filter{
		{Name: "Pictures (PNG, Art Studio, Koala …)", Pattern: strings.Join(pats, ";")},
		{Name: "All files", Pattern: "*"},
	}, a.mapDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	var px []int
	var w, h int
	if src, err := intro.SourceFromC64(filepath.Base(p), data); err == nil {
		px, w, h = src.Px, 320, 200
	} else {
		img, _, err2 := image.Decode(bytes.NewReader(data))
		if err2 != nil {
			a.host.Info(AppName, filepath.Base(p)+": "+T("not a picture the program can read"))
			return
		}
		px, w, h = a.mapIndexed(img)
	}
	a.mapFromPixels(px, w, h, filepath.Base(p))
}

// mapIndexed maps every pixel of an image to the nearest C64 colour (wide pixels of 2:1
// pictures are not halved: a PNG for a map is taken pixel for pixel).
func (a *App) mapIndexed(img image.Image) ([]int, int, int) {
	b := img.Bounds()
	w, h := min(b.Dx(), charmap.MaxMapDim*8), min(b.Dy(), charmap.MaxMapDim*8)
	px := make([]int, w*h)
	cache := map[uint32]int{}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			key := (r>>8)<<16 | (g>>8)<<8 | bl>>8
			c, ok := cache[key]
			if !ok {
				c = nearestColor(a.pal.Colors[:16], key)
				cache[key] = c
			}
			px[y*w+x] = c
		}
	}
	return px, w, h
}

func nearestColor(pal []uint32, rgb uint32) int {
	best, bd := 0, 1<<62
	r, g, b := int(rgb>>16&255), int(rgb>>8&255), int(rgb&255)
	for i, c := range pal {
		dr, dg, db := r-int(c>>16&255), g-int(c>>8&255), b-int(c&255)
		if d := 3*dr*dr + 4*dg*dg + 2*db*db; d < bd {
			best, bd = i, d
		}
	}
	return best
}

func (a *App) mapFromCurrentPicture() {
	pic := a.pic
	px := make([]int, 320*200)
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			px[y*320+x] = int(pic.ColorAt(x*pic.Width()/320, y)) & 15
		}
	}
	a.mapFromPixels(px, 320, 200, T("the current picture"))
}

// mapFromPixels makes the project from a picture; the background is the most common colour.
func (a *App) mapFromPixels(px []int, w, h int, name string) {
	var n [16]int
	for _, c := range px {
		n[c&15]++
	}
	bg := 0
	for c := range n {
		if n[c] > n[bg] {
			bg = c
		}
	}
	e := a.mp
	var np *charmap.Project
	var rep *charmap.ConvertReport
	if e.mc {
		np, rep = charmap.FromPictureMC(px, w, h, byte(bg), a.pal.Colors[:16], e.p.TileW, e.p.TileH)
	} else {
		np, rep = charmap.FromPicture(px, w, h, byte(bg), e.p.TileW, e.p.TileH)
	}
	e.push()
	np.Border = e.p.Border
	e.p = np
	e.sel, e.sx, e.sy, e.block, e.path = false, 0, 0, 0, ""
	msg := fmt.Sprintf(T("%s → %d × %d characters, %d different characters"), name, np.W, np.H, np.HighChar()+1)
	if rep.Merged > 0 {
		msg += " · " + fmt.Sprintf(T("%d cells use a similar character (more than 256 were needed)"), rep.Merged)
	}
	if rep.Changed > 0 {
		msg += " · " + fmt.Sprintf(T("%d cells had more than one colour on the background"), rep.Changed)
	}
	a.setStatus(msg)
}

// --- export -------------------------------------------------------------------------------------

func (a *App) mapExport(kind string) {
	e := a.mp
	base := "map"
	if e.path != "" {
		base = strings.TrimSuffix(filepath.Base(e.path), filepath.Ext(e.path))
	}
	type out struct {
		name, ext, title string
		data             []byte
	}
	var files []out
	switch kind {
	case "prg":
		prg, vr, err := e.p.ViewerPRG()
		if err != nil {
			a.host.Info(AppName, T(err.Error()))
			return
		}
		if msg := a.mapViewerWarning(vr); msg != "" {
			a.host.Info(AppName, msg)
		}
		files = []out{{base + "-viewer.prg", "prg", "Save the viewer", prg}}
	case "asm":
		files = []out{{base + ".asm", "asm", "Save ACME source", []byte(e.p.ASM(base))}}
	case "png":
		var buf bytes.Buffer
		png.Encode(&buf, a.mapImage())
		files = []out{{base + ".png", "png", "Save the map as picture", buf.Bytes()}}
	case "chars":
		files = []out{{base + "-charset.bin", "bin", "Save the character set", e.p.CharsetBin()}}
	case "colors":
		files = []out{{base + "-colors.bin", "bin", "Save the character colours", e.p.ColorsBin()}}
	case "map":
		files = []out{{base + "-map.bin", "bin", "Save the map", e.p.MapBin()}}
	case "tiles":
		t, tm, _, _ := e.p.TilesBin()
		files = []out{{base + "-tiles.bin", "bin", "Save the blocks", t}, {base + "-tilemap.bin", "bin", "Save the map of blocks", tm}}
	case "scroll":
		prg, err := e.p.ScrollPRG(e.scrollSpeed)
		if err != nil {
			a.host.Info(AppName, T(err.Error()))
			return
		}
		files = []out{{base + "-scroll.prg", "prg", "Save the scrolling viewer", prg}}
	case "level":
		prg, err := e.p.LevelPRG()
		if err != nil {
			a.host.Info(AppName, T(err.Error()))
			return
		}
		files = []out{{base + "-level.prg", "prg", "Save the level tester", prg}}
	case "events":
		files = []out{{base + "-events.bin", "bin", "Save the event layer", e.p.EventsBin()}}
	}
	for _, f := range files {
		p, ok := a.host.SaveFile(f.title, []Filter{{Name: strings.ToUpper(f.ext) + " (*." + f.ext + ")", Pattern: "*." + f.ext}}, a.mapDir(), f.name, f.ext)
		if !ok {
			return
		}
		if err := a.host.WriteFile(p, f.data); err != nil {
			a.host.Info(AppName, err.Error())
			return
		}
		a.setStatus(fmt.Sprintf(T("Saved: %s (%d bytes)"), filepath.Base(p), len(f.data)))
	}
}

// mapImage: the whole map as a picture.
func (a *App) mapImage() *image.RGBA {
	p := a.mp.p
	pal := a.pal.Colors
	img := image.NewRGBA(image.Rect(0, 0, p.W*8, p.H*8))
	for y := 0; y < p.H*8; y++ {
		for x := 0; x < p.W*8; x++ {
			c := pal[p.Pixel(x, y)]
			img.SetRGBA(x, y, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
	}
	return img
}

func (a *App) mapDropped(p string) {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".ctm":
		a.mapOpenPath(p)
	case ".c64font", ".64c", ".chr":
		a.mapLoadCharsetPath(p)
	default:
		a.setStatus(T("The map editor takes .ctm projects and character sets"))
	}
}

// --- try the viewer -----------------------------------------------------------------------------

// mapViewerDialog runs the viewer in the small C64 emulator; the cursor keys are the joystick.
type mapViewerDialog struct {
	m       *c64emu.Machine
	last    time.Time
	joyLeft int // frames the joystick stays pushed after a short press
	tap     byte
	title   string
	game    bool
}

func (a *App) mapTryViewer() {
	prg, vr, err := a.mp.p.ViewerPRG()
	if err != nil {
		a.host.Info(AppName, T(err.Error()))
		return
	}
	if msg := a.mapViewerWarning(vr); msg != "" {
		a.setStatus(msg)
	}
	a.modal = &mapViewerDialog{m: c64emu.New(prg, charmap.ViewerStart(prg)), last: time.Now(), title: "Viewer (as on the C64)"}
}

// mapTryScroll runs the scrolling viewer.
func (a *App) mapTryScroll() {
	prg, err := a.mp.p.ScrollPRG(a.mp.scrollSpeed)
	if err != nil {
		a.host.Info(AppName, T(err.Error()))
		return
	}
	a.modal = &mapViewerDialog{m: c64emu.New(prg, 0x1000), last: time.Now(), title: "Scrolling viewer (as on the C64)"}
}

// mapTryLevel runs the level tester.
func (a *App) mapTryLevel() {
	prg, err := a.mp.p.LevelPRG()
	if err != nil {
		a.host.Info(AppName, T(err.Error()))
		return
	}
	a.modal = &mapViewerDialog{m: c64emu.New(prg, 0x1000), last: time.Now(), title: "Level tester (as on the C64)", game: true}
}

// mapViewerWarning: screens that need more than 255 different characters show some wrong ones.
func (a *App) mapViewerWarning(vr *charmap.ViewerReport) string {
	if vr == nil || len(vr.TooMany) == 0 {
		return ""
	}
	sw, _ := a.mp.p.ViewerScreens()
	var list []string
	for _, n := range vr.TooMany {
		list = append(list, fmt.Sprintf("%d/%d", n%sw, n/sw))
	}
	return fmt.Sprintf(T("%d screens need more than 255 different characters (up to %d) and show a few wrong characters: screen %s"), len(vr.TooMany), vr.MaxPerScr, strings.Join(list, ", "))
}

func (d *mapViewerDialog) Title() string {
	if d.title == "" {
		return T("Viewer (as on the C64)")
	}
	return T(d.title)
}
func (d *mapViewerDialog) Size(a *App) (int, int) {
	return min(a.W-40, c64emu.ScreenW*2+60), min(a.H-40, c64emu.ScreenH*2+150)
}
func (d *mapViewerDialog) Key(a *App, k KeyEvent) {
	dirs := map[int]byte{KeyUp: 1, KeyDown: 2, KeyLeft: 4, KeyRight: 8}
	if b, ok := dirs[k.Key]; ok {
		d.tap, d.joyLeft = b, 4
		d.m.Joy |= b
	}
	if k.Key == KeySpace {
		d.m.Space = true
	}
	if k.Key == KeyEsc {
		a.closeModal(true)
	}
}
func (d *mapViewerDialog) Draw(a *App, r gfx.Rect) {
	m := a.img
	th := a.th
	// 50 frames per second of wall time (at most 5 frames at once)
	n := min(5, int(time.Since(d.last)/(20*time.Millisecond)))
	// the joystick: cursor keys held (a short press counts for 4 frames), fire: Ctrl or Enter
	var held byte
	for k, b := range map[int]byte{KeyUp: 1, KeyDown: 2, KeyLeft: 4, KeyRight: 8} {
		if a.in.Held[k] {
			held |= b
		}
	}
	d.m.Fire = a.in.Mods.Ctrl || a.in.Held[KeyEnter]
	for i := 0; i < n; i++ {
		joy := held
		if d.joyLeft > 0 {
			joy |= d.tap
			d.joyLeft--
		}
		d.m.Joy = joy
		d.m.Run(1)
	}
	if n > 0 {
		d.last = d.last.Add(time.Duration(n) * 20 * time.Millisecond)
	}
	a.needAnim = true
	if d.m.Stopped {
		a.closeModal(false)
		a.setStatus(T("The viewer ended (space) – on the C64 it makes a reset"))
		return
	}
	box := gfx.Rect{X: r.X + 10, Y: r.Y + 6, W: r.W - 20, H: r.H - 50}
	sw, sh := c64emu.ScreenW, c64emu.ScreenH
	sc := float64(min(box.W*100/sw, box.H*100/sh)) / 100 // whole numbers from 2× on
	if sc >= 2 {
		sc = float64(int(sc))
	}
	dw, dh := int(float64(sw)*sc), int(float64(sh)*sc)
	dx, dy := box.X+(box.W-dw)/2, box.Y+(box.H-dh)/2
	for y := 0; y < dh; y++ {
		Y := dy + y
		if Y < m.Clip.Y || Y >= m.Clip.Bottom() {
			continue
		}
		row := d.m.Pixels[min(sh-1, int(float64(y)/sc))*sw:]
		for x := 0; x < dw; x++ {
			if X := dx + x; X >= m.Clip.X && X < m.Clip.Right() {
				m.Pix[Y*m.W+X] = a.pal.Colors[row[min(sw-1, int(float64(x)/sc))]&15]
			}
		}
	}
	m.Frame(gfx.Rect{X: dx - 1, Y: dy - 1, W: dw + 2, H: dh + 2}, th.Border)
	hint := "Cursor keys = joystick in port 2 · Space ends the viewer · Esc closes"
	if d.game {
		hint = "Cursor keys = joystick · Ctrl or Enter = fire (jump) · Space ends · Esc closes"
	}
	m.TextC(font.UI, gfx.Rect{X: r.X, Y: r.Bottom() - 36, W: r.W, H: 24}, T(hint), th.TextDim)
}

// mapHex: a character number as 2 hex digits, or 3–4 with a bigger set.
func mapHex(p *charmap.Project, c int) string {
	switch {
	case p.N() > 4096:
		return fmt.Sprintf("%04X", c)
	case p.N() > 256:
		return fmt.Sprintf("%03X", c)
	}
	return fmt.Sprintf("%02X", c)
}
