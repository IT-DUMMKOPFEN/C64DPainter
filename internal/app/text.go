package app

import (
	"encoding/json"
	"fmt"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
	"c64dpainter/internal/typo"
)

// --- Text tool (1.1) ---------------------------------------------------------------
//
// The text becomes the brush. Fonts: the C64 ROM, own pixel fonts, bundled
// pixel fonts (OFL), your own TrueType / OpenType fonts, C64 character sets
// and bitmap font sheets. Effects: fill (solid, mixed, faded or a color
// ramp), inline, bevel, two outlines and a shadow (drop, long or
// perspective) – all combinable and every one with its own dithering.

type textDialog struct {
	tf         *textField
	fontScroll int
	fxScroll   int
	fxH        int
	key        string
	brush      *CustomBrush
	err        string
	bad        []gfx.Rect // cells with too many colors (brush pixels)
	cells      int
	cut        bool // wider or higher than the picture
	zoom       int  // 0 = fit
	panX, panY int
	panning    bool
	pmx, pmy   int
}

func (a *App) openTextDialog() {
	a.commitOrCancelForHistory()
	a.menuOpen = -1
	s := &a.set.Text
	s.clamp(a.fg, a.fg2)
	t := s.Last
	if t == "" {
		t = "C64 DPAINTER"
	}
	a.modal = &textDialog{tf: newTextField(t, 400)}
}

func (d *textDialog) Title() string { return "Text" }
func (d *textDialog) Size(a *App) (int, int) {
	return min(1280, a.W-20), min(820, a.H-20)
}

func (d *textDialog) Char(a *App, r rune) { d.tf.Char(r) }

func (d *textDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		if k.Mods.Shift {
			if strings.Count(d.tf.String(), "\n") < 15 {
				d.tf.Insert("\n")
			}
			return
		}
		d.use(a)
		return
	}
	d.tf.Key(k)
}

// textRaster renders the text in picture pixels.
func (a *App) textRaster(text string, f *typo.Font) *typo.Raster {
	s := &a.set.Text
	lay := typo.Layout{Spacing: s.Spacing, LineGap: s.LineGap, Align: s.Align, Bold: s.Bold, Italic: s.Italic, ScaleX: s.Size, ScaleY: s.Size}
	var r *typo.Raster
	switch {
	case asp == 1 && f.Wide: // multicolor character set in a hires picture
		lay.ScaleX = s.Size * 2
		r = typo.Render(text, f, lay)
	case asp == 1, f.Wide, s.Shape == 1, s.Shape == 0 && f.MWidth()*s.Size < 10:
		r = typo.Render(text, f, lay) // one font pixel = one multicolor pixel
	case s.Size%2 == 0: // even pixels in multicolor: half the width
		lay.ScaleX = s.Size / 2
		r = typo.Render(text, f, lay)
	default: // the multicolor version of the font (see typo.Halve)
		lay.ScaleX = 1
		r = typo.Render(text, a.mcFont(f, s.Size), lay)
	}
	return r.Crop()
}

// textFontIsMC: a font made for multicolor (wide pixels).
func (a *App) textFontIsMC(key string) bool {
	switch {
	case key == "narrow":
		return true
	case key == "editor":
		return a.fnt != nil && a.fnt.f != nil && a.fnt.f.Multi
	}
	u := a.userFont(key)
	return u != nil && u.Kind == "charset" && u.Multi
}

// mcFont: the multicolor version of a font (cached).
func (a *App) mcFont(f *typo.Font, sx int) *typo.Font {
	type key struct {
		f  *typo.Font
		sx int
	}
	if a.textMC == nil {
		a.textMC = map[any]*typo.Font{}
	}
	k := key{f, sx}
	if h, ok := a.textMC[k]; ok {
		return h
	}
	h := typo.HalveX(f, sx)
	a.textMC[k] = h
	return h
}

// textStrict: a hires picture with the cell rules – the text tool offers
// only the text color and the background color.
func (a *App) textStrict() bool {
	return a.pic.Mode == c64.ModeHires && !a.pic.IsFree(a.pic.Active)
}

// textStyle: the effect stack of the current mode.
func (a *App) textStyle() *TextStyle {
	if a.textStrict() {
		return &a.set.Text.StyleHi
	}
	return &a.set.Text.Style
}

// textStyleUsed: the effect stack that renders.
func (a *App) textStyleUsed() TextStyle {
	s := &a.set.Text
	if a.textStrict() {
		return hiresStyle(s.StyleHi, s.HiFG, s.HiBG, !s.HiNoGaps)
	}
	return s.Style
}

// build renders the brush (cached while nothing changes).
func (d *textDialog) build(a *App) *CustomBrush {
	s := &a.set.Text
	sk, _ := json.Marshal(struct {
		S            TextSettings
		T            string
		Asp, Pal, BG int
		Strict       bool
	}{textKeySettings(*s), d.tf.String(), asp, a.palIdx, int(a.pic.BG), a.textStrict()})
	key := string(sk)
	if a.fnt != nil && s.FontKey == "editor" {
		key += fmt.Sprintf("%p", a.fnt.f)
	}
	if key == d.key {
		return d.brush
	}
	d.key = key
	d.brush, d.err, d.bad, d.cells, d.cut = nil, "", nil, 0, false
	f, err := a.textFont(s.FontKey)
	if err != nil {
		d.err = err.Error()
		return nil
	}
	if strings.TrimSpace(d.tf.String()) == "" {
		return nil
	}
	r := a.textRaster(d.tf.String(), f)
	b := renderTextFX(r, a.textStyleUsed(), asp)
	if b == nil {
		return nil
	}
	d.cut = b.W > picW || b.H > c64.H
	if d.cut {
		b = cropBrush(b, min(b.W, picW), min(b.H, c64.H))
	}
	if s.Fit {
		a.textFitCells(b)
	}
	d.bad, d.cells = a.textCheckCells(b)
	d.brush = b
	return b
}

