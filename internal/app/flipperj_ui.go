package app

import (
	"fmt"
	"math"
	"reflect"
	"sync/atomic"
	"time"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/fli"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- FlipperJ (1.2) ------------------------------------------------------------------------
//
// FlipperJ by nanzee73 (github.com/nanzee73/FlipperJ) inside the paint
// program: any picture becomes an FLI, AFLI, IFLI, NUFLI, MUFLI or MUIFLI
// picture, written as a runnable C64 program, as ACME source and as raw or
// editor files. The converter is a port of FlipperJ and C64GfxLib
// (internal/fli, PolyForm Noncommercial 1.0.0); this file is the window.

// fjFit: the crop & scale settings as a comparable value.
type fjFit struct {
	Crop    fli.Rect
	HasCrop bool
	Mode    fli.ScaleMode
	Filter  fli.Filter
	Aspect  fli.Aspect
	Fill    uint32
}

func (f fjFit) settings() fli.FitSettings {
	s := fli.FitSettings{Mode: f.Mode, Filter: f.Filter, Aspect: f.Aspect, Fill: f.Fill}
	if f.HasCrop {
		c := f.Crop
		s.Crop = &c
	}
	return s
}

func fjFitFrom(s fli.FitSettings) fjFit {
	f := fjFit{Mode: s.Mode, Filter: s.Filter, Aspect: s.Aspect, Fill: s.Fill}
	if s.Crop != nil {
		f.Crop, f.HasCrop = *s.Crop, true
	}
	return f
}

// fjState: every setting of the window (undo, projects).
type fjState struct {
	Mode                                    fli.Mode
	Src                                     int // index in fjEditor.pals
	Space                                   fli.Space
	Prepare                                 bool
	Luma                                    bool
	WU, WV                                  int
	Contrast, Brightness, Gamma, Saturation int
	Dither                                  fli.Dither
	Strength                                int
	Bleeding                                bool
	Serpentine                              bool
	Passes                                  int
	BG                                      int // -1 = automatic
	Dst                                     int
	RenderBug                               bool
	PalAspect                               bool
	WritePrg, WriteAsm, WriteRaw            bool
	Fit                                     fjFit
}

// fjStateNames: the names of the fields for "Undo: …".
var fjStateNames = []string{"Mode", "Source palette", "Match in", "Prepare", "Respect luma ramp", "Weight U", "Weight V",
	"Contrast", "Brightness", "Gamma", "Saturation", "Dither", "Strength", "Bleeding", "Serpentine", "Passes",
	"Background", "Destination palette", "Render FLI bug", "PAL pixel aspect", "Write .prg", "Write ACME source",
	"Write raw data", "Crop & scale"}

func fjDefaultSource(s *fjState) {
	s.Src, s.Space, s.Luma, s.WU, s.WV = 0, fli.YUV, false, 25, 50
}

func fjDefaultPrepare(s *fjState) {
	s.Prepare, s.Contrast, s.Brightness, s.Gamma, s.Saturation = true, 0, 0, 100, 100
}

func fjDefaultDither(s *fjState) {
	s.Dither, s.Strength, s.Bleeding, s.Serpentine, s.Passes, s.BG = fli.FloydSteinberg, 80, true, false, 2, -1
}

func fjDefaultDest(s *fjState, set *FJSettings) {
	s.Dst, s.RenderBug, s.PalAspect = 0, true, set.PalAspect
}

// fjDiff: the name of the first setting that differs.
func fjDiff(a, b fjState) string {
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	for i := 0; i < va.NumField() && i < len(fjStateNames); i++ {
		if va.Field(i).Interface() != vb.Field(i).Interface() {
			return fjStateNames[i]
		}
	}
	return ""
}

// FJSettings: the lasting settings of the FlipperJ window.
type FJSettings struct {
	Init         bool     `json:"init"`
	LivePreview  bool     `json:"livePreview"`
	PixelGrid    bool     `json:"pixelGrid"`
	LinkViews    bool     `json:"linkPreviews"`
	PalAspect    bool     `json:"palAspect"`
	WritePrg     bool     `json:"writePrg"`
	WriteAsm     bool     `json:"writeAsm"`
	WriteRaw     bool     `json:"writeRaw"`
	OutNextToPic bool     `json:"outputNextToInput"`
	OutDir       string   `json:"outputDir,omitempty"`
	ProjectDir   string   `json:"projectDir,omitempty"`
	Recent       []string `json:"recent,omitempty"`
	Layout       int      `json:"layout"` // 0 automatic, 1 side by side, 2 one above the other
}

func defaultFJSettings() FJSettings {
	return FJSettings{Init: true, LivePreview: true, PixelGrid: true, LinkViews: true, PalAspect: true, WritePrg: true, WriteAsm: true}
}

// fjView: zoom and position of a preview.
type fjView struct {
	fit    bool
	zoom   float64 // screen pixels per C64 pixel (height)
	cx, cy float64 // picture point in the middle of the box
}

// fjJob: a conversion running in the background.
type fjJob struct {
	key      fjConvKey
	explicit bool
	start    time.Time
	cancel   atomic.Bool
	frac     atomic.Uint64
	done     atomic.Bool
	res      *fli.Result
	prog     *fli.Program
	progErr  error
	err      error
	secs     float64
	mean     float64
}

func (j *fjJob) Update(_ string, f float64) { j.frac.Store(math.Float64bits(f)) }
func (j *fjJob) Cancelled() bool            { return j.cancel.Load() }
func (j *fjJob) fraction() float64          { return math.Float64frombits(j.frac.Load()) }

// fjConvKey: everything a conversion depends on.
type fjConvKey struct {
	target              int
	mode                fli.Mode
	src                 [16]int
	space               fli.Space
	luma                bool
	wu, wv              int
	dither              fli.Dither
	strength            int
	bleeding, serp, bug bool
	passes, bg          int
}

type fjEditor struct {
	open bool
	pals []*fli.Palette
	st   fjState
	last fjState // committed state (undo)
	undo []fjState
	redo []fjState
	// picture
	src     *fli.Source
	c64pic  *fli.C64Picture
	c64Pal  int // palette the C64 picture was drawn with
	srcPath string
	srcName string
	srcData []byte // file contents (copied into projects)
	srcExt  string
	srcVer  int
	// pipeline
	fitKey struct {
		ver int
		fit fjFit
	}
	fitted []uint32
	fitVer int
	fitDue int64
	tgtKey struct {
		ver, c, b, g, s int
		prep            bool
	}
	target    []float32
	tgtVer    int
	job       *fjJob
	res       *fli.Result
	resKey    fjConvKey
	prog      *fli.Program
	progErr   error
	resSecs   float64
	resMean   float64
	lastKey   fjConvKey
	changedAt int64
	saveAfter bool
	exportDir string // project export folder to fill once the result is up to date
	// previews
	views     [2]fjView
	boxes     [2]gfx.Rect
	showOrig  bool
	showErr   bool
	focus     int
	imgVer    [4]int
	imgs      [4][]uint32
	imgRes    [4]*fli.Result
	dragV     int // preview being panned + 1
	dragBtn   int
	dragMoved bool
	dragX     int
	dragY     int
	hoverX    int
	hoverY    int
	hoverV    int
	// reframe in the preview
	reframe  bool
	rfBackup fjFit
	rfDrag   int // 1 move, 2 resize, 3 new
	rfStart  [2]float64
	rfOrig   fli.Rect
	// output
	outDir, outBase string
	// project
	projFile string
	saved    fjState
	savedPic int
	status   string
	statusT  int64
}

func (a *App) fjSet() *FJSettings {
	if !a.set.FlipperJ.Init {
		a.set.FlipperJ = defaultFJSettings()
	}
	return &a.set.FlipperJ
}

func newFJEditor(set *FJSettings) *fjEditor {
	e := &fjEditor{pals: fli.BuiltIns(), c64Pal: -1}
	e.st = fjState{Mode: fli.FLI, Fit: fjFitFrom(fli.DefaultFit())}
	fjDefaultSource(&e.st)
	fjDefaultPrepare(&e.st)
	fjDefaultDither(&e.st)
	fjDefaultDest(&e.st, set)
	e.st.WritePrg, e.st.WriteAsm, e.st.WriteRaw = set.WritePrg, set.WriteAsm, set.WriteRaw
	e.last, e.saved = e.st, e.st
	e.views[0].fit, e.views[1].fit = true, true
	return e
}

func (a *App) openFlipperJ() {
	a.commitOrCancelForHistory()
	a.menuOpen = -1
	if a.fj == nil {
		a.fj = newFJEditor(a.fjSet())
	}
	a.fj.open = true
	a.setStatus("FlipperJ")
}

func (a *App) closeFlipperJ() {
	e := a.fj
	if e.reframe {
		a.fjEndReframe(false)
	}
	e.open = false
	a.modal = nil
	a.setStatus("Back to the picture")
}

func (e *fjEditor) srcPal() *fli.Palette { return e.pals[clampI(e.st.Src, 0, len(e.pals)-1)] }
func (e *fjEditor) dstPal() *fli.Palette { return e.pals[clampI(e.st.Dst, 0, len(e.pals)-1)] }

func (e *fjEditor) settings() fli.Settings {
	s := e.st
	return fli.Settings{Mode: s.Mode, SourcePalette: e.srcPal(), Space: s.Space, WeightU: s.WU, WeightV: s.WV,
		RespectLuma: s.Luma, Dither: s.Dither, DitherStrength: s.Strength, Bleeding: s.Bleeding, Serpentine: s.Serpentine,
		RenderBug: s.RenderBug, Passes: s.Passes, FixedBackground: s.BG}
}

func (e *fjEditor) convKey() fjConvKey {
	s := e.st
	return fjConvKey{e.tgtVer, s.Mode, e.srcPal().RGB, s.Space, s.Luma, s.WU, s.WV, s.Dither, s.Strength, s.Bleeding,
		s.Serpentine, s.RenderBug, s.Passes, s.BG}
}

func (e *fjEditor) upToDate() bool { return e.res != nil && e.resKey == e.convKey() }

func (e *fjEditor) converting() bool { return e.job != nil }

// dirty: a saved project has changes (a picture without a project is not asked about).
func (e *fjEditor) dirty() bool {
	return e.src != nil && e.projFile != "" && (e.st != e.saved || e.savedPic != e.srcVer)
}

func (a *App) fjStatus(s string) {
	a.fj.status, a.fj.statusT = s, a.now
}

// aspectX: width of a C64 pixel compared with its height in the previews.
func (e *fjEditor) aspectX() float64 {
	if e.st.PalAspect {
		return 0.9365
	}
	return 1
}

// --- undo -----------------------------------------------------------------------------------

// fjCommit puts a finished change on the undo list (a slider drag counts once).
func (a *App) fjCommit() {
	e := a.fj
	if e.st == e.last || e.reframe || a.in.Down[0] || a.in.Down[2] {
		return
	}
	e.undo = append(e.undo, e.last)
	if len(e.undo) > 100 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
	e.last = e.st
}

func (e *fjEditor) undoLabel() string {
	if n := len(e.undo); n > 0 {
		if d := fjDiff(e.undo[n-1], e.st); d != "" {
			return "Undo: " + T(d)
		}
	}
	return "Undo"
}

func (e *fjEditor) redoLabel() string {
	if n := len(e.redo); n > 0 {
		if d := fjDiff(e.redo[n-1], e.st); d != "" {
			return "Redo: " + T(d)
		}
	}
	return "Redo"
}

func (a *App) fjUndo() {
	e := a.fj
	if e.reframe {
		a.fjEndReframe(false)
	}
	if n := len(e.undo); n > 0 {
		e.redo = append(e.redo, e.st)
		e.st = e.undo[n-1]
		e.undo = e.undo[:n-1]
		e.last = e.st
	}
}

func (a *App) fjRedo() {
	e := a.fj
	if n := len(e.redo); n > 0 {
		e.undo = append(e.undo, e.st)
		e.st = e.redo[n-1]
		e.redo = e.redo[:n-1]
		e.last = e.st
	}
}

// --- pipeline -------------------------------------------------------------------------------

// fjUpdate keeps the fitted picture, the target and the result up to date.
func (a *App) fjUpdate() {
	e := a.fj
	if e.src == nil {
		return
	}
	// C64 pictures are drawn with the source palette
	if e.c64pic != nil && e.c64Pal != e.st.Src {
		e.c64Pal = e.st.Src
		e.src = &fli.Source{W: fli.W, H: fli.H, Px: e.c64pic.Render(e.srcPal())}
		e.srcVer++
	}
	fk := struct {
		ver int
		fit fjFit
	}{e.srcVer, e.st.Fit}
	if fk != e.fitKey && (!e.reframe || a.now >= e.fitDue) {
		e.fitKey = fk
		e.fitted = fli.FitPicture(e.src, e.st.Fit.settings())
		e.fitVer++
	}
	tk := struct {
		ver, c, b, g, s int
		prep            bool
	}{e.fitVer, e.st.Contrast, e.st.Brightness, e.st.Gamma, e.st.Saturation, e.st.Prepare}
	if tk != e.tgtKey {
		e.tgtKey = tk
		e.target = fli.AdjustedRGB(e.fitted, fli.Adjust{Brightness: e.st.Brightness, Contrast: e.st.Contrast,
			Gamma: e.st.Gamma, Saturation: e.st.Saturation}, e.st.Prepare)
		e.tgtVer++
	}
	// the running job
	if j := e.job; j != nil {
		a.needAnim = true
		if j.done.Load() {
			e.job = nil
			switch {
			case j.cancel.Load():
				if j.explicit {
					a.fjStatus("Cancelled")
				}
			case j.err != nil:
				if j.explicit {
					a.host.Info(AppName, T("Conversion failed: ")+j.err.Error())
				}
				a.fjStatus(T("Preview failed: ") + j.err.Error())
			default:
				e.res, e.resKey, e.prog, e.progErr, e.resSecs, e.resMean = j.res, j.key, j.prog, j.progErr, j.secs, j.mean
				if j.explicit {
					e.showErr = false
				}
				a.fjStatus(fmt.Sprintf("Converted in %.1f s, mean error %.1f", j.secs, j.mean))
			}
		}
	}
	key := e.convKey()
	if key != e.lastKey {
		e.lastKey, e.changedAt = key, a.now
	}
	if e.job != nil && e.job.key != key && !e.job.explicit {
		e.job.cancel.Store(true)
		e.job = nil
	}
	if e.res == nil || e.resKey != key {
		switch {
		case e.saveAfter && (e.job == nil || e.job.key != key):
			a.fjStartJob(true)
		case e.job == nil && a.fjSet().LivePreview && a.now-e.changedAt >= 300:
			a.fjStartJob(false)
		case e.job == nil && a.fjSet().LivePreview:
			a.needAnim = true // wait for the debounce
		}
	}
	if e.upToDate() && e.job == nil {
		if e.saveAfter {
			e.saveAfter = false
			a.fjWriteOutputs(true)
		}
		if e.exportDir != "" {
			d := e.exportDir
			e.exportDir = ""
			a.fjWriteExport(d)
		}
	}
	if e.reframe && e.fitKey.fit != e.st.Fit {
		a.needAnim = true
	}
}

// fjStartJob converts in the background.
func (a *App) fjStartJob(explicit bool) {
	e := a.fj
	if e.target == nil {
		return
	}
	if e.job != nil {
		e.job.cancel.Store(true)
	}
	j := &fjJob{key: e.convKey(), explicit: explicit, start: time.Now()}
	e.job = j
	target := append([]float32(nil), e.target...)
	s := e.settings()
	name := e.outName()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				j.err = fmt.Errorf("%v", r)
			}
			j.done.Store(true)
		}()
		res, err := fli.Convert(target, s, j)
		if err != nil || j.cancel.Load() {
			j.err = err
			return
		}
		j.res = res
		j.mean = res.MeanError(s.SourcePalette)
		if res.Mode.HasPRG() {
			j.prog, j.progErr = fli.BuildProgram(res, name)
		}
		j.secs = time.Since(j.start).Seconds()
	}()
	a.needAnim = true
}

