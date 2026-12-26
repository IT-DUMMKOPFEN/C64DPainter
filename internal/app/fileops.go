package app

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"path/filepath"
	"strconv"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
)

func fontUI() *font.Face { return font.UI }
func itoa(v int) string  { return strconv.Itoa(v) }

const (
	exportKLA = iota
	exportPRG
	exportPNG320
	exportPNG160
	exportPNGBorder
	exportART
	exportDD
	exportPNG2x
	exportPNG4x
	exportRaw
	exportACME
	// exportFmt + i: c64.Formats[i]
	exportFmt = 100
)

// moreExts lists the extensions of c64.Formats for the open dialog.
func moreExts() string {
	var e []string
	for _, f := range c64.Formats {
		for _, x := range f.Exts {
			e = append(e, "*"+x)
		}
	}
	return strings.Join(e, ";")
}

func fmtFilter(f *c64.Format) Filter {
	var e []string
	for _, x := range f.Exts {
		e = append(e, "*"+x)
	}
	return Filter{f.Name + " (" + strings.Join(e, ", ") + ")", strings.Join(e, ";")}
}

var openFilters = func() []Filter {
	f := []Filter{
		{"All supported files", "*.c64dp;*.kla;*.koa;*.art;*.aas;*.hpi;*.dd;*.ddl;" + moreExts() + ";*.png;*.bmp"},
		{"C64 DPainter project with layers (*.c64dp)", "*.c64dp"},
		{"Koala Painter (*.kla, *.koa)", "*.kla;*.koa"},
		{"Art Studio hires (*.art, *.aas, *.hpi)", "*.art;*.aas;*.hpi"},
		{"Doodle hires (*.dd, *.ddl)", "*.dd;*.ddl"},
	}
	for i := range c64.Formats {
		f = append(f, fmtFilter(&c64.Formats[i]))
	}
	return append(f, Filter{"PNG image (*.png)", "*.png"}, Filter{"Windows bitmap (*.bmp)", "*.bmp"}, Filter{"All files", "*.*"})
}()

var tplFilters = []Filter{
	{"Images (*.png, *.bmp, *.jpg, *.gif)", "*.png;*.bmp;*.jpg;*.jpeg;*.gif"},
	{"All files", "*.*"},
}

// Template ist die Vorlage-Ebene (PNG/BMP als Hilfe zum Nachzeichnen).
type Template struct {
	src     image.Image
	name    string
	buf     []uint32
	alpha   []uint8
	w, h    int
	visible bool
	opacity int
	under   bool
	fit     c64.FitMode
	hidePic bool
}

const tplScale = 4 // Vorlage wird in 1280×800 vorgehalten

func (t *Template) rebuild() {
	if t.src == nil {
		t.buf, t.alpha = nil, nil
		return
	}
	t.w, t.h = 320*tplScale, 200*tplScale
	t.buf = make([]uint32, t.w*t.h)
	t.alpha = make([]uint8, t.w*t.h)
	b := t.src.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	dx, dy, dw, dh := 0.0, 0.0, 320.0, 200.0
	if t.fit != c64.FitStretch {
		sa := sw / sh
		if (t.fit == c64.FitContain) == (sa > 1.6) {
			dw, dh = 320, 320/sa
		} else {
			dh, dw = 200, 200*sa
		}
		dx, dy = (320-dw)/2, (200-dh)/2
	}
	// Quelle als RGBA
	rgba, ok := t.src.(*image.RGBA)
	if !ok || rgba.Bounds().Min != (image.Point{}) {
		rgba = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(rgba, rgba.Bounds(), t.src, b.Min, draw.Src)
	}
	rb := rgba.Bounds()
	for y := 0; y < t.h; y++ {
		fy := (float64(y)/tplScale + 0.5/tplScale - dy) / dh * sh
		if fy < 0 || fy >= sh {
			continue
		}
		iy := int(fy)
		for x := 0; x < t.w; x++ {
			fx := (float64(x)/tplScale + 0.5/tplScale - dx) / dw * sw
			if fx < 0 || fx >= sw {
				continue
			}
			ix := int(fx)
			if iy >= rb.Dy() || ix >= rb.Dx() {
				continue
			}
			o := iy*rgba.Stride + ix*4
			p := rgba.Pix[o : o+4]
			i := y*t.w + x
			t.buf[i] = uint32(p[0])<<16 | uint32(p[1])<<8 | uint32(p[2])
			t.alpha[i] = p[3]
		}
	}
}

