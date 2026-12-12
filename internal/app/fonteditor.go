package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Font editor ---------------------------------------------------------------------
//
// A full-window editor for C64 character sets (256 hires characters of 8 × 8
// pixels), with tiles of 2 × 1, 1 × 2 and 2 × 2 characters, the C64 ROM as
// start and reference, import from a 320 × 200 picture, project files and
// ACME export. Ideas from KANJI (AMID64, MIT) and the C64 BDF font editor
// (garymeg, MIT).

const (
	fntPencil = iota
	fntLine
	fntRect
	fntFill
	fntToolCount
)

var fntToolNames = [fntToolCount]string{"Pencil", "Line", "Rectangle", "Fill"}
var fntToolKeys = [fntToolCount]string{"D", "L", "R", "F"}

type fntEditor struct {
	cmap       *c64.CharMap // map and colors from "Picture → characters"
	cmapName   string
	open       bool
	f          *c64.Font
	undo, redo []c64.Font
	cur        int
	tool       int
	grid       bool
	compare    bool
	slot       int // drawing value: hires 0/1, multicolor 0..3
	clip       []int
	clipW      int
	clipH      int
	tf         *textField // test text
	path       string
	dirty      bool
	// stroke
	drawing bool
	on      int // value of the stroke
	sx, sy  int
	lx, ly  int
	before  c64.Font
	canvas  gfx.Rect
	z       int // pixel height on screen
	zx      int // pixel width on screen (twice z in multicolor)
	hx, hy  int
	textBox gfx.Rect
	// selection in the character grid (1.2)
	selA, selB int
	gridDrag   bool
	clipChars  [][8]byte
	clipCW     int
	clipCH     int
}

func (a *App) openFontEditor() {
	a.commitOrCancelForHistory()
	a.menuOpen = -1
	if a.fnt == nil {
		a.fnt = &fntEditor{f: c64.NewFont(0), cur: 1, grid: true, slot: 1, tf: &textField{text: []rune("HELLO C64 DPAINTER 1234"), maxLen: 120}}
	}
	a.fnt.open = true
	a.setStatus("Font editor")
}

func (a *App) closeFontEditor() {
	a.fnt.open = false
	a.fnt.tf.focus = false
	a.modal = nil
	a.setStatus("Back to the picture")
}

func (e *fntEditor) push() {
	e.undo = append(e.undo, *e.f)
	if len(e.undo) > 300 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
	e.dirty = true
}

func (e *fntEditor) doUndo() {
	if n := len(e.undo); n > 0 {
		e.redo = append(e.redo, *e.f)
		*e.f = e.undo[n-1]
		e.undo = e.undo[:n-1]
		e.dirty = true
	}
}

func (e *fntEditor) doRedo() {
	if n := len(e.redo); n > 0 {
		e.undo = append(e.undo, *e.f)
		*e.f = e.redo[n-1]
		e.redo = e.redo[:n-1]
		e.dirty = true
	}
}

// tileSize returns the tile size in editable pixels.
func (e *fntEditor) tileSize() (int, int) { return e.f.TilePixels() }

// canRotate: only square hires tiles can be rotated.
func (e *fntEditor) canRotate() bool {
	w, h := e.tileSize()
	return !e.f.Multi && w == h
}

// maxSlot is the highest pixel value (1 hires, 3 multicolor).
func (e *fntEditor) maxSlot() int {
	if e.f.Multi {
		return 3
	}
	return 1
}

type pixOp = func(get func(x, y int) int, w, h, x, y int) int

// op applies a pixel operation to the current tile with undo.
func (e *fntEditor) op(f pixOp) {
	e.push()
	if cs := e.selChars(); len(cs) > 1 {
		// every selected character on its own
		t := e.f.Tile
		e.f.Tile = 0
		for _, c := range cs {
			e.f.TileOp(c, f)
		}
		e.f.Tile = t
		return
	}
	e.f.TileOp(e.cur, f)
}

