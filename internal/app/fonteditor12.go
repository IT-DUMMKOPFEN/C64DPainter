package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/gfx"
)

// --- Font editor 1.2: selection of characters and the picture export ----------------

// selRect: the selected rectangle in the 16 × 16 character grid.
func (e *fntEditor) selRect() (x0, y0, x1, y1 int) {
	a, b := e.selA&255, e.selB&255
	return min(a%16, b%16), min(a/16, b/16), max(a%16, b%16), max(a/16, b/16)
}

// selChars: the selected characters (just the current one without a selection).
func (e *fntEditor) selChars() []int {
	x0, y0, x1, y1 := e.selRect()
	if x0 == x1 && y0 == y1 {
		return []int{e.cur}
	}
	var cs []int
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			cs = append(cs, y*16+x)
		}
	}
	return cs
}

func (e *fntEditor) inSel(c int) bool {
	x0, y0, x1, y1 := e.selRect()
	return c%16 >= x0 && c%16 <= x1 && c/16 >= y0 && c/16 <= y1
}

// fntGridInput: click chooses a character, dragging (or Shift+click)
// selects a rectangle of characters.
func (a *App) fntGridInput(gr gfx.Rect, cell int) {
	e := a.fnt
	in := &a.in
	at := func() int {
		x := clampI((in.MX-gr.X)/cell, 0, 15)
		y := clampI((in.MY-gr.Y)/cell, 0, 15)
		return y*16 + x
	}
	if a.ui.hover(gr) && in.Pressed[0] && !a.ui.blocked {
		c := at()
		if in.Mods.Shift {
			e.selB = c
		} else {
			e.selA, e.selB = c, c
			e.gridDrag = true
		}
		e.cur = c
	}
	if e.gridDrag {
		e.selB = at()
		if !in.Down[0] {
			e.gridDrag = false
		}
	}
}

func (e *fntEditor) selectAll() { e.selA, e.selB = 0, 255 }

// charPicture: the 256 characters one after another, 40 per row, in a
// 320 × 200 picture.
func (a *App) fntCharPicture() *gfx.Image {
	f := a.fnt.f
	img := gfx.New(320, 200)
	img.Fill(gfx.Rect{X: 0, Y: 0, W: 320, H: 200}, a.pal.Colors[f.BG])
	for c := 0; c < 256; c++ {
		ox, oy := (c%40)*8, (c/40)*8
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				img.Set(ox+x, oy+y, a.pal.Colors[f.ColorAt(c, x, y)])
			}
		}
	}
	return img
}

// fntCharBitmap: the same as C64 bitmap data; hires as Art Studio, multicolor
// as Koala.
func (a *App) fntCharBitmap() (data []byte, ext string) {
	f := a.fnt.f
	bm := make([]byte, 8000)
	for c := 0; c < 256; c++ {
		copy(bm[c*8:c*8+8], f.Data[c*8:c*8+8])
	}
	scr := make([]byte, 1000)
	if !f.Multi {
		for i := range scr {
			scr[i] = f.FG<<4 | f.BG&15
		}
		p := &c64.Picture{Mode: c64.ModeHires}
		p.SetHiresData(bm, scr)
		p.Border = f.BG & 15
		return p.SaveART(a.pal), "art"
	}
	col := make([]byte, 1000)
	for i := range scr {
		scr[i] = (f.MC1&15)<<4 | f.MC2&15
		col[i] = f.FG & 7
	}
	out := []byte{0x00, 0x60}
	out = append(out, bm...)
	out = append(out, scr...)
	out = append(out, col...)
	out = append(out, f.BG&15)
	return out, "kla"
}

func (a *App) fntExportPicture(kind string) {
	var flt []Filter
	ext := kind
	var data []byte
	var err error
	switch kind {
	case "png":
		flt = []Filter{{Name: "PNG image (*.png)", Pattern: "*.png"}}
		data, err = encodePNG(a.fntCharPicture())
	default:
		data, ext = a.fntCharBitmap()
		flt = []Filter{{Name: "Art Studio hires (*.art)", Pattern: "*.art"}}
		if ext == "kla" {
			flt = []Filter{{Name: "Koala Painter (*.kla)", Pattern: "*.kla"}}
		}
	}
	if err != nil {
		a.host.Info(AppName, "Export failed:\n"+err.Error())
		return
	}
	p, ok := a.host.SaveFile("Export the characters as a picture", flt, a.workDir(), a.fntName()+"-picture."+ext, ext)
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	if !strings.HasSuffix(strings.ToLower(p), "."+ext) {
		p += "." + ext
	}
	if err := a.host.WriteFile(p, data); err != nil {
		a.host.Info(AppName, "Export failed:\n"+err.Error())
		return
	}
	a.setStatus(fmt.Sprintf("Exported: %s (320 × 200, 40 characters per row)", filepath.Base(p)))
}