// fjConvertOrCancel: the Convert button (Ctrl+Enter).
func (a *App) fjConvertOrCancel() {
	e := a.fj
	if e.job != nil && (e.job.explicit || e.saveAfter) {
		e.job.cancel.Store(true)
		e.saveAfter = false
		return
	}
	if e.src == nil {
		a.host.Info(AppName, "Please open a picture first.")
		return
	}
	e.saveAfter = true
	if !e.upToDate() {
		a.fjStartJob(true)
		a.fjStatus("Converting …")
	}
}

// --- frame ----------------------------------------------------------------------------------

func (a *App) fjFrame() {
	e := a.fj
	a.edBegin(a.fjKeys)
	if !e.open {
		return
	}
	a.fjUpdate()
	L := a.edLayout()
	a.edCanvasBack(L.area)
	a.fjPreviews(L.area)
	a.edPanel("fj.left", L.left, true, a.fjLeft)
	a.edPanel("fj.right", L.right, false, a.fjRight)
	a.edTools(L.tools, a.fjToolBtns(), a.fjToolExtra)
	left := e.status
	if a.status != "" && a.now-a.statusTime < 5000 && a.statusTime > e.statusT {
		left = a.status
	}
	if e.reframe {
		left = "Reframe: mouse wheel = size · drag = move · right click or Enter = apply · Esc = cancel"
	} else if left == "" {
		left = "Open a picture: File → Open picture, or drop a file onto the window"
	}
	mid := ""
	if e.hoverV > 0 && e.hoverX >= 0 {
		mid = fmt.Sprintf("x %3d  y %3d", e.hoverX, e.hoverY)
		if e.hoverV == 2 && e.res != nil && !e.showErr {
			c := e.res.ColorIndex(0, e.hoverX, e.hoverY)
			mid += "  " + T(c64.ColorNames[c&15])
			if e.res.FrameCount() > 1 {
				mid += " / " + T(c64.ColorNames[e.res.ColorIndex(1, e.hoverX, e.hoverY)&15])
			}
		}
	}
	right := e.st.Mode.String()
	if j := e.job; j != nil {
		right = fmt.Sprintf("Converting … %d %%", int(j.fraction()*100))
	} else if e.res != nil {
		right += T(fmt.Sprintf("  ·  mean error %.1f", e.resMean))
		if !e.upToDate() {
			right += "  ·  " + T("outdated")
		}
	}
	a.edStatus(L.status, left, mid, right)
	title := "FlipperJ"
	if e.projFile != "" {
		title += " – " + fjBaseName(e.projFile)
	}
	if e.dirty() {
		title += " •"
	}
	a.edMenus(title, "flipperj", a.fjMenus(), "Close FlipperJ", a.closeFlipperJ)
	a.edEnd()
	a.fjCommit()
}