func (e *fntEditor) flipH() {
	e.op(func(g func(x, y int) int, w, h, x, y int) int { return g(w-1-x, y) })
}
func (e *fntEditor) flipV() {
	e.op(func(g func(x, y int) int, w, h, x, y int) int { return g(x, h-1-y) })
}
func (e *fntEditor) rotate() {
	if e.canRotate() {
		e.op(func(g func(x, y int) int, w, h, x, y int) int { return g(y, w-1-x) })
	}
}
func (e *fntEditor) invert() {
	ms := e.maxSlot()
	e.op(func(g func(x, y int) int, w, h, x, y int) int { return g(x, y) ^ ms })
}
func (e *fntEditor) clear() { e.op(func(g func(x, y int) int, w, h, x, y int) int { return 0 }) }
func (e *fntEditor) shift(dx, dy int) {
	e.op(func(g func(x, y int) int, w, h, x, y int) int { return g((x-dx+w)%w, (y-dy+h)%h) })
}

// setMulti switches the character set between hires and multicolor (the
// bits stay, as on the C64).
func (e *fntEditor) setMulti(on bool) {
	if e.f.Multi == on {
		return
	}
	e.push()
	e.f.Multi = on
	e.clip = nil
	if on {
		e.f.FG &= 7
		e.compare = false
	}
	e.slot = min(e.slot, e.maxSlot())
	if e.slot == 0 {
		e.slot = 1
	}
}

// restore copies the tile back from the reference ROM.
func (e *fntEditor) restore() {
	e.push()
	rom := e.f.RefROM()
	if cs := e.selChars(); len(cs) > 1 {
		for _, c := range cs {
			copy(e.f.Data[c*8:c*8+8], rom[c*8:c*8+8])
		}
		return
	}
	tw, th := e.f.TileSize()
	for ty := 0; ty < th; ty++ {
		for tx := 0; tx < tw; tx++ {
			c := e.f.TileChar(e.cur, tx, ty)
			copy(e.f.Data[c*8:c*8+8], rom[c*8:c*8+8])
		}
	}
}

func (e *fntEditor) copyTile() {
	if cs := e.selChars(); len(cs) > 1 {
		x0, y0, x1, y1 := e.selRect()
		e.clipCW, e.clipCH = x1-x0+1, y1-y0+1
		e.clipChars = nil
		for _, c := range cs {
			var b [8]byte
			copy(b[:], e.f.Data[c*8:c*8+8])
			e.clipChars = append(e.clipChars, b)
		}
		e.clip = []int{}
		return
	}
	e.clipChars = nil
	w, h := e.tileSize()
	e.clip = make([]int, w*h)
	e.clipW, e.clipH = w, h
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			e.clip[y*w+x] = e.f.TilePixel(e.cur, x, y)
		}
	}
}

func (e *fntEditor) pasteTile() {
	if e.clip == nil {
		return
	}
	if e.clipChars != nil {
		// the copied block of characters, starting at the current one
		e.push()
		cx, cy := e.cur%16, e.cur/16
		for y := 0; y < e.clipCH; y++ {
			for x := 0; x < e.clipCW; x++ {
				if cx+x < 16 && cy+y < 16 {
					c := (cy+y)*16 + cx + x
					copy(e.f.Data[c*8:c*8+8], e.clipChars[y*e.clipCW+x][:])
				}
			}
		}
		e.selA, e.selB = e.cur, min(cy+e.clipCH-1, 15)*16+min(cx+e.clipCW-1, 15)
		return
	}
	e.op(func(g func(x, y int) int, w, h, x, y int) int {
		if x < e.clipW && y < e.clipH {
			return e.clip[y*e.clipW+x]
		}
		return g(x, y)
	})
}

// moveCur moves the selection in the character grid.
func (e *fntEditor) moveCur(d int) {
	e.cur = (e.cur + d + 256) & 255
	e.selA, e.selB = e.cur, e.cur
}

// --- input -----------------------------------------------------------------------

