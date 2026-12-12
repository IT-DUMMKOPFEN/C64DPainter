package app

import (
	"strings"
	"testing"

	"c64dpainter/internal/c64"
)

// brushColors: the colors a brush uses.
func brushColors(b *CustomBrush) map[int8]int {
	m := map[int8]int{}
	for _, v := range b.Pix {
		if v >= 0 {
			m[v]++
		}
	}
	return m
}

func TestTextHiresModes(t *testing.T) {
	a, _ := setup(t)
	// multicolor: all fonts but no Narrow-only filtering, notes say multicolor
	mc := a.textFontEntries()
	hasNarrow := false
	for _, e := range mc {
		if e.key == "narrow" {
			hasNarrow = true
		}
	}
	if !hasNarrow || len(mc) < 45 {
		t.Fatalf("multicolor list: %d", len(mc))
	}
	// hires: no multicolor fonts
	a.newPicture(c64.ModeHires)
	for _, e := range a.textFontEntries() {
		if e.key == "narrow" {
			t.Fatal("narrow in hires")
		}
	}
	if !a.textStrict() {
		t.Fatal("hires is strict")
	}
	// strict: a colorful style becomes the two colors
	s := &a.set.Text
	s.clamp(a.fg, a.fg2)
	s.FontKey = "rom"
	s.Size = 2
	st := builtinTextStyles[len(builtinTextStyles)-1].Style
	for _, ns := range builtinTextStyles {
		if ns.Style.Out1.On && ns.Style.Shadow.On {
			st = ns.Style
		}
	}
	s.StyleHi = st
	s.HiFG, s.HiBG = 7, 6
	a.set.Text.FontKey = "narrow"
	a.openTextDialog()
	d := a.modal.(*textDialog)
	d.tf.Set("Hi!")
	step(a)
	if s.FontKey != "rom" {
		t.Fatalf("font %q in hires", s.FontKey)
	}
	b := d.build(a)
	if b == nil {
		t.Fatal("no brush")
	}
	cols := brushColors(b)
	for c := range cols {
		if c != 7 && c != 6 {
			t.Fatalf("strict hires uses %v", cols)
		}
	}
	if cols[7] == 0 || len(d.bad) != 0 {
		t.Fatalf("strict: %v, %d bad cells", cols, len(d.bad))
	}
	// gaps transparent: no background color unless the inline asks for it
	s.HiNoGaps = true
	s.StyleHi.Inline.On = false
	for _, l := range []*TextLook{&s.StyleHi.Fill, &s.StyleHi.Out1, &s.StyleHi.Out2, &s.StyleHi.Shadow} {
		l.Blend = blendSolid
	}
	b = d.build(a)
	if n := brushColors(b)[6]; n != 0 {
		t.Fatalf("gaps off but %d background pixels", n)
	}
	// hires free: the colors of the style stay
	a.closeModal(true)
	a.newPicture(c64.ModeFree)
	if a.textStrict() {
		t.Fatal("free is not strict")
	}
	s.Style = st
	a.openTextDialog()
	d = a.modal.(*textDialog)
	d.tf.Set("Hi!")
	step(a)
	if len(brushColors(d.build(a))) < 2 {
		t.Fatal("free: colors lost")
	}
}