func (a *App) fjKeys() {
	e := a.fj
	for _, k := range a.in.Keys {
		m := k.Mods
		switch {
		case e.reframe && k.Key == KeyEsc:
			a.fjEndReframe(false)
		case e.reframe && k.Key == KeyEnter:
			a.fjEndReframe(true)
		case m.Ctrl && k.Key == KeyEnter:
			a.fjConvertOrCancel()
		case m.Ctrl && k.Key == 'Z' && !m.Shift:
			a.fjUndo()
		case m.Ctrl && (k.Key == 'Y' || (k.Key == 'Z' && m.Shift)):
			a.fjRedo()
		case m.Ctrl && k.Key == 'S' && m.Shift:
			a.later(func() { a.fjSaveProject(true) })
		case m.Ctrl && k.Key == 'S':
			a.later(func() { a.fjSaveProject(false) })
		case m.Ctrl && k.Key == 'O' && m.Shift:
			a.later(a.fjOpenProject)
		case m.Ctrl && k.Key == 'O':
			a.later(a.fjOpenPicture)
		case m.Ctrl && k.Key == 'N':
			a.later(a.fjNewProject)
		case m.Ctrl && k.Key == 'W':
			a.later(a.fjNewProject)
		case m.Ctrl && k.Key == 'K':
			a.later(a.fjOpenCrop)
		case m.Ctrl && k.Key == 'R':
			a.fjStartReframe()
		case k.Key == KeyF1:
			a.openHelp("flipperj")
		case k.Key == KeyPlus:
			a.fjZoom(e.focus, 1.25, nil)
		case k.Key == KeyMinus:
			a.fjZoom(e.focus, 0.8, nil)
		}
	}
}