func decodeImage(data []byte, path string) (image.Image, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".bmp" || (len(data) > 2 && data[0] == 'B' && data[1] == 'M') {
		return c64.DecodeBMP(data)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("Cannot read image: %v", err)
	}
	return img, nil
}

func (a *App) rememberDir(p string) {
	a.set.LastDir = filepath.Dir(p)
	a.saveSettings()
}

// confirmDiscard fragt bei ungesicherten Änderungen. true = weitermachen.
func (a *App) confirmDiscard() bool {
	if !a.dirty[a.page] {
		return true
	}
	switch a.host.Ask(AppName, "The picture has been changed.\n\nSave changes first?") {
	case 0:
		return a.cmdSave()
	case 1:
		return true
	}
	return false
}

func (a *App) cmdNew() {
	a.commitOrCancelForHistory()
	if !a.confirmDiscard() {
		return
	}
	a.askMode(false, func() { a.askWorkDir(nil) })
}

func (a *App) cmdOpen() {
	a.commitOrCancelForHistory()
	p, ok := a.host.OpenFile("Open picture", openFilters, a.set.LastDir)
	if !ok {
		return
	}
	a.openPath(p)
}

func (a *App) openPath(p string) {
	a.commitOrCancelForHistory()
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, "Cannot read file:\n"+err.Error())
		return
	}
	a.rememberDir(p)
	ext := strings.ToLower(filepath.Ext(p))
	switch ext {
	case ".petmate":
		a.openPetscii()
		a.petLoad(p, data)
		return
	case ".c64sprites", ".spm", ".spd", ".spr":
		a.openSprites()
		a.sprLoad(p, data)
		return
	case ".c64font":
		a.openFontEditor()
		a.fntLoad(p, data)
		return
	}
	if ext == ".c64dp" || isProject(data) {
		if a.loadProject(data, p) {
			a.filePath[a.page] = p
			a.dirty[a.page] = false
			a.sel.state = selNone
			a.updateTitle()
			a.setStatus("Project loaded: " + filepath.Base(p))
			a.addRecent(p)
		}
		return
	}
	if ext == ".art" || ext == ".aas" || ext == ".hpi" || ext == ".dd" || ext == ".ddl" {
		load, kind := c64.LoadART, "Art Studio hires"
		if ext == ".dd" || ext == ".ddl" {
			load, kind = c64.LoadDD, "Doodle"
		}
		pic, err := load(data)
		if err != nil {
			a.host.Info(AppName, err.Error())
			return
		}
		if !a.confirmDiscard() {
			return
		}
		if kind == "Doodle" {
			pic.Border = a.pic.Border
		}
		a.pushUndo(a.pic.Clone())
		a.setFlatPicture(pic)
		a.syncMode()
		a.filePath[a.page] = p
		a.dirty[a.page] = false
		a.sel.state = selNone
		a.updateTitle()
		a.setStatus("Loaded " + kind + " picture: " + filepath.Base(p))
		a.addRecent(p)
		return
	}
	if _, f := c64.FormatByExt(ext); f != nil {
		pic, err := f.Load(data)
		if err != nil {
			a.host.Info(AppName, err.Error())
			return
		}
		if !a.confirmDiscard() {
			return
		}
		if !f.Border {
			pic.Border = a.pic.Border
		}
		a.pushUndo(a.pic.Clone())
		a.setFlatPicture(pic)
		a.syncMode()
		a.filePath[a.page] = p
		msg := "Loaded " + f.Name + " picture: " + filepath.Base(p)
		if f.Save == nil {
			// read only: saving asks for a new file
			a.filePath[a.page] = ""
			msg += " (read only – save as project or another format)"
		}
		a.dirty[a.page] = false
		a.sel.state = selNone
		a.updateTitle()
		a.setStatus(msg)
		a.addRecent(p)
		return
	}
	if ext == ".kla" || ext == ".koa" || ((len(data) == 10003 || len(data) == 10001) && ext != ".png" && ext != ".bmp") {
		pic, err := c64.LoadKLA(data)
		if err != nil {
			a.host.Info(AppName, err.Error())
			return
		}
		if !a.confirmDiscard() {
			return
		}
		pic.Border = a.pic.Border
		a.pushUndo(a.pic.Clone())
		a.setFlatPicture(pic)
		a.filePath[a.page] = p
		a.dirty[a.page] = false
		a.sel.state = selNone
		a.updateTitle()
		a.setStatus("Loaded: " + filepath.Base(p))
		a.addRecent(p)
		return
	}
	img, err := decodeImage(data, p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	a.addRecent(p)
	a.modal = newImportDialog(a, img, filepath.Base(p))
}