func cropBrush(b *CustomBrush, w, h int) *CustomBrush {
	n := &CustomBrush{W: w, H: h, Pix: make([]int8, w*h)}
	for y := 0; y < h; y++ {
		copy(n.Pix[y*w:y*w+w], b.Pix[y*b.W:y*b.W+w])
	}
	return n
}

// textKeySettings: the settings that change the brush.
func textKeySettings(s TextSettings) TextSettings {
	s.Last, s.Styles, s.Preset, s.PresetHi, s.Snap = "", nil, 0, 0, false
	return s
}

// textCells walks the cells the brush covers when it is placed on the cell
// grid with the offset CellX / CellY.
func (a *App) textCells(b *CustomBrush, f func(cell gfx.Rect)) {
	s := &a.set.Text
	cw, ch := 4, 8
	if a.hires() {
		cw = 8
	}
	ox, oy := s.CellX%cw, s.CellY%ch
	for cy := -oy; cy < b.H; cy += ch {
		for cx := -ox; cx < b.W; cx += cw {
			f(gfx.Rect{X: cx, Y: cy, W: cw, H: ch})
		}
	}
}

func (a *App) cellColors(b *CustomBrush, c gfx.Rect) [16]int {
	var cnt [16]int
	for y := max(0, c.Y); y < min(b.H, c.Bottom()); y++ {
		for x := max(0, c.X); x < min(b.W, c.Right()); x++ {
			if v := b.Pix[y*b.W+x]; v >= 0 {
				cnt[v]++
			}
		}
	}
	return cnt
}

// cellLimit: colors a cell may have besides the background.
func (a *App) cellLimit() (int, int) {
	if a.hires() {
		return 2, -1
	}
	return 3, int(a.pic.BG)
}

// textCheckCells returns the cells with too many colors.
func (a *App) textCheckCells(b *CustomBrush) ([]gfx.Rect, int) {
	lim, bg := a.cellLimit()
	var bad []gfx.Rect
	n := 0
	a.textCells(b, func(c gfx.Rect) {
		cnt := a.cellColors(b, c)
		k := 0
		used := false
		for i, v := range cnt {
			if v > 0 {
				used = true
				if i != bg {
					k++
				}
			}
		}
		if used {
			n++
		}
		if k > lim {
			bad = append(bad, c)
		}
	})
	return bad, n
}

// textFitCells reduces every cell to the colors it may have: the most used
// ones stay, the others become the nearest of them.
func (a *App) textFitCells(b *CustomBrush) {
	lim, bg := a.cellLimit()
	a.textCells(b, func(c gfx.Rect) {
		cnt := a.cellColors(b, c)
		var keep []int
		for len(keep) < lim {
			best := -1
			for i, v := range cnt {
				if v > 0 && i != bg && !containsInt(keep, i) && (best < 0 || v > cnt[best]) {
					best = i
				}
			}
			if best < 0 {
				break
			}
			keep = append(keep, best)
		}
		if bg >= 0 {
			keep = append(keep, bg)
		}
		for y := max(0, c.Y); y < min(b.H, c.Bottom()); y++ {
			for x := max(0, c.X); x < min(b.W, c.Right()); x++ {
				v := b.Pix[y*b.W+x]
				if v < 0 || containsInt(keep, int(v)) {
					continue
				}
				b.Pix[y*b.W+x] = int8(a.nearestOf(int(v), keep))
			}
		}
	})
}