// --- previews -------------------------------------------------------------------------------

func (a *App) fjPreviews(area gfx.Rect) {
	e := a.fj
	area = area.Inset(8)
	ax := e.aspectX()
	const head = 26
	side := func(w, h int) float64 { return math.Min(float64(w)/(320*ax), float64(h-head)/200) }
	sideBySide := side((area.W-8)/2, area.H) >= side(area.W, (area.H-8)/2)
	switch a.fjSet().Layout {
	case 1:
		sideBySide = true
	case 2:
		sideBySide = false
	}
	if sideBySide {
		w := (area.W - 8) / 2
		e.boxes[0] = gfx.Rect{X: area.X, Y: area.Y, W: w, H: area.H}
		e.boxes[1] = gfx.Rect{X: area.X + w + 8, Y: area.Y, W: area.W - w - 8, H: area.H}
	} else {
		h := (area.H - 8) / 2
		e.boxes[0] = gfx.Rect{X: area.X, Y: area.Y, W: area.W, H: h}
		e.boxes[1] = gfx.Rect{X: area.X, Y: area.Y + h + 8, W: area.W, H: area.H - h - 8}
	}
	e.hoverV = 0
	for i := 0; i < 2; i++ {
		a.fjPreviewBox(i, e.boxes[i])
	}
	if !a.in.Down[0] && !a.in.Down[2] {
		e.dragV = 0
		e.rfDrag = 0
	}
}

