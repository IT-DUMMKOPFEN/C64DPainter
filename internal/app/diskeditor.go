package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/d64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- D64 disk manager ------------------------------------------------------------------------------
//
// Makes and changes C64 disk images (.d64): files in, out, renamed, sorted; disk name and ID;
// directory art with PETSCII characters (file names of DEL entries), shown as the C64 lists it.

type diskEditor struct {
	open       bool
	d          *d64.Disk
	undo, redo []*d64.Disk
	path       string
	dirty      bool
	sel        int // file; -1: the disk name
	cur        int // cursor in the name
	scroll     int // first file line shown
	idTF       *textField
	idFor      *d64.Disk
	screen     gfx.Rect
}

func (a *App) openDiskEditor() {
	a.commitOrCancelForHistory()
	a.menuOpen = -1
	if a.dk == nil {
		a.dk = &diskEditor{d: d64.New("C64 DPAINTER", "26"), sel: -1, idTF: &textField{maxLen: 5}}
	}
	a.dk.open = true
	a.setStatus("D64 disk manager")
}

func (a *App) closeDiskEditor() {
	a.dk.open = false
	a.modal = nil
	a.setStatus("Back to the picture")
}

func cloneDisk(d *d64.Disk) *d64.Disk {
	q := &d64.Disk{Name: append([]byte(nil), d.Name...), ID: append([]byte(nil), d.ID...)}
	for _, f := range d.Files {
		g := *f
		g.Name = append([]byte(nil), f.Name...)
		q.Files = append(q.Files, &g) // (data is not changed in place)
	}
	return q
}

func (e *diskEditor) push() {
	e.undo = append(e.undo, cloneDisk(e.d))
	if len(e.undo) > 100 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
	e.dirty = true
}

func (e *diskEditor) doUndo() {
	if n := len(e.undo); n > 0 {
		e.redo = append(e.redo, e.d)
		e.d = e.undo[n-1]
		e.undo = e.undo[:n-1]
		e.fix()
	}
}

func (e *diskEditor) doRedo() {
	if n := len(e.redo); n > 0 {
		e.undo = append(e.undo, e.d)
		e.d = e.redo[n-1]
		e.redo = e.redo[:n-1]
		e.fix()
	}
}

func (e *diskEditor) fix() {
	e.sel = clampI(e.sel, -1, len(e.d.Files)-1)
	e.cur = clampI(e.cur, 0, 16)
}

// name: the name being edited (file or disk).
func (e *diskEditor) name() *[]byte {
	if e.sel >= 0 && e.sel < len(e.d.Files) {
		return &e.d.Files[e.sel].Name
	}
	return &e.d.Name
}

// putChar writes a PETSCII byte at the cursor of the name.
func (e *diskEditor) putChar(c byte) {
	if !d64.ArtCode(c) {
		return
	}
	n := e.name()
	e.push()
	b := append([]byte(nil), (*n)...)
	for len(b) < e.cur {
		b = append(b, ' ')
	}
	if e.cur < len(b) {
		b[e.cur] = c
	} else if len(b) < 16 {
		b = append(b, c)
	}
	*n = b
	e.cur = min(e.cur+1, 15)
}

func (e *diskEditor) backspace() {
	n := e.name()
	if e.cur == 0 || len(*n) == 0 {
		return
	}
	e.push()
	b := append([]byte(nil), (*n)...)
	i := min(e.cur, len(b)) - 1
	*n = append(b[:i], b[i+1:]...)
	e.cur = i
}

func (e *diskEditor) deleteChar() {
	n := e.name()
	if e.cur >= len(*n) {
		return
	}
	e.push()
	b := append([]byte(nil), (*n)...)
	*n = append(b[:e.cur], b[e.cur+1:]...)
}

func (e *diskEditor) move(d int) {
	i, j := e.sel, e.sel+d
	if i < 0 || j < 0 || j >= len(e.d.Files) {
		return
	}
	e.push()
	e.d.Files[i], e.d.Files[j] = e.d.Files[j], e.d.Files[i]
	e.sel = j
}

