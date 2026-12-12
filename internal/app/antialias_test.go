package app

import (
	"testing"

	"c64dpainter/internal/c64"
)

func aaColors(p *c64.Picture) map[uint8]int {
	m := map[uint8]int{}
	for y := 0; y < c64.H; y++ {
		for x := 0; x < picW; x++ {
			m[p.ColorAt(x, y)]++
		}
	}
	return m
}

func aaShape(a *App, tool, x0, y0, x1, y1 int) {
	a.tool = tool
	a.drag = dragState{active: true, base: a.pic.Clone(), sx: x0, sy: y0}
	a.shapePreview(x1, y1)
	a.drag = dragState{}
	a.aaEnd()
}

func TestAntialias(t *testing.T) {
	a := newTestApp(t)
	if a.set.Paint.Antialias {
		t.Fatal("antialias must be off by default")
	}
	a.fg, a.brushSize = 1, 1
	for _, on := range []bool{false, true} {
		a.pic.Clear()
		a.set.Paint.Antialias = on
		aaShape(a, ToolLine, 3, 10, 150, 40)
		aaShape(a, ToolStar, 80, 120, 80, 80)
		aaShape(a, ToolEllipseF, 40, 150, 60, 180)
		cols := aaColors(a.pic)
		if !on && len(cols) != 2 {
			t.Fatal("without antialias only black and white", cols)
		}
		if on && (cols[11]+cols[12]+cols[15] == 0) {
			t.Fatal("no grey in-between pixels", cols)
		}
		if on && cols[1] == 0 {
			t.Fatal("the hard pixels are lost")
		}
	}
	// the hard line stays: every pixel the line draws without antialias is white with it
	a.pic.Clear()
	a.set.Paint.Antialias = false
	aaShape(a, ToolLine, 3, 50, 150, 70)
	hard := a.pic.Clone()
	a.pic.Clear()
	a.set.Paint.Antialias = true
	aaShape(a, ToolLine, 3, 50, 150, 70)
	for y := 0; y < c64.H; y++ {
		for x := 0; x < picW; x++ {
			if hard.ColorAt(x, y) == 1 && a.pic.ColorAt(x, y) != 1 {
				t.Fatal("hard pixel changed at", x, y)
			}
		}
	}
	// no color conflicts: a cell full of other colors gets no new color
	a.pic.Clear()
	for x := 0; x < 4; x++ {
		for y := 0; y < 8; y++ {
			a.pic.Plot(x, y, uint8(2+(x+y)%3), c64.ConflictBlock, a.pal)
		}
	}
	before := a.pic.Clone()
	a.fg = 1
	a.set.Paint.Antialias = true
	aaShape(a, ToolLine, 5, 0, 5, 7)
	for y := 0; y < 8; y++ {
		for x := 0; x < 4; x++ {
			if a.pic.ColorAt(x, y) != before.ColorAt(x, y) {
				t.Fatal("antialias changed a full cell at", x, y)
			}
		}
	}
	// pattern: no antialias
	a.pic.Clear()
	a.pattern = 3
	aaShape(a, ToolLine, 3, 10, 150, 40)
	if len(aaColors(a.pic)) != 2 {
		t.Fatal("antialias with a pattern")
	}
	a.pattern = 0
	// freehand through the canvas
	a.pic.Clear()
	a.tool = ToolDraw
	snap := a.pic.Clone()
	a.dab(a.pic, 10, 100, 0)
	a.aaBegin(snap, 0)
	a.aaSeg(10, 100, 10, 100)
	a.aaApply()
	pts := [][2]int{{10, 100}, {40, 110}, {70, 100}, {40, 105}}
	for i := 1; i < len(pts); i++ {
		a.lineDabs(a.pic, pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], 0)
		a.aaSeg(pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1])
		a.aaApply()
	}
	a.aaEnd()
	cols := aaColors(a.pic)
	if cols[1] == 0 || cols[11]+cols[12]+cols[15] == 0 {
		t.Fatal("freehand antialias", cols)
	}
}
