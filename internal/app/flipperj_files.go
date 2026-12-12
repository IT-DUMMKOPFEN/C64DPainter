package app

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/fli"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- FlipperJ: pictures, output files and projects ------------------------------------------

func fjBaseName(p string) string {
	b := filepath.Base(p)
	return strings.TrimSuffix(b, filepath.Ext(b))
}

// fjSafeName: a file name without extension and without characters that are not allowed.
func fjSafeName(name string) string {
	n := strings.TrimSuffix(name, filepath.Ext(name))
	n = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) || r < 32 {
			return '_'
		}
		return r
	}, n)
	n = strings.TrimSpace(n)
	if n == "" {
		return "project"
	}
	return n
}

func (e *fjEditor) outName() string {
	if e.outBase != "" {
		return e.outBase
	}
	if e.srcName != "" {
		return fjSafeName(e.srcName)
	}
	return "picture"
}

func (e *fjEditor) outFolder(a *App) string {
	if e.outDir != "" {
		return e.outDir
	}
	return a.workDir()
}

var fjPicExts = []string{"png", "jpg", "jpeg", "gif", "bmp"}

func fjPictureFilters() []Filter {
	all, c := []string{}, []string{}
	for _, x := range fjPicExts {
		all = append(all, "*."+x)
	}
	for _, x := range fli.C64Extensions {
		c = append(c, "*."+x)
	}
	return []Filter{
		{Name: "All pictures", Pattern: strings.Join(append(append([]string{}, all...), c...), ";")},
		{Name: "PC pictures (PNG, JPEG, GIF, BMP)", Pattern: strings.Join(all, ";")},
		{Name: "C64 pictures (Koala, FLI, Gunpaint, Drazlace …)", Pattern: strings.Join(c, ";")},
	}
}

// fjConfirmDiscard asks before unsaved changes of the project are lost.
func (a *App) fjConfirmDiscard() bool {
	e := a.fj
	if !e.dirty() {
		return true
	}
	name := T("Untitled")
	if e.projFile != "" {
		name = fjBaseName(e.projFile)
	}
	switch a.host.Ask(AppName, T(fmt.Sprintf("The FlipperJ project “%s” has unsaved changes.\n\nSave them first?", name))) {
	case 0:
		return a.fjSaveProject(false)
	case 1:
		return true
	}
	return false
}

func (a *App) fjOpenPicture() {
	if !a.fjConfirmDiscard() {
		return
	}
	dir := a.workDir()
	if a.fj.srcPath != "" {
		dir = filepath.Dir(a.fj.srcPath)
	}
	p, ok := a.host.OpenFile("Open picture", fjPictureFilters(), dir)
	if !ok {
		return
	}
	a.fjLoadPicture(p, nil, true)
}

// fjDropped: a file dropped onto the FlipperJ window.
func (a *App) fjDropped(p string) {
	if strings.EqualFold(filepath.Ext(p), ".flipperj") {
		a.fjOpenProjectPath(p)
		return
	}
	if a.fjConfirmDiscard() {
		a.fjLoadPicture(p, nil, true)
	}
}

// fjReadPicture reads a PC or C64 picture.
func (a *App) fjReadPicture(p string, data []byte) (*fli.Source, *fli.C64Picture, error) {
	if fli.IsC64File(p) {
		pic, err := fli.ReadC64(p, data)
		if err != nil {
			return nil, nil, err
		}
		return &fli.Source{W: fli.W, H: fli.H, Px: pic.Render(a.fj.srcPal())}, pic, nil
	}
	img, err := decodeImage(data, p)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %v", filepath.Base(p), err)
	}
	return fli.SourceFrom(img), nil, nil
}

// fjLoadPicture loads a picture. Pictures that are not C64-sized open the
// crop & scale tool first unless the frame is given (project); cancelling
// keeps the previous picture. newProject: the picture starts a new project.
func (a *App) fjLoadPicture(p string, frame *fjFit, newProject bool) bool {
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, T("Could not read picture: ")+err.Error())
		return false
	}
	src, pic, err := a.fjReadPicture(p, data)
	if err != nil {
		a.host.Info(AppName, T("Could not read picture: ")+err.Error())
		return false
	}
	a.rememberDir(p)
	take := func(fit fjFit) {
		a.fjSetPicture(src, pic, p, filepath.Base(p), data, fit, newProject)
	}
	switch {
	case frame != nil:
		take(*frame)
	case fli.IsNativeSize(src.W, src.H):
		take(fjFitFrom(fli.DefaultFit()))
	default:
		a.modal = newFJCropDialog(src, fjFitFrom(fli.DefaultFit()), take, func() { a.fjStatus("Loading cancelled – previous picture kept") })
	}
	return true
}