func (e *diskEditor) addFile(name []byte, typ int, data []byte) {
	e.push()
	f := &d64.File{Name: name, Type: typ, Data: data, Closed: true}
	i := len(e.d.Files)
	if e.sel >= 0 {
		i = e.sel + 1
	}
	e.d.Files = append(e.d.Files[:i], append([]*d64.File{f}, e.d.Files[i:]...)...)
	e.sel, e.cur = i, len(name)
}

// --- frame -------------------------------------------------------------------------------------

func (a *App) diskFrame() {
	e := a.dk
	a.edBegin(a.diskKeys)
	if !e.open {
		return
	}
	L := a.edLayout()
	a.edCanvasBack(L.area)
	a.diskScreen(L.area.Inset(10))
	a.edPanel("dk.left", L.left, true, a.diskLeft)
	a.edPanel("dk.right", L.right, false, a.diskRight)
	a.edTools(L.tools, a.diskToolBtns(), nil)
	left := T("Click a line of the directory; type or pick characters for its name")
	if a.status != "" && a.now-a.statusTime < 5000 {
		left = a.status
	}
	name := T("new disk")
	if e.path != "" {
		name = filepath.Base(e.path)
	}
	a.edStatus(L.status, left, name, fmt.Sprintf(T("%d entries · %d blocks free"), len(e.d.Files), e.d.Free()))
	a.edMenus("D64 disk manager", "d64", a.diskMenus(), "Close the disk manager", a.closeDiskEditor)
	a.edEnd()
}

func (a *App) diskToolBtns() []toolBtn {
	e := a.dk
	return []toolBtn{
		edToolBtn("dk_undo", "undo", "Undo (Ctrl+Z)", nil, e.doUndo),
		edToolBtn("dk_redo", "redo", "Redo (Ctrl+Y)", nil, e.doRedo),
		{},
		edToolBtn("dk_help", "help", "Disk manager help (F1)", nil, func() { a.openHelp("d64") }),
	}
}

func (a *App) diskMenus() []*Menu {
	e := a.dk
	hasSel := func() bool { return e.sel >= 0 }
	fromMap := func(kind string) func() { return func() { a.later(func() { a.diskFromMap(kind) }) } }
	mapOK := func() bool { return a.mp != nil }
	return []*Menu{
		{Title: "File", Items: []MenuItem{
			item("New disk", "", func() { e.push(); e.d = d64.New("C64 DPAINTER", "26"); e.path, e.sel = "", -1 }),
			item("Open disk image (.d64) …", "Ctrl+O", func() { a.later(a.diskOpen) }),
			item("Save", "Ctrl+S", func() { a.later(func() { a.diskSave(false) }) }),
			item("Save as …", "", func() { a.later(func() { a.diskSave(true) }) }),
			sep(),
			item("Add files …", "", func() { a.later(a.diskAddFiles) }),
			{Label: "Save the file on the PC …", Action: func() { a.later(a.diskExtract) }, Enabled: hasSel},
			sep(),
			head("From the map editor"),
			{Label: "Viewer (.prg)", Action: fromMap("prg"), Enabled: mapOK},
			{Label: "Scrolling viewer (.prg)", Action: fromMap("scroll"), Enabled: mapOK},
			{Label: "Level tester (.prg)", Action: fromMap("level"), Enabled: mapOK},
			sep(),
			item("Close the disk manager", "", func() { a.later(a.closeDiskEditor) }),
		}},
		{Title: "Edit", Items: []MenuItem{
			item("Undo", "Ctrl+Z", e.doUndo),
			item("Redo", "Ctrl+Y", e.doRedo),
			sep(),
			item("New directory art line", "", func() { e.addFile(nil, d64.DEL, nil) }),
			{Label: "Delete the entry", Key: "Del", Action: func() { a.diskDelete() }, Enabled: hasSel},
			{Label: "Move up", Key: "Alt+↑", Action: func() { e.move(-1) }, Enabled: hasSel},
			{Label: "Move down", Key: "Alt+↓", Action: func() { e.move(1) }, Enabled: hasSel},
		}},
		{Title: "Help", Items: []MenuItem{
			item("Disk manager help", "F1", func() { a.openHelp("d64") }),
		}},
	}
}

