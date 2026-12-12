package app

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/fli"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
	"c64dpainter/internal/muf"
)

// --- Mufflon: pictures, output files and the command line -----------------------------------

func (e *mufEditor) outName() string {
	if e.outBase != "" {
		return e.outBase
	}
	if e.srcName != "" {
		return fjSafeName(e.srcName)
	}
	return "picture"
}

func (e *mufEditor) outFolder(a *App) string {
	if e.outDir != "" {
		return e.outDir
	}
	if d := a.mufSet().OutDir; d != "" {
		return d
	}
	return a.workDir()
}

// mufRawType: the interlace pictures Mufflon reads itself (-1: none).
func mufRawType(p string) int {
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(p), ".")) {
	case "gun", "ifl", "fun", "fp2":
		return muf.InIFLI
	case "drl":
		return muf.InDRL
	}
	return -1
}

func mufPictureFilters() []Filter {
	pc := []string{}
	for _, x := range fjPicExts {
		pc = append(pc, "*."+x)
	}
	il := []string{"*.gun", "*.ifl", "*.fun", "*.fp2", "*.drl"}
	c := []string{}
	for _, x := range fli.C64Extensions {
		c = append(c, "*."+x)
	}
	return []Filter{
		{Name: "All pictures", Pattern: strings.Join(append(append([]string{}, pc...), c...), ";")},
		{Name: "PC pictures (PNG, JPEG, GIF, BMP)", Pattern: strings.Join(pc, ";")},
		{Name: "Interlace pictures (Gunpaint, Funpaint, Drazlace)", Pattern: strings.Join(il, ";")},
		{Name: "C64 pictures (Koala, FLI, Gunpaint, Drazlace …)", Pattern: strings.Join(c, ";")},
	}
}

func (a *App) mufOpenPicture() {
	e := a.mf
	dir := a.workDir()
	if e.srcPath != "" {
		dir = filepath.Dir(e.srcPath)
	}
	p, ok := a.host.OpenFile("Open picture", mufPictureFilters(), dir)
	if !ok {
		return
	}
	a.mufLoadPicture(p)
}

func (a *App) mufDropped(p string) { a.mufLoadPicture(p) }

// mufLoadPicture: Gunpaint, Funpaint and Drazlace pictures go to Mufflon as they are (its interlace input);
// other C64 pictures are shown with the source palette and converted like a PC picture.
func (a *App) mufLoadPicture(p string) {
	e := a.mf
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, T("Could not read picture: ")+err.Error())
		return
	}
	if rt := mufRawType(p); rt >= 0 {
		pic, _ := fli.ReadC64(p, data)
		if _, err := muf.Convert(data, mufProbe(rt), nil); err != nil {
			a.host.Info(AppName, T("Could not read picture: ")+filepath.Base(p)+": "+err.Error())
			return
		}
		a.rememberDir(p)
		a.mufSetPicture(nil, data, rt, pic, p, filepath.Base(p))
		return
	}
	var src *fli.Source
	if fli.IsC64File(p) {
		pic, err := fli.ReadC64(p, data)
		if err != nil {
			a.host.Info(AppName, T("Could not read picture: ")+err.Error())
			return
		}
		src = &fli.Source{W: fli.W, H: fli.H, Px: pic.Render(muf2fli(muf.Palettes[clampI(e.tab().Src, 0, 4)]))}
	} else {
		img, err := decodeImage(data, p)
		if err != nil {
			a.host.Info(AppName, T("Could not read picture: ")+filepath.Base(p)+": "+err.Error())
			return
		}
		src = fli.SourceFrom(img)
	}
	a.rememberDir(p)
	a.mufSetPicture(src, nil, 0, nil, p, filepath.Base(p))
}

// mufProbe: options that only read an interlace picture (to find broken files at once).
func mufProbe(rt int) muf.Options {
	o := muf.DefaultOptions()
	o.In, o.Out = rt, muf.OutBMP
	return o
}