func (a *App) loadTemplateDialog() {
	p, ok := a.host.OpenFile("Load template (PNG/BMP)", tplFilters, a.set.LastDir)
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	img, err := decodeImage(data, p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	a.rememberDir(p)
	a.setTemplate(img, filepath.Base(p))
}

func (a *App) setTemplate(img image.Image, name string) {
	a.tpl.src = img
	a.tpl.name = name
	a.tpl.visible = true
	a.tpl.rebuild()
	a.setStatus("Template loaded: " + name + " (T shows/hides it)")
}

func (a *App) clearTemplate() {
	a.tpl.src = nil
	a.tpl.name = ""
	a.tpl.rebuild()
}

// cmdSave speichert im Format der aktuellen Datei (Standard: Koala).
func (a *App) cmdSave() bool {
	a.commitOrCancelForHistory()
	p := a.filePath[a.page]
	if p == "" {
		return a.cmdSaveAs()
	}
	return a.saveTo(p)
}

func (a *App) cmdSaveAs() bool {
	a.commitOrCancelForHistory()
	name := "picture.c64dp"
	if a.filePath[a.page] != "" {
		name = filepath.Base(a.filePath[a.page])
	}
	filters := []Filter{
		{"C64 DPainter project with layers (*.c64dp)", "*.c64dp"},
		{"Koala Painter (*.kla)", "*.kla"},
	}
	if a.hires() {
		filters = []Filter{
			{"C64 DPainter project with layers (*.c64dp)", "*.c64dp"},
			{"Art Studio hires (*.art)", "*.art"},
			{"Doodle (*.dd)", "*.dd"},
		}
	}
	for i := range c64.Formats {
		if f := &c64.Formats[i]; f.Save != nil && f.Hires == a.hires() {
			filters = append(filters, Filter{f.Name + " (*" + f.Exts[0] + ")", "*" + f.Exts[0]})
		}
	}
	filters = append(filters, Filter{"PNG image 320×200 (*.png)", "*.png"}, Filter{"C64 program (*.prg)", "*.prg"})
	if a.hires() {
		if ext := strings.ToLower(filepath.Ext(name)); ext == ".kla" || ext == ".koa" {
			name = trimExt(name) + ".c64dp"
		}
	} else if ext := strings.ToLower(filepath.Ext(name)); ext == ".art" || ext == ".dd" {
		name = trimExt(name) + ".c64dp"
	}
	if _, f := c64.FormatByExt(strings.ToLower(filepath.Ext(name))); f != nil && (f.Save == nil || f.Hires != a.hires()) {
		name = trimExt(name) + ".c64dp"
	}
	p, ok := a.host.SaveFile("Save as", filters, a.set.LastDir, name, "c64dp")
	if !ok {
		return false
	}
	p = FixDoubleExt(p)
	if a.saveTo(p) {
		a.filePath[a.page] = p
		a.updateTitle()
		return true
	}
	return false
}

func (a *App) saveTo(p string) bool {
	p = FixDoubleExt(p)
	ext := strings.ToLower(filepath.Ext(p))
	if ext == ".c64dp" {
		data, err := a.encodeProject()
		if err == nil {
			err = a.host.WriteFile(p, data)
		}
		if err != nil {
			a.host.Info(AppName, "Saving failed:\n"+err.Error())
			return false
		}
		a.dirty[a.page] = false
		a.rememberDir(p)
		a.updateTitle()
		a.setStatus(fmt.Sprintf("Project saved: %s (%d bytes, all layers)", filepath.Base(p), len(data)))
		a.addRecent(p)
		return true
	}
	kind := exportKLA
	switch ext {
	case ".png":
		kind = exportPNG320
	case ".prg":
		kind = exportPRG
	case ".art", ".aas", ".hpi":
		kind = exportART
	case ".dd", ".ddl":
		kind = exportDD
	default:
		if i, f := c64.FormatByExt(ext); f != nil {
			if f.Save == nil {
				a.host.Info(AppName, f.Name+" files can only be read. Choose another format.")
				return false
			}
			if f.Hires != a.hires() {
				mode := "multicolor"
				if f.Hires {
					mode = "hires"
				}
				a.host.Info(AppName, f.Name+" is a "+mode+" format and cannot hold this picture. Choose another format.")
				return false
			}
			kind = exportFmt + i
		}
	}
	if a.hires() && kind == exportKLA {
		a.host.Info(AppName, "A hires picture cannot be saved as Koala (multicolor). Choose .c64dp, .art, .dd, .png or .prg.")
		return false
	}
	if !a.hires() && (kind == exportART || kind == exportDD) {
		a.host.Info(AppName, "A multicolor picture cannot be saved as a hires file. Choose .c64dp, .kla, .png or .prg.")
		return false
	}
	if c64Format(kind) && a.pic.HasFreeLayers() {
		a.later(func() { a.openFreeConvert(p, kind, true) })
		return false
	}
	if !a.writeExport(p, kind) {
		return false
	}
	a.dirty[a.page] = false
	a.rememberDir(p)
	a.updateTitle()
	if a.usesLayers() {
		a.setStatus("Saved " + filepath.Base(p) + " – visible layers merged. Save as .c64dp to keep the layers.")
	}
	if ext == ".kla" || ext == ".koa" || ext == ".c64dp" || kind == exportART || kind == exportDD || kind >= exportFmt {
		a.addRecent(p)
	}
	return true
}

// usesLayers reports whether a plain C64 file would lose anything: more than
// one painted layer, a hidden layer or a template.
func (a *App) usesLayers() bool {
	n := 0
	for l := 0; l < a.pic.LayerCount(); l++ {
		if a.pic.LayerPixels(l) > 0 {
			n++
			if a.pic.Hide[l] {
				return true
			}
		}
	}
	return n > 1 || a.tpl.src != nil
}

// c64Format: a file format with the C64 color rules (free layers must be
// converted first).
func c64Format(kind int) bool {
	return kind == exportKLA || kind == exportPRG || kind == exportART || kind == exportDD || kind == exportRaw || kind == exportACME || kind >= exportFmt
}

func (a *App) writeExport(p string, kind int) bool {
	return a.writeExportOf(a.pic, p, kind)
}

func (a *App) writeExportOf(pic *c64.Picture, p string, kind int) bool {
	p = FixDoubleExt(p)
	var data []byte
	var err error
	switch kind {
	case exportKLA:
		data = pic.SaveKLA()
	case exportPRG:
		if pic.Hires() {
			data = pic.HiresPRG(a.pal)
		} else {
			data = pic.PRG()
		}
	case exportART:
		data = pic.SaveART(a.pal)
	case exportDD:
		data = pic.SaveDD(a.pal)
	case exportRaw:
		return a.writeRaw(pic, p)
	case exportACME:
		return a.writeACME(pic, p)
	case exportPNG320:
		data, err = a.pic.SavePNG(a.pal, c64.PNG320)
	case exportPNG160:
		data, err = a.pic.SavePNG(a.pal, c64.PNG160)
	case exportPNGBorder:
		data, err = a.pic.SavePNG(a.pal, c64.PNGBorder)
	case exportPNG2x, exportPNG4x:
		f := 2
		if kind == exportPNG4x {
			f = 4
		}
		data, err = scaledPNG(a.pic.ToImage(a.pal, c64.PNG320), f)
	default:
		if kind >= exportFmt && kind-exportFmt < len(c64.Formats) {
			data = c64.Formats[kind-exportFmt].Save(pic, a.pal)
		}
	}
	if err == nil {
		err = a.host.WriteFile(p, data)
	}
	if err != nil {
		a.host.Info(AppName, "Saving failed:\n"+err.Error())
		return false
	}
	a.setStatus(fmt.Sprintf("Saved: %s (%d bytes)", filepath.Base(p), len(data)))
	return true
}

func (a *App) cmdExport(kind int) { a.exportWith(kind, false) }

// fileKind: the export writes a picture file that can be loaded again.
func fileKind(kind int) bool {
	return kind == exportKLA || kind == exportART || kind == exportDD || kind >= exportFmt
}

// exportWith asks for a file name and exports; with adopt a picture file
// becomes the file of the page (Ctrl+S saves there).
func (a *App) exportWith(kind int, adopt bool) {
	a.commitOrCancelForHistory()
	base := "picture"
	if a.filePath[a.page] != "" {
		base = trimExt(filepath.Base(a.filePath[a.page]))
	}
	var f []Filter
	var name, ext, title string
	switch kind {
	case exportKLA:
		f, name, ext, title = []Filter{{"Koala Painter (*.kla)", "*.kla"}}, base+".kla", "kla", "Export as Koala"
	case exportPRG:
		f, name, ext, title = []Filter{{"C64 program (*.prg)", "*.prg"}}, base+".prg", "prg", "Export as C64 program"
	case exportPNG320:
		f, name, ext, title = []Filter{{"PNG image (*.png)", "*.png"}}, base+".png", "png", "Export PNG 320×200"
	case exportPNG160:
		f, name, ext, title = []Filter{{"PNG image (*.png)", "*.png"}}, base+"_160.png", "png", "Export PNG 160×200"
	case exportPNGBorder:
		f, name, ext, title = []Filter{{"PNG image (*.png)", "*.png"}}, base+"_border.png", "png", "Export PNG with border"
	case exportPNG2x:
		f, name, ext, title = []Filter{{"PNG image (*.png)", "*.png"}}, base+"_2x.png", "png", "Export PNG 640×400"
	case exportPNG4x:
		f, name, ext, title = []Filter{{"PNG image (*.png)", "*.png"}}, base+"_4x.png", "png", "Export PNG 1280×800"
	case exportART:
		f, name, ext, title = []Filter{{"Art Studio hires (*.art)", "*.art"}}, base+".art", "art", "Export as Art Studio hires"
	case exportDD:
		f, name, ext, title = []Filter{{"Doodle (*.dd)", "*.dd"}}, base+".dd", "dd", "Export as Doodle"
	case exportRaw:
		f, name, ext, title = []Filter{{"ACME source + raw data (*.asm)", "*.asm"}}, base+".asm", "asm", "Export raw data for programmers"
	case exportACME:
		f, name, ext, title = []Filter{{"ACME source (*.asm)", "*.asm"}}, base+".asm", "asm", "Export ACME program + data (.asm, _data.asm, .prg)"
	default:
		if kind >= exportFmt {
			ff := &c64.Formats[kind-exportFmt]
			ext = ff.Exts[0][1:]
			f, name, title = []Filter{fmtFilter(ff)}, base+ff.Exts[0], "Export as "+ff.Name
		}
	}
	p, ok := a.host.SaveFile(title, f, a.set.LastDir, name, ext)
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	if c64Format(kind) && a.pic.HasFreeLayers() {
		a.openFreeConvert(p, kind, false)
		return
	}
	if a.writeExport(p, kind) {
		a.rememberDir(p)
		if fileKind(kind) {
			a.dirty[a.page] = false
			if adopt {
				a.filePath[a.page] = p
				a.addRecent(p)
			}
			a.updateTitle()
		}
	}
}

func (a *App) cmdQuit() {
	if a.CanClose() {
		a.quitting = true
		a.host.Quit()
	}
}

// pngOf ist für Tests: das Bild als PNG.
func (a *App) pngOf() []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, a.pic.ToImage(a.pal, c64.PNG320))
	return buf.Bytes()
}

func baseName(p string) string { return filepath.Base(p) }

// FixDoubleExt removes a doubled file extension ("picture.kla.kla" →
// "picture.kla"), which some system save dialogs produce.
func FixDoubleExt(p string) string {
	for {
		ext := filepath.Ext(p)
		if ext == "" {
			return p
		}
		rest := strings.TrimSuffix(p, ext)
		if !strings.EqualFold(filepath.Ext(rest), ext) {
			return p
		}
		p = rest
	}
}

// scaledPNG enlarges an indexed picture by a whole factor (sharp pixels, for
// showing pictures on the web).
func scaledPNG(src *image.Paletted, f int) ([]byte, error) {
	b := src.Bounds()
	dst := image.NewPaletted(image.Rect(0, 0, b.Dx()*f, b.Dy()*f), src.Palette)
	for y := 0; y < b.Dy()*f; y++ {
		row := dst.Pix[y*dst.Stride:]
		srow := src.Pix[(y/f)*src.Stride:]
		for x := 0; x < b.Dx()*f; x++ {
			row[x] = srow[x/f]
		}
	}
	var buf bytes.Buffer
	err := png.Encode(&buf, dst)
	return buf.Bytes(), err
}