func (a *App) diskKeys() {
	e := a.dk
	if e.idTF.focus {
		for _, k := range a.in.Keys {
			switch k.Key {
			case KeyEsc, KeyEnter:
				e.idTF.focus = false
			default:
				e.idTF.Key(k)
			}
		}
		for _, c := range a.in.Chars {
			e.idTF.Char(c)
		}
		return
	}
	for _, k := range a.in.Keys {
		m := k.Mods
		switch {
		case m.Ctrl && k.Key == 'Z' && !m.Shift:
			e.doUndo()
		case m.Ctrl && (k.Key == 'Y' || (k.Key == 'Z' && m.Shift)):
			e.doRedo()
		case m.Ctrl && k.Key == 'S':
			a.later(func() { a.diskSave(false) })
		case m.Ctrl && k.Key == 'O':
			a.later(a.diskOpen)
		case m.Alt && k.Key == KeyUp:
			e.move(-1)
		case m.Alt && k.Key == KeyDown:
			e.move(1)
		case k.Key == KeyUp:
			e.sel, e.cur = max(-1, e.sel-1), 0
		case k.Key == KeyDown:
			e.sel, e.cur = min(len(e.d.Files)-1, e.sel+1), 0
		case k.Key == KeyLeft:
			e.cur = max(0, e.cur-1)
		case k.Key == KeyRight:
			e.cur = min(15, e.cur+1)
		case k.Key == KeyHome:
			e.cur = 0
		case k.Key == KeyEnd:
			e.cur = min(15, len(*e.name()))
		case k.Key == KeyBackspace:
			e.backspace()
		case k.Key == KeyDelete:
			if m.Shift {
				a.diskDelete()
			} else {
				e.deleteChar()
			}
		case k.Key == KeyF1:
			a.openHelp("d64")
		}
	}
	for _, c := range a.in.Chars {
		if c < 128 {
			if b := d64.ASCIIToPETSCII(string(c)); len(b) == 1 {
				e.putChar(b[0])
			}
		}
	}
}

func (a *App) diskDelete() {
	e := a.dk
	if e.sel < 0 || e.sel >= len(e.d.Files) {
		return
	}
	e.push()
	e.d.Files = append(e.d.Files[:e.sel], e.d.Files[e.sel+1:]...)
	e.fix()
}

// --- the directory as the C64 shows it ---------------------------------------------------------

// diskLine: one line of the listing as screen codes (40) and where the name starts.
func diskLine(f *d64.File) []byte {
	var s []byte
	num := fmt.Sprintf("%d", f.Size())
	s = append(s, num...)
	for len(s) < 5 {
		s = append(s, ' ')
	}
	if len(num) >= 5 {
		s = append(s, ' ')
	}
	s = append(s, '"')
	s = append(s, f.Name...)
	s = append(s, '"')
	for i := len(f.Name); i < 16; i++ {
		s = append(s, ' ')
	}
	t := " "
	if !f.Closed && f.Type != d64.DEL && len(f.Data) > 0 {
		t = "*"
	}
	t += d64.TypeNames[f.Type]
	if f.Locked {
		t += "<"
	}
	s = append(s, t...)
	return s
}