func (a *App) mufSetPicture(src *fli.Source, raw []byte, rt int, pic *fli.C64Picture, path, name string) {
	e := a.mf
	for _, j := range []*mufJob{e.pjob, e.cjob} {
		if j != nil {
			j.cancel.Store(true)
		}
	}
	e.pjob, e.cjob = nil, nil
	e.src, e.raw, e.rawType, e.rawPic = src, raw, rt, pic
	e.srcPath, e.srcName = path, name
	e.srcVer++
	e.inVer++
	e.fitKey.ver = -1
	e.input = nil
	e.prep, e.res, e.prepKey, e.resKey = nil, nil, mufKey{}, mufKey{}
	e.imgs, e.imgRes = [4][]uint32{}, [4]*muf.Result{}
	e.saveAfter = false
	e.st.Fit = mufDefaultFit()
	e.last = e.st
	e.views[0].fit, e.views[1].fit = true, true
	e.outBase, e.outDir = "", ""
	if path != "" {
		e.outDir = filepath.Dir(path)
	}
	if src != nil {
		a.mufStatus(fmt.Sprintf("Loaded %s (%d×%d)", name, src.W, src.H))
	} else {
		a.mufStatus(T("Loaded ") + name)
	}
}

// mufTakePicture converts the picture of the paint program.
func (a *App) mufTakePicture() {
	img := a.pic.ToImage(a.pal, c64.PNG320)
	name := fjBaseName(a.filePath[a.page])
	if name == "" || name == "." {
		name = "picture"
	}
	a.mufSetPicture(fli.SourceFrom(img), nil, 0, nil, "", name+".png")
}

func (a *App) mufOpenCrop() {
	e := a.mf
	if e.src == nil {
		return
	}
	a.modal = newFJCropDialog(e.src, e.st.Fit, func(f fjFit) { e.st.Fit = f }, nil)
}

func (a *App) mufChooseOutput() {
	e := a.mf
	ext := []string{"nuf", "mui"}[e.st.Tab]
	p, ok := a.host.SaveFile("Output file", []Filter{{Name: strings.ToUpper(ext) + " (*." + ext + ")", Pattern: "*." + ext}}, e.outFolder(a), e.outName()+"."+ext, ext)
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	e.outDir, e.outBase = filepath.Dir(p), fjBaseName(p)
	a.mufSet().OutDir = e.outDir
	a.saveSettings()
}

// mufWriteOutputs: Convert & save – the editor file and, if switched on, the .prg and the ACME source.
func (a *App) mufWriteOutputs() {
	e := a.mf
	r := e.res
	if r == nil {
		return
	}
	dir, base := e.outFolder(a), e.outName()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.host.Info(AppName, T("Writing failed: ")+err.Error())
		return
	}
	var written []string
	write := func(name string, data []byte) bool {
		if err := a.host.WriteFile(filepath.Join(dir, name), data); err != nil {
			a.host.Info(AppName, T("Writing failed: ")+err.Error())
			return false
		}
		written = append(written, name)
		return true
	}
	ext := []string{".nuf", ".mui"}[e.resTab]
	if !write(base+ext, r.File) {
		return
	}
	if e.st.Prg || e.st.Asm {
		prog, err := muf.BuildProgram(r.File, base)
		if err != nil {
			a.host.Info(AppName, T("No program: ")+err.Error())
		} else {
			if e.st.Prg && !write(base+".prg", prog.PRG) {
				return
			}
			if e.st.Asm && !write(base+".asm", []byte(prog.ACME)) {
				return
			}
		}
	}
	a.mufStatus(T("Saved: ") + strings.Join(written, " + ") + "  (" + dir + ")")
}