func (a *App) fjSetPicture(src *fli.Source, pic *fli.C64Picture, path, name string, data []byte, fit fjFit, newProject bool) {
	e := a.fj
	if e.reframe {
		a.fjEndReframe(false)
	}
	if e.job != nil {
		e.job.cancel.Store(true)
		e.job = nil
	}
	e.src, e.c64pic, e.srcPath, e.srcName, e.srcData = src, pic, path, name, data
	e.c64Pal = e.st.Src
	e.srcVer++
	e.st.Fit = fit
	e.res, e.prog, e.progErr = nil, nil, nil
	e.saveAfter, e.exportDir = false, ""
	e.views[0].fit, e.views[1].fit = true, true
	e.undo, e.redo = nil, nil
	e.last = e.st
	if newProject {
		e.projFile = ""
		e.savedPic = -1
		e.outBase = ""
		set := a.fjSet()
		e.outDir = ""
		if path != "" && (set.OutNextToPic || set.OutDir == "") {
			e.outDir = filepath.Dir(path)
		} else if set.OutDir != "" {
			e.outDir = set.OutDir
		}
	}
	a.fjStatus(fmt.Sprintf("Loaded %s (%d×%d)", name, src.W, src.H))
}

// fjTakePicture converts the picture of the paint program.
func (a *App) fjTakePicture() {
	if !a.fjConfirmDiscard() {
		return
	}
	img := a.pic.ToImage(a.pal, c64.PNG320)
	name := fjBaseName(a.filePath[a.page])
	if name == "" || name == "." {
		name = "picture"
	}
	a.fjSetPicture(fli.SourceFrom(img), nil, "", name+".png", nil, fjFitFrom(fli.DefaultFit()), true)
}

func (a *App) fjOpenCrop() {
	e := a.fj
	if e.src == nil {
		return
	}
	if e.reframe {
		a.fjEndReframe(false)
	}
	a.modal = newFJCropDialog(e.src, e.st.Fit, func(f fjFit) { e.st.Fit = f }, nil)
}

func (a *App) fjChooseOutput() {
	e := a.fj
	p, ok := a.host.SaveFile("Output file", []Filter{{Name: "C64 program (*.prg)", Pattern: "*.prg"}}, e.outFolder(a), e.outName()+".prg", "prg")
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	e.outDir, e.outBase = filepath.Dir(p), fjBaseName(p)
	set := a.fjSet()
	set.OutDir = e.outDir
	a.saveSettings()
}

// --- writing --------------------------------------------------------------------------------

func fjPNG(px []uint32) ([]byte, error) {
	var buf bytes.Buffer
	err := png.Encode(&buf, fli.RGBImage(px, fli.W, fli.H))
	return buf.Bytes(), err
}

// fjWriteOutputs: Convert & save – the switched-on files next to each other.
func (a *App) fjWriteOutputs(after bool) {
	e := a.fj
	r := e.res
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
	s := e.st
	if r.Mode.HasPRG() && (s.WritePrg || s.WriteAsm) {
		prog, err := fli.BuildProgram(r, base)
		if err != nil {
			a.host.Info(AppName, T("No program: ")+err.Error())
		} else {
			if s.WritePrg && !write(base+".prg", prog.PRG) {
				return
			}
			if s.WriteAsm && !write(base+".asm", []byte(prog.ACME)) {
				return
			}
		}
	}
	if r.Mode.Underlay() || s.WriteRaw {
		files := fli.RawFiles(r)
		for _, f := range files {
			if !write(base+f.Suffix, f.Data) {
				return
			}
		}
		if !r.Mode.Underlay() {
			written = written[:len(written)-len(files)]
			written = append(written, T(fmt.Sprintf("%d raw files", len(files))))
		}
	}
	msg := ""
	if after {
		msg = T(fmt.Sprintf("Converted in %.1f s, mean error %.1f", e.resSecs, e.resMean)) + " – "
	}
	if len(written) == 0 {
		a.fjStatus(msg + T("Nothing to write (all outputs are switched off)"))
		return
	}
	a.fjStatus(msg + T("Saved: ") + strings.Join(written, " + ") + "  (" + dir + ")")
}