// diskScreen draws the listing like LOAD"$",8 and LIST: light blue on blue, upper case set.
func (a *App) diskScreen(area gfx.Rect) {
	e := a.dk
	m := a.img
	u := &a.ui
	pal := a.pal.Colors
	sc := max(1, min(area.W/(40*8), area.H/(25*8)))
	r := gfx.Rect{X: area.X + (area.W-320*sc)/2, Y: area.Y + (area.H-200*sc)/2, W: 320 * sc, H: 200 * sc}
	e.screen = r
	m.Fill(r.Inset(-16*sc/2), pal[14])
	m.Fill(r, pal[6])
	glyph := func(col, row int, code byte, fg uint32) {
		if col >= 40 || row >= 25 {
			return
		}
		ch := c64.CharsetUpper[int(code&0x7F)*8:]
		rev := code&0x80 != 0
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				on := ch[y]&(0x80>>uint(x)) != 0
				if on != rev {
					m.Fill(gfx.Rect{X: r.X + (col*8+x)*sc, Y: r.Y + (row*8+y)*sc, W: sc, H: sc}, fg)
				}
			}
		}
	}
	text := func(col, row int, s []byte, rev bool) {
		for i, c := range s {
			code := d64.ScreenCode(c)
			if rev {
				code ^= 0x80
			}
			glyph(col+i, row, code, pal[14])
		}
	}
	// header: 0 "NAME" ID 2A, the name part reversed
	text(0, 0, []byte("0 "), false)
	hd := []byte{'"'}
	hd = append(hd, e.d.Name...)
	for len(hd) < 17 {
		hd = append(hd, ' ')
	}
	hd = append(hd, '"', ' ')
	id := e.d.ID
	if len(id) == 0 {
		id = []byte("01")
	}
	if len(id) <= 2 {
		id = append(append([]byte(nil), id...), ' ', '2', 'A')
	}
	for _, c := range id {
		if c == 0xA0 {
			c = ' '
		}
		hd = append(hd, c)
	}
	text(2, 0, hd, true)
	rows := 22
	e.scroll = clampI(e.scroll, 0, max(0, len(e.d.Files)-rows))
	if e.sel >= 0 {
		if e.sel < e.scroll {
			e.scroll = e.sel
		} else if e.sel >= e.scroll+rows {
			e.scroll = e.sel - rows + 1
		}
	}
	lineRect := func(row int) gfx.Rect { return gfx.Rect{X: r.X, Y: r.Y + row*8*sc, W: r.W, H: 8 * sc} }
	for i := e.scroll; i < len(e.d.Files) && i < e.scroll+rows; i++ {
		row := 1 + i - e.scroll
		f := e.d.Files[i]
		text(0, row, diskLine(f), false)
	}
	free := fmt.Sprintf("%d BLOCKS FREE.", e.d.Free())
	frow := 1 + min(rows, len(e.d.Files)-e.scroll)
	text(0, frow, []byte(free), false)
	text(0, frow+1, []byte("READY."), false)
	// selection and the cursor in the name
	selRow := 0
	nameCol := 3
	if e.sel >= 0 {
		selRow = 1 + e.sel - e.scroll
		nameCol = 6 // after the number and the quote
		if n := len(fmt.Sprintf("%d", e.d.Files[e.sel].Size())); n >= 5 {
			nameCol = n + 2
		}
	}
	if selRow >= 0 && selRow <= rows {
		lr := lineRect(selRow)
		m.Frame(lr.Inset(-1), 0xFFFFFF)
		if (a.now/400)%2 == 0 {
			cr := gfx.Rect{X: r.X + (nameCol+e.cur)*8*sc, Y: lr.Y + 7*sc, W: 8 * sc, H: sc}
			m.Fill(cr, 0xFFFFFF)
		}
		a.needAnim = true
	}
	// clicks: a line selects it, inside the name the cursor goes there
	if !u.blocked && u.hover(r) && a.in.Pressed[0] {
		row := (a.in.MY - r.Y) / (8 * sc)
		col := (a.in.MX - r.X) / (8 * sc)
		e.idTF.focus = false
		switch {
		case row == 0:
			e.sel, e.cur = -1, clampI(col-3, 0, 15)
		case row >= 1 && row <= rows && e.scroll+row-1 < len(e.d.Files):
			e.sel = e.scroll + row - 1
			nc := 6
			if n := len(fmt.Sprintf("%d", e.d.Files[e.sel].Size())); n >= 5 {
				nc = n + 2
			}
			e.cur = clampI(col-nc, 0, 15)
		}
	}
	if u.hover(r) && a.in.Wheel != 0 && !u.wheelUsed {
		u.wheelUsed = true
		e.scroll -= a.in.Wheel * 3
	}
}