func TestPetsciiSelectionAndBlocks(t *testing.T) {
	a, _ := setup(t)
	a.openPetscii()
	e := a.pet
	for _, lower := range []bool{false, true} {
		tb := petTablesFor(lower)
		for p := 0; p < 16; p++ {
			if int(tb.quarterOf[tb.quarter[p]]) != p {
				t.Fatalf("lower %v: pattern %d → $%02X → %d", lower, p, tb.quarter[p], tb.quarterOf[tb.quarter[p]])
			}
		}
	}
	// block pen: two top blocks make the upper half, then the whole cell
	e.color = 5
	e.quarter(0, 0, false)
	e.quarter(1, 0, false)
	tb := petTablesFor(false)
	if tb.quarterOf[e.scr.Chars[0]] != 3 || e.scr.Colors[0] != 5 {
		t.Fatalf("upper half: $%02X", e.scr.Chars[0])
	}
	e.quarter(0, 1, false)
	e.quarter(1, 1, false)
	if e.scr.Chars[0] != 160 {
		t.Fatalf("full: $%02X", e.scr.Chars[0])
	}
	e.quarter(1, 1, true)
	if tb.quarterOf[e.scr.Chars[0]] != 7 {
		t.Fatalf("erase: $%02X", e.scr.Chars[0])
	}
	// selection: mirror, invert, copy, delete
	e.scr.Chars[1] = tb.quarter[1] // top left block in cell 1
	e.sel, e.selX0, e.selY0, e.selX1, e.selY1 = true, 0, 0, 1, 0
	e.selMirror(true)
	if tb.quarterOf[e.scr.Chars[0]] != 2 || tb.quarterOf[e.scr.Chars[1]] != 11 {
		t.Fatalf("mirror: %d %d", tb.quarterOf[e.scr.Chars[0]], tb.quarterOf[e.scr.Chars[1]])
	}
	e.selMirror(false)
	if tb.quarterOf[e.scr.Chars[0]] != 8 {
		t.Fatalf("mirror v: %d", tb.quarterOf[e.scr.Chars[0]])
	}
	c0 := e.scr.Chars[0]
	e.selInvert()
	if e.scr.Chars[0] != c0^0x80 {
		t.Fatal("invert")
	}
	e.selCopyTo(3, 2)
	if e.scr.Chars[2*c64.PetCols+3] != c0^0x80 || e.scr.Chars[0] != c0^0x80 || e.selX0 != 3 || e.selY0 != 2 {
		t.Fatal("copy")
	}
	e.selClear()
	if e.scr.Chars[2*c64.PetCols+3] != 32 || e.scr.Chars[0] == 32 {
		t.Fatal("delete")
	}
	e.doUndo()
	if e.scr.Chars[2*c64.PetCols+3] != c0^0x80 {
		t.Fatal("undo")
	}
	// the tools draw
	for _, tool := range []int{petSelect, petQuarter} {
		e.tool = tool
		step(a)
	}
}

func TestPetsciiMouse(t *testing.T) {
	a, _ := setup(t)
	a.openPetscii()
	e := a.pet
	step(a)
	cr := e.canvas
	z := e.zoom
	at := func(cx, cy int) (int, int) { return cr.X + cx*8*z + 4*z, cr.Y + cy*8*z + 4*z }
	// block pen: a stroke over the top blocks of cells 0 … 2
	e.tool = petQuarter
	tdrag(a, cr.X+z, cr.Y+z, cr.X+6*4*z-z, cr.Y+z, 0)
	tb := petTablesFor(false)
	for c := 0; c < 3; c++ {
		if tb.quarterOf[e.scr.Chars[c]] != 3 {
			t.Fatalf("cell %d: $%02X", c, e.scr.Chars[c])
		}
	}
	// select cells 0 … 2 and drag a copy to row 5
	e.tool = petSelect
	x0, y0 := at(0, 0)
	x1, y1 := at(2, 0)
	tdrag(a, x0, y0, x1, y1, 0)
	if !e.sel || e.selX1 != 2 || e.selY1 != 0 {
		t.Fatalf("selection %v %d,%d-%d,%d", e.sel, e.selX0, e.selY0, e.selX1, e.selY1)
	}
	x2, y2 := at(1, 5)
	x3, y3 := at(1, 0)
	tdrag(a, x3, y3, x2, y2, 0)
	if e.scr.Chars[5*c64.PetCols] != e.scr.Chars[0] || e.scr.Chars[0] == 32 || e.selY0 != 5 {
		t.Fatalf("drag copy: $%02X sel y %d", e.scr.Chars[5*c64.PetCols], e.selY0)
	}
}