func (a *App) fntKeys() {
	e := a.fnt
	for _, k := range a.in.Keys {
		m := k.Mods
		if e.tf.focus {
			switch k.Key {
			case KeyEsc, KeyEnter:
				e.tf.focus = false
			default:
				e.tf.Key(k)
			}
			continue
		}
		switch {
		case m.Ctrl && k.Key == 'Z' && !m.Shift:
			e.doUndo()
		case m.Ctrl && (k.Key == 'Y' || (k.Key == 'Z' && m.Shift)):
			e.doRedo()
		case m.Ctrl && k.Key == 'S':
			a.later(a.fntSave)
		case m.Ctrl && k.Key == 'O':
			a.later(a.fntOpen)
		case m.Ctrl && k.Key == 'A':
			e.selectAll()
		case k.Key == KeyEsc && len(e.selChars()) > 1:
			e.selA, e.selB = e.cur, e.cur
		case m.Ctrl && k.Key == 'C':
			e.copyTile()
		case m.Ctrl && k.Key == 'V':
			e.pasteTile()
		case m.Alt && k.Key == KeyLeft:
			e.shift(-1, 0)
		case m.Alt && k.Key == KeyRight:
			e.shift(1, 0)
		case m.Alt && k.Key == KeyUp:
			e.shift(0, -1)
		case m.Alt && k.Key == KeyDown:
			e.shift(0, 1)
		case k.Key == KeyLeft:
			e.moveCur(-1)
		case k.Key == KeyRight:
			e.moveCur(1)
		case k.Key == KeyUp:
			e.moveCur(-16)
		case k.Key == KeyDown:
			e.moveCur(16)
		case k.Key == KeyDelete:
			e.clear()
		case k.Key == KeyF1:
			a.openHelp("fonts")
		}
	}
	for _, c := range a.in.Chars {
		if e.tf.focus {
			e.tf.Char(c)
			continue
		}
		switch c {
		case 'd', 'D':
			e.tool = fntPencil
		case 'l', 'L':
			e.tool = fntLine
		case 'r', 'R':
			e.tool = fntRect
		case 'f', 'F':
			e.tool = fntFill
		case 'g', 'G':
			e.grid = !e.grid
		case 'b', 'B':
			e.compare = !e.compare && !e.f.Multi
		case 'x', 'X':
			e.flipH()
		case 'y', 'Y':
			e.flipV()
		case 't', 'T':
			e.rotate()
		case '0', '1', '2', '3':
			if v := int(c - '0'); v <= e.maxSlot() {
				e.slot = v
			}
		case 'c', 'C':
			e.setMulti(!e.f.Multi)
		case 'i', 'I':
			e.invert()
		case 'u':
			e.doUndo()
		case 'U':
			e.doRedo()
		}
	}
}

func (e *fntEditor) pixelAt(x, y int) (int, int, bool) {
	w, h := e.tileSize()
	px := (x - e.canvas.X) / e.zx
	py := (y - e.canvas.Y) / e.z
	in := x >= e.canvas.X && y >= e.canvas.Y && px < w && py < h
	return clampI(px, 0, w-1), clampI(py, 0, h-1), in
}

func (e *fntEditor) shape(x0, y0, x1, y1 int, on int) {
	switch e.tool {
	case fntLine:
		forLine(x0, y0, x1, y1, func(x, y int) { e.f.SetTilePixel(e.cur, x, y, on) })
	case fntRect:
		ax, bx := min(x0, x1), max(x0, x1)
		ay, by := min(y0, y1), max(y0, y1)
		for y := ay; y <= by; y++ {
			for x := ax; x <= bx; x++ {
				if x == ax || x == bx || y == ay || y == by {
					e.f.SetTilePixel(e.cur, x, y, on)
				}
			}
		}
	}
}