// fjImage: the picture a preview shows (320×200), nil when there is none.
func (a *App) fjImage(i int) ([]uint32, string) {
	e := a.fj
	if i == 0 {
		if e.fitted == nil {
			return nil, "Open or drop a picture (File → Open picture)"
		}
		if e.showOrig {
			return e.fitted, ""
		}
		if e.imgVer[1] != e.tgtVer || e.imgs[1] == nil {
			e.imgVer[1] = e.tgtVer
			e.imgs[1] = fli.FloatToRGB(e.target)
		}
		return e.imgs[1], ""
	}
	if e.res == nil {
		if e.job != nil {
			return nil, "Converting …"
		}
		return nil, "The result appears here automatically"
	}
	k := 2
	if e.showErr {
		k = 3
	}
	ver := e.resKey.target*7919 + e.st.Dst*31 + int(e.resKey.mode) + 1
	if e.res != e.imgRes[k] || e.imgVer[k] != ver {
		e.imgVer[k] = ver
		e.imgRes[k] = e.res
		if k == 2 {
			e.imgs[2] = e.res.Perceived(e.dstPal())
		} else {
			e.imgs[3] = e.res.ErrorMap(e.srcPal())
		}
	}
	return e.imgs[k], ""
}

func (a *App) fjPreviewBox(i int, box gfx.Rect) {
	e := a.fj
	u := &a.ui
	m := a.img
	th := a.th
	m.Fill(box, th.Panel)
	m.Frame(box, th.Border)
	hr := gfx.Rect{X: box.X + 1, Y: box.Y + 1, W: box.W - 2, H: 24}
	m.Fill(hr, th.Header)
	m.HLine(hr.X, hr.Right()-1, hr.Bottom(), th.Border)
	x := hr.X + 6
	radio := func(id, label string, on bool) bool {
		w := font.UI.Width(T(label)) + 24
		c := u.Radio(id, gfx.Rect{X: x, Y: hr.Y + 2, W: w, H: 20}, label, on)
		x += w + 6
		return c
	}
	if i == 0 {
		if radio("fj_vo", "Original", e.showOrig) {
			e.showOrig = true
		}
		if radio("fj_vp", "Pre-convert", !e.showOrig) {
			e.showOrig = false
		}
	} else {
		if radio("fj_vr", "Result", !e.showErr) {
			e.showErr = false
		}
		if radio("fj_ve", "Error map", e.showErr) {
			e.showErr = true
		}
	}
	// zoom buttons
	bx := hr.Right() - 4
	btn := func(id, label, tip string, f func()) {
		w := max(24, font.UI.Width(T(label))+12)
		bx -= w + 2
		r := gfx.Rect{X: bx, Y: hr.Y + 2, W: w, H: 20}
		if bx < x {
			return
		}
		if u.Button(id, r, label) {
			f()
		}
		u.Tip(id, r, tip)
	}
	id := fmt.Sprintf("fj_z%d_", i)
	btn(id+"4", "4×", "4 screen pixels per C64 pixel", func() { a.fjSetZoom(i, 4) })
	btn(id+"f", "Fit", "Fit to the box (or double click)", func() { a.fjFitView(i) })
	btn(id+"i", "+", "Zoom in (or mouse wheel)", func() { a.fjZoom(i, 1.25, nil) })
	btn(id+"o", "−", "Zoom out", func() { a.fjZoom(i, 0.8, nil) })
	if i == 0 && e.reframe {
		bx = hr.Right() - 4
		x = hr.X + 6
		m.Fill(gfx.Rect{X: hr.X, Y: hr.Y, W: hr.W, H: hr.H - 1}, th.Header)
		m.TextL(font.UIB, gfx.Rect{X: x, Y: hr.Y, W: hr.W - 200, H: hr.H}, "Reframe", th.Text)
		btn("fj_rfno", "Cancel", "Keep the old frame (Esc)", func() { a.fjEndReframe(false) })
		btn("fj_rfok", "Apply", "Use this frame (Enter or right click)", func() { a.fjEndReframe(true) })
	}
	cr := gfx.Rect{X: box.X + 1, Y: hr.Bottom() + 1, W: box.W - 2, H: box.Bottom() - hr.Bottom() - 2}
	m.Fill(cr, th.Bg)
	if i == 0 && e.reframe {
		a.fjReframeView(cr)
		return
	}
	px, msg := a.fjImage(i)
	v := &e.views[i]
	ax := e.aspectX()
	fitZ := math.Min(float64(cr.W)/(320*ax), float64(cr.H)/200)
	if v.fit || v.zoom <= 0 {
		v.zoom, v.cx, v.cy = fitZ, 160, 100
	}
	if px == nil {
		m.TextC(font.UI, cr, msg, th.TextDim)
	} else {
		a.fjBlit(cr, px, 320, 200, v.zoom*ax, v.zoom, v.cx, v.cy)
		step := 1
		if i == 1 && e.res != nil && e.res.Mode.Multicolor() && !e.showErr {
			step = 2
		}
		if a.fjSet().PixelGrid {
			a.fjGrid(cr, v, ax, step)
		}
		if i == 1 && e.res != nil && !e.upToDate() {
			m.FillA(gfx.Rect{X: cr.X, Y: cr.Y, W: cr.W, H: 18}, th.Panel, 200)
			m.TextL(font.UI, gfx.Rect{X: cr.X + 6, Y: cr.Y, W: cr.W - 12, H: 18}, "outdated – the settings have changed", th.TextDim)
		}
	}
	if j := e.job; j != nil && i == 1 {
		pr := gfx.Rect{X: cr.X + cr.W/2 - 100, Y: cr.Bottom() - 26, W: 200, H: 16}
		m.Fill(pr, th.PanelAlt)
		m.Fill(gfx.Rect{X: pr.X, Y: pr.Y, W: int(float64(pr.W) * j.fraction()), H: pr.H}, th.Accent)
		m.Frame(pr, th.Border)
		m.TextC(font.UI, pr, fmt.Sprintf("%d %%", int(j.fraction()*100)), th.Text)
	}
	a.fjPreviewInput(i, cr, px != nil)
}