// fjWriteExport: all results into the export folder of a project.
func (a *App) fjWriteExport(dir string) {
	e := a.fj
	r := e.res
	base := filepath.Base(filepath.Dir(dir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.host.Info(AppName, T("Writing failed: ")+err.Error())
		return
	}
	var err error
	put := func(name string, data []byte) {
		if err == nil {
			err = a.host.WriteFile(filepath.Join(dir, name), data)
		}
	}
	if r.Mode.HasPRG() {
		if prog, perr := fli.BuildProgram(r, base); perr == nil {
			put(base+".prg", prog.PRG)
			put(base+".asm", []byte(prog.ACME))
		}
	}
	for _, f := range fli.RawFiles(r) {
		put(base+f.Suffix, f.Data)
	}
	if b, perr := fjPNG(r.Perceived(e.dstPal())); perr == nil {
		put(base+".png", b)
	}
	if err != nil {
		a.host.Info(AppName, T("Writing failed: ")+err.Error())
	}
}

// fjExport: one kind of file with a save dialog.
func (a *App) fjExport(kind string) {
	e := a.fj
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
	case "prg", "asm":
		var prog *fli.Program
		if prog, err = fli.BuildProgram(r, base); err != nil {
			break
		}
		if kind == "prg" {
			if p = save("Save C64 program", "C64 program (*.prg)", "prg", base+".prg"); p != "" {
				if prog, err = fli.BuildProgram(r, fjBaseName(p)); err == nil {
					err = a.host.WriteFile(p, prog.PRG)
				}
			}
		} else if p = save("Save ACME source", "ACME source (*.asm)", "asm", base+".asm"); p != "" {
			if prog, err = fli.BuildProgram(r, fjBaseName(p)); err == nil {
				err = a.host.WriteFile(p, []byte(prog.ACME))
			}
		}
	case "raw":
		ext := r.Mode.RawExtension()
		if p = save("Save raw data", strings.ToUpper(ext)+" (*."+ext+")", ext, base+"."+ext); p != "" {
			b := strings.TrimSuffix(p, filepath.Ext(p))
			for _, f := range fli.RawFiles(r) {
				if err = a.host.WriteFile(b+f.Suffix, f.Data); err != nil {
					break
				}
			}
		}
	case "png", "err", "pre":
		name := map[string]string{"png": "result.png", "err": "errormap.png", "pre": "pre-convert.png"}[kind]
		if p = save("Save PNG", "PNG (*.png)", "png", base+"_"+name); p != "" {
			var px []uint32
			switch kind {
			case "png":
				px = r.Perceived(e.dstPal())
			case "err":
				px = r.ErrorMap(e.srcPal())
			default:
				px = fli.FloatToRGB(e.target)
			}
			var b []byte
			if b, err = fjPNG(px); err == nil {
				err = a.host.WriteFile(p, b)
			}
		}
	}
	if err != nil {
		a.host.Info(AppName, T("Writing failed: ")+err.Error())
		return
	}
	if p != "" {
		a.fjStatus(T("Saved: ") + filepath.Base(p))
	}
}

// fjTestPicture writes the FLI test picture, its ACME source and how the screen must look.
func (a *App) fjTestPicture() {
	e := a.fj
	p, ok := a.host.SaveFile("Save FLI test picture", []Filter{{Name: "C64 program (*.prg)", Pattern: "*.prg"}}, e.outFolder(a), "fli-test.prg", "prg")
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	r := fli.TestPicture()
	base := strings.TrimSuffix(p, filepath.Ext(p))
	prog, err := fli.BuildProgram(r, fjBaseName(p))
	if err == nil {
		err = a.host.WriteFile(p, prog.PRG)
	}
	if err == nil {
		err = a.host.WriteFile(base+".asm", []byte(prog.ACME))
	}
	var b []byte
	if err == nil {
		b, err = fjPNG(r.Perceived(e.srcPal()))
	}
	if err == nil {
		err = a.host.WriteFile(base+"_expected.png", b)
	}
	if err != nil {
		a.host.Info(AppName, T("Writing failed: ")+err.Error())
		return
	}
	a.fjStatus(fmt.Sprintf("Test picture written: %s – compare the screen in VICE with %s", filepath.Base(p), filepath.Base(base)+"_expected.png"))
}

// --- projects (.flipperj, compatible with FlipperJ) --------------------------------------

func (a *App) fjProjectsDir() string {
	if d := a.fjSet().ProjectDir; d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	docs := filepath.Join(home, "Documents")
	if st, err := os.Stat(docs); err != nil || !st.IsDir() {
		docs = home
	}
	return filepath.Join(docs, "FlipperJ", "Projects")
}

func (a *App) fjNewProject() {
	e := a.fj
	if !a.fjConfirmDiscard() {
		return
	}
	if e.job != nil {
		e.job.cancel.Store(true)
	}
	pals := e.pals
	n := newFJEditor(a.fjSet())
	n.pals, n.open = pals, true
	a.fj = n
	a.fjStatus("New project")
}

func (a *App) fjShowFolder() {
	e := a.fj
	if e.projFile != "" {
		a.host.Info(AppName, T("The project folder:")+"\n"+filepath.Dir(e.projFile))
	}
}

// fjSaveProject: a new project gets a folder named after the picture in the projects folder.
func (a *App) fjSaveProject(as bool) bool {
	e := a.fj
	if e.src == nil {
		return false
	}
	var dir string
	switch {
	case as:
		start := a.fjProjectsDir()
		_ = os.MkdirAll(start, 0o755)
		name := fjSafeName(e.srcName)
		if e.projFile != "" {
			name = fjBaseName(e.projFile)
		}
		p, ok := a.host.SaveFile("Save project as", []Filter{{Name: "FlipperJ project (*.flipperj)", Pattern: "*.flipperj"}}, start, name+".flipperj", "flipperj")
		if !ok {
			return false
		}
		p = FixDoubleExt(p)
		n := fjSafeName(filepath.Base(p))
		dir = filepath.Join(filepath.Dir(p), n)
		if filepath.Base(filepath.Dir(p)) == n {
			dir = filepath.Dir(p)
		}
	case e.projFile != "":
		dir = filepath.Dir(e.projFile)
	default:
		parent := a.fjProjectsDir()
		name := fjSafeName(e.srcName)
		dir = filepath.Join(parent, name)
		for i := 2; ; i++ {
			if _, err := os.Stat(dir); err != nil {
				break
			}
			dir = filepath.Join(parent, fmt.Sprintf("%s (%d)", name, i))
		}
	}
	if err := a.fjSaveTo(dir); err != nil {
		a.host.Info(AppName, T("The project could not be saved: ")+err.Error())
		return false
	}
	return true
}