// --- panels ------------------------------------------------------------------------------------

func (a *App) diskLeft(x, y, w int) int {
	e := a.dk
	u := &a.ui
	m := a.img
	th := a.th
	var open bool
	if y, open = a.edSection("dk.Disk", "Disk", y, 0); open {
		y = a.fjText(x, y, w, "Name: click the top line of the directory and type.", true)
		if e.idFor != e.d || (!e.idTF.focus && e.idTF.String() != d64.PETSCIIToASCII(e.d.ID)) {
			e.idTF.Set(strings.ToUpper(d64.PETSCIIToASCII(e.d.ID)))
			e.idFor = e.d
		}
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 40, H: 24}, "ID", th.Text)
		r := gfx.Rect{X: x + 42, Y: y, W: w - 42, H: 24}
		e.idTF.Draw(a, "dk_id", r)
		u.Tip("dk_id", r, "Disk ID: usually 2 characters (the 1541 adds “2A”)")
		if id := d64.ASCIIToPETSCII(e.idTF.String()); string(id) != string(e.d.ID) {
			e.push()
			e.d.ID = id
		}
		y += 32
	}
	if y, open = a.edSection("dk.Files", "Files", y, 0); open {
		bw := (w - 4) / 2
		row := func(i int) gfx.Rect { return gfx.Rect{X: x + (i%2)*(bw+4), Y: y + (i/2)*26, W: bw, H: 22} }
		if u.Button("dk_add", row(0), "Add …") {
			a.later(a.diskAddFiles)
		}
		u.Tip("dk_add", row(0), "Put files from the PC on the disk (.prg as PRG, others as SEQ)")
		has := e.sel >= 0
		if u.ButtonEx("dk_ext", row(1), "Save on PC …", false, has) && has {
			a.later(a.diskExtract)
		}
		if u.ButtonEx("dk_up", row(2), "Up", false, has && e.sel > 0) {
			e.move(-1)
		}
		if u.ButtonEx("dk_down", row(3), "Down", false, has && e.sel < len(e.d.Files)-1) {
			e.move(1)
		}
		if u.ButtonEx("dk_del", row(4), "Delete", false, has) && has {
			a.diskDelete()
		}
		if u.Button("dk_art", row(5), "Art line") {
			e.addFile(nil, d64.DEL, nil)
		}
		u.Tip("dk_art", row(5), "A new DEL entry for directory art: give it a name of PETSCII characters")
		y += 3*26 + 4
		if has {
			f := e.d.Files[e.sel]
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 50, H: 22}, "Type", th.Text)
			tw := (w - 52) / 4
			for i, t := range []int{d64.PRG, d64.SEQ, d64.USR, d64.DEL} {
				r := gfx.Rect{X: x + 52 + i*tw, Y: y, W: tw - 2, H: 22}
				if u.ButtonEx("dk_t"+itoa(t), r, d64.TypeNames[t], f.Type == t, true) && f.Type != t {
					e.push()
					e.d.Files[e.sel].Type = t
				}
			}
			y += 28
			if len(f.Data) == 0 {
				m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Blocks shown", th.Text)
				r := gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}
				if v := u.Spinner("dk_blk", r, f.Blocks, 0, 9999, 1, ""); v != f.Blocks {
					e.push()
					e.d.Files[e.sel].Blocks = v
				}
				u.Tip("dk_blk", r, "The number in front of the name (directory art: often 0)")
				y += 28
			} else {
				y = a.fjText(x, y, w, fmt.Sprintf(T("%d bytes · %d blocks"), len(f.Data), f.Size()), true)
				if f.Type == d64.PRG && len(f.Data) >= 2 {
					y = a.fjText(x, y, w, fmt.Sprintf(T("Load address $%04X"), int(f.Data[0])|int(f.Data[1])<<8), true)
				}
			}
		}
	}
	if y, open = a.edSection("dk.Map", "From the map editor", y, 0); open {
		if a.mp == nil {
			y = a.fjText(x, y, w, "Open a map editor (Tools) to put its viewers and the level tester on the disk.", true)
		} else {
			for _, k := range []struct{ id, label, kind string }{{"dk_mv", "Viewer", "prg"}, {"dk_ms", "Scrolling viewer", "scroll"}, {"dk_ml", "Level tester", "level"}} {
				if u.Button(k.id, gfx.Rect{X: x, Y: y, W: w, H: 22}, k.label) {
					kind := k.kind
					a.later(func() { a.diskFromMap(kind) })
				}
				y += 26
			}
			y = a.fjText(x, y, w, fmt.Sprintf(T("From %s"), a.mp.title()), true)
		}
	}
	return y
}