func TestFontEditorSelectionAndPicture(t *testing.T) {
	a, h := setup(t)
	a.openFontEditor()
	e := a.fnt
	step(a)
	// select characters $01 … $13 (a 3 × 2 block) and clear them
	e.cur, e.selA, e.selB = 1, 1, 0x13
	if n := len(e.selChars()); n != 6 {
		t.Fatalf("%d selected", n)
	}
	before := e.f.Data
	e.copyTile()
	e.clear()
	for _, c := range []int{1, 2, 3, 0x11, 0x12, 0x13} {
		for i := 0; i < 8; i++ {
			if e.f.Data[c*8+i] != 0 {
				t.Fatalf("char %d not clear", c)
			}
		}
	}
	if string(e.f.Data[4*8:4*8+8]) != string(before[4*8:4*8+8]) {
		t.Fatal("char 4 changed")
	}
	// paste the block at $40
	e.cur = 0x40
	e.pasteTile()
	if string(e.f.Data[0x40*8:0x40*8+8]) != string(before[8:16]) || string(e.f.Data[0x51*8:0x51*8+8]) != string(before[0x12*8:0x12*8+8]) {
		t.Fatal("paste")
	}
	// the picture: 40 characters per row
	img := a.fntCharPicture()
	if img.W != 320 || img.H != 200 {
		t.Fatal("size")
	}
	data, ext := a.fntCharBitmap()
	if ext != "art" || len(data) != 9009 {
		t.Fatalf("%s %d", ext, len(data))
	}
	// character 41 sits in row 1, column 1 of the bitmap
	if string(data[2+41*8:2+41*8+8]) != string(e.f.Data[41*8:41*8+8]) {
		t.Fatal("art data")
	}
	p, err := c64.LoadART(data)
	if err != nil || p == nil {
		t.Fatal(err)
	}
	e.setMulti(true)
	if data, ext = a.fntCharBitmap(); ext != "kla" || len(data) != 10003 {
		t.Fatalf("%s %d", ext, len(data))
	}
	h.save = h.dir + "/chars.kla"
	a.fntExportPicture("art")
	h.save = h.dir + "/chars.png"
	a.fntExportPicture("png")
	// drag selection in the grid draws
	e.selectAll()
	step(a)
}

func TestSpriteGroup(t *testing.T) {
	a, h := setup(t)
	a.openSprites()
	e := a.spr
	step(a)
	e.setGroup(2, 2)
	b := e.bank
	if len(b.Sprites) != 4 || len(b.Group) != 4 || !e.groupActive() {
		t.Fatalf("group: %d sprites %v", len(b.Sprites), b.Group)
	}
	step(a)
	// a line across all four sprites
	e.slot = 1
	e.gShape(0, 0, 47, 41, 1, sprLine)
	for _, si := range b.Group {
		n := 0
		s := &b.Sprites[si]
		for y := 0; y < c64.SpriteH; y++ {
			for x := 0; x < s.PixelW(); x++ {
				if s.Get(x, y) != 0 {
					n++
				}
			}
		}
		if si == 1 || si == 2 {
			continue // the diagonal misses the other corners
		}
		if n == 0 {
			t.Fatalf("sprite %d untouched", si)
		}
	}
	// mouse: draw a horizontal stroke over the border of sprite 0 and 1
	e.tool = sprPencil
	cr := e.canvas
	z := e.z
	for i := range b.Sprites {
		b.Sprites[i].Data = [c64.SpriteBytes]byte{}
	}
	tdrag(a, cr.X+20*z+z/2, cr.Y+5*z+z/2, cr.X+28*z+z/2, cr.Y+5*z+z/2, 0)
	if b.Sprites[0].Get(b.Sprites[0].PixelW()-1, 5) == 0 || b.Sprites[1].Get(0, 5) == 0 {
		t.Fatal("stroke did not cross the border")
	}
	// fill runs across sprites
	e.gFill(0, 20, 2)
	if b.Sprites[2].Get(0, 0) != 2 || b.Sprites[3].Get(11, 20) != 2 {
		t.Fatalf("fill %d %d %v", b.Sprites[2].Get(0, 0), b.Sprites[3].Get(11, 20), b.Group)
	}
	// choose the sprite of place 4: click the place, then sprite 0
	e.pickSlot = 3
	e.groupPick(0)
	if b.Group[3] != 0 || e.pickSlot != -1 {
		t.Fatalf("pick %v", b.Group)
	}
	// saved with the project
	data, _ := b.Marshal()
	nb, err := c64.LoadSpriteBank(data)
	if err != nil || nb.GroupW != 2 || len(nb.Group) != 4 || nb.Group[3] != 0 {
		t.Fatalf("load %v %+v", err, nb)
	}
	_ = h
	e.setGroup(1, 1)
	if e.groupActive() {
		t.Fatal("off")
	}
	step(a)
}

