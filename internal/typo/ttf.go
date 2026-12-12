package typo

import (
	"image"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// TTF is a parsed TrueType / OpenType font; Font makes a pixel font of one
// size from it.
type TTF struct {
	f    *sfnt.Font
	Name string
}

// ParseTTF reads a .ttf or .otf file.
func ParseTTF(data []byte) (*TTF, error) {
	f, err := sfnt.Parse(data)
	if err != nil {
		return nil, err
	}
	t := &TTF{f: f}
	var b sfnt.Buffer
	for _, id := range []sfnt.NameID{sfnt.NameIDFull, sfnt.NameIDFamily} {
		if n, err := f.Name(&b, id); err == nil && n != "" {
			t.Name = n
			break
		}
	}
	return t, nil
}

// Font renders the glyphs at px pixels per em (fractions allowed: some
// pixel fonts are crisp only at sizes like 18.5). A pixel is set when it is
// at least half covered, so pixel fonts stay sharp.
func (t *TTF) Font(px float64) *Font {
	ppem := fixed.Int26_6(math.Round(px * 64))
	var b sfnt.Buffer
	m, _ := t.f.Metrics(&b, ppem, font.HintingNone)
	asc, desc := m.Ascent.Ceil(), m.Descent.Ceil()
	f := &Font{Name: t.Name, H: max(1, asc+desc)}
	f.Space = max(1, int(math.Round(px/3)))
	if gi, err := t.f.GlyphIndex(&b, ' '); err == nil && gi != 0 {
		if adv, err := t.f.GlyphAdvance(&b, gi, ppem, font.HintingNone); err == nil {
			f.Space = max(1, adv.Round())
		}
	}
	f.get = func(r rune) *Glyph {
		var b sfnt.Buffer
		gi, err := t.f.GlyphIndex(&b, r)
		if err != nil || gi == 0 {
			return nil
		}
		adv, err := t.f.GlyphAdvance(&b, gi, ppem, font.HintingNone)
		if err != nil {
			return nil
		}
		bounds, _, err := t.f.GlyphBounds(&b, gi, ppem, font.HintingNone)
		if err != nil {
			return nil
		}
		x0 := min(0, bounds.Min.X.Floor())
		x1 := max(adv.Round(), bounds.Max.X.Ceil())
		w := max(1, x1-x0)
		segs, err := t.f.LoadGlyph(&b, gi, ppem, nil)
		if err != nil {
			return nil
		}
		h := f.H
		rz := vector.NewRasterizer(w, h)
		pt := func(p fixed.Point26_6) (float32, float32) {
			return float32(p.X)/64 - float32(x0), float32(p.Y)/64 + float32(asc)
		}
		for _, s := range segs {
			switch s.Op {
			case sfnt.SegmentOpMoveTo:
				rz.MoveTo(pt(s.Args[0]))
			case sfnt.SegmentOpLineTo:
				rz.LineTo(pt(s.Args[0]))
			case sfnt.SegmentOpQuadTo:
				ax, ay := pt(s.Args[0])
				bx, by := pt(s.Args[1])
				rz.QuadTo(ax, ay, bx, by)
			case sfnt.SegmentOpCubeTo:
				ax, ay := pt(s.Args[0])
				bx, by := pt(s.Args[1])
				cx, cy := pt(s.Args[2])
				rz.CubeTo(ax, ay, bx, by, cx, cy)
			}
		}
		dst := image.NewAlpha(image.Rect(0, 0, w, h))
		rz.Draw(dst, dst.Bounds(), image.Opaque, image.Point{})
		g := newGlyph(w, h)
		g.Adv = max(1, adv.Round())
		g.OffX = x0
		for i, a := range dst.Pix {
			if a >= 128 {
				g.Pix[i] = 1
			}
		}
		return g
	}
	return f
}