// diskRight: the characters for names (directory art).
func (a *App) diskRight(x, y, w int) int {
	e := a.dk
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	var open bool
	if y, open = a.edSection("dk.Chars", "Characters for the name", y, 0); open {
		y = a.fjText(x, y, w, "Click a character: it goes to the cursor. Reversed characters are control codes that the C64 shows reversed in quotes.", true)
		cols := max(4, w/18) // characters at least twice the C64 size
		cell := w / cols
		s := max(2, (cell-2)/8)
		var codes []byte
		for c := 0; c < 256; c++ {
			if d64.ArtCode(byte(c)) {
				codes = append(codes, byte(c))
			}
		}
		grid := gfx.Rect{X: x, Y: y, W: cell * cols, H: cell * ((len(codes) + cols - 1) / cols)}
		m.Fill(grid, pal[6])
		for i, c := range codes {
			cx, cy := x+(i%cols)*cell, y+(i/cols)*cell
			code := d64.ScreenCode(c)
			ch := c64.CharsetUpper[int(code&0x7F)*8:]
			for yy := 0; yy < 8; yy++ {
				for xx := 0; xx < 8; xx++ {
					if (ch[yy]&(0x80>>uint(xx)) != 0) != (code&0x80 != 0) {
						m.Fill(gfx.Rect{X: cx + (cell-8*s)/2 + xx*s, Y: cy + (cell-8*s)/2 + yy*s, W: s, H: s}, pal[14])
					}
				}
			}
			cr := gfx.Rect{X: cx, Y: cy, W: cell, H: cell}
			if u.hover(cr) {
				m.Frame(cr, 0xFFFFFF)
				u.Tip("dk_pc", grid, fmt.Sprintf("PETSCII $%02X", c))
				if a.in.Pressed[0] && !u.blocked {
					e.putChar(c)
				}
			}
		}
		y += grid.H + 6
		y = a.fjText(x, y, w, "Keys: letters and digits type, ← → move the cursor, Backspace / Del delete, ↑ ↓ choose the line, Alt+↑ ↓ move the entry.", true)
	}
	if y, open = a.edSection("dk.Info", "About disks", y, 0); open {
		y = a.fjText(x, y, w, fmt.Sprintf(T("A 1541 disk holds %d blocks of 254 bytes and 144 directory entries."), d64.TotalFree), true)
		y = a.fjText(x, y, w, "Saving writes the disk new: all files are kept, special formats (own loaders) are not.", true)
		_ = th
	}
	return y
}

// --- files -------------------------------------------------------------------------------------

var d64Filter = []Filter{{Name: "Disk images (*.d64)", Pattern: "*.d64"}}

func (a *App) diskDir() string {
	if a.dk.path != "" {
		return filepath.Dir(a.dk.path)
	}
	return a.workDir()
}

func (a *App) diskOpen() {
	p, ok := a.host.OpenFile("Open disk image", append(d64Filter, Filter{Name: "All files", Pattern: "*"}), a.diskDir())
	if ok {
		a.diskOpenPath(p)
	}
}

func (a *App) diskOpenPath(path string) {
	data, err := a.host.ReadFile(path)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	d, err := d64.Read(data)
	if err != nil && d == nil {
		a.host.Info(AppName, filepath.Base(path)+": "+T(err.Error()))
		return
	}
	e := a.dk
	e.push()
	e.d, e.path, e.sel, e.cur, e.scroll, e.dirty = d, path, -1, 0, 0, false
	msg := fmt.Sprintf(T("%s: %d entries, %d blocks free"), filepath.Base(path), len(d.Files), d.Free())
	if err != nil {
		msg += " · " + T(err.Error())
	}
	a.setStatus(msg)
}