func (e *fntEditor) fill(x, y int, on int) {
	w, h := e.tileSize()
	if e.f.TilePixel(e.cur, x, y) == on {
		return
	}
	stack := [][2]int{{x, y}}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if p[0] < 0 || p[1] < 0 || p[0] >= w || p[1] >= h || e.f.TilePixel(e.cur, p[0], p[1]) == on {
			continue
		}
		e.f.SetTilePixel(e.cur, p[0], p[1], on)
		stack = append(stack, [2]int{p[0] + 1, p[1]}, [2]int{p[0] - 1, p[1]}, [2]int{p[0], p[1] + 1}, [2]int{p[0], p[1] - 1})
	}
}

func (a *App) fntCanvasInput() {
	e := a.fnt
	in := &a.in
	x, y, inside := e.pixelAt(in.MX, in.MY)
	e.hx, e.hy = -1, -1
	if inside {
		e.hx, e.hy = x, y
	}
	if a.ui.blocked {
		return
	}
	if (in.Pressed[0] || in.Pressed[1]) && !e.textBox.Contains(in.MX, in.MY) {
		e.tf.focus = false
	}
	pressed := inside && (in.Pressed[0] || in.Pressed[1])
	if pressed {
		e.push()
		e.drawing = true
		e.on = e.slot
		if in.Pressed[1] {
			e.on = 0
		}
		// hires: the pencil on a set pixel clears (as in most font editors)
		if !e.f.Multi && e.tool == fntPencil && in.Pressed[0] && e.f.TilePixel(e.cur, x, y) == e.slot && e.slot != 0 {
			e.on = 0
		}
		e.sx, e.sy, e.lx, e.ly = x, y, x, y
		e.before = *e.f
		switch e.tool {
		case fntPencil:
			e.f.SetTilePixel(e.cur, x, y, e.on)
		case fntFill:
			e.fill(x, y, e.on)
			e.drawing = false
		default:
			e.shape(x, y, x, y, e.on)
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
	switch e.tool {
	case fntPencil:
		if in.Mods.Shift {
			*e.f = e.before
			e.tool = fntLine
			e.shape(e.sx, e.sy, x, y, e.on)
			e.tool = fntPencil
			return
		}
		if x != e.lx || y != e.ly {
			forLine(e.lx, e.ly, x, y, func(px, py int) { e.f.SetTilePixel(e.cur, px, py, e.on) })
			e.lx, e.ly = x, y
		}
	default:
		*e.f = e.before
		e.shape(e.sx, e.sy, x, y, e.on)
	}
}

// --- drawing -----------------------------------------------------------------------

// charLabel describes a screen code.
func charLabel(c int, lower bool) string {
	r := ""
	b := c & 127
	switch {
	case b == 0:
		r = "@"
	case b >= 1 && b <= 26 && lower:
		r = string(rune('a' + b - 1))
	case b >= 1 && b <= 26:
		r = string(rune('A' + b - 1))
	case b >= 33 && b <= 63:
		r = string(rune(b))
	case b >= 65 && b <= 90 && lower:
		r = string(rune('A' + b - 65))
	}
	s := fmt.Sprintf("$%02X (%d)", c, c)
	if r != "" {
		s += "  " + r
	}
	if c >= 128 {
		s += " inverted"
	}
	return s
}

// fntGlyph draws a character of the font in its colors (the background
// is left out).
func (a *App) fntGlyph(f *c64.Font, c, x, y, s int) {
	m := a.img
	for yy := 0; yy < 8; yy++ {
		for xx := 0; xx < 8; xx++ {
			if col := f.ColorAt(c, xx, yy); col != f.BG {
				m.Fill(gfx.Rect{X: x + xx*s, Y: y + yy*s, W: s, H: s}, a.pal.Colors[col])
			}
		}
	}
}

func (a *App) fntDrawCanvas() {
	e := a.fnt
	m := a.img
	f := e.f
	cr := e.canvas
	z := e.z
	pal := a.pal.Colors
	w, h := e.tileSize()
	m.FillA(gfx.Rect{X: cr.Right(), Y: cr.Y + 6, W: 6, H: cr.H}, a.th.Shadow, 80)
	m.FillA(gfx.Rect{X: cr.X + 6, Y: cr.Bottom(), W: cr.W, H: 6}, a.th.Shadow, 80)
	m.Fill(cr, pal[f.BG])
	rom := f.RefROM()
	zx := e.zx
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := f.TilePixel(e.cur, x, y)
			on := v != 0
			r := gfx.Rect{X: cr.X + x*zx, Y: cr.Y + y*z, W: zx, H: z}
			if f.Multi {
				if v != 0 {
					m.Fill(r, pal[f.SlotColor(v)])
				}
				continue
			}
			if e.compare {
				c := f.TileChar(e.cur, x/8, y/8)
				orig := rom[c*8+y%8]&(0x80>>(x%8)) != 0
				switch {
				case on && orig:
					m.Fill(r, pal[f.FG])
				case on:
					m.Fill(r, 0x40C040) // new pixel
				case orig:
					m.Fill(r, 0xD04040) // removed pixel
				}
				continue
			}
			if on {
				m.Fill(r, pal[f.FG])
			}
		}
	}
	if e.grid {
		pw := f.PixW()
		for x := 1; x < w; x++ {
			al := 60
			if x%pw == 0 {
				al = 200
			}
			for y := cr.Y; y < cr.Bottom(); y++ {
				m.BlendPix(cr.X+x*zx, y, 0x808080, al)
			}
		}
		for y := 1; y < h; y++ {
			al := 60
			if y%8 == 0 {
				al = 200
			}
			for x := cr.X; x < cr.Right(); x++ {
				m.BlendPix(x, cr.Y+y*z, 0x808080, al)
			}
		}
	}
	m.Frame(cr.Inset(-1), a.th.Border)
	if e.hx >= 0 && a.modal == nil {
		dashedFrame(m, gfx.Rect{X: cr.X + e.hx*zx, Y: cr.Y + e.hy*z, W: zx, H: z}, 0xFFFFFF, 0, 0)
	}
}