func fjExisting(parent string, names ...string) string {
	for _, n := range names {
		if st, err := os.Stat(filepath.Join(parent, n)); err == nil && st.IsDir() {
			return filepath.Join(parent, n)
		}
	}
	return filepath.Join(parent, names[0])
}

func (a *App) fjSaveTo(dir string) error {
	e := a.fj
	imp := fjExisting(dir, "import", "Import")
	if err := os.MkdirAll(imp, 0o755); err != nil {
		return err
	}
	// the picture
	name := e.srcName
	data := e.srcData
	if data == nil {
		b, err := fjPNG(e.src.Px)
		if e.src.W != fli.W || e.src.H != fli.H {
			var buf bytes.Buffer
			img := image.NewRGBA(image.Rect(0, 0, e.src.W, e.src.H))
			for i, c := range e.src.Px {
				img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = uint8(c>>16), uint8(c>>8), uint8(c), 255
			}
			err = png.Encode(&buf, img)
			b = buf.Bytes()
		}
		if err != nil {
			return err
		}
		data = b
	}
	cp := filepath.Join(imp, name)
	if abs1, _ := filepath.Abs(e.srcPath); abs1 != cp || e.srcPath == "" {
		if err := a.host.WriteFile(cp, data); err != nil {
			return err
		}
	}
	p := a.fjProjectValues()
	p["picture"] = filepath.Base(imp) + "/" + name
	f := filepath.Join(dir, filepath.Base(dir)+".flipperj")
	if err := a.host.WriteFile(f, fjWriteProperties(p, "FlipperJ project")); err != nil {
		return err
	}
	e.srcPath, e.srcData = cp, data
	e.projFile = f
	e.saved, e.savedPic = e.st, e.srcVer
	a.fjAddRecent(f)
	exp := fjExisting(dir, "export", "Export")
	e.outDir, e.outBase = exp, filepath.Base(dir)
	if e.upToDate() && e.job == nil {
		a.fjWriteExport(exp)
	} else {
		e.exportDir = exp
	}
	a.fjStatus(T("Project saved: ") + f)
	return nil
}

func (a *App) fjAddRecent(f string) {
	set := a.fjSet()
	list := []string{f}
	for _, r := range set.Recent {
		if r != f && len(list) < 10 {
			list = append(list, r)
		}
	}
	set.Recent = list
	a.saveSettings()
}

func (a *App) fjRemoveRecent(f string) {
	set := a.fjSet()
	var list []string
	for _, r := range set.Recent {
		if r != f {
			list = append(list, r)
		}
	}
	set.Recent = list
	a.saveSettings()
}

func (a *App) fjOpenProject() {
	if !a.fjConfirmDiscard() {
		return
	}
	dir := a.fjProjectsDir()
	p, ok := a.host.OpenFile("Open project", []Filter{{Name: "FlipperJ project (*.flipperj)", Pattern: "*.flipperj"}}, dir)
	if ok {
		a.fjLoadProject(p)
	}
}

func (a *App) fjOpenProjectPath(p string) {
	if a.fjConfirmDiscard() {
		a.fjLoadProject(p)
	}
}

func (a *App) fjLoadProject(f string) {
	e := a.fj
	data, err := a.host.ReadFile(f)
	if err == nil {
		props := fjReadProperties(data)
		pic := props["picture"]
		if pic == "" {
			err = fmt.Errorf("%s", T("The project has no picture."))
		} else {
			pp := filepath.Join(filepath.Dir(f), filepath.FromSlash(pic))
			st := a.fjDecodeProject(props)
			e.st.Src = st.Src // C64 pictures are drawn with it
			if _, err = os.Stat(pp); err == nil && a.fjLoadPicture(pp, &st.Fit, true) {
				e = a.fj
				e.st = st
				e.last, e.saved, e.savedPic = st, st, e.srcVer
				e.projFile = f
				dir := filepath.Dir(f)
				e.outDir, e.outBase = fjExisting(dir, "export", "Export"), filepath.Base(dir)
				a.fjAddRecent(f)
				a.fjStatus(T("Project opened: ") + f)
				return
			} else if err == nil {
				return
			} else {
				err = fmt.Errorf("%s", T(fmt.Sprintf("The picture of the project is missing: %s", pp)))
			}
		}
	}
	a.fjRemoveRecent(f)
	a.host.Info(AppName, T("The project could not be opened: ")+err.Error())
}