// mufExport: one kind of file with a save dialog.
func (a *App) mufExport(kind string) {
	e := a.mf
	r := e.res
	if r == nil && kind != "pre" {
		return
	}
	base := e.outName()
	save := func(title, flt, ext, name string) string {
		p, ok := a.host.SaveFile(title, []Filter{{Name: flt, Pattern: "*." + ext}}, e.outFolder(a), name, ext)
		if !ok {
			return ""
		}
		p = FixDoubleExt(p)
		if !strings.EqualFold(filepath.Ext(p), "."+ext) {
			p += "." + ext
		}
		return p
	}
	var p string
	var err error
	switch kind {
	case "file":
		ext := []string{"nuf", "mui"}[e.resTab]
		flt := []string{"NUFLI Editor (*.nuf)", "MUIFLI Editor (*.mui)"}[e.resTab]
		if p = save("Save editor file", flt, ext, base+"."+ext); p != "" {
			err = a.host.WriteFile(p, r.File)
		}
	case "prg", "asm":
		var prog *muf.Program
		if kind == "prg" {
			if p = save("Save C64 program", "C64 program (*.prg)", "prg", base+".prg"); p != "" {
				if prog, err = muf.BuildProgram(r.File, fjBaseName(p)); err == nil {
					err = a.host.WriteFile(p, prog.PRG)
				}
			}
		} else if p = save("Save ACME source", "ACME source (*.asm)", "asm", base+".asm"); p != "" {
			if prog, err = muf.BuildProgram(r.File, fjBaseName(p)); err == nil {
				err = a.host.WriteFile(p, []byte(prog.ACME))
			}
		}
	default:
		var px []byte
		switch kind {
		case "result":
			px = r.Rendered
		case "error":
			px = r.ErrorMap
		case "flicker":
			px = r.FlickMap
		default:
			if e.prep != nil {
				px = make([]byte, len(e.prep)*3)
				for i, c := range e.prep {
					px[i*3], px[i*3+1], px[i*3+2] = byte(c>>16), byte(c>>8), byte(c)
				}
			}
		}
		if px == nil {
			return
		}
		name := map[string]string{"result": "result", "error": "errormap", "flicker": "flickermap", "pre": "pre-convert"}[kind]
		if p = save("Save PNG", "PNG (*.png)", "png", base+"_"+name+".png"); p != "" {
			var b []byte
			if b, err = fjPNG(mufRGB(px)); err == nil {
				err = a.host.WriteFile(p, b)
			}
		}
	}
	if err != nil {
		a.host.Info(AppName, T("Writing failed: ")+err.Error())
		return
	}
	if p != "" {
		a.mufStatus(T("Saved: ") + filepath.Base(p))
	}
}

// --- command line dialog --------------------------------------------------------------------

type mufCmdDialog struct{ text string }

func (a *App) mufShowCmdLine() {
	e := a.mf
	in := "picture.png"
	if e.srcName != "" {
		in = e.srcName
	}
	if strings.ContainsRune(in, ' ') {
		in = `"` + in + `"`
	}
	out := e.outName() + []string{".nuf", ".mui"}[e.st.Tab]
	if strings.ContainsRune(out, ' ') {
		out = `"` + out + `"`
	}
	a.modal = &mufCmdDialog{text: "c64dpainter --mufflon " + e.cmdLine() + " " + in + " -o " + out}
}

