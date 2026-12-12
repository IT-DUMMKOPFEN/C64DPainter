package typo

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func show(r *Raster) string {
	var b strings.Builder
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			if r.At(x, y) >= 0 {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestFontsRender(t *testing.T) {
	fonts := []*Font{ROMFont(false, false), ROMFont(true, true), NarrowFont(), TinyFont(), ClassicFont()}
	for _, b := range BundledFonts {
		f, err := BundledFont(b, func(r, g, bl uint8) int8 { return 1 })
		if err != nil {
			t.Fatalf("%s: %v", b.Name, err)
		}
		fonts = append(fonts, f)
	}
	for _, f := range fonts {
		r := Render("Hello C64\nAbc 123", f, Layout{ScaleX: 1, ScaleY: 1})
		if r.W == 0 || r.H < f.H*2 || len(r.Lines) != 2 {
			t.Fatalf("%s: %d × %d, %d lines", f.Name, r.W, r.H, len(r.Lines))
		}
		n := 0
		for _, v := range r.Pix {
			if v >= 0 {
				n++
			}
		}
		if n < 40 {
			t.Fatalf("%s: only %d pixels", f.Name, n)
		}
	}
	// Press Start 2P "H" at 8 px is the classic 8 × 8 glyph
	tt, _ := BundledTTF("PressStart2P-Regular")
	r := Render("H", tt.Font(8), Layout{})
	if r.W < 7 || r.H != 8 {
		t.Fatalf("Press Start H: %d × %d\n%s", r.W, r.H, show(r))
	}
	t.Log("\n" + show(r))
}

func TestLayoutOptions(t *testing.T) {
	f := TinyFont()
	base := Render("AB", f, Layout{})
	if base.W != 7 || base.H != 5 {
		t.Fatalf("AB: %d × %d", base.W, base.H)
	}
	if b := Render("AB", f, Layout{Bold: true}); b.W != 8 {
		t.Fatalf("bold %d", b.W)
	}
	if s := Render("AB", f, Layout{ScaleX: 2, ScaleY: 3}); s.W != 14 || s.H != 15 {
		t.Fatalf("scale %d × %d", s.W, s.H)
	}
	c := Render("A\nABC", f, Layout{Align: 1, LineGap: 2})
	if c.H != 12 || c.At(4, 0) < 0 || c.At(0, 0) >= 0 {
		t.Fatalf("center:\n%s", show(c))
	}
	if it := Render("I", f, Layout{Italic: true}); it.W <= 3 {
		t.Fatal("italic")
	}
}

func TestSheetFont(t *testing.T) {
	// two cells of 8 × 8: "A" red/white block, "B" white bar
	img := image.NewRGBA(image.Rect(0, 0, 16, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.Black)
		}
	}
	for y := 1; y < 7; y++ {
		img.Set(2, y, color.White)
		img.Set(3, y, color.RGBA{200, 0, 0, 255})
		img.Set(10, y, color.White)
	}
	s := GuessSheet("TEST8X8.png", img)
	if s.CellW != 8 || s.CellH != 8 {
		t.Fatalf("guess %d × %d", s.CellW, s.CellH)
	}
	s.Order = "AB"
	f := SheetFont("test", img, s, func(r, g, b uint8) int8 {
		if r > 150 && g < 100 {
			return 2
		}
		return 1
	})
	if !f.Colored {
		t.Fatal("two colors: colored font")
	}
	g := f.Glyph('A')
	if g == nil || g.W != 2 || g.Pix[1*2+0] != 1 || g.Pix[1*2+1] != 2 {
		t.Fatalf("glyph A: %+v", g)
	}
	if f.Glyph('b') == nil {
		t.Fatal("lower case falls back to upper case")
	}
}

func TestCharsetFont(t *testing.T) {
	data := make([]byte, 2048)
	data[1*8+0] = 0b01101100 // "A" row 0: 01 10 11 00
	f := CharsetFont("x", data, true, false, [4]int8{-1, 5, 6, 7})
	g := f.Glyph('A')
	if !f.Wide || g.W != 4 || g.Pix[0] != 5 || g.Pix[1] != 6 || g.Pix[2] != 7 || g.Pix[3] != -1 {
		t.Fatalf("multicolor charset: %+v", g)
	}
}