// fntDrawTest draws the test text field and the text in the font.
func (a *App) fntDrawTest(r gfx.Rect) {
	e := a.fnt
	u := &a.ui
	m := a.img
	th := a.th
	f := e.f
	pal := a.pal.Colors
	in := a.edBox(r, "Test text")
	x := in.X
	y := in.Y
	m.Text(font.UI, x, y+5, "Text", th.Text)
	tf := gfx.Rect{X: x + 50, Y: y, W: in.W - 50, H: 26}
	e.textBox = tf
	e.tf.Draw(a, "fe_tf", tf)
	u.Tip("fe_tf", tf, "Click and type – Enter or Esc ends")
	y += 34
	box := gfx.Rect{X: x, Y: y, W: in.W, H: r.Bottom() - y - 8}
	m.Fill(box, pal[f.BG])
	tw2, th2 := f.TileSize()
	cw, ch := tw2*8, th2*8
	s := max(1, min(3, box.H/(ch+2)/2))
	cx, cy := box.X+4, box.Y+4
	old := m.SetClip(box.Intersect(m.Clip))
	for _, rc := range e.tf.text {
		code := int(c64.ScreenCode(rc, f.Ref == 1))
		if cx+cw*s > box.Right()-4 {
			cx = box.X + 4
			cy += ch*s + 2
		}
		for ty := 0; ty < th2; ty++ {
			for tx := 0; tx < tw2; tx++ {
				a.fntGlyph(f, f.TileChar(code, tx, ty), cx+tx*8*s, cy+ty*8*s, s)
			}
		}
		cx += cw * s
	}
	m.SetClip(old)
	m.Frame(box.Inset(-1), th.Border)
}

// --- new ---------------------------------------------------------------------------

type fntNewDialog struct{}

