package app

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"c64dpainter/internal/charmap"
)

// TestMapEditorMC: Map-Editor-MC opens beside Map-Editor-Hires, opens a multicolour CharPad
// project, edits a character with the multicolour pens, sets an animation, events, a block
// name and flags, and keeps everything through CharPad 9 and the extras file.
func TestMapEditorMC(t *testing.T) {
	a := newTestApp(t)
	a.openMapEditorMode(false)
	hires := a.mp
	a.Frame()
	a.openMapEditorMode(true)
	e := a.mp
	a.Frame()
	if e == hires || !e.mc || !e.p.Multi || hires.open || !e.open {
		t.Fatal("two editors expected")
	}
	if dir := os.Getenv("CTM_SAMPLES"); dir != "" {
		a.mapOpenPath(filepath.Join(dir, "Subchrist - Demo - Parklife - 4x4_v5.ctm"))
		if a.mp != e || !e.p.Multi {
			t.Fatal("MC project not in the MC editor")
		}
		e.zoom = 2
	}
	// character editor: paint pen 2 (MC2) into a multicolour character
	e.setChar(5)
	e.p.Colors[5] = 8 + 2
	e.p.Chars[5] = [8]byte{}
	e.pen = 2
	a.Frame()
	g := e.ceGrid
	cs := g.W / 8
	px, py := g.X+cs/2, g.Y+cs/2
	a.MouseMove(px, py)
	a.Frame()
	a.MouseDown(0, px, py, false)
	a.Frame()
	a.MouseMove(px+6*cs, py) // drag over to pixel 6
	a.Frame()
	a.MouseUp(0, px+6*cs, py)
	a.Frame()
	if e.p.CharPixel(5, 1, 0) != e.p.MC2 || e.p.Pen(5, 6, 0) != 2 || e.p.Chars[5][0] != 0xAA {
		t.Fatalf("pen 2 → MC2: %08b", e.p.Chars[5][0])
	}
	e.doUndo()
	if e.p.Chars[5][0] != 0 {
		t.Fatal("undo of the character edit")
	}
	// animation, events, block info
	e.p.SetAnim(5, 3, 4)
	e.tool, e.evVal = mapEvent, 7
	e.setCell(3, 2, false)
	if e.p.Event(3, 2) != 7 {
		t.Fatal("event")
	}
	k := e.p.AddTile(make([]uint16, e.p.TileW*e.p.TileH))
	e.p.SetTileInfo(k, "door", 0x81)
	e.block = k
	e.showEvents = true
	for i := 0; i < 3; i++ {
		a.Frame()
	}
	data, _, err := e.p.WriteCTM(9)
	if err != nil {
		t.Fatal(err)
	}
	q, _, err := charmap.ReadCTM(data)
	if err != nil || !q.Multi || q.TileName(k) != "door" || q.TileFlag(k) != 0x81 {
		t.Fatalf("CharPad 9: %v", err)
	}
	if err := q.ApplyExtras(e.p.ExtrasJSON()); err != nil || q.Event(3, 2) != 7 || len(q.Anims) != 1 {
		t.Fatalf("extras: %v", err)
	}
	if out := os.Getenv("MAP_SHOT"); out != "" {
		e.tool = mapDraw
		a.Frame()
		img := image.NewRGBA(image.Rect(0, 0, a.img.W, a.img.H))
		for i, c := range a.img.Pix {
			img.SetRGBA(i%a.img.W, i/a.img.W, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
		f, _ := os.Create(out)
		png.Encode(f, img)
		f.Close()
	}
	// a hires project opened in the MC editor goes to Map-Editor-Hires
	hp := charmap.New(40, 25, 2, 2)
	hd, _, _ := hp.WriteCTM(9)
	path := filepath.Join(t.TempDir(), "h.ctm")
	os.WriteFile(path, hd, 0o644)
	a.mapOpenPath(path)
	if a.mp != hires || !hires.open || e.open {
		t.Fatal("hires project not in the hires editor")
	}
	a.Frame()
	if out := os.Getenv("MAP_SHOT2"); out != "" {
		hires.setChar(1)
		a.Frame()
		img := image.NewRGBA(image.Rect(0, 0, a.img.W, a.img.H))
		for i, c := range a.img.Pix {
			img.SetRGBA(i%a.img.W, i/a.img.W, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
		f, _ := os.Create(out)
		png.Encode(f, img)
		f.Close()
	}
}

// TestMapLevelUI: the level tester and the scrolling viewer run from the map editor.
func TestMapLevelUI(t *testing.T) {
	a := newTestApp(t)
	a.openMapEditorMode(false)
	e := a.mp
	p := charmap.New(60, 30, 2, 2)
	for x := 0; x < 60; x++ {
		p.Set(x, 20, 1)
	}
	p.Chars[1] = [8]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	p.SetCharFlag(1, 1)
	p.SetEvent(3, 10, 1)
	e.p = p
	e.showFlags = true
	a.Frame()
	a.mapTryLevel()
	d, ok := a.modal.(*mapViewerDialog)
	if !ok || !d.game {
		t.Fatal("no level tester")
	}
	a.KeyDown(KeyRight, Mods{})
	for i := 0; i < 30; i++ {
		d.last = d.last.Add(-60 * time.Millisecond)
		a.Frame()
	}
	a.KeyUp(KeyRight, Mods{})
	x := int(d.m.RAM[0x62]) | int(d.m.RAM[0x63])<<8
	y := int(d.m.RAM[0x64]) | int(d.m.RAM[0x65])<<8
	if x <= 24 || y != 148 {
		t.Fatalf("circle at %d,%d", x, y)
	}
	if out := os.Getenv("MAP_SHOT3"); out != "" {
		a.Frame()
		img := image.NewRGBA(image.Rect(0, 0, a.img.W, a.img.H))
		for i, c := range a.img.Pix {
			img.SetRGBA(i%a.img.W, i/a.img.W, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
		f, _ := os.Create(out)
		png.Encode(f, img)
		f.Close()
	}
	a.modal = nil
	a.mapTryScroll()
	if _, ok := a.modal.(*mapViewerDialog); !ok {
		t.Fatal("no scrolling viewer")
	}
	a.modal = nil
	a.Frame()
}
