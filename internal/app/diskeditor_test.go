package app

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"c64dpainter/internal/d64"
)

func TestDiskEditor(t *testing.T) {
	a := newTestApp(t)
	a.openDiskEditor()
	e := a.dk
	a.Frame()
	if !e.open {
		t.Fatal("not open")
	}
	// a map viewer and the level tester from the map editor
	a.openMapEditorMode(true)
	a.mp.open = false
	a.dk.open = true
	a.diskFromMap("prg")
	a.diskFromMap("level")
	if len(e.d.Files) != 2 || e.d.Files[1].Type != d64.PRG {
		t.Fatalf("files %d", len(e.d.Files))
	}
	// directory art: a DEL line, typed and picked characters
	e.addFile(nil, d64.DEL, nil)
	a.Char('h')
	a.Char('i')
	a.Frame()
	e.putChar(0x12) // shows as reversed R
	e.putChar(0xA6)
	if got := e.d.Files[2].Name; string(got) != "HI\x12\xa6" {
		t.Fatalf("art name %q", got)
	}
	// the disk name: click on the top line
	r := e.screen
	sc := r.W / 320
	a.MouseMove(r.X+5*8*sc, r.Y+4*sc)
	a.Frame()
	a.MouseDown(0, r.X+5*8*sc, r.Y+4*sc, false)
	a.Frame()
	a.MouseUp(0, r.X+5*8*sc, r.Y+4*sc)
	a.Frame()
	if e.sel != -1 || e.cur != 2 {
		t.Fatalf("click on the name: sel %d cur %d", e.sel, e.cur)
	}
	e.move(0)
	img, err := e.d.Write()
	if err != nil {
		t.Fatal(err)
	}
	q, err := d64.Read(img)
	if err != nil || len(q.Files) != 3 || string(q.Files[2].Name) != "HI\x12\xa6" {
		t.Fatalf("read back: %v", err)
	}
	e.doUndo()
	if out := os.Getenv("DISK_SHOT"); out != "" {
		e.doRedo()
		e.sel, e.cur = 2, 4
		a.Frame()
		im := image.NewRGBA(image.Rect(0, 0, a.img.W, a.img.H))
		for i, c := range a.img.Pix {
			im.SetRGBA(i%a.img.W, i/a.img.W, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
		f, _ := os.Create(out)
		png.Encode(f, im)
		f.Close()
	}
	a.closeDiskEditor()
	a.Frame()
}