func (d *fntNewDialog) Title() string          { return "New character set" }
func (d *fntNewDialog) Size(a *App) (int, int) { return 420, 200 }
func (d *fntNewDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	m.Text(font.UI, r.X, r.Y, "Start with:", a.th.Text)
	for i, n := range []string{"The C64 font, upper case / graphics", "The C64 font, lower / upper case", "An empty character set"} {
		if u.Button("fn_n"+itoa(i), gfx.Rect{X: r.X, Y: r.Y + 24 + i*32, W: r.W, H: 28}, n) {
			e := a.fnt
			e.push()
			rom := []int{0, 1, -1}[i]
			nf := c64.NewFont(rom)
			nf.FG, nf.BG, nf.Tile, nf.TileLayout = e.f.FG, e.f.BG, e.f.Tile, e.f.TileLayout
			nf.Multi, nf.MC1, nf.MC2 = e.f.Multi, e.f.MC1, e.f.MC2
			*e.f = *nf
			e.path = ""
			a.closeModal(false)
			return
		}
	}
	if u.Button("fn_cancel", gfx.Rect{X: r.Right() - 110, Y: r.Bottom() - 28, W: 110, H: 28}, "Cancel") {
		a.closeModal(true)
	}
}

// --- files -------------------------------------------------------------------------

var fntFilters = []Filter{{Name: "C64 DPainter font (*.c64font)", Pattern: "*.c64font"}}

func (a *App) fntName() string {
	if a.fnt.path != "" {
		return strings.TrimSuffix(filepath.Base(a.fnt.path), filepath.Ext(a.fnt.path))
	}
	return "font"
}

func (a *App) fntOpen() {
	p, ok := a.host.OpenFile("Open character set", []Filter{
		{Name: "Character sets (*.c64font, *.bin, *.64c)", Pattern: "*.c64font;*.bin;*.64c;*.chr"}}, a.workDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, "Cannot open the file:\n"+err.Error())
		return
	}
	a.fntLoad(p, data)
}

// fntLoad reads a font project or a raw character set.
func (a *App) fntLoad(p string, data []byte) {
	project := strings.EqualFold(filepath.Ext(p), ".c64font")
	var f *c64.Font
	var err error
	if project {
		f, err = c64.LoadFont(data)
	} else {
		f, err = c64.LoadRawFont(data)
		if err == nil {
			f.FG, f.BG = a.fnt.f.FG, a.fnt.f.BG
		}
	}
	if err != nil {
		a.host.Info(AppName, "Cannot open the file:\n"+err.Error())
		return
	}
	e := a.fnt
	e.push()
	*e.f = *f
	e.dirty = !project
	e.path = ""
	if project {
		e.path = p
		a.addRecent(p)
	}
}

func (a *App) fntSave() {
	p, ok := a.host.SaveFile("Save character set", fntFilters, a.workDir(), a.fntName()+".c64font", "c64font")
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	data, err := a.fnt.f.Marshal()
	if err == nil {
		err = a.host.WriteFile(p, data)
	}
	if err != nil {
		a.host.Info(AppName, "Saving failed:\n"+err.Error())
		return
	}
	a.fnt.path = p
	a.fnt.dirty = false
	a.setStatus("Saved: " + filepath.Base(p))
}

// fontSheet renders all 256 characters (16 × 16) as a picture.
func (a *App) fontSheet() *gfx.Image {
	f := a.fnt.f
	img := gfx.New(128, 128)
	img.Fill(gfx.Rect{X: 0, Y: 0, W: 128, H: 128}, a.pal.Colors[f.BG])
	for c := 0; c < 256; c++ {
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				img.Set((c%16)*8+x, (c/16)*8+y, a.pal.Colors[f.ColorAt(c, x, y)])
			}
		}
	}
	return img
}