func containsInt(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func (a *App) nearestOf(c int, set []int) int {
	pc := a.pal.Colors[c]
	best, bd := set[0], 1<<30
	for _, k := range set {
		q := a.pal.Colors[k]
		dr := int(pc>>16&255) - int(q>>16&255)
		dg := int(pc>>8&255) - int(q>>8&255)
		db := int(pc&255) - int(q&255)
		if d := dr*dr*3 + dg*dg*4 + db*db*2; d < bd {
			best, bd = k, d
		}
	}
	return best
}

func (d *textDialog) use(a *App) {
	b := d.build(a)
	if b == nil {
		return
	}
	s := &a.set.Text
	s.Last = d.tf.String()
	a.saveSettings()
	a.closeModal(false)
	msg := "Text brush – click to place it  ·  X / Y flip, H / Shift+H size"
	a.useBrush(b, true, msg)
	a.textSnapBrush = nil
	if s.Snap {
		a.textSnapBrush = b
		a.setStatus(msg + "  ·  snaps to the cell grid")
	}
}

// snapTextBrush moves the mouse point so that the text brush lands on the
// cell grid (with the chosen offset).
func (a *App) snapTextBrush(px, py int) (int, int) {
	b := a.textSnapBrush
	if b == nil || a.custom != b || a.brushShape != BrushCustom || (a.tool != ToolDots && a.tool != ToolDraw) {
		return px, py
	}
	cw := 4
	if a.hires() {
		cw = 8
	}
	s := &a.set.Text
	hx, hy := b.W/2, b.H/2
	ox, oy := s.CellX%cw, s.CellY%8
	x0 := floorDiv(px-hx-ox+cw/2, cw)*cw + ox
	y0 := floorDiv(py-hy-oy+4, 8)*8 + oy
	return x0 + hx, y0 + hy
}

// --- the dialog -------------------------------------------------------------------

func (d *textDialog) Draw(a *App, r gfx.Rect) {
	s := &a.set.Text
	s.clamp(a.fg, a.fg2)
	if a.hires() && a.textFontIsMC(s.FontKey) {
		s.FontKey = "rom" // hires lists no multicolor fonts
	}
	leftW, rightW := 250, 350
	mid := gfx.Rect{X: r.X + leftW + 16, Y: r.Y, W: r.W - leftW - rightW - 32, H: r.H}
	d.drawFonts(a, gfx.Rect{X: r.X, Y: r.Y, W: leftW, H: r.H - 40})
	d.drawEffects(a, gfx.Rect{X: r.Right() - rightW, Y: r.Y, W: rightW, H: r.H - 40})
	d.drawMiddle(a, mid)
	u := &a.ui
	by := r.Bottom() - 28
	if b := d.brush; b != nil {
		info, col := fmt.Sprintf("Brush: %d × %d screen pixels", b.W*asp, b.H), a.th.TextDim
		if d.cut {
			info, col = "Larger than the picture – cut off", gfx.RGB(240, 140, 40)
		}
		a.img.TextL(font.UI, gfx.Rect{X: mid.X, Y: by, W: mid.W, H: 28}, info, col)
	}
	if u.Button("tx_cancel", gfx.Rect{X: r.Right() - 260, Y: by, W: 120, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("tx_ok", gfx.Rect{X: r.Right() - 130, Y: by, W: 130, H: 28}, "Use as brush", true, d.brush != nil) {
		d.use(a)
	}
}

// drawFonts: the font list.
func (d *textDialog) drawFonts(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	s := &a.set.Text
	m.Text(font.UIB, r.X, r.Y+4, "Font", th.Text)
	list := gfx.Rect{X: r.X, Y: r.Y + 26, W: r.W, H: r.H - 26 - 100}
	m.Fill(list, th.Popup)
	m.Frame(list, th.Border)
	ents := a.textFontEntries()
	const rowH = 20
	// rows: group titles and fonts
	type row struct {
		title string
		e     *fontEntry
	}
	var rows []row
	group := ""
	for i := range ents {
		if ents[i].group != group {
			group = ents[i].group
			rows = append(rows, row{title: group})
		}
		rows = append(rows, row{e: &ents[i]})
	}
	total := len(rows) * rowH
	if u.hover(list) && a.in.Wheel != 0 && !u.wheelUsed {
		d.fontScroll -= a.in.Wheel * rowH * 3
		u.wheelUsed = true
	}
	d.fontScroll = clampI(d.fontScroll, 0, max(0, total-list.H+4))
	old := m.SetClip(list.Inset(1).Intersect(m.Clip))
	var cur *fontEntry
	for i, rw := range rows {
		y := list.Y + 2 + i*rowH - d.fontScroll
		if y+rowH < list.Y || y > list.Bottom() {
			continue
		}
		rr := gfx.Rect{X: list.X + 2, Y: y, W: list.W - 4, H: rowH}
		if rw.e == nil {
			m.Text(font.UIB, rr.X+4, y+3, rw.title, th.TextDim)
			continue
		}
		e := rw.e
		sel := e.key == s.FontKey
		if sel {
			cur = e
			m.Fill(rr, th.Accent)
		} else if u.hover(rr) && list.Contains(a.in.MX, a.in.MY) {
			m.Fill(rr, th.BtnHover)
		}
		tc := th.Text
		if sel {
			tc = th.AccentText
		}
		m.Text(font.UI, rr.X+12, y+3, gfx.Elide(font.UI, e.name, rr.W-16), tc)
		if list.Contains(a.in.MX, a.in.MY) {
			if c, _ := u.press("tx_font_"+e.key, rr, 0); c {
				s.FontKey = e.key
			}
			u.Tip("tx_font_"+e.key, rr, e.note)
		}
	}
	m.SetClip(old)
	if cur == nil {
		for i := range ents {
			if ents[i].key == s.FontKey {
				cur = &ents[i]
			}
		}
	}
	y := list.Bottom() + 8
	bw := (r.W - 4) / 2
	if u.Button("tx_addfont", gfx.Rect{X: r.X, Y: y, W: bw, H: 24}, "Add font …") {
		a.later(func() {
			back := a.modal
			a.addTextFont(func(key string) {
				s.FontKey = key
				a.textFonts = nil
			})
			if a.modal == nil {
				a.modal = back
			}
		})
	}
	u.Tip("tx_addfont", gfx.Rect{X: r.X, Y: y, W: bw, H: 24}, "TrueType / OpenType (.ttf, .otf), a font sheet image (.png, .gif, .bmp) or a C64 character set (.64c, .bin)")
	isUser := cur != nil && cur.user >= 0
	if u.ButtonEx("tx_delfont", gfx.Rect{X: r.X + bw + 4, Y: y, W: bw, H: 24}, "Remove", false, isUser) && isUser {
		fs := s.Fonts
		s.Fonts = append(fs[:cur.user:cur.user], fs[cur.user+1:]...)
		s.FontKey = "rom"
		a.textFonts = nil
		a.saveSettings()
	}
	y += 30
	if isUser {
		uf := &s.Fonts[cur.user]
		switch uf.Kind {
		case "ttf":
			m.Text(font.UI, r.X, y+4, "Pixel size", th.Text)
			v := u.Spinner("tx_px", gfx.Rect{X: r.X + 90, Y: y, W: r.W - 90, H: 22}, int(uf.Px), 4, 96, 1, " px")
			if float64(v) != uf.Px {
				uf.Px = float64(v)
				a.textFonts = nil
			}
		case "sheet":
			idx := cur.user
			if u.Button("tx_sheet", gfx.Rect{X: r.X, Y: y, W: r.W, H: 22}, "Character grid and order …") {
				a.later(func() { a.openSheetDialog(idx, nil, nil) })
			}
		case "charset":
			if v := u.Checkbox("tx_csmc", gfx.Rect{X: r.X, Y: y, W: r.W, H: 22}, "Multicolor character set", uf.Multi); v != uf.Multi {
				uf.Multi = v
				a.textFonts = nil
			}
		}
		y += 28
	}
	if cur != nil {
		m.Text(font.UI, r.X, y, gfx.Elide(font.UI, cur.note, r.W), th.TextDim)
	}
}

// drawMiddle: text, layout, preview and the C64 check.
func (d *textDialog) drawMiddle(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	s := &a.set.Text
	y := r.Y
	d.tf.focus = true
	d.tf.Draw(a, "tx_field", gfx.Rect{X: r.X, Y: y, W: r.W, H: 28})
	y += 32
	m.Text(font.UI, r.X, y, "Shift+Enter: new line  ·  Enter: use as brush", th.TextDim)
	y += 22
	// layout
	lbl := func(x int, t string) { m.Text(font.UI, x, y+4, t, th.Text) }
	cw := (r.W - 8) / 3
	lbl(r.X, "Size")
	s.Size = u.Spinner("tx_size", gfx.Rect{X: r.X + 44, Y: y, W: cw - 48, H: 22}, s.Size, 1, 6, 1, "×")
	lbl(r.X+cw+4, "Spacing")
	s.Spacing = u.Spinner("tx_sp", gfx.Rect{X: r.X + cw + 64, Y: y, W: cw - 64, H: 22}, s.Spacing, -4, 16, 1, "")
	lbl(r.X+2*cw+8, "Lines")
	s.LineGap = u.Spinner("tx_lg", gfx.Rect{X: r.X + 2*cw + 52, Y: y, W: cw - 52, H: 22}, s.LineGap, -8, 32, 1, "")
	y += 28
	bw := (r.W - 4*6) / 7
	bx := func(i int) gfx.Rect { return gfx.Rect{X: r.X + i*(bw+4), Y: y, W: bw, H: 22} }
	for i, n := range []string{"Left", "Center", "Right"} {
		if u.ButtonEx("tx_al"+itoa(i), bx(i), n, s.Align == i, true) {
			s.Align = i
		}
	}
	if u.ButtonEx("tx_bold", bx(3), "Bold", s.Bold, true) {
		s.Bold = !s.Bold
	}
	if u.ButtonEx("tx_ital", bx(4), "Italic", s.Italic, true) {
		s.Italic = !s.Italic
	}
	caseOK := s.FontKey == "rom" || s.FontKey == "rom-tall" || s.FontKey == "editor" || strings.HasPrefix(s.FontKey, "user:")
	if u.ButtonEx("tx_case", bx(5), map[bool]string{false: "Upper set", true: "Lower set"}[s.Lower], false, caseOK) {
		s.Lower = !s.Lower
		a.textFonts = nil
	}
	u.Tip("tx_case", bx(5), "C64 fonts: the upper case / graphics or the lower case character set")
	if !a.hires() {
		lab := []string{"Pixels: auto", "Wide pixels", "Even pixels"}[s.Shape]
		if u.ButtonEx("tx_shape", bx(6), lab, false, true) {
			s.Shape = (s.Shape + 1) % 3
		}
		u.Tip("tx_shape", bx(6), "Wide: every font pixel becomes one wide multicolor pixel. Even: the font keeps its shape (half the width; best with sizes 2×, 4×, 6×). Auto: wide for small fonts, the multicolor version for large ones.")
	}
	y += 32
	// preview
	b := d.build(a)
	pr := gfx.Rect{X: r.X, Y: y, W: r.W, H: r.Bottom() - y - 110}
	pbg := a.pic.BG
	if a.textStrict() {
		pbg = s.HiBG
	}
	m.Fill(pr, a.pal.Colors[pbg])
	m.Frame(pr, th.Border)
	// zoom buttons in the corner
	zl := []string{"Fit", "1×", "2×", "3×", "4×", "6×"}
	zv := []int{0, 1, 2, 3, 4, 6}
	for i := range zl {
		zr := gfx.Rect{X: pr.Right() - (len(zl)-i)*38 - 4, Y: pr.Y + 4, W: 36, H: 20}
		if u.ButtonEx("tx_z"+itoa(i), zr, zl[i], d.zoom == zv[i], true) {
			d.zoom, d.panX, d.panY = zv[i], 0, 0
		}
	}
	if b != nil {
		sc := d.zoom
		if sc == 0 {
			sc = max(1, min(8, min((pr.W-8)/(b.W*asp), (pr.H-36)/b.H)))
		}
		// drag to move the text when it is larger than the preview
		if !d.panning && u.hover(pr) && a.in.Pressed[0] && a.in.MY > pr.Y+28 && !u.blocked {
			d.panning, d.pmx, d.pmy = true, a.in.MX-d.panX, a.in.MY-d.panY
		}
		if d.panning {
			d.panX, d.panY = a.in.MX-d.pmx, a.in.MY-d.pmy
			if !a.in.Down[0] {
				d.panning = false
			}
		}
		ox := pr.X + (pr.W-b.W*asp*sc)/2 + d.panX
		oy := pr.Y + 14 + (pr.H-b.H*sc)/2 + d.panY
		old := m.SetClip(gfx.Rect{X: pr.X + 1, Y: pr.Y + 28, W: pr.W - 2, H: pr.H - 29}.Intersect(m.Clip))
		for yy := 0; yy < b.H; yy++ {
			for xx := 0; xx < b.W; xx++ {
				if v := b.Pix[yy*b.W+xx]; v >= 0 {
					m.Fill(gfx.Rect{X: ox + xx*asp*sc, Y: oy + yy*sc, W: asp * sc, H: sc}, a.pal.Colors[v])
				}
			}
		}
		if s.Check {
			a.textCells(b, func(c gfx.Rect) {
				cr := gfx.Rect{X: ox + c.X*asp*sc, Y: oy + c.Y*sc, W: c.W * asp * sc, H: c.H * sc}
				m.FrameA(cr, 0x808080, 60)
			})
			for _, c := range d.bad {
				cr := gfx.Rect{X: ox + c.X*asp*sc, Y: oy + c.Y*sc, W: c.W * asp * sc, H: c.H * sc}
				m.Frame(cr, 0xFF3030)
				if sc > 1 {
					m.Frame(cr.Inset(1), 0xFF3030)
				}
			}
		}
		m.SetClip(old)
		if b.W*asp*sc > pr.W || b.H*sc > pr.H-28 {
			m.Text(font.UI, pr.X+6, pr.Y+6, "Drag to move", 0xA0A0A0)
		}
	} else if d.err != "" {
		m.TextC(font.UI, pr, d.err, gfx.RGB(240, 140, 40))
	}
	y = pr.Bottom() + 8
	// C64 check
	s.Check = u.Checkbox("tx_check", gfx.Rect{X: r.X, Y: y, W: 140, H: 22}, "C64 check", s.Check)
	u.Tip("tx_check", gfx.Rect{X: r.X, Y: y, W: 140, H: 22}, "Shows the cells of the brush on the cell grid; red: too many colors for one cell")
	msg := ""
	col := th.TextDim
	if b != nil {
		lim, _ := a.cellLimit()
		if len(d.bad) == 0 {
			msg = fmt.Sprintf("All %d cells fit the C64 (≤ %d colors + background)", d.cells, lim)
			if a.hires() {
				msg = fmt.Sprintf("All %d cells fit the C64 (≤ 2 colors)", d.cells)
			}
		} else {
			msg = fmt.Sprintf("%d of %d cells have too many colors", len(d.bad), d.cells)
			col = gfx.RGB(240, 140, 40)
		}
	}
	m.Text(font.UI, r.X+150, y+4, gfx.Elide(font.UI, msg, r.W-150), col)
	y += 28
	if v := u.Checkbox("tx_fit", gfx.Rect{X: r.X, Y: y, W: 200, H: 22}, "Fit to the C64 cells", s.Fit); v != s.Fit {
		s.Fit = v
	}
	u.Tip("tx_fit", gfx.Rect{X: r.X, Y: y, W: 200, H: 22}, "Reduce every cell to the colors the C64 allows (the most used stay)")
	s.Snap = u.Checkbox("tx_snap", gfx.Rect{X: r.X + 210, Y: y, W: r.W - 210, H: 22}, "Snap to the cell grid when placing", s.Snap)
	u.Tip("tx_snap", gfx.Rect{X: r.X + 210, Y: y, W: r.W - 210, H: 22}, "The brush lands exactly as checked here")
	y += 28
	cwid := 4
	if a.hires() {
		cwid = 8
	}
	m.Text(font.UI, r.X, y+4, "Cell offset", th.Text)
	s.CellX = u.Spinner("tx_cx", gfx.Rect{X: r.X + 90, Y: y, W: 110, H: 22}, s.CellX%cwid, 0, cwid-1, 1, " x")
	s.CellY = u.Spinner("tx_cy", gfx.Rect{X: r.X + 206, Y: y, W: 110, H: 22}, s.CellY, 0, 7, 1, " y")

}

// --- effects column ---------------------------------------------------------------

func (d *textDialog) drawEffects(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	s := &a.set.Text
	st := a.textStyle()
	strict := a.textStrict()
	preset := &s.Preset
	y := r.Y
	if strict {
		// hires: two colors only
		m.Text(font.UIB, r.X, y+3, "Hires – two colors per cell", th.Text)
		y += 24
		m.Text(font.UI, r.X, y+3, "Text", th.Text)
		swatchRow(a, "tx_hifg", r.X+80, y, r.W-80, &s.HiFG)
		y += 24
		m.Text(font.UI, r.X, y+3, "Background", th.Text)
		swatchRow(a, "tx_hibg", r.X+80, y, r.W-80, &s.HiBG)
		y += 24
		gaps := u.Checkbox("tx_higap", gfx.Rect{X: r.X, Y: y, W: r.W, H: 22}, "Gaps and holes in the background color", !s.HiNoGaps)
		s.HiNoGaps = !gaps
		u.Tip("tx_higap", gfx.Rect{X: r.X, Y: y, W: r.W, H: 22}, "On: the space between fill, inline and outlines is painted in the background color. Off: it stays transparent.")
		y += 30
		preset = &s.PresetHi
	}
	// style presets
	styles := allTextStyles(s)
	m.Text(font.UIB, r.X, y+4, "Style", th.Text)
	*preset = clampI(*preset, 0, len(styles)-1)
	sr := gfx.Rect{X: r.X + 50, Y: y, W: r.W - 50, H: 24}
	if i, ch := selector(a, "tx_style", sr, *preset, len(styles), func(i int) string { return styles[i].Name }); ch {
		*preset = i
		ns := styles[i].Style
		ns.Fill.Ramp = append([]uint8(nil), ns.Fill.Ramp...)
		*st = ns
	}
	y += 30
	bw := (r.W - 4) / 2
	if u.Button("tx_savestyle", gfx.Rect{X: r.X, Y: y, W: bw, H: 22}, "Save style …") {
		back := a.modal
		a.later(func() {
			a.modal = &promptDialog{title: "Save style", label: "Name of the style", tf: newTextField("My style", 40), ok: func(name string) {
				a.modal = back
				name = strings.TrimSpace(name)
				if name == "" {
					return
				}
				s.Styles = append(s.Styles, NamedStyle{Name: name, Style: *st})
				*preset = len(allTextStyles(s)) - 1
				a.saveSettings()
			}}
		})
	}
	own := *preset >= len(builtinTextStyles)
	if u.ButtonEx("tx_delstyle", gfx.Rect{X: r.X + bw + 4, Y: y, W: bw, H: 22}, "Delete style", false, own) && own {
		k := *preset - len(builtinTextStyles)
		s.Styles = append(s.Styles[:k:k], s.Styles[k+1:]...)
		s.Preset, s.PresetHi = 0, 0
		a.saveSettings()
	}
	y += 30
	// the effect sections, scrolled
	area := gfx.Rect{X: r.X, Y: y, W: r.W, H: r.Bottom() - y}
	m.Frame(area, th.Border)
	if u.hover(area) && a.in.Wheel != 0 && !u.wheelUsed {
		d.fxScroll -= a.in.Wheel * 40
		u.wheelUsed = true
	}
	d.fxScroll = clampI(d.fxScroll, 0, max(0, d.fxH-area.H))
	old := m.SetClip(area.Inset(1).Intersect(m.Clip))
	// clicks outside the visible area must not reach hidden controls
	blocked := u.blocked
	if !area.Contains(a.in.MX, a.in.MY) {
		u.blocked = true
	}
	x := area.X + 8
	w := area.W - 24
	y0 := area.Y + 4 - d.fxScroll
	y = y0
	sec := func(key, title string, on *bool) bool {
		hr := gfx.Rect{X: area.X + 1, Y: y, W: area.W - 2, H: 24}
		if a.collapsed == nil {
			a.collapsed = map[string]bool{}
		}
		shut, set := a.collapsed["tx."+key]
		if !set {
			shut = on != nil && !*on // sections of switched-off effects start folded
		}
		open := !shut
		arrow := "▸ "
		if open {
			arrow = "▾ "
		}
		u.Header(hr, arrow+title)
		if on != nil {
			cb := gfx.Rect{X: hr.Right() - 60, Y: hr.Y + 1, W: 56, H: 22}
			*on = u.Checkbox("tx_on_"+key, cb, "On", *on)
		}
		ar := hr
		ar.W -= 64
		if c, _ := u.press("tx_sec_"+key, ar, 0); c {
			a.collapsed["tx."+key] = open
			open = !open
		}
		if on != nil && *on && !open {
			if _, set := a.collapsed["tx."+key]; !set {
				open = true
			}
		}
		y += 28
		return open
	}
	if sec("fill", "Fill", &st.Fill.On) {
		y = lookUI(a, "tx_fill", &st.Fill, x, y, w, true, strict)
		y = selRow(a, "tx_filldir", "Direction", x, y, w, &st.FillDir, fillDirs)
		if f, err := a.textFont(s.FontKey); err == nil && f.Colored && !strict {
			st.FontColors = u.Checkbox("tx_fcol", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Keep the colors of the font", st.FontColors)
			y += 26
		}
		y += 6
	}
	if sec("inline", "Inline", &st.Inline.On) {
		y = spinRow(a, "tx_ingap", "Distance", x, y, w, &st.InGap, 0, 8)
		y = spinRow(a, "tx_inw", "Thickness", x, y, w, &st.InWidth, 1, 8)
		y = lookUI(a, "tx_inl", &st.Inline, x, y, w, false, strict) + 6
	}
	if !strict && sec("bevel", "Bevel", &st.Bevel) {
		y = selRow(a, "tx_bvdir", "Light", x, y, w, &st.BevelDir, bevelDirs)
		y = spinRow(a, "tx_bvw", "Width", x, y, w, &st.BevelWidth, 1, 4)
		m.Text(font.UI, x, y+3, "Light", th.Text)
		swatchRow(a, "tx_bvl", x+70, y, w-70, &st.BevelLight)
		y += 24
		m.Text(font.UI, x, y+3, "Dark", th.Text)
		swatchRow(a, "tx_bvd", x+70, y, w-70, &st.BevelDark)
		y += 30
	}
	if sec("out1", "Outline 1", &st.Out1.On) {
		y = spinRow(a, "tx_o1g", "Distance", x, y, w, &st.Out1Gap, 0, 8)
		y = spinRow(a, "tx_o1w", "Thickness", x, y, w, &st.Out1Width, 1, 8)
		y = lookUI(a, "tx_o1", &st.Out1, x, y, w, false, strict) + 6
	}
	if sec("out2", "Outline 2", &st.Out2.On) {
		y = spinRow(a, "tx_o2g", "Distance", x, y, w, &st.Out2Gap, 0, 8)
		y = spinRow(a, "tx_o2w", "Thickness", x, y, w, &st.Out2Width, 1, 8)
		y = lookUI(a, "tx_o2", &st.Out2, x, y, w, false, strict) + 6
	}
	if st.Out1.On || st.Out2.On || st.Inline.On {
		if sec("shape", "Outline shape", nil) {
			hw := (w - 4) / 2
			if u.ButtonEx("tx_round", gfx.Rect{X: x, Y: y, W: hw, H: 22}, "Round", !st.Square, true) {
				st.Square = false
			}
			if u.ButtonEx("tx_square", gfx.Rect{X: x + hw + 4, Y: y, W: hw, H: 22}, "Square", st.Square, true) {
				st.Square = true
			}
			y += 26
			if !a.hires() && !strict {
				st.PixelOut = u.Checkbox("tx_pixout", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Count in multicolor pixels (wider)", st.PixelOut)
				y += 26
			}
			y += 6
		}
	}
	if sec("shadow", "Shadow", &st.Shadow.On) {
		y = selRow(a, "tx_sht", "Type", x, y, w, &st.ShType, shadowTypes)
		switch st.ShType {
		case 0, 1:
			y = angleRow(a, "tx_sha", x, y, w, &st.ShAngle)
			lab := "Distance"
			if st.ShType == 1 {
				lab = "Length"
			}
			st.ShDist = u.Slider("tx_shd", gfx.Rect{X: x, Y: y, W: w, H: 22}, lab, clampI(st.ShDist, 1, 64), 1, 64, " px")
			y += 28
		case 2:
			hw := (w - 4) / 2
			if u.ButtonEx("tx_shf", gfx.Rect{X: x, Y: y, W: hw, H: 22}, "In front (floor)", !st.ShBehind, true) {
				st.ShBehind = false
			}
			if u.ButtonEx("tx_shb", gfx.Rect{X: x + hw + 4, Y: y, W: hw, H: 22}, "Behind (wall)", st.ShBehind, true) {
				st.ShBehind = true
			}
			y += 28
			st.ShDist = u.Slider("tx_shh", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Length", clampI(st.ShDist, 5, 200), 5, 200, " %")
			y += 28
			st.ShSlant = u.Slider("tx_shs", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Lean", st.ShSlant, -200, 200, " %")
			y += 28
		}
		y = lookUI(a, "tx_sh", &st.Shadow, x, y, w, false, strict) + 6
	}
	d.fxH = y - y0 + 8
	u.blocked = blocked
	m.SetClip(old)
	if d.fxH > area.H {
		track := gfx.Rect{X: area.Right() - 8, Y: area.Y + 2, W: 5, H: area.H - 4}
		m.Fill(track, th.PanelAlt)
		h := track.H * area.H / d.fxH
		ty := track.Y + (track.H-h)*d.fxScroll/max(1, d.fxH-area.H)
		m.Fill(gfx.Rect{X: track.X, Y: ty, W: track.W, H: h}, th.Track)
	}
}

// selector draws "< name >" and returns the new index and whether it changed.
func selector(a *App, id string, r gfx.Rect, cur, n int, name func(int) string) (int, bool) {
	u := &a.ui
	m := a.img
	ab := 24
	step := 0
	if u.Button(id+"_l", gfx.Rect{X: r.X, Y: r.Y, W: ab, H: r.H}, "<") {
		step = -1
	}
	mid := gfx.Rect{X: r.X + ab + 3, Y: r.Y, W: r.W - 2*ab - 6, H: r.H}
	m.Fill(mid, a.th.Btn)
	m.Frame(mid, a.th.BtnBorder)
	m.TextC(font.UI, mid, gfx.Elide(font.UI, name(cur), mid.W-8), a.th.Text)
	if c, _ := u.press(id+"_m", mid, 0); c {
		step = 1
	}
	if u.Button(id+"_r", gfx.Rect{X: mid.Right() + 3, Y: r.Y, W: ab, H: r.H}, ">") {
		step = 1
	}
	if step == 0 || n == 0 {
		return cur, false
	}
	if cur < 0 {
		if step > 0 {
			return 0, true
		}
		return n - 1, true
	}
	return (cur + step + n) % n, true
}

func selRow(a *App, id, label string, x, y, w int, cur *int, names []string) int {
	a.img.Text(font.UI, x, y+4, label, a.th.Text)
	if i, ch := selector(a, id, gfx.Rect{X: x + 70, Y: y, W: w - 70, H: 22}, *cur, len(names), func(i int) string { return names[i] }); ch {
		*cur = i
	}
	return y + 26
}

func spinRow(a *App, id, label string, x, y, w int, v *int, lo, hi int) int {
	a.img.Text(font.UI, x, y+4, label, a.th.Text)
	*v = a.ui.Spinner(id, gfx.Rect{X: x + 90, Y: y, W: w - 90, H: 22}, clampI(*v, lo, hi), lo, hi, 1, " px")
	return y + 26
}

// angleRow: eight arrows plus a fine slider.
func angleRow(a *App, id string, x, y, w int, ang *int) int {
	u := &a.ui
	arrows := []string{"→", "↘", "↓", "↙", "←", "↖", "↑", "↗"}
	bw := (w - 7*2) / 8
	for i, ar := range arrows {
		deg := i * 45
		if u.ButtonEx(id+itoa(i), gfx.Rect{X: x + i*(bw+2), Y: y, W: bw, H: 22}, ar, *ang == deg, true) {
			*ang = deg
		}
	}
	y += 26
	*ang = u.Slider(id+"_s", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Direction", *ang, 0, 359, "°")
	return y + 28
}

// swatchRow: the 16 colors in one row.
func swatchRow(a *App, id string, x, y, w int, cur *uint8) {
	u := &a.ui
	m := a.img
	sw := max(8, w/16)
	for i := 0; i < 16; i++ {
		br := gfx.Rect{X: x + i*sw, Y: y, W: sw - 1, H: 18}
		m.Fill(br, a.pal.Colors[i])
		if *cur == uint8(i) {
			m.Frame(br.Inset(-1), a.th.Accent)
			m.Frame(br, 0xFFFFFF)
		}
		if c, _ := u.press(fmt.Sprintf("%s%d", id, i), br, 0); c {
			*cur = uint8(i)
		}
		u.Tip(fmt.Sprintf("%s%d", id, i), br, c64.ColorNames[i])
	}
}

// lookUI: color, blend, dither and the fade of one effect layer.
func lookUI(a *App, id string, l *TextLook, x, y, w int, fill, strict bool) int {
	u := &a.ui
	m := a.img
	th := a.th
	if strict {
		// hires: the colors are the text and the background color
		if l.Blend == blendRamp {
			l.Blend = blendFade
		}
		other := "background"
		if id == "tx_inl" {
			other = "text color"
		}
		names := []string{"Solid", "Dither with the " + other, "Fade to the " + other, "Fade out"}
		y = selRow(a, id+"_bl", "Blend", x, y, w, &l.Blend, names)
		switch l.Blend {
		case blendSolid:
			l.Amount = u.Slider(id+"_am", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Density", l.Amount, 0, 100, " %")
			y += 28
		case blendMix:
			l.Amount = u.Slider(id+"_am", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Share", l.Amount, 0, 100, " %")
			y += 28
		}
		if l.Blend != blendSolid || l.Amount < 100 {
			m.Text(font.UI, x, y+4, "Dither", th.Text)
			if i, ch := selector(a, id+"_dm", gfx.Rect{X: x + 70, Y: y, W: w - 70, H: 22}, l.Method, len(gradMethods), func(i int) string { return gradMethods[i].name }); ch {
				l.Method = i
			}
			y += 26
		}
		if l.Blend >= blendFade {
			l.Width = u.Slider(id+"_tw", gfx.Rect{X: x, Y: y, W: w - 90, H: 22}, "Mix width", l.Width, 0, 100, " %")
			l.Rev = u.Checkbox(id+"_rev", gfx.Rect{X: x + w - 84, Y: y, W: 84, H: 22}, "Reverse", l.Rev)
			y += 28
		}
		return y
	}
	m.Text(font.UI, x, y+3, "Color", th.Text)
	swatchRow(a, id+"_c1", x+70, y, w-70, &l.C1)
	y += 24
	names := lookBlends[:]
	y = selRow(a, id+"_bl", "Blend", x, y, w, &l.Blend, names)
	switch l.Blend {
	case blendSolid:
		l.Amount = u.Slider(id+"_am", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Density", l.Amount, 0, 100, " %")
		y += 28
	case blendMix:
		m.Text(font.UI, x, y+3, "Color 2", th.Text)
		swatchRow(a, id+"_c2", x+70, y, w-70, &l.C2)
		y += 24
		l.Amount = u.Slider(id+"_am", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Color 2", l.Amount, 0, 100, " %")
		y += 28
	case blendFade:
		m.Text(font.UI, x, y+3, "Color 2", th.Text)
		swatchRow(a, id+"_c2", x+70, y, w-70, &l.C2)
		y += 24
	case blendRamp:
		ramps := shadeRamps()
		cur := -1
		for i, r := range ramps {
			if fmt.Sprint(r.cols) == fmt.Sprint(l.Ramp) {
				cur = i
			}
		}
		m.Text(font.UI, x, y+4, "Ramp", th.Text)
		name := func(i int) string {
			if i < 0 {
				return "Style ramp"
			}
			return ramps[i].name
		}
		if i, ch := selector(a, id+"_rp", gfx.Rect{X: x + 70, Y: y, W: w - 70, H: 22}, cur, len(ramps), name); ch {
			l.Ramp = append([]uint8(nil), ramps[i].cols...)
		}
		y += 26
		sw := (w - 70) / max(1, len(l.Ramp))
		for i, c := range l.Ramp {
			m.Fill(gfx.Rect{X: x + 70 + i*sw, Y: y, W: sw - 1, H: 12}, a.pal.Colors[c])
		}
		y += 18
	}
	needDither := l.Blend != blendSolid || l.Amount < 100
	if needDither {
		m.Text(font.UI, x, y+4, "Dither", th.Text)
		if i, ch := selector(a, id+"_dm", gfx.Rect{X: x + 70, Y: y, W: w - 70, H: 22}, l.Method, len(gradMethods), func(i int) string { return gradMethods[i].name }); ch {
			l.Method = i
		}
		y += 26
	}
	if l.Blend >= blendFade {
		l.Width = u.Slider(id+"_tw", gfx.Rect{X: x, Y: y, W: w - 90, H: 22}, "Mix width", l.Width, 0, 100, " %")
		l.Rev = u.Checkbox(id+"_rev", gfx.Rect{X: x + w - 84, Y: y, W: 84, H: 22}, "Reverse", l.Rev)
		y += 28
	}
	return y
}