// fjBlit draws a picture scaled with nearest neighbour.
func (a *App) fjBlit(cr gfx.Rect, px []uint32, w, h int, zx, zy, cx, cy float64) {
	m := a.img
	clip := cr.Intersect(m.Clip)
	if clip.Empty() {
		return
	}
	midX, midY := float64(cr.X)+float64(cr.W)/2, float64(cr.Y)+float64(cr.H)/2
	cols := make([]int, clip.W)
	for x := range cols {
		ix := int(math.Floor(cx + (float64(clip.X+x)+0.5-midX)/zx))
		if ix < 0 || ix >= w {
			ix = -1
		}
		cols[x] = ix
	}
	for y := clip.Y; y < clip.Bottom(); y++ {
		iy := int(math.Floor(cy + (float64(y)+0.5-midY)/zy))
		if iy < 0 || iy >= h {
			continue
		}
		row := px[iy*w : iy*w+w]
		dst := m.Pix[y*m.W+clip.X : y*m.W+clip.Right()]
		for x, ix := range cols {
			if ix >= 0 {
				dst[x] = row[ix]
			}
		}
	}
}

// fjGrid: pixel and cell lines when zoomed in.
func (a *App) fjGrid(cr gfx.Rect, v *fjView, ax float64, step int) {
	m := a.img
	zx, zy := v.zoom*ax, v.zoom
	if zy < 6 {
		return
	}
	old := m.SetClip(cr.Intersect(m.Clip))
	defer m.SetClip(old)
	midX, midY := float64(cr.X)+float64(cr.W)/2, float64(cr.Y)+float64(cr.H)/2
	sx := func(ix int) int { return int(math.Floor(midX + (float64(ix)-v.cx)*zx)) }
	sy := func(iy int) int { return int(math.Floor(midY + (float64(iy)-v.cy)*zy)) }
	x0, x1 := max(0, int(v.cx-float64(cr.W)/2/zx)-1), min(320, int(v.cx+float64(cr.W)/2/zx)+2)
	y0, y1 := max(0, int(v.cy-float64(cr.H)/2/zy)-1), min(200, int(v.cy+float64(cr.H)/2/zy)+2)
	top, bot := max(cr.Y, sy(0)), min(cr.Bottom(), sy(200))
	left, right := max(cr.X, sx(0)), min(cr.Right(), sx(320))
	for ix := x0; ix <= x1; ix++ {
		if ix%step != 0 {
			continue
		}
		al := 40
		if ix%8 == 0 {
			al = 110
		} else if zx*float64(step) < 6 {
			continue
		}
		X := sx(ix)
		for y := top; y < bot; y++ {
			m.BlendPix(X, y, 0x808080, al)
		}
	}
	for iy := y0; iy <= y1; iy++ {
		al := 40
		if iy%8 == 0 {
			al = 110
		}
		Y := sy(iy)
		for x := left; x < right; x++ {
			m.BlendPix(x, Y, 0x808080, al)
		}
	}
}

func (a *App) fjFitView(i int) {
	e := a.fj
	e.views[i].fit = true
	a.fjLink(i)
}

func (a *App) fjSetZoom(i int, z float64) {
	e := a.fj
	v := &e.views[i]
	if v.fit {
		v.cx, v.cy = 160, 100
	}
	v.fit, v.zoom = false, z
	a.fjLink(i)
}

// fjZoom zooms around the mouse (at) or the middle.
func (a *App) fjZoom(i int, f float64, at *[2]int) {
	e := a.fj
	v := &e.views[i]
	cr := e.boxes[i]
	cr.Y += 26
	cr.H -= 26
	ax := e.aspectX()
	z := math.Max(0.25, math.Min(64, v.zoom*f))
	if at != nil {
		midX, midY := float64(cr.X)+float64(cr.W)/2, float64(cr.Y)+float64(cr.H)/2
		ix := v.cx + (float64(at[0])-midX)/(v.zoom*ax)
		iy := v.cy + (float64(at[1])-midY)/v.zoom
		v.cx = ix - (float64(at[0])-midX)/(z*ax)
		v.cy = iy - (float64(at[1])-midY)/z
	}
	v.fit, v.zoom = false, z
	a.fjLink(i)
}

func (a *App) fjPan(i int, dx, dy float64) {
	e := a.fj
	v := &e.views[i]
	v.fit = false
	v.cx += dx
	v.cy += dy
	a.fjLink(i)
}

func (a *App) fjLink(i int) {
	e := a.fj
	e.focus = i
	if a.fjSet().LinkViews {
		e.views[1-i] = e.views[i]
	}
}