func (d *mufCmdDialog) Title() string          { return "Command line" }
func (d *mufCmdDialog) Size(a *App) (int, int) { return 640, 330 }
func (d *mufCmdDialog) Draw(a *App, r gfx.Rect) {
	m := a.img
	th := a.th
	y := r.Y + 4
	for _, ln := range wrapText(font.UI, T("The same conversion on the command line (the options are those of the original mufflon3; it also writes the .prg, the .asm and the result, error and flicker maps):"), r.W-10) {
		m.Text(font.UI, r.X+5, y, ln, th.Text)
		y += font.UI.Height + 2
	}
	y += 6
	box := gfx.Rect{X: r.X, Y: y, W: r.W, H: r.Bottom() - 40 - y}
	m.Fill(box, th.Bg)
	m.Frame(box, th.Border)
	yy := box.Y + 6
	for _, ln := range wrapText(font.Mono, d.text, box.W-12) {
		m.Text(font.Mono, box.X+6, yy, ln, th.Text)
		yy += font.Mono.Height + 2
	}
	by := r.Bottom() - 28
	if a.ui.Button("mfc_save", gfx.Rect{X: r.X, Y: by, W: 200, H: 28}, "Save as text file …") {
		text := d.text
		a.later(func() {
			p, ok := a.host.SaveFile("Save command line", []Filter{{Name: "Text (*.txt)", Pattern: "*.txt"}}, a.mf.outFolder(a), a.mf.outName()+"_mufflon.txt", "txt")
			if ok {
				if err := a.host.WriteFile(FixDoubleExt(p), []byte(text+"\n")); err != nil {
					a.host.Info(AppName, T("Writing failed: ")+err.Error())
				}
			}
		})
	}
	if a.ui.ButtonEx("mfc_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "Close", true, true) {
		a.closeModal(false)
	}
}

// --- command line ---------------------------------------------------------------------------

const mufUsage = `Mufflon 3.0 (altered version in C64 DPainter) - NUFLI/MUIFLI converter for the Commodore 64
by Bitbreaker, Crossbow, DeeKay, enthusi, Mr.SID, A Life in Hell and daddlerTL

Usage: c64dpainter --mufflon [options] <input> -o <output>

The options are those of the original mufflon3:
  --otype nufli|muifli|bmp      output type (default: nufli)
  --itype bmp|ifli|drl          input: a picture (any PC picture, stretched to 320x200 with
                                nearest neighbour), Gunpaint/Funpaint (ifli) or Drazlace (drl)
  --imode rastered|blended      how interlace input is mixed (default: rastered)
  --src-palette NAME            pepto, deekay, palette, colodore, custom (default: palette)
  --dest-palette NAME
  --solid                       only solid colours (NUFLI)
  -p                            prepare: fit the picture to C64 colours
  --dither  --lumaramp          (with -p)
  --prep_mode rgb|yuv|hsl       (with -p)
  --weight_y N --weight_u N --weight_v N   YUV weights 0..1
  --contrast N --brightness N   -1..1
  --gamma N                     0..5 (1 = unchanged)
  --saturation N                0..2 (1 = unchanged)
  --flibug                      NUFLI: render the FLI bug area
  --multipass                   NUFLI: FLI bug with multiple passes (slow)
  --block-sprite-col N          NUFLI: don't use colour N for sprites
  --deblock                     NUFLI: deblock (very slow)
  --bugcol N                    MUIFLI: FLI bug colour
  --2ink --2paper --2sprite     MUIFLI: frame-individual colours
  --anything-goes               MUIFLI: all three
  -d                            MUIFLI: deflicker
  -b                            MUIFLI: brute force sprite colours
Additional options of C64 DPainter:
  --no-prg                      do not write the runnable .prg
  --no-asm                      do not write the ACME source (.asm)
  --no-maps                     do not write <output>_result/_errormap/_flickermap.bmp

Mufflon (c) 2008-2014 Crest & Metalvotze, GUI (c) 2010 Martin Wendt, v3.0 (c) 2023 daddlerTL. Free to use.
`

// MufflonCLI is the command line of Mufflon: c64dpainter --mufflon [options] <input> -o <output>.
func MufflonCLI(args []string, out io.Writer) int {
	if err := mufCLI(args, out); err != nil {
		fmt.Fprintln(out, "Error:", err)
		return 1
	}
	return 0
}