func (a *App) fntExport(kind string) {
	f := a.fnt.f
	var flt []Filter
	switch kind {
	case "asm":
		flt = []Filter{{Name: "ACME assembler source (*.asm)", Pattern: "*.asm"}}
	case "bin":
		flt = []Filter{{Name: "Raw character set (*.bin)", Pattern: "*.bin"}}
	case "png":
		flt = []Filter{{Name: "PNG image (*.png)", Pattern: "*.png"}}
	}
	p, ok := a.host.SaveFile("Export character set", flt, a.workDir(), a.fntName()+"."+kind, kind)
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	base := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	var data []byte
	var err error
	switch kind {
	case "asm":
		data = []byte(f.ACME(base, 0x3000))
	case "bin":
		data = append([]byte(nil), f.Data[:]...)
	case "png":
		data, err = encodePNG(a.fontSheet())
	}
	if err == nil {
		err = a.host.WriteFile(p, data)
	}
	if err != nil {
		a.host.Info(AppName, "Export failed:\n"+err.Error())
		return
	}
	a.setStatus(fmt.Sprintf("Exported: %s (%d bytes)", filepath.Base(p), len(data)))
}

// --- import dialog -----------------------------------------------------------------

type fntImportDialog struct {
	src  []int8
	name string
	o    c64.FontImport
}

// romPicture lays out a ROM character set as a picture: 40 characters per row.
func romPicture(rom []byte) []int8 {
	px := make([]int8, 320*200)
	for c := 0; c < 256; c++ {
		cx, cy := c%40*8, c/40*8
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				if rom[c*8+y]&(0x80>>x) != 0 {
					px[(cy+y)*320+cx+x] = 1
				}
			}
		}
	}
	return px
}

func (a *App) fntOpenImport() {
	a.modal = &fntImportDialog{src: a.pictureIndexes(), name: "the multicolor picture",
		o: c64.FontImport{Count: 256, BG: int(a.pic.BG), Multi: a.fnt.f.Multi}}
}

func (d *fntImportDialog) Title() string          { return "Import characters" }
func (d *fntImportDialog) Size(a *App) (int, int) { return 1000, min(560, a.H-20) }
func (d *fntImportDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		d.apply(a)
	}
}

func (d *fntImportDialog) count() int {
	return max(0, min(d.o.Count, 256-d.o.Target, 1000-d.o.StartCell))
}

func (d *fntImportDialog) apply(a *App) {
	e := a.fnt
	e.push()
	o := d.o
	o.Count = d.count()
	e.f.ImportFont(d.src, o, a.c64Dist())
	e.cur = o.Target
	a.closeModal(false)
	a.setStatus(fmt.Sprintf("Imported %d characters from %s", o.Count, d.name))
}