func (a *App) fjPreviewInput(i int, cr gfx.Rect, has bool) {
	e := a.fj
	in := &a.in
	u := &a.ui
	v := &e.views[i]
	ax := e.aspectX()
	over := u.hover(cr)
	if over && has {
		midX, midY := float64(cr.X)+float64(cr.W)/2, float64(cr.Y)+float64(cr.H)/2
		ix := int(math.Floor(v.cx + (float64(in.MX)+0.5-midX)/(v.zoom*ax)))
		iy := int(math.Floor(v.cy + (float64(in.MY)+0.5-midY)/v.zoom))
		if ix >= 0 && iy >= 0 && ix < 320 && iy < 200 {
			e.hoverV, e.hoverX, e.hoverY = i+1, ix, iy
		}
	}
	if u.blocked {
		return
	}
	if over && in.Wheel != 0 && !u.wheelUsed && has {
		u.wheelUsed = true
		f := 1.25
		if in.Wheel < 0 {
			f = 0.8
		}
		a.fjZoom(i, f, &[2]int{in.MX, in.MY})
	}
	if over && in.Double && has {
		a.fjFitView(i)
		return
	}
	for b := 0; b <= 2; b += 2 {
		if over && in.Pressed[b] && e.dragV == 0 && u.active == "" {
			e.dragV, e.dragBtn, e.dragMoved, e.dragX, e.dragY = i+1, b, false, in.MX, in.MY
			e.focus = i
		}
	}
	if e.dragV == i+1 {
		b := e.dragBtn
		if in.Down[b] {
			dx, dy := in.MX-e.dragX, in.MY-e.dragY
			if abs(dx)+abs(dy) > 2 || e.dragMoved {
				if !e.dragMoved {
					dx, dy = 0, 0
				}
				e.dragMoved = true
				if has {
					if v.fit {
						v.cx, v.cy = 160, 100
					}
					a.fjPan(i, -float64(dx)/(v.zoom*ax), -float64(dy)/v.zoom)
				}
				e.dragX, e.dragY = in.MX, in.MY
			}
		} else {
			if b == 2 && !e.dragMoved && i == 0 && e.src != nil {
				a.fjStartReframe()
			}
			e.dragV = 0
		}
	}
}

// --- reframe in the preview -----------------------------------------------------------------

func (e *fjEditor) frameRatio() float64 {
	if r := e.st.Fit.Aspect.Ratio(); r > 0 {
		return r
	}
	return 1.6
}

func (a *App) fjStartReframe() {
	e := a.fj
	if e.src == nil || e.reframe {
		return
	}
	e.reframe = true
	e.rfBackup = e.st.Fit
	if !e.st.Fit.HasCrop {
		// start with the largest centred frame
		c := fjMaxCentred(e.src.W, e.src.H, e.frameRatio())
		e.st.Fit.Crop, e.st.Fit.HasCrop = c, true
	}
	e.st.Fit.Mode = fli.Fill
	if e.st.Fit.Aspect == fli.AspectFree {
		e.st.Fit.Aspect = fli.AspectPAL
	}
	e.fitDue = a.now
}

func (a *App) fjEndReframe(accept bool) {
	e := a.fj
	if !e.reframe {
		return
	}
	e.reframe = false
	e.rfDrag = 0
	if !accept {
		e.st.Fit = e.rfBackup
		a.fjStatus("Reframe cancelled")
	} else {
		if e.views[0].fit && a.fjSet().LinkViews {
			e.views[1] = e.views[0]
		}
		a.fjStatus("Frame applied")
	}
}

func fjMaxCentred(w, h int, ratio float64) fli.Rect {
	cw, ch := w, h
	if ratio > 0 {
		if float64(w)/float64(h) > ratio {
			cw = max(1, int(math.Round(float64(h)*ratio)))
		} else {
			ch = max(1, int(math.Round(float64(w)/ratio)))
		}
	}
	return fli.Rect{X: (w - cw) / 2, Y: (h - ch) / 2, W: cw, H: ch}
}

func fjClampRect(r fli.Rect, w, h int) fli.Rect {
	r.W = max(1, min(r.W, w))
	r.H = max(1, min(r.H, h))
	r.X = max(0, min(r.X, w-r.W))
	r.Y = max(0, min(r.Y, h-r.H))
	return r
}