func mufCLI(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(out, mufUsage)
		return nil
	}
	prg, asm, maps := true, true, true
	var pre []string
	output := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--no-prg":
			prg = false
		case "--no-asm":
			asm = false
		case "--no-maps":
			maps = false
		case "-o":
			if i+1 >= len(args) {
				return fmt.Errorf("no output file given")
			}
			i++
			output = args[i]
		default:
			pre = append(pre, args[i])
		}
	}
	o, rest, err := muf.ParseArgs(pre)
	if err != nil {
		return err
	}
	if len(rest) != 1 {
		return fmt.Errorf("one input file needed (see --help)")
	}
	input := rest[0]
	data, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	if output == "" {
		output = strings.TrimSuffix(input, filepath.Ext(input)) + []string{".bmp", ".nuf", ".mui"}[o.Out]
	}
	in := data
	if o.In == muf.InRGB {
		img, err := decodeImage(data, input)
		if err != nil {
			return err
		}
		px := fli.FitPicture(fli.SourceFrom(img), mufDefaultFit().settings())
		in = make([]byte, 320*200*3)
		for i, c := range px {
			in[i*3], in[i*3+1], in[i*3+2] = byte(c>>16), byte(c>>8), byte(c)
		}
	}
	start := time.Now()
	last := -1
	r, err := muf.Convert(in, o, func(p int) bool {
		if p/10 != last {
			last = p / 10
			fmt.Fprintf(out, "\r%3d %%", p)
		}
		return false
	})
	fmt.Fprint(out, "\r       \r")
	if err != nil {
		return err
	}
	base := strings.TrimSuffix(output, filepath.Ext(output))
	write := func(p string, b []byte) error {
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
		fmt.Fprintln(out, "written:", p)
		return nil
	}
	if o.Out == muf.OutBMP {
		return write(output, mufBMP(r.Prepared, 320, 200))
	}
	if err := write(output, r.File); err != nil {
		return err
	}
	if prg || asm {
		prog, err := muf.BuildProgram(r.File, filepath.Base(base))
		if err != nil {
			return err
		}
		if prg {
			if err := write(base+".prg", prog.PRG); err != nil {
				return err
			}
		}
		if asm {
			if err := write(base+".asm", []byte(prog.ACME)); err != nil {
				return err
			}
		}
	}
	if maps {
		if err := write(base+"_result.bmp", mufBMP(r.Rendered, 320, 200)); err != nil {
			return err
		}
		if err := write(base+"_errormap.bmp", mufBMP(r.ErrorMap, 320, 200)); err != nil {
			return err
		}
		if r.FlickMap != nil {
			if err := write(base+"_flickermap.bmp", mufBMP(r.FlickMap, 320, 200)); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(out, "overall error: %.2f %%, erroneous pixels: %d, %.1f s\n", r.ErrorPct, r.ErrPixels, time.Since(start).Seconds())
	fmt.Fprintln(out, "itsdone")
	return nil
}

// mufBMP: a 24 bit BMP of 320×200 RGB pixels, as mufflon3 writes it.
func mufBMP(rgb []byte, w, h int) []byte {
	row := (w*3 + 3) &^ 3
	size := 54 + row*h
	b := make([]byte, size)
	b[0], b[1] = 'B', 'M'
	binary.LittleEndian.PutUint32(b[2:], uint32(size))
	binary.LittleEndian.PutUint32(b[10:], 54)
	binary.LittleEndian.PutUint32(b[14:], 40)
	binary.LittleEndian.PutUint32(b[18:], uint32(w))
	binary.LittleEndian.PutUint32(b[22:], uint32(h))
	binary.LittleEndian.PutUint16(b[26:], 1)
	binary.LittleEndian.PutUint16(b[28:], 24)
	binary.LittleEndian.PutUint32(b[34:], uint32(row*h))
	for y := 0; y < h; y++ {
		d := b[54+(h-1-y)*row:]
		for x := 0; x < w; x++ {
			s := rgb[(y*w+x)*3:]
			d[x*3], d[x*3+1], d[x*3+2] = s[2], s[1], s[0]
		}
	}
	return b
}