func (a *App) diskSave(as bool) {
	e := a.dk
	img, err := e.d.Write()
	if err != nil {
		a.host.Info(AppName, T(err.Error()))
		return
	}
	path := e.path
	if as || path == "" {
		name := "disk.d64"
		if path != "" {
			name = filepath.Base(path)
		}
		p, ok := a.host.SaveFile("Save disk image", d64Filter, a.diskDir(), name, "d64")
		if !ok {
			return
		}
		path = p
	}
	if err := a.host.WriteFile(path, img); err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	e.path, e.dirty = path, false
	a.setStatus(fmt.Sprintf(T("Saved: %s (%d blocks free)"), filepath.Base(path), d64.BlocksFree(img)))
}

func (a *App) diskAddFiles() {
	p, ok := a.host.OpenFile("Add a file to the disk", []Filter{{Name: "C64 programs (*.prg)", Pattern: "*.prg"}, {Name: "All files", Pattern: "*"}}, a.diskDir())
	if ok {
		a.diskAddPath(p)
	}
}

func (a *App) diskAddPath(path string) {
	data, err := a.host.ReadFile(path)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	ext := strings.ToLower(filepath.Ext(path))
	typ := d64.SEQ
	if ext == ".prg" {
		typ = d64.PRG
	}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	name := d64.ASCIIToPETSCII(base)
	if len(name) > 16 {
		name = name[:16]
	}
	a.dk.addFile(name, typ, data)
	a.setStatus(fmt.Sprintf(T("%s added (%d blocks)"), filepath.Base(path), (len(data)+253)/254))
}

func (a *App) diskExtract() {
	e := a.dk
	if e.sel < 0 || e.sel >= len(e.d.Files) {
		return
	}
	f := e.d.Files[e.sel]
	ext := strings.ToLower(d64.TypeNames[f.Type])
	p, ok := a.host.SaveFile("Save the file on the PC", []Filter{{Name: strings.ToUpper(ext) + " (*." + ext + ")", Pattern: "*." + ext}}, a.diskDir(), d64.PETSCIIToASCII(f.Name)+"."+ext, ext)
	if !ok {
		return
	}
	if err := a.host.WriteFile(p, f.Data); err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	a.setStatus(fmt.Sprintf(T("Saved: %s (%d bytes)"), filepath.Base(p), len(f.Data)))
}

// diskFromMap puts a viewer or the level tester of the open map editor on the disk.
func (a *App) diskFromMap(kind string) {
	if a.mp == nil {
		return
	}
	p := a.mp.p
	var prg []byte
	var err error
	var name string
	switch kind {
	case "scroll":
		prg, err = p.ScrollPRG(a.mp.scrollSpeed)
		name = "SCROLL"
	case "level":
		prg, err = p.LevelPRG()
		name = "LEVEL"
	default:
		prg, _, err = p.ViewerPRG()
		name = "VIEWER"
	}
	if err != nil {
		a.host.Info(AppName, T(err.Error()))
		return
	}
	if a.mp.path != "" {
		base := strings.ToUpper(strings.TrimSuffix(filepath.Base(a.mp.path), filepath.Ext(a.mp.path)))
		name = strings.TrimSpace(base[:min(len(base), 10)]) + " " + map[string]string{"scroll": "SCROLL", "level": "LEVEL", "prg": "VIEW"}[kind]
	}
	a.dk.addFile(d64.ASCIIToPETSCII(name), d64.PRG, prg)
	a.setStatus(fmt.Sprintf(T("%s added (%d blocks)"), name, (len(prg)+253)/254))
}

func (a *App) diskDropped(p string) {
	if strings.ToLower(filepath.Ext(p)) == ".d64" {
		a.diskOpenPath(p)
		return
	}
	a.diskAddPath(p)
}