var fjJavaDither = []string{"NONE", "FLOYD_STEINBERG", "ATKINSON", "JARVIS", "STUCKI", "SIERRA_LITE", "BAYER2", "BAYER4", "BAYER8"}
var fjJavaScale = []string{"STRETCH", "FIT", "FILL", "NONE"}
var fjJavaFilter = []string{"NEAREST", "BILINEAR", "BICUBIC", "AREA"}
var fjJavaAspect = []string{"PAL", "SQUARE", "NTSC", "FREE"}

func fjPalString(p *fli.Palette) string {
	var b strings.Builder
	b.WriteString(p.Name + "|")
	for i := 0; i < 16; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%06X", p.RGB[i])
	}
	return b.String()
}

// fjProjectValues: the settings with the keys of FlipperJ.
func (a *App) fjProjectValues() map[string]string {
	e := a.fj
	s := e.st
	b := strconv.FormatBool
	i := strconv.Itoa
	space := map[fli.Space]string{fli.RGB: "rgb", fli.YUV: "yuv", fli.HSL: "hsl"}[s.Space]
	f := s.Fit
	crop := ""
	if f.HasCrop {
		crop = fmt.Sprintf("%d,%d,%d,%d", f.Crop.X, f.Crop.Y, f.Crop.W, f.Crop.H)
	}
	return map[string]string{
		"app":            "FlipperJ",
		"undo.mode":      s.Mode.String(),
		"src.title":      fjPalString(e.srcPal()),
		"src.matchIn":    space,
		"src.prepare":    b(s.Prepare),
		"src.luma":       b(s.Luma),
		"src.weightU":    i(s.WU),
		"src.weightV":    i(s.WV),
		"src.contrast":   i(s.Contrast),
		"src.brightness": i(s.Brightness),
		"src.gamma":      i(s.Gamma),
		"src.saturation": i(s.Saturation),
		"dit.dither":     fjJavaDither[s.Dither],
		"dit.strength":   i(s.Strength),
		"dit.bleeding":   b(s.Bleeding),
		"dit.serpentine": b(s.Serpentine),
		"dit.passes":     i(s.Passes),
		"dit.background": i(s.BG + 1),
		"dst.title":      fjPalString(e.dstPal()),
		"dst.renderBug":  b(s.RenderBug),
		"dst.palAspect":  b(s.PalAspect),
		"file.writePrg":  b(s.WritePrg),
		"file.writeRaw":  b(s.WriteRaw),
		"file.writeAsm":  b(s.WriteAsm),
		"menu.file.crop": fmt.Sprintf("%s;%s;%s;%s;%06X", crop, fjJavaScale[f.Mode], fjJavaFilter[f.Filter], fjJavaAspect[f.Aspect], f.Fill&0xFFFFFF),
	}
}

func fjIndex(list []string, v string) int {
	for i, s := range list {
		if s == strings.TrimSpace(v) {
			return i
		}
	}
	return -1
}

// fjPalFrom: a palette from "name|RRGGBB,…" (a known one with the same colors, or a new one).
func (e *fjEditor) fjPalFrom(t string) int {
	parts := strings.SplitN(t, "|", 2)
	if len(parts) != 2 {
		return -1
	}
	hex := strings.Split(parts[1], ",")
	if len(hex) < 16 {
		return -1
	}
	var p fli.Palette
	p.Name = parts[0]
	for i := 0; i < 16; i++ {
		v, err := strconv.ParseUint(strings.TrimSpace(hex[i]), 16, 32)
		if err != nil {
			return -1
		}
		p.RGB[i] = int(v)
	}
	for i, q := range e.pals {
		if q.Name == p.Name && q.RGB == p.RGB {
			return i
		}
	}
	e.pals = append(e.pals, &p)
	return len(e.pals) - 1
}