// fjReframeView: the whole original with the frame.
func (a *App) fjReframeView(cr gfx.Rect) {
	e := a.fj
	m := a.img
	in := &a.in
	u := &a.ui
	s := e.src
	sc := math.Min(float64(cr.W-16)/float64(s.W), float64(cr.H-16)/float64(s.H))
	ox := float64(cr.X) + (float64(cr.W)-float64(s.W)*sc)/2
	oy := float64(cr.Y) + (float64(cr.H)-float64(s.H)*sc)/2
	a.fjBlit(cr, s.Px, s.W, s.H, sc, sc, (float64(cr.X)+float64(cr.W)/2-ox)/sc, (float64(cr.Y)+float64(cr.H)/2-oy)/sc)
	c := e.st.Fit.Crop
	toS := func(x, y int) (int, int) { return int(ox + float64(x)*sc), int(oy + float64(y)*sc) }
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
	if u.blocked {
		return
	}
	px := (float64(in.MX) - ox) / sc
	py := (float64(in.MY) - oy) / sc
	ratio := e.frameRatio()
	over := u.hover(cr)
	set := func(r fli.Rect) {
		e.st.Fit.Crop = fjClampRect(r, s.W, s.H)
		e.fitDue = a.now + 120
	}
	if over && in.Wheel != 0 && !u.wheelUsed {
		u.wheelUsed = true
		f := 0.9
		if in.Wheel < 0 {
			f = 1.1
		}
		w := max(8, int(math.Round(float64(c.W)*f)))
		h := max(5, int(math.Round(float64(w)/ratio)))
		if h > s.H {
			h = s.H
			w = int(math.Round(float64(h) * ratio))
		}
		if w > s.W {
			w = s.W
			h = int(math.Round(float64(w) / ratio))
		}
		set(fli.Rect{X: c.X + (c.W-w)/2, Y: c.Y + (c.H-h)/2, W: w, H: h})
	}
	if over && in.Pressed[2] {
		a.fjEndReframe(true)
		return
	}
	if over && in.Pressed[0] && e.rfDrag == 0 {
		e.rfStart = [2]float64{px, py}
		e.rfOrig = c
		switch {
		case math.Hypot(float64(in.MX-x1), float64(in.MY-y1)) < 10:
			e.rfDrag = 2
		case fr.Contains(in.MX, in.MY):
			e.rfDrag = 1
		default:
			e.rfDrag = 3
		}
	}
	if e.rfDrag > 0 && in.Down[0] {
		dx, dy := px-e.rfStart[0], py-e.rfStart[1]
		o := e.rfOrig
		switch e.rfDrag {
		case 1:
			set(fli.Rect{X: o.X + int(math.Round(dx)), Y: o.Y + int(math.Round(dy)), W: o.W, H: o.H})
		case 2:
			w := max(8, o.W+int(math.Round(dx)))
			w = min(w, s.W-o.X)
			h := max(5, int(math.Round(float64(w)/ratio)))
			if o.Y+h > s.H {
				h = s.H - o.Y
				w = int(math.Round(float64(h) * ratio))
			}
			set(fli.Rect{X: o.X, Y: o.Y, W: w, H: h})
		case 3:
			w := max(8, int(math.Abs(dx)))
			h := max(5, int(math.Round(float64(w)/ratio)))
			x := int(math.Min(e.rfStart[0], px))
			y := int(e.rfStart[1])
			if py < e.rfStart[1] {
				y -= h
			}
			set(fli.Rect{X: x, Y: y, W: w, H: h})
		}
		a.needAnim = true
	}
}

// --- tool column ----------------------------------------------------------------------------

func (a *App) fjToolBtns() []toolBtn {
	e := a.fj
	set := a.fjSet()
	return []toolBtn{
		edToolBtn("fj_conv", "play", "Convert & save (Ctrl+Enter)", func() bool { return e.saveAfter }, a.fjConvertOrCancel),
		edToolBtn("fj_crop", "select", "Crop & scale … (Ctrl+K)", nil, func() { a.later(a.fjOpenCrop) }),
		edToolBtn("fj_rf", "quarter", "Choose the frame in the preview (Ctrl+R, or right click on the left preview)", func() bool { return e.reframe }, a.fjStartReframe),
		edToolBtn("fj_err", "eye", "Show the error map", func() bool { return e.showErr }, func() { e.showErr = !e.showErr }),
		toolBtn{},
		edToolBtn("fj_zi", "zoomin", "Zoom in (+)", nil, func() { a.fjZoom(e.focus, 1.25, nil) }),
		edToolBtn("fj_zo", "zoomout", "Zoom out (−)", nil, func() { a.fjZoom(e.focus, 0.8, nil) }),
		edToolBtn("fj_grid", "grid", "Pixel and cell grid when zoomed in", func() bool { return set.PixelGrid }, func() { set.PixelGrid = !set.PixelGrid; a.saveSettings() }),
		edToolBtn("fj_link", "symmetry", "Link: zoom and pan both previews together", func() bool { return set.LinkViews }, func() {
			set.LinkViews = !set.LinkViews
			a.saveSettings()
			if set.LinkViews {
				e.views[1-e.focus] = e.views[e.focus]
			}
		}),
		toolBtn{},
		edToolBtn("fj_undo", "undo", "Undo (Ctrl+Z)", nil, a.fjUndo),
		edToolBtn("fj_redo", "redo", "Redo (Ctrl+Y)", nil, a.fjRedo),
	}
}

func (a *App) fjToolExtra(x, y, w int) {
	e := a.fj
	u := &a.ui
	if u.Button("fj_tfit", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Fit") {
		a.fjFitView(e.focus)
	}
	u.Tip("fj_tfit", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Fit to the box (or double click)")
	y += 24
	if u.Button("fj_t4", gfx.Rect{X: x, Y: y, W: w, H: 22}, "4×") {
		a.fjSetZoom(e.focus, 4)
	}
	u.Tip("fj_t4", gfx.Rect{X: x, Y: y, W: w, H: 22}, "4 screen pixels per C64 pixel")
	y += 30
	// pan arrows
	step := func() (float64, float64) {
		v := e.views[e.focus]
		return 0.25 * 320 / math.Max(1, v.zoom), 0.25 * 200 / math.Max(1, v.zoom)
	}
	aw := (w - 4) / 3
	arrow := func(id, label, tip string, cx, cy int, dx, dy float64) {
		r := gfx.Rect{X: x + cx*(aw+2), Y: y + cy*24, W: aw, H: 22}
		if u.Button(id, r, label) {
			sx, sy := step()
			v := &e.views[e.focus]
			if v.fit {
				v.cx, v.cy = 160, 100
			}
			a.fjPan(e.focus, dx*sx, dy*sy)
		}
		u.Tip(id, r, tip)
	}
	arrow("fj_pu", "▲", "Pan up", 1, 0, 0, -1)
	arrow("fj_pl", "◀", "Pan left (or drag)", 0, 1, -1, 0)
	arrow("fj_pr", "▶", "Pan right", 2, 1, 1, 0)
	arrow("fj_pd", "▼", "Pan down", 1, 2, 0, 1)
}
