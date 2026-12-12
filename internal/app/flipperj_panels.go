package app

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/fli"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- FlipperJ: panels, menus and dialogs -----------------------------------------------------

var fjModeLabels = []string{"FLI (multicolor)", "AFLI (hires FLI)", "IFLI (multicolor interlace)",
	"NUFLI (hires + sprites)", "MUFLI (hires + sprites)", "MUIFLI (MUFLI interlace)"}

var fjModeTips = []string{
	"160×200 double-wide pixels. Per 4×8 cell: one color from the color RAM, two colors per cell and pixel line, one background color for the whole picture.",
	"320×200. Two colors per 8×1 cell (one cell, one pixel line).",
	"Two FLI pictures shown alternately, the second one shifted by one pixel: more colors and finer detail, flickers slightly.",
	"Hires FLI (two colors per 8×2 cell) over six double-wide sprites that add a third color per 48-pixel strip and line pair. Written as NUFLI Editor file (.nuf) and .prg.",
	"Like NUFLI, but the sprites can be multicolor per line pair; the FLI bug area stays black. Written as MUFLI Editor file (.muf) and .prg.",
	"Two MUFLI pictures shown alternately. Written as MUIFLI Editor file (.mui); there is no displayer (.prg) for it yet.",
}

var fjSpaceNames = map[fli.Space]string{fli.RGB: "RGB", fli.YUV: "YUV", fli.HSL: "HSL"}

// fjSlider: label, slider, value; a mark shows the default, the knob snaps
// to it and a double click puts it back.
func (a *App) fjSlider(id string, x, y, w int, label string, v *int, lo, hi, def int, unit, tip string) int {
	u := &a.ui
	m := a.img
	th := a.th
	const lw = 86
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: lw, H: 22}, gfx.Elide(font.UI, label, lw-4), th.Text)
	r := gfx.Rect{X: x + lw, Y: y, W: w - lw, H: 22}
	trk := gfx.Rect{X: r.X + 4, Y: y + 11, W: r.W - 40 - 8, H: 1}
	if hi > lo {
		dx := trk.X + (def-lo)*trk.W/(hi-lo)
		m.VLine(dx, y+16, y+19, th.TextDim)
	}
	n := u.Slider(id, r, "", *v, lo, hi, unit)
	if u.active == id+"#s" && abs(n-def) <= max(1, (hi-lo)/60) {
		n = def
	}
	if u.hover(r) && a.in.Double {
		n = def
	}
	if u.hover(r) && a.in.Wheel != 0 && !u.wheelUsed {
		n = clampI(n+sign(a.in.Wheel), lo, hi)
		u.wheelUsed = true
	}
	*v = n
	if tip != "" {
		u.Tip(id+"_t", gfx.Rect{X: x, Y: y, W: w, H: 22}, tip)
	}
	return y + 26
}

// fjChooser: ◂ name ▸, a click on the name shows the whole list.
func (a *App) fjChooser(id string, r gfx.Rect, names []string, cur int, swatch func(int) []uint32, title string, enabled bool, set func(int)) {
	u := &a.ui
	m := a.img
	th := a.th
	if u.ButtonEx(id+"_p", gfx.Rect{X: r.X, Y: r.Y, W: 22, H: r.H}, "◂", false, enabled) {
		set((cur + len(names) - 1) % len(names))
	}
	if u.ButtonEx(id+"_n", gfx.Rect{X: r.Right() - 22, Y: r.Y, W: 22, H: r.H}, "▸", false, enabled) {
		set((cur + 1) % len(names))
	}
	nr := gfx.Rect{X: r.X + 24, Y: r.Y, W: r.W - 48, H: r.H}
	fill := th.PanelAlt
	if enabled && u.hover(nr) {
		fill = th.BtnHover
	}
	m.Fill(nr, fill)
	m.Frame(nr, th.Border)
	tc := th.Text
	if !enabled {
		tc = th.TextDim
	}
	tx := nr.X + 6
	tw := nr.W - 18
	if swatch != nil {
		sw := swatch(cur)
		bw := 4
		if len(sw) == 1 {
			bw = 12
		}
		for k, c := range sw {
			m.Fill(gfx.Rect{X: tx + k*bw, Y: nr.Y + 5, W: bw, H: nr.H - 10}, c)
		}
		tx += len(sw)*bw + 6
		tw -= len(sw)*bw + 6
	}
	m.TextL(font.UI, gfx.Rect{X: tx, Y: nr.Y, W: tw, H: nr.H}, gfx.Elide(font.UI, names[cur], tw), tc)
	m.TextL(font.UI, gfx.Rect{X: nr.Right() - 12, Y: nr.Y, W: 10, H: nr.H}, "▾", th.TextDim)
	if !enabled {
		return
	}
	if c, _ := u.press(id+"_l", nr, 0); c {
		back := a.modal
		a.later(func() {
			a.modal = &fjListDialog{title: title, names: names, sel: cur, swatch: swatch, ok: func(i int) {
				a.modal = back
				set(i)
			}}
		})
	}
	u.Tip(id+"_l", nr, "Click for the list · ◂ ▸ step through")
}

func (a *App) fjDefaults(id string, x, y, w int, reset func()) int {
	u := &a.ui
	bw := max(90, font.UI.Width(T("Defaults"))+20)
	r := gfx.Rect{X: x + w - bw, Y: y, W: bw, H: 22}
	if u.Button(id, r, "Defaults") {
		reset()
	}
	u.Tip(id, r, "Reset this group to its default settings")
	return y + 30
}