// fjDecodeProject: missing or broken entries keep the current value.
func (a *App) fjDecodeProject(p map[string]string) fjState {
	e := a.fj
	s := e.st
	intv := func(k string, v *int) {
		if n, err := strconv.Atoi(strings.TrimSpace(p[k])); err == nil {
			*v = n
		}
	}
	boolv := func(k string, v *bool) {
		if t, ok := p[k]; ok {
			*v = strings.EqualFold(strings.TrimSpace(t), "true")
		}
	}
	if i := fjIndex(fli.ModeNames, p["undo.mode"]); i >= 0 {
		s.Mode = fli.Mode(i)
	}
	if i := e.fjPalFrom(p["src.title"]); i >= 0 {
		s.Src = i
	}
	switch strings.TrimSpace(p["src.matchIn"]) {
	case "rgb":
		s.Space = fli.RGB
	case "hsl":
		s.Space = fli.HSL
	case "yuv":
		s.Space = fli.YUV
	}
	boolv("src.prepare", &s.Prepare)
	boolv("src.luma", &s.Luma)
	intv("src.weightU", &s.WU)
	intv("src.weightV", &s.WV)
	intv("src.contrast", &s.Contrast)
	intv("src.brightness", &s.Brightness)
	intv("src.gamma", &s.Gamma)
	intv("src.saturation", &s.Saturation)
	if i := fjIndex(fjJavaDither, p["dit.dither"]); i >= 0 {
		s.Dither = fli.Dither(i)
	}
	intv("dit.strength", &s.Strength)
	boolv("dit.bleeding", &s.Bleeding)
	boolv("dit.serpentine", &s.Serpentine)
	intv("dit.passes", &s.Passes)
	bg := s.BG + 1
	intv("dit.background", &bg)
	s.BG = clampI(bg, 0, 16) - 1
	if i := e.fjPalFrom(p["dst.title"]); i >= 0 {
		s.Dst = i
	}
	boolv("dst.renderBug", &s.RenderBug)
	boolv("dst.palAspect", &s.PalAspect)
	boolv("file.writePrg", &s.WritePrg)
	boolv("file.writeRaw", &s.WriteRaw)
	boolv("file.writeAsm", &s.WriteAsm)
	if t, ok := p["menu.file.crop"]; ok {
		f := strings.Split(t, ";")
		if len(f) == 5 {
			fit := s.Fit
			okAll := true
			fit.HasCrop = false
			if c := strings.TrimSpace(f[0]); c != "" {
				var v [4]int
				parts := strings.Split(c, ",")
				if len(parts) != 4 {
					okAll = false
				}
				for i := 0; i < 4 && okAll; i++ {
					n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
					okAll = okAll && err == nil
					v[i] = n
				}
				fit.Crop, fit.HasCrop = fli.Rect{X: v[0], Y: v[1], W: v[2], H: v[3]}, true
			}
			m, fl, as := fjIndex(fjJavaScale, f[1]), fjIndex(fjJavaFilter, f[2]), fjIndex(fjJavaAspect, f[3])
			col, err := strconv.ParseUint(strings.TrimSpace(f[4]), 16, 32)
			if okAll && m >= 0 && fl >= 0 && as >= 0 && err == nil {
				fit.Mode, fit.Filter, fit.Aspect, fit.Fill = fli.ScaleMode(m), fli.Filter(fl), fli.Aspect(as), uint32(col)
				s.Fit = fit
			}
		}
	}
	s.Passes = clampI(s.Passes, 1, 5)
	return s
}

