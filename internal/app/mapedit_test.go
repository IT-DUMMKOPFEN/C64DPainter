package app

import (
	"testing"
	"time"

	"c64dpainter/internal/charmap"
)

// TestMapEditor: open from Tools, draw with the mouse, make a block from a selection, stamp it,
// undo, save and read back as CharPad 9, build the viewer, picture → map, close.
func TestMapEditor(t *testing.T) {
	a := newTestApp(t)
	a.openMapEditor()
	e := a.mp
	a.Frame()
	if !e.open || e.canvas.W < 100 {
		t.Fatalf("editor not open (canvas %v)", e.canvas)
	}
	cell := func(x, y int) (int, int) { // window position of a map cell (zoom 2, view at 0,0)
		return e.canvas.X + x*8*e.zoom + 4, e.canvas.Y + y*8*e.zoom + 4
	}
	click := func(x, y int) {
		a.MouseMove(x, y)
		a.Frame()
		a.MouseDown(0, x, y, false)
		a.Frame()
		a.MouseUp(0, x, y)
		a.Frame()
	}
	// draw character $41 at (2,1) .. (5,1)
	e.ch, e.tool = 0x41, mapDraw
	x0, y0 := cell(2, 1)
	x1, _ := cell(5, 1)
	a.MouseMove(x0, y0)
	a.Frame()
	a.MouseDown(0, x0, y0, false)
	a.Frame()
	for i := 1; i <= 4; i++ {
		a.MouseMove(x0+(x1-x0)*i/4, y0)
		a.Frame()
	}
	a.MouseUp(0, x1, y0)
	a.Frame()
	for x := 2; x <= 5; x++ {
		if e.p.At(x, 1) != 0x41 {
			t.Fatalf("cell %d,1 = %d", x, e.p.At(x, 1))
		}
	}
	// select (0,0)..(3,3) and make a 4×4 block
	e.tool = mapSelect
	sx, sy := cell(0, 0)
	ex, ey := cell(3, 3)
	a.MouseMove(sx, sy)
	a.Frame()
	a.MouseDown(0, sx, sy, false)
	a.Frame()
	a.MouseMove(ex, ey)
	a.Frame()
	a.MouseUp(0, ex, ey)
	a.Frame()
	if n := e.selToBlocks(); n != 1 || len(e.p.Tiles) != 1 {
		t.Fatalf("blocks from selection: %d, %d blocks", n, len(e.p.Tiles))
	}
	// stamp it at (9,9): on the block raster → (8,8)
	e.tool = mapBlock
	click(cell(9, 9))
	if e.p.At(10, 9) != 0x41 || e.p.At(8+2, 8+1) != 0x41 {
		t.Fatalf("stamp on the raster: %d", e.p.At(10, 9))
	}
	// undo removes the stamp
	e.doUndo()
	if e.p.At(10, 9) == 0x41 {
		t.Fatal("undo did not remove the stamp")
	}
	e.doRedo()
	// colour of the character
	e.p.Colors[0x41] = 7
	data, _, err := e.p.WriteCTM(9)
	if err != nil {
		t.Fatal(err)
	}
	q, _, err := charmap.ReadCTM(data)
	if err != nil || q.At(10, 9) != 0x41 || q.Colors[0x41] != 7 {
		t.Fatalf("CharPad 9 round trip: %v", err)
	}
	if _, _, err := e.p.ViewerPRG(); err != nil {
		t.Fatal(err)
	}
	// the viewer dialog: cursor right = joystick right, one screen on
	e.p.Set(40, 0, 0x42)
	a.mapTryViewer()
	d := a.modal.(*mapViewerDialog)
	d.m.Run(5)
	a.KeyDown(KeyRight, Mods{})
	a.Frame()
	a.KeyUp(KeyRight, Mods{})
	d.m.Run(10)
	for i := 0; i < 10 && d.joyLeft > 0; i++ {
		d.last = d.last.Add(-40 * time.Millisecond)
		a.Frame()
	}
	d.m.Run(5)
	if d.m.RAM[0x0400] != 0x42 {
		t.Fatalf("viewer did not move right: $%02x", d.m.RAM[0x0400])
	}
	a.modal = nil
	// picture → map from the paint program's picture
	a.mapFromCurrentPicture()
	if e.p.W != 40 || e.p.H != 25 {
		t.Fatalf("picture → map: %d×%d", e.p.W, e.p.H)
	}
	// the menus and dialogs draw without trouble
	a.modal = &mapNewDialog{w: 80, h: 50, tw: 2, th: 2}
	a.Frame()
	a.modal = nil
	a.Frame()
	a.closeMapEditor()
	a.Frame()
	if e.open {
		t.Fatal("did not close")
	}
}