func TestPaintModes(t *testing.T) {
	a, _ := setup(t)
	p := a.pic
	// stencil: color 2 is locked
	a.plot(p, 10, 10, 2)
	a.set.Paint.Stencil, a.set.Paint.Locked[2] = true, true
	a.plot(p, 10, 10, 5)
	if p.ColorAt(10, 10) != 2 {
		t.Fatal("stencil")
	}
	a.set.Paint.Stencil = false
	// wrap: x = -1 lands on the right edge
	a.set.Paint.Wrap = true
	a.plot(p, -1, 5, 7)
	if p.ColorAt(picW-1, 5) != 7 {
		t.Fatal("wrap")
	}
	a.set.Paint.Wrap = false
	// cycle: dabs step through the ramp
	a.set.Paint.Cycle, a.set.Paint.CycleStep = true, 1
	a.tool = ToolDots
	a.brushShape, a.brushSize = BrushRound, 1
	a.stampCache = nil
	r := a.cycleRamp()
	a.paint.cycleN = 0
	for i := 0; i < 3; i++ {
		a.dab(p, 20+i*2, 20, 0)
	}
	if p.ColorAt(20, 20) != r[0] || p.ColorAt(22, 20) != r[1%len(r)] {
		t.Fatalf("cycle %d %d %v", p.ColorAt(20, 20), p.ColorAt(22, 20), r)
	}
	a.set.Paint.Cycle = false
	// pixel-perfect: a stair stroke leaves no L corners
	a.set.Paint.PixelPerfect = true
	a.setTool(ToolDraw)
	a.brushShape, a.brushSize = BrushRound, 1
	a.stampCache = nil
	a.fg = 1
	a.pushUndo(p.Clone())
	a.ppStart(40, 40)
	a.dab(p, 40, 40, 0)
	a.ppLine(40, 40, 41, 40, 0)
	a.ppLine(41, 40, 41, 41, 0)
	if p.ColorAt(41, 40) == 1 {
		t.Fatal("L corner kept")
	}
	if p.ColorAt(41, 41) != 1 || p.ColorAt(40, 40) != 1 {
		t.Fatal("stroke lost")
	}
	a.set.Paint.PixelPerfect = false
	// brush outline
	a.custom = &CustomBrush{W: 1, H: 1, Pix: []int8{3}}
	a.brushShape = BrushCustom
	a.fg = 1
	a.outlineBrush(false)
	if a.custom.W != 3 || a.custom.Pix[0] != 1 || a.custom.Pix[4] != 3 {
		t.Fatalf("outline %+v", a.custom)
	}
	a.outlineBrush(true)
	if a.custom.W != 1 || a.custom.Pix[0] != 3 {
		t.Fatalf("remove outline %+v", a.custom)
	}
	// the dialog draws
	a.modal = &modesDialog{}
	step(a)
	a.closeModal(true)
	a.set.Paint.Stencil = true
	step(a)
}

func TestCellRepair(t *testing.T) {
	a, _ := setup(t)
	a.newPicture(c64.ModeFree)
	if a.pic.Mode != c64.ModeFree {
		t.Skip("no free mode")
	}
	p := a.pic
	for i := 0; i < 5; i++ {
		a.plot(p, i, 0, uint8(i+1))
	}
	cell := p.Cell(0, 0)
	if !p.CellClash(cell) {
		t.Skip("free mode has no clash check")
	}
	a.repairAll()
	if p.CellClash(cell) {
		t.Fatal("still a clash")
	}
}

func TestLassoAndWand(t *testing.T) {
	a, _ := setup(t)
	p := a.pic
	a.fg = 2
	for y := 10; y < 20; y++ {
		for x := 10; x < 20; x++ {
			a.plot(p, x, y, 2)
		}
	}
	a.setTool(ToolSelect)
	a.set.SelShape = 2
	a.magicWand(12, 12, false)
	if a.sel.state != selSelected || a.maskCount() != 100 {
		t.Fatalf("wand %d", a.maskCount())
	}
	b := a.selCurrentBrush()
	if b.W != 10 || b.H != 10 || b.Pix[0] != 2 {
		t.Fatalf("wand brush %dx%d", b.W, b.H)
	}
	// lasso: a triangle
	a.sel.state = selMarking
	a.sel.lasso = []pt{{30, 30}, {50, 30}, {30, 50}}
	a.lassoDone()
	if a.sel.state != selSelected || !a.inMask(32, 32) || a.inMask(49, 49) {
		t.Fatalf("lasso %v", a.sel.mask == nil)
	}
	// delete only removes the inside
	a.plot(p, 49, 49, 5)
	a.plot(p, 31, 31, 5)
	a.selDelete()
	if p.ColorAt(49, 49) != 5 || p.ColorAt(31, 31) == 5 {
		t.Fatal("masked delete")
	}
	// mouse lasso
	a.set.SelShape = 1
	sx, sy := a.picToScreen(60, 60)
	ex, ey := a.picToScreen(80, 90)
	a.MouseMove(sx, sy)
	step(a)
	a.MouseDown(0, sx, sy, false)
	step(a)
	a.MouseMove(ex, sy)
	step(a)
	a.MouseMove(ex, ey)
	step(a)
	a.MouseUp(0, ex, ey)
	step(a)
	if a.sel.state != selSelected || a.sel.mask == nil {
		t.Fatalf("mouse lasso state %d", a.sel.state)
	}
	step(a)
}