// fjWriteProperties writes sorted key=value lines like java.util.Properties.
func fjWriteProperties(p map[string]string, comment string) []byte {
	var keys []string
	for k := range p {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("#" + comment + "\n")
	esc := func(s string, key bool) string {
		var o strings.Builder
		for i, r := range s {
			switch {
			case r == '\\':
				o.WriteString(`\\`)
			case r == '=' || r == ':' || r == '#' || r == '!':
				o.WriteString(`\` + string(r))
			case r == ' ' && (key || i == 0):
				o.WriteString(`\ `)
			case r == '\n':
				o.WriteString(`\n`)
			case r == '\t':
				o.WriteString(`\t`)
			default:
				o.WriteRune(r)
			}
		}
		return o.String()
	}
	for _, k := range keys {
		b.WriteString(esc(k, true) + "=" + esc(p[k], false) + "\n")
	}
	return []byte(b.String())
}

// fjReadProperties reads a java.util.Properties file.
func fjReadProperties(data []byte) map[string]string {
	out := map[string]string{}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		ln := strings.TrimLeft(lines[i], " \t\f")
		if ln == "" || ln[0] == '#' || ln[0] == '!' {
			continue
		}
		// continuation lines
		for strings.HasSuffix(ln, `\`) && (len(ln)-len(strings.TrimRight(ln, `\`)))%2 == 1 && i+1 < len(lines) {
			i++
			ln = ln[:len(ln)-1] + strings.TrimLeft(lines[i], " \t\f")
		}
		var key, val strings.Builder
		cur := &key
		inKey := true
		rs := []rune(ln)
		for j := 0; j < len(rs); j++ {
			r := rs[j]
			if r == '\\' && j+1 < len(rs) {
				j++
				switch rs[j] {
				case 'n':
					cur.WriteRune('\n')
				case 't':
					cur.WriteRune('\t')
				case 'r':
					cur.WriteRune('\r')
				case 'f':
					cur.WriteRune('\f')
				case 'u':
					if j+4 < len(rs) {
						if v, err := strconv.ParseUint(string(rs[j+1:j+5]), 16, 32); err == nil {
							cur.WriteRune(rune(v))
							j += 4
							continue
						}
					}
					cur.WriteRune('u')
				default:
					cur.WriteRune(rs[j])
				}
				continue
			}
			if inKey && (r == '=' || r == ':' || r == ' ' || r == '\t') {
				inKey = false
				cur = &val
				// skip spaces and one separator
				for j+1 < len(rs) && (rs[j+1] == ' ' || rs[j+1] == '\t') {
					j++
				}
				if r == ' ' || r == '\t' {
					if j+1 < len(rs) && (rs[j+1] == '=' || rs[j+1] == ':') {
						j++
					}
					for j+1 < len(rs) && (rs[j+1] == ' ' || rs[j+1] == '\t') {
						j++
					}
				}
				continue
			}
			cur.WriteRune(r)
		}
		out[key.String()] = val.String()
	}
	return out
}

// --- crop & scale dialog --------------------------------------------------------------------

type fjCropDialog struct {
	src     *fli.Source
	fit     fjFit
	crop    fli.Rect
	lock    bool
	ok      func(fjFit)
	cancel  func()
	prev    []uint32
	prevKey fjFit
	drag    int
	start   [2]float64
	orig    fli.Rect
}

func newFJCropDialog(src *fli.Source, fit fjFit, ok func(fjFit), cancel func()) *fjCropDialog {
	d := &fjCropDialog{src: src, fit: fit, ok: ok, cancel: cancel, lock: true}
	d.crop = fli.Rect{W: src.W, H: src.H}
	if fit.HasCrop {
		d.crop = fjClampRect(fit.Crop, src.W, src.H)
	}
	return d
}

func (d *fjCropDialog) settings() fjFit {
	f := d.fit
	f.HasCrop = d.crop != fli.Rect{W: d.src.W, H: d.src.H}
	f.Crop = d.crop
	if !f.HasCrop {
		f.Crop = fli.Rect{}
	}
	return f
}

func (d *fjCropDialog) Title() string {
	return fmt.Sprintf("Crop & scale (%d×%d → 320×200)", d.src.W, d.src.H)
}
func (d *fjCropDialog) Size(a *App) (int, int) { return min(1100, a.W-20), min(700, a.H-20) }
func (d *fjCropDialog) Cancel(a *App) {
	if d.cancel != nil {
		d.cancel()
	}
}
func (d *fjCropDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		a.closeModal(false)
		d.ok(d.settings())
	}
}

func (d *fjCropDialog) ratio() float64 { return d.fit.Aspect.Ratio() }

func (d *fjCropDialog) sized(x, y, w, h int) fli.Rect {
	w, h = max(4, w), max(4, h)
	if a := d.ratio(); d.lock && a > 0 {
		h = int(math.Round(float64(w) / a))
	}
	return fli.Rect{X: x, Y: y, W: w, H: h}
}

func (d *fjCropDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	in := &a.in
	s := d.src
	side := 330
	vr := gfx.Rect{X: r.X, Y: r.Y, W: r.W - side - 12, H: r.H - 40}
	m.Fill(vr, 0x404040)
	sc := math.Min(float64(vr.W)/float64(s.W), float64(vr.H)/float64(s.H))
	ox := float64(vr.X) + (float64(vr.W)-float64(s.W)*sc)/2
	oy := float64(vr.Y) + (float64(vr.H)-float64(s.H)*sc)/2
	a.fjBlit(vr, s.Px, s.W, s.H, sc, sc, (float64(vr.X)+float64(vr.W)/2-ox)/sc, (float64(vr.Y)+float64(vr.H)/2-oy)/sc)
	toS := func(x, y int) (int, int) { return int(ox + float64(x)*sc), int(oy + float64(y)*sc) }
	c := d.crop
	x0, y0 := toS(c.X, c.Y)
	x1, y1 := toS(c.X+c.W, c.Y+c.H)
	ix0, iy0 := toS(0, 0)
	ix1, iy1 := toS(s.W, s.H)
	m.FillA(gfx.Rect{X: ix0, Y: iy0, W: ix1 - ix0, H: y0 - iy0}, 0, 140)
	m.FillA(gfx.Rect{X: ix0, Y: y1, W: ix1 - ix0, H: iy1 - y1}, 0, 140)
	m.FillA(gfx.Rect{X: ix0, Y: y0, W: x0 - ix0, H: y1 - y0}, 0, 140)
	m.FillA(gfx.Rect{X: x1, Y: y0, W: ix1 - x1, H: y1 - y0}, 0, 140)
	fr := gfx.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	m.Frame(fr, 0xFFD700)
	m.Fill(gfx.Rect{X: x1 - 4, Y: y1 - 4, W: 8, H: 8}, 0xFFD700)
	u.Tip("fjk_view", vr, "Drag inside the frame to move it, drag the corner handle to resize, drag outside to draw a new frame")
	px, py := (float64(in.MX)-ox)/sc, (float64(in.MY)-oy)/sc
	if u.hover(vr) && in.Pressed[0] && u.active == "" {
		d.start, d.orig = [2]float64{px, py}, c
		switch {
		case math.Hypot(float64(in.MX-x1), float64(in.MY-y1)) < 10:
			d.drag = 2
		case fr.Contains(in.MX, in.MY):
			d.drag = 1
		default:
			d.drag = 3
		}
	}
	if d.drag > 0 {
		if !in.Down[0] {
			d.drag = 0
		} else {
			dx, dy := int(math.Round(px-d.start[0])), int(math.Round(py-d.start[1]))
			o := d.orig
			var nr fli.Rect
			switch d.drag {
			case 1:
				nr = fli.Rect{X: o.X + dx, Y: o.Y + dy, W: o.W, H: o.H}
			case 2:
				nr = d.sized(o.X, o.Y, o.W+dx, o.H+dy)
			default:
				sx, sy := int(d.start[0]), int(d.start[1])
				nr = d.sized(min(sx, int(px)), min(sy, int(py)), abs(dx), abs(dy))
			}
			d.crop = fjClampRect(nr, s.W, s.H)
		}
	}
	// side column
	x := vr.Right() + 12
	w := side
	y := r.Y
	lab := func(s string) {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, s, th.Text)
		y += 20
	}
	lab("Display aspect")
	a.fjChooser("fjk_asp", gfx.Rect{X: x, Y: y, W: w, H: 22}, fli.AspectNames, int(d.fit.Aspect), nil, "Display aspect", true, func(i int) { d.fit.Aspect = fli.Aspect(i) })
	y += 28
	lab("Scale mode")
	a.fjChooser("fjk_mode", gfx.Rect{X: x, Y: y, W: w, H: 22}, fli.ScaleModeNames, int(d.fit.Mode), nil, "Scale mode", true, func(i int) { d.fit.Mode = fli.ScaleMode(i) })
	y += 28
	lab("Filter")
	a.fjChooser("fjk_flt", gfx.Rect{X: x, Y: y, W: w, H: 22}, fli.FilterNames, int(d.fit.Filter), nil, "Filter", true, func(i int) { d.fit.Filter = fli.Filter(i) })
	y += 30
	br := gfx.Rect{X: x, Y: y, W: 160, H: 22}
	if u.Button("fjk_border", br, "Border color …") {
		back := a.modal
		a.later(func() {
			a.modal = newFJColorDialog(T("Border color"), d.fit.Fill, a.fj.srcPal(), func(c uint32) {
				d.fit.Fill = c
				a.modal = back
			})
		})
	}
	u.Tip("fjk_border", br, "Color of the borders that Fit adds")
	m.Fill(gfx.Rect{X: br.Right() + 8, Y: y + 3, W: 40, H: 16}, d.fit.Fill)
	m.Frame(gfx.Rect{X: br.Right() + 8, Y: y + 3, W: 40, H: 16}, th.Border)
	y += 28
	d.lock = u.Checkbox("fjk_lock", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Lock the frame to the display aspect", d.lock)
	y += 26
	spin := func(id, l string, v int, lo, hi int) int {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 56, H: 22}, gfx.Elide(font.UI, l, 54), th.Text)
		n := u.Spinner(id, gfx.Rect{X: x + 56, Y: y, W: 100, H: 22}, v, lo, hi, 1, "")
		y += 26
		return n
	}
	half := y
	nx := spin("fjk_x", "X", c.X, 0, s.W-1)
	ny := spin("fjk_y", "Y", c.Y, 0, s.H-1)
	y = half
	x += 168
	nw := spin("fjk_w", "Width", c.W, 1, s.W)
	nh := spin("fjk_h", "Height", c.H, 1, s.H)
	x -= 168
	if nx != c.X || ny != c.Y || nw != c.W || nh != c.H {
		if nw != c.W && d.lock && d.ratio() > 0 {
			nh = int(math.Round(float64(nw) / d.ratio()))
		}
		d.crop = fjClampRect(fli.Rect{X: nx, Y: ny, W: nw, H: nh}, s.W, s.H)
	}
	bw := (w - 6) / 2
	if u.Button("fjk_whole", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Whole picture") {
		d.crop = fli.Rect{W: s.W, H: s.H}
	}
	if u.Button("fjk_cent", gfx.Rect{X: x + bw + 6, Y: y, W: bw, H: 22}, "Largest centred frame") {
		d.crop = fjMaxCentred(s.W, s.H, d.ratio())
	}
	y += 32
	lab("Result preview")
	f := d.settings()
	if d.prev == nil || f != d.prevKey {
		d.prevKey = f
		d.prev = fli.FitPicture(s, f.settings())
	}
	pr := gfx.Rect{X: x, Y: y, W: 320, H: 200}
	if pr.Bottom() > r.Bottom()-36 {
		pr.H = max(50, r.Bottom()-36-y)
	}
	z := math.Min(float64(pr.W)/320, float64(pr.H)/200)
	a.fjBlit(pr, d.prev, 320, 200, z, z, 160, 100)
	m.Frame(pr.Inset(-1), th.Border)
	by := r.Bottom() - 28
	m.TextL(font.UI, gfx.Rect{X: r.X, Y: by, W: vr.W - 240, H: 28}, fmt.Sprintf("%d, %d  ·  %d × %d", c.X, c.Y, c.W, c.H), th.TextDim)
	if u.Button("fjk_cancel", gfx.Rect{X: r.Right() - 230, Y: by, W: 110, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("fjk_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "OK", true, true) {
		a.closeModal(false)
		d.ok(d.settings())
	}
}