func (d *fntImportDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	pr := gfx.Rect{X: r.X, Y: r.Y, W: 640, H: 400}
	a.drawIndexPicture(d.src, pr.X, pr.Y, 2)
	// selected cells
	n := d.count()
	for i := 0; i < n; i++ {
		c := d.o.StartCell + i
		cr := gfx.Rect{X: pr.X + c%40*16, Y: pr.Y + c/40*16, W: 16, H: 16}
		m.FillA(cr, 0xFFFFFF, 70)
		m.Frame(cr, 0x000000)
	}
	if n > 0 {
		c := d.o.StartCell
		m.Frame(gfx.Rect{X: pr.X + c%40*16, Y: pr.Y + c/40*16, W: 16, H: 16}, 0xFFFFFF)
	}
	m.Frame(pr.Inset(-1), th.Border)
	if c, _ := u.press("fi_src", pr, 0); c {
		d.o.StartCell = clampI((a.in.MY-pr.Y)/16*40+(a.in.MX-pr.X)/16, 0, 999)
	}
	m.Text(font.UI, r.X, pr.Bottom()+8, "Source: "+d.name+"   ·   click the first cell; cells are read row by row", th.TextDim)
	bx := r.X
	src := func(id, label string, f func()) {
		w := font.UI.Width(label) + 20
		if u.Button(id, gfx.Rect{X: bx, Y: pr.Bottom() + 28, W: w, H: 24}, label) {
			f()
		}
		bx += w + 6
	}
	src("fi_s0", "Multicolor picture", func() {
		d.src, d.name, d.o.BG = a.pictureIndexes(), "the multicolor picture", int(a.pic.BG)
	})
	src("fi_s1", "Load an image (320×200) …", func() {
		a.later(func() {
			if px, name, ok := a.loadIndexImage("Image with characters"); ok {
				d.src, d.name, d.o.BG = px, name, -1
			}
		})
	})
	src("fi_s2", "C64 font upper case", func() {
		d.src, d.name, d.o.BG, d.o.StartCell = romPicture(c64.CharsetUpper), "the C64 font (upper case)", 0, 0
		a.fnt.f.Ref = 0
	})
	src("fi_s3", "C64 font lower case", func() {
		d.src, d.name, d.o.BG, d.o.StartCell = romPicture(c64.CharsetLower), "the C64 font (lower case)", 0, 0
		a.fnt.f.Ref = 1
	})
	x := pr.Right() + 24
	w := r.Right() - x
	y := r.Y
	hdr := func(t string) {
		u.Header(gfx.Rect{X: x, Y: y, W: w, H: 22}, t)
		y += 28
	}
	lbl := func(s string) { m.Text(font.UI, x, y+5, s, th.Text) }
	hdr("Cells → characters")
	lbl("First cell")
	d.o.StartCell = u.Spinner("fi_sc", gfx.Rect{X: x + 120, Y: y, W: w - 120, H: 22}, d.o.StartCell, 0, 999, 1, "")
	y += 26
	m.Text(font.UI, x+120, y, fmt.Sprintf("column %d, row %d", d.o.StartCell%40, d.o.StartCell/40), th.TextDim)
	y += 20
	lbl("Number")
	d.o.Count = u.Spinner("fi_n", gfx.Rect{X: x + 120, Y: y, W: w - 120, H: 22}, d.o.Count, 1, 256, 1, "")
	y += 26
	lbl("To character")
	d.o.Target = u.Spinner("fi_t", gfx.Rect{X: x + 120, Y: y, W: w - 120, H: 22}, d.o.Target, 0, 255, 1, "")
	y += 26
	m.Text(font.UI, x+120, y, fmt.Sprintf("%d characters: $%02X – $%02X", d.count(), d.o.Target, d.o.Target+max(0, d.count()-1)), th.TextDim)
	y += 28
	hdr("Mode")
	bw := (w - 4) / 2
	for i, l := range []string{"Hires", "Multicolor"} {
		if u.ButtonEx("fi_m"+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}, l, d.o.Multi == (i == 1), true) {
			d.o.Multi = i == 1
		}
	}
	y += 28
	hdr("Background")
	a.toolColorChoice("fi_bg", x, y, w, d.o.BG, "Most frequent color", func(c int) { d.o.BG = c })
	y += 30
	info := "Every pixel that is not the background color becomes a set pixel. A multicolor picture is read with its double wide pixels."
	if d.o.Multi {
		for i, l := range []string{"Find colors", "Keep colors"} {
			br := gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}
			if u.ButtonEx("fi_k"+itoa(i), br, l, d.o.KeepColors == (i == 1), true) {
				d.o.KeepColors = i == 1
			}
			u.Tip("fi_k"+itoa(i), br, []string{"Multicolor 1, 2 and the character color (0–7) become the most frequent colors", "Keep the colors of the character set"}[i])
		}
		y += 28
		info = "Every pixel pair gets the nearest of the four colors: background, multicolor 1 and 2 and the character color (0–7)."
	}
	y += 4
	for _, ln := range wrapText(font.UI, info, w) {
		m.Text(font.UI, x, y, ln, th.TextDim)
		y += font.UI.Height + 2
	}
	by := r.Bottom() - 28
	if u.Button("fi_cancel", gfx.Rect{X: r.Right() - 250, Y: by, W: 120, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("fi_ok", gfx.Rect{X: r.Right() - 120, Y: by, W: 120, H: 28}, "Import", true, d.count() > 0) {
		d.apply(a)
	}
}