func TestMagnifier(t *testing.T) {
	a, _ := setup(t)
	a.toggleMagnifier()
	step(a)
	a.mag.cx, a.mag.cy = 50, 50
	a.setTool(ToolDraw)
	a.brushShape, a.brushSize = BrushRound, 1
	a.stampCache = nil
	a.fg = 7
	ox, oy, z := a.magOrigin()
	sx, sy := ox+52*asp*z+1, oy+51*z+1
	tclick(a, sx, sy, 0)
	if a.pic.ColorAt(52, 51) != 7 {
		t.Fatalf("paint in the magnifier: %d", a.pic.ColorAt(52, 51))
	}
	if a.mag.painting {
		t.Fatal("still painting")
	}
	a.KeyDown(KeyF6, Mods{})
	step(a)
	if a.mag.open {
		t.Fatal("F6")
	}
}

func TestUndoHistory(t *testing.T) {
	a, _ := setup(t)
	for i := 0; i < 4; i++ {
		a.pushUndo(a.pic.Clone())
		a.plot(a.pic, 10+i, 10, uint8(i+1))
	}
	a.openHistory()
	d := a.modal.(*historyDialog)
	step(a)
	if len(d.thumbs) != 4 {
		t.Fatalf("%d thumbs", len(d.thumbs))
	}
	// go back to the first state, then forward again
	a.undo()
	a.undo()
	a.undo()
	a.undo()
	if a.pic.ColorAt(10, 10) == 1 || len(a.redos[a.page]) != 4 {
		t.Fatal("undo")
	}
	a.redo()
	a.redo()
	if a.pic.ColorAt(11, 10) != 2 {
		t.Fatal("redo")
	}
	step(a)
}

func TestAnimation(t *testing.T) {
	a, h := setup(t)
	a.plot(a.pic, 5, 5, 1)
	a.animAdd(true)
	if a.animCount() != 2 || a.an().cur != 1 || a.pic.ColorAt(5, 5) != 1 {
		t.Fatal("add copy")
	}
	a.pushUndo(a.pic.Clone())
	a.plot(a.pic, 6, 5, 2)
	a.animAdd(false)
	if a.animCount() != 3 || a.pic.ColorAt(5, 5) == 1 {
		t.Fatal("add empty")
	}
	a.plot(a.pic, 7, 5, 3)
	a.animGoto(1)
	if a.pic.ColorAt(6, 5) != 2 || len(a.undos[a.page]) != 1 {
		t.Fatalf("goto: undo %d", len(a.undos[a.page]))
	}
	a.animGoto(0)
	if a.pic.ColorAt(6, 5) == 2 || a.pic.ColorAt(5, 5) != 1 {
		t.Fatal("frame 0")
	}
	// onion skin and the panel draw
	a.an().onion = true
	step(a)
	// playing steps through the frames
	a.animPlay()
	tnow += 1000
	step(a)
	a.an().playing = false
	// project round trip
	a.animGoto(1)
	data, err := a.encodeProject()
	if err != nil {
		t.Fatal(err)
	}
	a.anims[a.page] = nil
	a.dirty[a.page] = false
	if !a.loadProject(data, "x.c64dp") || a.animCount() != 3 || a.an().cur != 1 || a.pic.ColorAt(6, 5) != 2 {
		t.Fatalf("project: %d frames", a.animCount())
	}
	if a.frameAt(2).ColorAt(7, 5) != 3 {
		t.Fatal("frame 3 lost")
	}
	// export
	h.save = h.dir + "/a.prg"
	a.animExport("prg")
	if a.host.(*recHost) == nil {
		t.Fatal()
	}
	// delete and move
	a.animDelete()
	if a.animCount() != 2 {
		t.Fatal("delete")
	}
	a.animGoto(0)
	a.animMove(1)
	if a.an().cur != 1 || a.pic.ColorAt(5, 5) != 1 {
		t.Fatal("move")
	}
}