func (a *App) fjText(x, y, w int, s string, dim bool) int {
	c := a.th.Text
	if dim {
		c = a.th.TextDim
	}
	for _, ln := range wrapText(font.UI, T(s), w) {
		a.img.Text(font.UI, x, y, ln, c)
		y += font.UI.Height + 2
	}
	return y + 2
}

func (e *fjEditor) palNames() []string {
	var n []string
	for _, p := range e.pals {
		n = append(n, p.Name)
	}
	return n
}

func (e *fjEditor) palSwatch(i int) []uint32 {
	var out []uint32
	for k := 0; k < 16; k++ {
		out = append(out, uint32(e.pals[i].RGB[k]))
	}
	return out
}

// --- left panel ----------------------------------------------------------------------------

func (a *App) fjLeft(x, y, w int) int {
	e := a.fj
	u := &a.ui
	m := a.img
	th := a.th
	s := &e.st
	var open bool
	if y, open = a.edSection("fj.Mode", "Mode", y, 0); open {
		for i, l := range fjModeLabels {
			r := gfx.Rect{X: x, Y: y, W: w, H: 20}
			if u.Radio("fj_m"+itoa(i), r, l, s.Mode == fli.Mode(i)) {
				s.Mode = fli.Mode(i)
			}
			u.Tip("fj_m"+itoa(i), r, fjModeTips[i])
			y += 22
		}
		y = a.fjText(x, y+4, w, fjModeTips[s.Mode], true)
		y += 4
	}
	if y, open = a.edSection("fj.Picture", "Picture", y, 0); open {
		if e.src == nil {
			y = a.fjText(x, y, w, "No picture yet. Any PC picture (PNG, JPEG, GIF, BMP) or C64 picture (Koala, FLI, Gunpaint, Drazlace …). Pictures that are not 320×200 or 160×200 open the crop & scale tool.", true)
		} else {
			m.Text(font.UIB, x, y, gfx.Elide(font.UIB, e.srcName, w), th.Text)
			y += font.UIB.Height + 4
			info := fmt.Sprintf("%d × %d", e.src.W, e.src.H)
			if e.c64pic != nil {
				info = e.c64pic.Format + " · " + T("drawn with the source palette")
			}
			y = a.fjText(x, y, w, info, true)
		}
		bw := (w - 4) / 2
		if u.Button("fj_open", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Open …") {
			a.later(a.fjOpenPicture)
		}
		u.Tip("fj_open", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Open a picture (Ctrl+O) – or drop a file onto the window")
		if u.Button("fj_take", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Paint picture") {
			a.later(a.fjTakePicture)
		}
		u.Tip("fj_take", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Convert the picture of the paint program")
		y += 26
		if u.ButtonEx("fj_cropb", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Crop & scale …", false, e.src != nil) {
			a.later(a.fjOpenCrop)
		}
		u.Tip("fj_cropb", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Choose the part of the picture and how it is scaled to 320×200 (Ctrl+K)")
		if u.ButtonEx("fj_rfb", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Reframe", e.reframe, e.src != nil) {
			if e.reframe {
				a.fjEndReframe(true)
			} else {
				a.fjStartReframe()
			}
		}
		u.Tip("fj_rfb", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Choose the frame directly in the left preview (Ctrl+R or right click)")
		y += 32
	}
	if y, open = a.edSection("fj.Source", "Source palette & matching", y, 0); open {
		a.fjChooser("fj_src", gfx.Rect{X: x, Y: y, W: w, H: 22}, e.palNames(), s.Src, e.palSwatch, "Source palette", true, func(i int) { s.Src = i })
		u.Tip("fj_src_t", gfx.Rect{X: x, Y: y, W: w, H: 22}, "The RGB colors of the 16 C64 colors the picture is compared with")
		y += 26
		if u.Button("fj_srcc", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Custom palette …") {
			a.later(func() { a.fjEditPalette(&s.Src) })
		}
		u.Tip("fj_srcc", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Change single colors, load .vpl, .gpl or hex files, save as .vpl")
		y += 28
		lw := font.UI.Width(T("Match in")) + 10
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: lw, H: 20}, "Match in", th.Text)
		rx := x + lw
		for _, sp := range []fli.Space{fli.RGB, fli.YUV, fli.HSL} {
			r := gfx.Rect{X: rx, Y: y, W: (w - lw) / 3, H: 20}
			if u.Radio("fj_sp"+itoa(int(sp)), r, fjSpaceNames[sp], s.Space == sp) {
				s.Space = sp
			}
			rx += r.W
		}
		u.Tip("fj_sp_t", gfx.Rect{X: x, Y: y, W: lw, H: 20}, "YUV: brightness apart from color, like a TV · RGB: weighted RGB distance · HSL: hue, saturation, lightness")
		y += 24
		s.Luma = u.Checkbox("fj_luma", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Respect luma ramp", s.Luma)
		u.Tip("fj_luma", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Also punishes colors that are too bright or too dark: keeps gradients and faces in the right order of brightness")
		y += 24
		y = a.fjSlider("fj_wu", x, y, w, "Weight U", &s.WU, 0, 100, 25, "", "How much the U color difference counts compared with brightness (YUV)")
		y = a.fjSlider("fj_wv", x, y, w, "Weight V", &s.WV, 0, 100, 50, "", "How much the V color difference counts compared with brightness (YUV)")
		y = a.fjDefaults("fj_srcd", x, y, w, func() { fjDefaultSource(s) })
	}
	if y, open = a.edSection("fj.Prepare", "Prepare", y, 0); open {
		s.Prepare = u.Checkbox("fj_prep", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Prepare the picture", s.Prepare)
		u.Tip("fj_prep", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Change the picture before the conversion (see the Pre-convert view)")
		y += 24
		y = a.fjSlider("fj_con", x, y, w, "Contrast", &s.Contrast, -100, 100, 0, "", "")
		y = a.fjSlider("fj_bri", x, y, w, "Brightness", &s.Brightness, -100, 100, 0, "", "")
		y = a.fjSlider("fj_gam", x, y, w, "Gamma %", &s.Gamma, 10, 300, 100, "", "Below 100 = brighter middle tones, above 100 = darker")
		y = a.fjSlider("fj_sat", x, y, w, "Saturation %", &s.Saturation, 0, 200, 100, "", "0 = grey, above 100 = more colorful")
		y = a.fjDefaults("fj_prepd", x, y, w, func() { fjDefaultPrepare(s) })
	}
	return y
}

// --- right panel ---------------------------------------------------------------------------

func (a *App) fjRight(x, y, w int) int {
	e := a.fj
	u := &a.ui
	m := a.img
	th := a.th
	s := &e.st
	set := a.fjSet()
	classic := !s.Mode.Underlay()
	var open bool
	if y, open = a.edSection("fj.Dither", "Dithering & color selection", y, 0); open {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 80, H: 22}, "Dither", th.Text)
		a.fjChooser("fj_dit", gfx.Rect{X: x + 80, Y: y, W: w - 80, H: 22}, fli.DitherNames, int(s.Dither), nil, "Dither", true, func(i int) { s.Dither = fli.Dither(i) })
		u.Tip("fj_dit_t", gfx.Rect{X: x, Y: y, W: 80, H: 22}, "Error diffusion (Floyd-Steinberg …): natural, grainy · Bayer: regular pattern, retro look")
		y += 26
		y = a.fjSlider("fj_str", x, y, w, "Strength %", &s.Strength, 0, 100, 80, "", "How much error is spread: lower = calmer, higher = more detail and more noise")
		s.Bleeding = u.Checkbox("fj_bleed", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Bleeding (error crosses cell borders)", s.Bleeding)
		u.Tip("fj_bleed", gfx.Rect{X: x, Y: y, W: w, H: 20}, "On: smoother transitions · off: every cell is dithered on its own (cleaner cell edges)")
		y += 24
		s.Serpentine = u.Checkbox("fj_serp", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Serpentine", s.Serpentine)
		u.Tip("fj_serp", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Every second line from right to left: avoids diagonal “worm” patterns")
		y += 24
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 80, H: 22}, "Passes", th.Text)
		s.Passes = u.Spinner("fj_pass", gfx.Rect{X: x + 80, Y: y, W: 90, H: 22}, s.Passes, 1, 5, 1, "")
		u.Tip("fj_pass_t", gfx.Rect{X: x, Y: y, W: 80, H: 22}, "After the first run the colors of each cell are chosen again from what the dithering wanted; the best run is kept. More = better, slower.")
		y += 26
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 80, H: 22}, "Background", th.Text)
		bgNames := []string{T("Auto")}
		for c := 0; c < 16; c++ {
			bgNames = append(bgNames, fmt.Sprintf("%d %s", c, T(c64.ColorNames[c])))
		}
		dst := e.dstPal()
		a.fjChooser("fj_bg", gfx.Rect{X: x + 80, Y: y, W: w - 80, H: 22}, bgNames, s.BG+1, func(i int) []uint32 {
			if i == 0 {
				return nil
			}
			return []uint32{uint32(dst.RGB[i-1])}
		}, "Background", classic, func(i int) { s.BG = i - 1 })
		u.Tip("fj_bg_t", gfx.Rect{X: x, Y: y, W: 80, H: 22}, "The one color all cells share. Auto picks the best one.")
		y += 26
		if !classic {
			y = a.fjText(x, y, w, "NUFLI, MUFLI and MUIFLI choose their colors themselves (no background color).", true)
		}
		y = a.fjDefaults("fj_ditd", x, y, w, func() { fjDefaultDither(s) })
	}
	if y, open = a.edSection("fj.Dest", "Destination palette", y, 0); open {
		a.fjChooser("fj_dst", gfx.Rect{X: x, Y: y, W: w, H: 22}, e.palNames(), s.Dst, e.palSwatch, "Destination palette", true, func(i int) { s.Dst = i })
		u.Tip("fj_dst_t", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Only for showing the result – choose the one that looks like your monitor or emulator. The C64 data stay the same.")
		y += 26
		if u.Button("fj_dstc", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Custom palette …") {
			a.later(func() { a.fjEditPalette(&s.Dst) })
		}
		y += 28
		if classic {
			s.RenderBug = u.Checkbox("fj_bug", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Render FLI bug", s.RenderBug)
			u.Tip("fj_bug", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Shows the three left columns as the C64 does (the converter uses only the background color there)")
			y += 24
		}
		if v := u.Checkbox("fj_pal", gfx.Rect{X: x, Y: y, W: w, H: 20}, "PAL pixel aspect in previews", s.PalAspect); v != s.PalAspect {
			s.PalAspect = v
		}
		u.Tip("fj_pal", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Shows the pictures slightly narrower, as on a PAL monitor")
		y += 24
		y = a.fjDefaults("fj_dstd", x, y, w, func() { fjDefaultDest(s, set) })
	}
	if y, open = a.edSection("fj.Output", "Output", y, 0); open {
		if e.src == nil {
			y = a.fjText(x, y, w, "The files get the name of the picture.", true)
		} else {
			y = a.fjText(x, y, w, gfx.Elide(font.UI, filepath.Join(e.outFolder(a), e.outName()+".prg"), w*2-20), false)
		}
		if u.ButtonEx("fj_outc", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Output file …", false, e.src != nil) {
			a.later(a.fjChooseOutput)
		}
		u.Tip("fj_outc", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Name and folder of the files that Convert & save writes")
		y += 28
		hasPrg := s.Mode.HasPRG()
		s.WritePrg = u.Checkbox("fj_wprg", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Runnable .prg (RUN / SYS 2061)", s.WritePrg)
		u.Tip("fj_wprg", gfx.Rect{X: x, Y: y, W: w, H: 20}, "The picture with its displayer in one C64 program")
		y += 22
		s.WriteAsm = u.Checkbox("fj_wasm", gfx.Rect{X: x, Y: y, W: w, H: 20}, "ACME source (.asm)", s.WriteAsm)
		u.Tip("fj_wasm", gfx.Rect{X: x, Y: y, W: w, H: 20}, "The same program as ACME assembler source: acme -f cbm -o name.prg name.asm gives exactly the .prg")
		y += 22
		if classic {
			s.WriteRaw = u.Checkbox("fj_wraw", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Raw data (bitmap, screens, color RAM)", s.WriteRaw)
			u.Tip("fj_wraw", gfx.Rect{X: x, Y: y, W: w, H: 20}, "For your own displayer: _bitmap.bin, _screens.bin, _colorram.bin, _bg.bin and one combined file with load address $3C00")
			y += 22
		} else {
			y = a.fjText(x, y+2, w, fmt.Sprintf("The editor file .%s is always written.", s.Mode.RawExtension()), true)
		}
		if !hasPrg {
			y = a.fjText(x, y, w, "MUIFLI has no displayer yet: no .prg and no .asm.", true)
		}
		y += 4
		if v := u.Checkbox("fj_live", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Live preview", set.LivePreview); v != set.LivePreview {
			set.LivePreview = v
			a.saveSettings()
			if !v && e.job != nil && !e.job.explicit {
				e.job.cancel.Store(true)
				e.job = nil
			}
		}
		u.Tip("fj_live", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Convert automatically whenever a setting changes")
		y += 26
		label := "Convert & save"
		busy := e.job != nil && (e.job.explicit || e.saveAfter)
		if busy {
			label = "Cancel"
		}
		br := gfx.Rect{X: x, Y: y, W: w, H: 30}
		if u.ButtonEx("fj_go", br, label, !busy, e.src != nil) {
			a.fjConvertOrCancel()
		}
		u.Tip("fj_go", br, "Write the files (converts first if the preview is not up to date) · Ctrl+Enter")
		y += 36
		if j := e.job; j != nil {
			pr := gfx.Rect{X: x, Y: y, W: w, H: 12}
			m.Fill(pr, th.PanelAlt)
			m.Fill(gfx.Rect{X: x, Y: y, W: int(float64(w) * j.fraction()), H: 12}, th.Accent)
			m.Frame(pr, th.Border)
			y += 18
		}
		if e.res != nil {
			y = a.fjText(x, y, w, fmt.Sprintf("Converted in %.1f s, mean error %.1f", e.resSecs, e.resMean), true)
			if e.prog != nil {
				y = a.fjText(x, y, w, fmt.Sprintf("Program: %d bytes ($0801–$%04X)", len(e.prog.PRG)-2, 0x0801+len(e.prog.PRG)-3), true)
			}
			if e.progErr != nil {
				y = a.fjText(x, y, w, T("No program: ")+e.progErr.Error(), true)
			}
		}
	}
	if y, open = a.edSection("fj.Export", "Export", y, 0); open {
		bw := (w - 4) / 2
		btn := func(i int, id, label, tip string, ok bool, f func()) {
			r := gfx.Rect{X: x + (i%2)*(bw+4), Y: y + (i/2)*26, W: bw, H: 22}
			if u.ButtonEx(id, r, label, false, ok) {
				a.later(f)
			}
			u.Tip(id, r, tip)
		}
		has := e.res != nil
		btn(0, "fj_xprg", ".prg …", "Save the C64 program", has && e.prog != nil, func() { a.fjExport("prg") })
		btn(1, "fj_xasm", "ACME .asm …", "Save the ACME source of the program", has && e.prog != nil, func() { a.fjExport("asm") })
		rawL := "Raw data …"
		if !classic {
			rawL = "Editor file …"
		}
		btn(2, "fj_xraw", rawL, "Save the raw data (NUFLI/MUFLI/MUIFLI: the editor file)", has, func() { a.fjExport("raw") })
		btn(3, "fj_xpng", "PNG result …", "Save the result as PNG (with the destination palette)", has, func() { a.fjExport("png") })
		btn(4, "fj_xerr", "PNG error map …", "Save the error map as PNG", has, func() { a.fjExport("err") })
		btn(5, "fj_xpre", "PNG pre-convert …", "Save the prepared picture as PNG", e.target != nil, func() { a.fjExport("pre") })
		y += 3*26 + 4
		r := gfx.Rect{X: x, Y: y, W: w, H: 22}
		if u.Button("fj_xtest", r, "FLI test picture for VICE …") {
			a.later(a.fjTestPicture)
		}
		u.Tip("fj_xtest", r, "A test program and a PNG of how the screen must look: checks the displayer timing")
		y += 30
	}
	return y
}

// --- menus ---------------------------------------------------------------------------------

func (a *App) fjMenus() []*Menu {
	e := a.fj
	set := a.fjSet()
	has := func() bool { return e.src != nil }
	hasRes := func() bool { return e.res != nil }
	hasProg := func() bool { return e.prog != nil }
	file := []MenuItem{
		item("New project", "Ctrl+N", func() { a.later(a.fjNewProject) }),
		item("Open picture …", "Ctrl+O", func() { a.later(a.fjOpenPicture) }),
		item("Take the paint program's picture", "", func() { a.later(a.fjTakePicture) }),
		sep(),
		item("Open project …", "Ctrl+Shift+O", func() { a.later(a.fjOpenProject) }),
	}
	if len(set.Recent) > 0 {
		file = append(file, head("Open recent"))
		for _, p := range set.Recent {
			p := p
			file = append(file, item(fjBaseName(p)+"  –  "+filepath.Dir(filepath.Dir(p)), "", func() { a.later(func() { a.fjOpenProjectPath(p) }) }))
		}
	}
	file = append(file,
		MenuItem{Label: "Save project", Key: "Ctrl+S", Action: func() { a.later(func() { a.fjSaveProject(false) }) }, Enabled: has},
		MenuItem{Label: "Save project as …", Key: "Ctrl+Shift+S", Action: func() { a.later(func() { a.fjSaveProject(true) }) }, Enabled: has},
		MenuItem{Label: "Close project", Key: "Ctrl+W", Action: func() { a.later(a.fjNewProject) }, Enabled: has},
		MenuItem{Label: "Show the project folder", Action: a.fjShowFolder, Enabled: func() bool { return e.projFile != "" }},
		sep(),
		MenuItem{Label: "Crop & scale …", Key: "Ctrl+K", Action: func() { a.later(a.fjOpenCrop) }, Enabled: has},
		MenuItem{Label: "Reframe in the preview", Key: "Ctrl+R", Action: a.fjStartReframe, Enabled: has},
		MenuItem{Label: "Convert & save", Key: "Ctrl+Enter", Action: a.fjConvertOrCancel, Enabled: has},
		sep(),
		head("Export"),
		MenuItem{Label: "C64 program (.prg) …", Action: func() { a.later(func() { a.fjExport("prg") }) }, Enabled: hasProg},
		MenuItem{Label: "ACME source (.asm) …", Action: func() { a.later(func() { a.fjExport("asm") }) }, Enabled: hasProg},
		MenuItem{Label: "Raw data / editor file …", Action: func() { a.later(func() { a.fjExport("raw") }) }, Enabled: hasRes},
		MenuItem{Label: "PNG of the result …", Action: func() { a.later(func() { a.fjExport("png") }) }, Enabled: hasRes},
		MenuItem{Label: "PNG of the error map …", Action: func() { a.later(func() { a.fjExport("err") }) }, Enabled: hasRes},
		MenuItem{Label: "PNG of the pre-converted picture …", Action: func() { a.later(func() { a.fjExport("pre") }) }, Enabled: func() bool { return e.target != nil }},
		sep(),
		item("Settings …", "", func() { a.later(func() { a.modal = &fjOptionsDialog{s: *set} }) }),
		item("Close FlipperJ", "", func() { a.later(a.closeFlipperJ) }),
	)
	return []*Menu{
		{Title: "File", Items: file},
		{Title: "Edit", Items: []MenuItem{
			{Label: e.undoLabel(), Key: "Ctrl+Z", Action: a.fjUndo, Enabled: func() bool { return len(e.undo) > 0 }},
			{Label: e.redoLabel(), Key: "Ctrl+Y", Action: a.fjRedo, Enabled: func() bool { return len(e.redo) > 0 }},
			sep(),
			item("All settings to their defaults", "", func() {
				s := &e.st
				s.Mode = fli.FLI
				fjDefaultSource(s)
				fjDefaultPrepare(s)
				fjDefaultDither(s)
				fjDefaultDest(s, set)
			}),
		}},
		{Title: "View", Items: []MenuItem{
			check("Original", "", func() bool { return e.showOrig }, func() { e.showOrig = true }),
			check("Pre-convert", "", func() bool { return !e.showOrig }, func() { e.showOrig = false }),
			check("Result", "", func() bool { return !e.showErr }, func() { e.showErr = false }),
			check("Error map", "", func() bool { return e.showErr }, func() { e.showErr = true }),
			sep(),
			check("Link the previews", "", func() bool { return set.LinkViews }, func() { set.LinkViews = !set.LinkViews; a.saveSettings() }),
			check("Pixel grid when zoomed in", "", func() bool { return set.PixelGrid }, func() { set.PixelGrid = !set.PixelGrid; a.saveSettings() }),
			check("PAL pixel aspect", "", func() bool { return e.st.PalAspect }, func() { e.st.PalAspect = !e.st.PalAspect }),
			sep(),
			check("Previews: automatic", "", func() bool { return set.Layout == 0 }, func() { set.Layout = 0; a.saveSettings() }),
			check("Previews side by side", "", func() bool { return set.Layout == 1 }, func() { set.Layout = 1; a.saveSettings() }),
			check("Previews one above the other", "", func() bool { return set.Layout == 2 }, func() { set.Layout = 2; a.saveSettings() }),
			sep(),
			item("Fit both", "", func() { e.views[0].fit, e.views[1].fit = true, true }),
			item("4 screen pixels per C64 pixel", "", func() { a.fjSetZoom(0, 4); a.fjSetZoom(1, 4) }),
		}},
		{Title: "Help", Items: []MenuItem{
			item("FlipperJ help", "F1", func() { a.openHelp("flipperj") }),
			item("FLI test picture for VICE …", "", func() { a.later(a.fjTestPicture) }),
			sep(),
			item("About FlipperJ …", "", func() { a.later(func() { a.modal = &fjAboutDialog{} }) }),
		}},
	}
}

// --- list dialog ---------------------------------------------------------------------------

type fjListDialog struct {
	title  string
	names  []string
	sel    int
	swatch func(int) []uint32
	ok     func(int)
	scroll int
}

func (d *fjListDialog) Title() string { return d.title }
func (d *fjListDialog) Size(a *App) (int, int) {
	return 520, min(110+len(d.names)*26, a.H-60)
}
func (d *fjListDialog) Key(a *App, k KeyEvent) {
	switch k.Key {
	case KeyUp:
		d.sel = max(0, d.sel-1)
	case KeyDown:
		d.sel = min(len(d.names)-1, d.sel+1)
	case KeyEnter:
		a.closeModal(false)
		d.ok(d.sel)
	}
}
func (d *fjListDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	lr := gfx.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H - 40}
	m.Fill(lr, th.PanelAlt)
	m.Frame(lr, th.Border)
	const rh = 26
	total := len(d.names) * rh
	d.scroll = clampI(d.scroll, 0, max(0, total-lr.H+2))
	if u.hover(lr) && a.in.Wheel != 0 {
		d.scroll = clampI(d.scroll-a.in.Wheel*rh*2, 0, max(0, total-lr.H+2))
	}
	old := m.SetClip(lr.Inset(1).Intersect(m.Clip))
	for i, n := range d.names {
		y := lr.Y + 1 + i*rh - d.scroll
		if y+rh < lr.Y || y > lr.Bottom() {
			continue
		}
		row := gfx.Rect{X: lr.X + 1, Y: y, W: lr.W - 2, H: rh}
		tc := th.Text
		if i == d.sel {
			m.Fill(row, th.Accent)
			tc = th.AccentText
		} else if u.hover(row) {
			m.Fill(row, th.BtnHover)
		}
		tx := row.X + 8
		if d.swatch != nil {
			for k, c := range d.swatch(i) {
				m.Fill(gfx.Rect{X: row.Right() - 16*12 - 8 + k*12, Y: row.Y + 5, W: 11, H: rh - 10}, c)
			}
		}
		m.TextL(font.UI, gfx.Rect{X: tx, Y: row.Y, W: 260, H: rh}, gfx.Elide(font.UI, n, 260), tc)
		if c, _ := u.press("fjl_"+itoa(i), row, 0); c {
			d.sel = i
			if a.in.Double {
				a.closeModal(false)
				d.ok(i)
				m.SetClip(old)
				return
			}
		}
	}
	m.SetClip(old)
	by := r.Bottom() - 28
	if u.Button("fjl_cancel", gfx.Rect{X: r.Right() - 230, Y: by, W: 110, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("fjl_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "OK", true, true) {
		a.closeModal(false)
		d.ok(d.sel)
	}
}

// --- color dialog (one RGB color) ----------------------------------------------------------

type fjColorDialog struct {
	title string
	c     [3]int
	hex   *textField
	pal   *fli.Palette
	ok    func(uint32)
}

func newFJColorDialog(title string, c uint32, pal *fli.Palette, ok func(uint32)) *fjColorDialog {
	d := &fjColorDialog{title: title, pal: pal, ok: ok}
	d.c = [3]int{int(c >> 16 & 255), int(c >> 8 & 255), int(c & 255)}
	d.hex = newTextField(fmt.Sprintf("%06X", c&0xFFFFFF), 6)
	return d
}

func (d *fjColorDialog) rgb() uint32            { return uint32(d.c[0]<<16 | d.c[1]<<8 | d.c[2]) }
func (d *fjColorDialog) Title() string          { return d.title }
func (d *fjColorDialog) Size(a *App) (int, int) { return 440, 300 }
func (d *fjColorDialog) Char(a *App, r rune)    { d.hex.Char(r); d.fromHex() }
func (d *fjColorDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		a.closeModal(false)
		d.ok(d.rgb())
		return
	}
	d.hex.Key(k)
	d.fromHex()
}
func (d *fjColorDialog) fromHex() {
	if v, err := strconv.ParseUint(strings.TrimPrefix(d.hex.String(), "#"), 16, 32); err == nil && len(d.hex.String()) >= 6 {
		d.c = [3]int{int(v >> 16 & 255), int(v >> 8 & 255), int(v & 255)}
	}
}
func (d *fjColorDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	y := r.Y
	m.Fill(gfx.Rect{X: r.X, Y: y, W: 70, H: 70}, d.rgb())
	m.Frame(gfx.Rect{X: r.X, Y: y, W: 70, H: 70}, a.th.Border)
	old := d.rgb()
	for i, l := range []string{"Red", "Green", "Blue"} {
		d.c[i] = u.Slider("fjc_"+itoa(i), gfx.Rect{X: r.X + 84, Y: y + i*26, W: r.W - 84, H: 22}, l, d.c[i], 0, 255, "")
	}
	if d.rgb() != old {
		d.hex = newTextField(fmt.Sprintf("%06X", d.rgb()), 6)
	}
	y += 84
	m.TextL(font.UI, gfx.Rect{X: r.X, Y: y, W: 60, H: 26}, "Hex", a.th.Text)
	d.hex.focus = true
	d.hex.Draw(a, "fjc_hex", gfx.Rect{X: r.X + 60, Y: y, W: 100, H: 26})
	y += 36
	if d.pal != nil {
		m.TextL(font.UI, gfx.Rect{X: r.X, Y: y, W: r.W, H: 18}, "C64 colors:", a.th.TextDim)
		y += 20
		sw := (r.W - 15) / 16
		for k := 0; k < 16; k++ {
			sr := gfx.Rect{X: r.X + k*(sw+1), Y: y, W: sw, H: 22}
			m.Fill(sr, uint32(d.pal.RGB[k]))
			if c, _ := u.press("fjc_s"+itoa(k), sr, 0); c {
				v := d.pal.RGB[k]
				d.c = [3]int{v >> 16 & 255, v >> 8 & 255, v & 255}
				d.hex = newTextField(fmt.Sprintf("%06X", d.rgb()), 6)
			}
			u.Tip("fjc_s"+itoa(k), sr, c64.ColorNames[k])
		}
	}
	by := r.Bottom() - 28
	if u.Button("fjc_cancel", gfx.Rect{X: r.Right() - 230, Y: by, W: 110, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("fjc_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "OK", true, true) {
		a.closeModal(false)
		d.ok(d.rgb())
	}
}

// --- palette editor ------------------------------------------------------------------------

type fjPalDialog struct {
	p      fli.Palette
	name   *textField
	sel    int
	target *int
}

func (a *App) fjEditPalette(target *int) {
	e := a.fj
	p := *e.pals[*target]
	d := &fjPalDialog{p: p, target: target, name: newTextField(T("Custom"), 40)}
	a.modal = d
}

func (d *fjPalDialog) Title() string          { return "Custom palette" }
func (d *fjPalDialog) Size(a *App) (int, int) { return 560, 400 }
func (d *fjPalDialog) Char(a *App, r rune)    { d.name.Char(r) }
func (d *fjPalDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		d.accept(a)
		return
	}
	d.name.Key(k)
}

func (d *fjPalDialog) accept(a *App) {
	e := a.fj
	a.closeModal(false)
	p := d.p
	p.Name = strings.TrimSpace(d.name.String())
	if p.Name == "" {
		p.Name = T("Custom")
	}
	// the same colors and name: use that one
	for i, q := range e.pals {
		if q.Name == p.Name && q.RGB == p.RGB {
			*d.target = i
			return
		}
	}
	base, n := p.Name, 2
	for e.palIndex(p.Name) >= 0 {
		p.Name = fmt.Sprintf("%s %d", base, n)
		n++
	}
	e.pals = append(e.pals, &p)
	*d.target = len(e.pals) - 1
}

func (e *fjEditor) palIndex(name string) int {
	for i, q := range e.pals {
		if q.Name == name {
			return i
		}
	}
	return -1
}

var fjPalFilters = []Filter{{Name: "Palettes (*.vpl, *.gpl, *.hex, *.txt)", Pattern: "*.vpl;*.gpl;*.hex;*.txt"}}

func (d *fjPalDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	m.TextL(font.UI, gfx.Rect{X: r.X, Y: r.Y, W: 60, H: 26}, "Name", th.Text)
	d.name.focus = true
	d.name.Draw(a, "fjp_name", gfx.Rect{X: r.X + 60, Y: r.Y, W: r.W - 60 - 240, H: 26})
	if u.Button("fjp_load", gfx.Rect{X: r.Right() - 230, Y: r.Y, W: 110, H: 26}, "Load …") {
		back := a.modal
		a.later(func() {
			p, ok := a.host.OpenFile("Load palette", fjPalFilters, a.workDir())
			a.modal = back
			if !ok {
				return
			}
			data, err := a.host.ReadFile(p)
			if err == nil {
				var pal *fli.Palette
				if pal, err = fli.ParsePalette(p, data); err == nil {
					d.p = *pal
					d.name = newTextField(pal.Name, 40)
				}
			}
			if err != nil {
				a.host.Info(AppName, err.Error())
			}
		})
	}
	if u.Button("fjp_save", gfx.Rect{X: r.Right() - 110, Y: r.Y, W: 110, H: 26}, "Save .vpl …") {
		back := a.modal
		a.later(func() {
			p, ok := a.host.SaveFile("Save palette", []Filter{{Name: "VICE palette (*.vpl)", Pattern: "*.vpl"}}, a.workDir(), d.name.String()+".vpl", "vpl")
			a.modal = back
			if !ok {
				return
			}
			q := d.p
			q.Name = d.name.String()
			if err := a.host.WriteFile(FixDoubleExt(p), q.VPL()); err != nil {
				a.host.Info(AppName, err.Error())
			}
		})
	}
	y := r.Y + 40
	m.TextL(font.UI, gfx.Rect{X: r.X, Y: y, W: r.W, H: 18}, "Click a color to change it:", th.TextDim)
	y += 22
	sw := (r.W - 7*6) / 8
	for k := 0; k < 16; k++ {
		sr := gfx.Rect{X: r.X + (k%8)*(sw+6), Y: y + (k/8)*58, W: sw, H: 36}
		m.Fill(sr, uint32(d.p.RGB[k]))
		if k == d.sel {
			m.Frame(sr.Inset(-2), th.Accent)
			m.Frame(sr.Inset(-3), th.Accent)
		} else {
			m.Frame(sr, th.Border)
		}
		m.TextC(font.UI, gfx.Rect{X: sr.X, Y: sr.Bottom() + 1, W: sr.W, H: 16}, itoa(k), th.TextDim)
		u.Tip("fjp_t"+itoa(k), sr, fmt.Sprintf("%d %s – double click to change", k, T(c64.ColorNames[k])))
		if c, _ := u.press("fjp_c"+itoa(k), sr, 0); c {
			d.sel = k
			if a.in.Double {
				d.pickColor(a, k)
			}
		}
	}
	y += 2*58 + 6
	c := d.p.RGB[d.sel]
	m.TextL(font.UI, gfx.Rect{X: r.X, Y: y, W: 260, H: 26}, fmt.Sprintf("%d %s: #%06X", d.sel, T(c64.ColorNames[d.sel]), c), th.Text)
	if u.Button("fjp_edit", gfx.Rect{X: r.X + 270, Y: y, W: 140, H: 26}, "Change color …") {
		d.pickColor(a, d.sel)
	}
	by := r.Bottom() - 28
	if u.Button("fjp_cancel", gfx.Rect{X: r.Right() - 230, Y: by, W: 110, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("fjp_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "OK", true, true) {
		d.accept(a)
	}
}

func (d *fjPalDialog) pickColor(a *App, k int) {
	back := a.modal
	a.later(func() {
		a.modal = newFJColorDialog(fmt.Sprintf("%d %s", k, T(c64.ColorNames[k])), uint32(d.p.RGB[k]), nil, func(c uint32) {
			d.p.RGB[k] = int(c)
			a.modal = back
		})
	})
}

// --- settings dialog -----------------------------------------------------------------------

type fjOptionsDialog struct{ s FJSettings }

func (d *fjOptionsDialog) Title() string          { return "FlipperJ settings" }
func (d *fjOptionsDialog) Size(a *App) (int, int) { return 520, 420 }
func (d *fjOptionsDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	y := r.Y
	m.Text(font.UIB, r.X, y, "Preview", th.Text)
	y += 22
	cb := func(id, l string, v *bool) {
		*v = u.Checkbox(id, gfx.Rect{X: r.X, Y: y, W: r.W, H: 22}, l, *v)
		y += 24
	}
	cb("fjo_live", "Live preview", &d.s.LivePreview)
	cb("fjo_grid", "Pixel grid when zoomed in", &d.s.PixelGrid)
	cb("fjo_link", "Zoom and pan both previews together", &d.s.LinkViews)
	cb("fjo_pal", "PAL pixel aspect in previews (for new projects)", &d.s.PalAspect)
	y += 8
	m.Text(font.UIB, r.X, y, "Output (for new projects)", th.Text)
	y += 22
	cb("fjo_prg", "Write runnable .prg", &d.s.WritePrg)
	cb("fjo_asm", "Write ACME source (.asm)", &d.s.WriteAsm)
	cb("fjo_raw", "Write raw data", &d.s.WriteRaw)
	y += 8
	m.Text(font.UIB, r.X, y, "Output folder for new pictures", th.Text)
	y += 22
	if u.Radio("fjo_next", gfx.Rect{X: r.X, Y: y, W: r.W, H: 22}, "Next to the input picture", d.s.OutNextToPic) {
		d.s.OutNextToPic = true
	}
	y += 24
	if u.Radio("fjo_last", gfx.Rect{X: r.X, Y: y, W: r.W, H: 22}, "Last folder chosen for output (otherwise next to the picture)", !d.s.OutNextToPic) {
		d.s.OutNextToPic = false
	}
	by := r.Bottom() - 28
	if u.Button("fjo_def", gfx.Rect{X: r.X, Y: by, W: 150, H: 28}, "Restore defaults") {
		keep := d.s
		d.s = defaultFJSettings()
		d.s.Recent, d.s.OutDir, d.s.ProjectDir, d.s.Layout = keep.Recent, keep.OutDir, keep.ProjectDir, keep.Layout
	}
	if u.Button("fjo_cancel", gfx.Rect{X: r.Right() - 230, Y: by, W: 110, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("fjo_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "OK", true, true) {
		a.closeModal(false)
		a.set.FlipperJ = d.s
		a.saveSettings()
	}
}

// --- about FlipperJ ------------------------------------------------------------------------

type fjAboutDialog struct{}

func (d *fjAboutDialog) Title() string          { return "About FlipperJ" }
func (d *fjAboutDialog) Size(a *App) (int, int) { return 640, 520 }
func (d *fjAboutDialog) Draw(a *App, r gfx.Rect) {
	defer a.trOff()()
	m := a.img
	th := a.th
	y := r.Y + 4
	center := func(f *font.Face, s string, c uint32, gap int) {
		m.Text(f, r.X+(r.W-f.Width(s))/2, y, s, c)
		y += f.Height + gap
	}
	center(font.H1, "FlipperJ", th.Text, 4)
	center(font.Body, "by nanzee73 (nanzee@chocotrophy)", th.Text, 4)
	center(font.UI, "github.com/nanzee73/FlipperJ  ·  github.com/nanzee73/C64GfxLib", th.Accent, 12)
	for _, p := range []string{
		"FLI / AFLI / IFLI / NUFLI / MUFLI / MUIFLI converter for the Commodore 64, inspired by Mufflon.",
		"C64 DPainter contains a port of FlipperJ and of C64GfxLib to Go: the converter gives exactly the same C64 data as the original. The window, the ACME source export and the translations were added for C64 DPainter.",
		"A big thank you to nanzee73 for FlipperJ and C64GfxLib, for all the work in them and for making them available!",
	} {
		for _, ln := range wrapText(font.UI, T(p), r.W-20) {
			m.Text(font.UI, r.X+10, y, ln, th.Text)
			y += font.UI.Height + 2
		}
		y += 8
	}
	m.HLine(r.X, r.Right()-1, y, th.Border)
	y += 10
	m.Text(font.UIB, r.X+10, y, T("License"), th.Text)
	y += font.UIB.Height + 4
	for _, p := range []string{
		"Required Notice: Copyright (c) 2026 nanzee73 (https://github.com/nanzee73/FlipperJ)",
		"Required Notice: Copyright (c) 2026 nanzee73 (https://github.com/nanzee73/C64GfxLib)",
		"FlipperJ and C64GfxLib are licensed under the PolyForm Noncommercial License 1.0.0 (https://polyformproject.org/licenses/noncommercial/1.0.0). The license texts are included with the program (folder Licenses). Commercial use needs the permission of nanzee73.",
	} {
		for _, ln := range wrapText(font.UI, T(p), r.W-20) {
			m.Text(font.UI, r.X+10, y, ln, th.TextDim)
			y += font.UI.Height + 2
		}
		y += 6
	}
	by := r.Bottom() - 28
	if a.ui.ButtonEx("fja_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "Close", true, true) {
		a.closeModal(false)
	}
}