func TestSpriteOverlay(t *testing.T) {
	a, h := setup(t)
	a.openOverlay()
	s := a.ovl()
	b := a.spriteBank()
	for y := 0; y < c64.SpriteH; y++ {
		b.Sprites[0].Set(0, y, 1)
	}
	b.Sprites[0].Color = 7
	s.sprites[0].On, s.sprites[0].X, s.sprites[0].Y = true, 100, 50
	step(a)
	a.closeModal(false)
	step(a)
	// export
	bm, scr, col, _ := a.pic.RawParts(a.pal, "p")
	prg, src, err := c64.OverlayPRG(c64.AnimFrame{Bitmap: bm, Screen: scr, Color: col}, false, 0, 0, s.sprites, b)
	if err != nil || len(prg) < 0x3F00 || !strings.Contains(src, "sta $d015") {
		t.Fatalf("%v %d", err, len(prg))
	}
	// sprite data at $0c00
	if prg[2+0x0c00-0x0801]&0xC0 == 0 {
		t.Fatal("sprite data")
	}
	h.save = h.dir + "/o.prg"
	a.ovlExport("prg")
	// project round trip
	data, _ := a.encodeProject()
	a.ovls[a.page] = nil
	b.Sprites[0].Color = 2
	a.dirty[a.page] = false
	if !a.loadProject(data, "x") || !a.ovl().sprites[0].On || a.spriteBank().Sprites[0].Color != 7 {
		t.Fatal("project")
	}
	// too many
	for i := range s.sprites {
		s.sprites[i].On, s.sprites[i].Sprite = true, 0
	}
	s.sprites = append(s.sprites, c64.OverlaySprite{On: true})
	if _, _, err := c64.OverlayPRG(c64.AnimFrame{Bitmap: bm, Screen: scr, Color: col}, false, 0, 0, s.sprites, b); err == nil {
		t.Fatal("9 sprites")
	}
}

func TestColorCycling(t *testing.T) {
	a, h := setup(t)
	for i := 0; i < 60; i++ {
		a.plot(a.pic, 10+i%40, 20+i/2, uint8(6+i%3*8)%16)
	}
	a.openCycling()
	e := a.cyc
	step(a)
	if e.p == nil || !e.open {
		t.Fatal("not open")
	}
	// a region by rectangle
	cr, z := e.canvas, e.z
	at := func(x, y int) (int, int) { return cr.X + x*2*z + z, cr.Y + y*z + z/2 }
	x0, y0 := at(5, 10)
	x1, y1 := at(60, 60)
	e.tool = ctRect
	tdrag(a, x0, y0, x1, y1, 0)
	r := e.cur()
	if r == nil || r.Mask[20*160+20] == 0 || r.Mask[100*160+100] != 0 {
		t.Fatal("rect mask")
	}
	// lasso
	e.tool = ctLasso
	a.MouseMove(at(100, 100))
	step(a)
	a.MouseDown(0, 0, 0, false)
	ax, ay := at(100, 100)
	a.MouseDown(0, ax, ay, false)
	step(a)
	for _, p := range [][2]int{{140, 100}, {140, 140}, {100, 140}} {
		a.MouseMove(at(p[0], p[1]))
		step(a)
	}
	a.MouseUp(0, ax, ay)
	step(a)
	if r.Mask[120*160+120] == 0 {
		t.Fatal("lasso mask")
	}
	// steps mode and back
	e.push()
	r.Mode = "steps"
	a.cycStartSteps(r)
	e.changed()
	step(a)
	r.Mode = "cycle"
	e.changed()
	// play
	a.cycTogglePlay()
	tnow += 500
	step(a)
	if e.frame == 0 {
		t.Fatal("not playing")
	}
	a.cycTogglePlay()
	// analysis and program
	a.cycUpdate()
	if e.gen == nil {
		t.Fatal(e.genErr)
	}
	a.cycRepair()
	a.cycForce()
	e.doUndo()
	// export and project
	h.save = h.dir + "/c.prg"
	a.cycExport("prg")
	h.save = h.dir + "/c.d64cc"
	a.cycSaveProject()
	h.open = h.dir + "/c.d64cc"
	a.cycOpenProject()
	if len(e.p.Regions) != 1 || e.p.Regions[0].Mask[120*160+120] == 0 {
		t.Fatal("project")
	}
	// the original project of C64 Color Cycling opens
	h.open = "../c64/testdata/cycling/demo-wasserfall.d64cc"
	a.cycOpenProject()
	if len(e.p.Regions) != 2 {
		t.Fatal("demo")
	}
	a.cycApplyPicture()
	step(a)
	a.closeCycling()
	step(a)
}
