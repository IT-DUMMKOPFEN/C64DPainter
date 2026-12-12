package app

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/fli"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
	"c64dpainter/internal/muf"
)

// --- Mufflon (1.2) ---------------------------------------------------------------------------
//
// Mufflon 3.0, the high quality NUFLI / MUIFLI converter by Bitbreaker, Crossbow and DeeKay (GUI by enthusi,
// v3.0 by daddlerTL), inside the paint program. The converter is a port in internal/muf; this is the window,
// laid out after the original GUI with its two tabs.

// mufTab: the settings of one tab (NUFLI or MUIFLI), as the original GUI keeps them.
type mufTab struct {
	Src, Dst          int // index in muf.Palettes
	Prepare           bool
	PrepMode          int
	Dither, LumaRamp  bool
	Contrast          int // -100..100
	Brightness        int
	Gamma, Saturation int // 0..200, 100 = neutral
	WeightU, WeightV  int // 0..100
	Blended           bool
	// NUFLI
	FliBug, Multipass bool
	BlockSprite       int // -1 = none
	Deblock           bool
	// MUIFLI
	Inks, Papers, Sprites bool
	Deflicker, Brute      bool
	BugCol                int
}

func defaultMufTab(muifli bool) mufTab {
	t := mufTab{Src: 2, Dst: 2, Gamma: 100, Saturation: 100, WeightU: 25, WeightV: 50, FliBug: true, BlockSprite: -1}
	if muifli {
		t.Deflicker, t.Brute = true, true
	}
	return t
}

// mufState: everything that undo covers.
type mufState struct {
	Tab  int // 0 NUFLI, 1 MUIFLI
	T    [2]mufTab
	Fit  fjFit
	Prg  bool
	Asm  bool
	PalA bool
}

// MufSettings: lasting settings of the Mufflon window.
type MufSettings struct {
	Init   bool      `json:"init"`
	Tabs   [2]mufTab `json:"tabs"`
	Tab    int       `json:"tab"`
	Prg    bool      `json:"writePrg"`
	Asm    bool      `json:"writeAsm"`
	OutDir string    `json:"outputDir,omitempty"`
	Grid   bool      `json:"pixelGrid"`
	Link   bool      `json:"linkPreviews"`
	Layout int       `json:"layout"`
}

func (a *App) mufSet() *MufSettings {
	s := &a.set.Mufflon
	if !s.Init {
		*s = MufSettings{Init: true, Tabs: [2]mufTab{defaultMufTab(false), defaultMufTab(true)}, Prg: true, Asm: true, Grid: true, Link: true}
	}
	return s
}

type mufJob struct {
	preview bool
	key     mufKey
	start   time.Time
	cancel  atomic.Bool
	pct     atomic.Int32
	done    atomic.Bool
	res     *muf.Result
	err     error
	secs    float64
}

type mufKey struct {
	tab  mufTab
	ver  int
	muif bool
}

type mufEditor struct {
	open bool
	st   mufState
	last mufState
	undo []mufState
	redo []mufState
	// picture
	src     *fli.Source // PC picture
	raw     []byte      // interlace file (Gunpaint, Funpaint, Drazlace)
	rawType int
	rawPic  *fli.C64Picture
	rawPal  int
	srcName string
	srcPath string
	srcVer  int
	fitted  []uint32
	fitKey  struct {
		ver int
		fit fjFit
	}
	inVer int
	input []byte // what the converter gets
	// jobs and results
	pjob, cjob *mufJob
	prep       []uint32
	prepKey    mufKey
	res        *muf.Result
	resKey     mufKey
	resSecs    float64
	resTab     int
	lastKey    mufKey
	changedAt  int64
	saveAfter  bool
	imgs       [4][]uint32
	imgRes     [4]*muf.Result
	// views
	views     [2]fjView
	boxes     [2]gfx.Rect
	focus     int
	showOrig  bool
	right     int // 0 result, 1 error map, 2 flicker map
	dragV     int
	dragBtn   int
	dragMoved bool
	dragX     int
	dragY     int
	hoverV    int
	hoverX    int
	hoverY    int
	// output
	outDir, outBase string
	status          string
	statusT         int64
}

func (a *App) openMufflon() {
	a.commitOrCancelForHistory()
	a.menuOpen = -1
	if a.mf == nil {
		set := a.mufSet()
		e := &mufEditor{}
		e.st = mufState{Tab: set.Tab, T: set.Tabs, Fit: mufDefaultFit(), Prg: set.Prg, Asm: set.Asm}
		e.last = e.st
		e.views[0].fit, e.views[1].fit = true, true
		a.mf = e
	}
	a.mf.open = true
	a.setStatus("Mufflon")
}

func (a *App) closeMufflon() {
	e := a.mf
	e.open = false
	a.modal = nil
	set := a.mufSet()
	set.Tabs, set.Tab, set.Prg, set.Asm = e.st.T, e.st.Tab, e.st.Prg, e.st.Asm
	a.saveSettings()
	a.setStatus("Back to the picture")
}

// mufDefaultFit: like the original GUI, pictures of another size are stretched to 320×200 with nearest
// neighbour.
func mufDefaultFit() fjFit {
	return fjFit{Mode: fli.Stretch, Filter: fli.Nearest, Aspect: fli.AspectFree}
}

func (e *mufEditor) tab() *mufTab { return &e.st.T[e.st.Tab] }
func (e *mufEditor) muifli() bool { return e.st.Tab == 1 }

func (a *App) mufStatus(s string) { a.mf.status, a.mf.statusT = s, a.now }

// options: the options the original GUI passes to mufflon3.
func (e *mufEditor) options(preview bool) muf.Options {
	t := e.tab()
	o := muf.DefaultOptions()
	o.Src, o.Dest = muf.Palettes[clampI(t.Src, 0, 4)], muf.Palettes[clampI(t.Dst, 0, 4)]
	if e.raw != nil {
		o.In = e.rawType
		o.Rastered = !t.Blended
		o.Src = o.Dest
	}
	o.Brightness = float64(t.Brightness) / 100
	o.Contrast = float64(t.Contrast) / 100
	o.Gamma = float64(t.Gamma) / 100
	o.Saturation = float64(t.Saturation) / 100
	if t.Prepare {
		o.Prepare = true
		o.Dither = t.Dither
		o.LumaRamp = t.LumaRamp
		o.PrepMode = t.PrepMode
		if t.PrepMode == muf.PrepYUV {
			o.Weights[1], o.Weights[2] = float64(t.WeightU)/100, float64(t.WeightV)/100
		}
	}
	if e.muifli() {
		o.Out = muf.OutMUIFLI
		o.SecondInk, o.SecondPaper, o.SecondSprite = t.Inks, t.Papers, t.Sprites
		o.Deflicker, o.Bruteforce = t.Deflicker, t.Brute
		o.BugCol = t.BugCol
	} else {
		o.Out = muf.OutNUFLI
		o.Solid = 1
		o.FliBug, o.Multipass = t.FliBug, t.Multipass
		if t.BlockSprite >= 0 {
			o.BlockSpriteCol = t.BlockSprite
		}
		o.Deblock = t.Deblock
	}
	if preview {
		o.Out = muf.OutBMP
	}
	return o
}

// cmdLine: the same settings as options of the command line (also of the original mufflon3).
func (e *mufEditor) cmdLine() string {
	t := e.tab()
	var p []string
	add := func(s ...string) { p = append(p, s...) }
	if e.raw != nil {
		if e.rawType == muf.InDRL {
			add("--itype", "drl")
		} else {
			add("--itype", "ifli")
		}
		if t.Blended {
			add("--imode", "blended")
		} else {
			add("--imode", "rastered")
		}
	} else {
		add("--itype", "bmp")
	}
	if e.muifli() {
		add("--otype", "muifli")
	} else {
		add("--otype", "nufli", "--solid")
	}
	src := muf.PaletteCLINames[t.Src]
	if e.raw != nil {
		src = muf.PaletteCLINames[t.Dst]
	}
	add("--src-palette", src, "--dest-palette", muf.PaletteCLINames[t.Dst])
	add("--brightness", fmt.Sprintf("%1.2f", float64(t.Brightness)/100), "--contrast", fmt.Sprintf("%1.2f", float64(t.Contrast)/100),
		"--gamma", fmt.Sprintf("%1.2f", float64(t.Gamma)/100), "--saturation", fmt.Sprintf("%1.2f", float64(t.Saturation)/100))
	if t.Prepare {
		add("-p")
		if t.Dither {
			add("--dither")
		}
		if t.LumaRamp {
			add("--lumaramp")
		}
		if t.PrepMode == muf.PrepYUV {
			add("--weight_u", fmt.Sprintf("%1.2f", float64(t.WeightU)/100), "--weight_v", fmt.Sprintf("%1.2f", float64(t.WeightV)/100))
		}
		add("--prep_mode", []string{"rgb", "yuv", "hsl"}[t.PrepMode])
	}
	if e.muifli() {
		if t.Inks {
			add("--2ink")
		}
		if t.Papers {
			add("--2paper")
		}
		if t.Sprites {
			add("--2sprite")
		}
		if t.Deflicker {
			add("-d")
		}
		if t.Brute {
			add("-b")
		}
		add("--bugcol", itoa(t.BugCol))
	} else {
		if t.Multipass {
			add("--multipass")
		}
		if t.FliBug {
			add("--flibug")
		}
		if t.BlockSprite >= 0 {
			add("--block-sprite-col", itoa(t.BlockSprite))
		}
		if t.Deblock {
			add("--deblock")
		}
	}
	return strings.Join(p, " ")
}

// --- undo -------------------------------------------------------------------------------------

func (a *App) mufCommit() {
	e := a.mf
	if e.st == e.last || a.in.Down[0] || a.in.Down[2] {
		return
	}
	e.undo = append(e.undo, e.last)
	if len(e.undo) > 100 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
	e.last = e.st
}

func (a *App) mufUndo() {
	e := a.mf
	if n := len(e.undo); n > 0 {
		e.redo = append(e.redo, e.st)
		e.st = e.undo[n-1]
		e.undo = e.undo[:n-1]
		e.last = e.st
	}
}

func (a *App) mufRedo() {
	e := a.mf
	if n := len(e.redo); n > 0 {
		e.undo = append(e.undo, e.st)
		e.st = e.redo[n-1]
		e.redo = e.redo[:n-1]
		e.last = e.st
	}
}

// --- pipeline ---------------------------------------------------------------------------------

func (e *mufEditor) key() mufKey {
	k := mufKey{tab: *e.tab(), ver: e.inVer, muif: e.muifli()}
	// settings the converter does not get must not make the result outdated
	if !k.tab.Prepare {
		k.tab.Dither, k.tab.LumaRamp, k.tab.PrepMode = false, false, 0
	}
	if !k.tab.Prepare || k.tab.PrepMode != muf.PrepYUV {
		k.tab.WeightU, k.tab.WeightV = 0, 0
	}
	if e.raw != nil {
		k.tab.Src = 0
	} else {
		k.tab.Blended = false
	}
	return k
}

// previewKey: what the pre-convert picture depends on.
func (e *mufEditor) previewKey() mufKey {
	k := e.key()
	t := &k.tab
	t.FliBug, t.Multipass, t.BlockSprite, t.Deblock = false, false, 0, false
	t.Inks, t.Papers, t.Sprites, t.Deflicker, t.Brute, t.BugCol = false, false, false, false, false, 0
	return k
}

func (a *App) mufUpdate() {
	e := a.mf
	if e.src == nil && e.raw == nil {
		return
	}
	if e.raw == nil {
		fk := struct {
			ver int
			fit fjFit
		}{e.srcVer, e.st.Fit}
		if fk != e.fitKey {
			e.fitKey = fk
			e.fitted = fli.FitPicture(e.src, e.st.Fit.settings())
			buf := make([]byte, 320*200*3)
			for i, c := range e.fitted {
				buf[i*3], buf[i*3+1], buf[i*3+2] = byte(c>>16), byte(c>>8), byte(c)
			}
			e.input = buf
			e.inVer++
		}
	}
	// finished jobs
	for _, jp := range []**mufJob{&e.pjob, &e.cjob} {
		j := *jp
		if j == nil {
			continue
		}
		a.needAnim = true
		if !j.done.Load() {
			continue
		}
		*jp = nil
		switch {
		case j.cancel.Load():
			if !j.preview {
				a.mufStatus("Cancelled")
				e.saveAfter = false
			}
		case j.err != nil:
			if !j.preview {
				e.saveAfter = false
				a.host.Info(AppName, T("Conversion failed: ")+j.err.Error())
			}
		case j.preview:
			e.prep = mufRGB(j.res.Prepared)
			e.prepKey = j.key
		default:
			e.res, e.resKey, e.resSecs, e.resTab = j.res, j.key, j.secs, e.st.Tab
			e.prep = mufRGB(j.res.Prepared)
			e.prepKey = e.previewKey()
			a.mufStatus(fmt.Sprintf("Converted in %.1f s, overall error %.2f %%", j.secs, j.res.ErrorPct))
			if e.saveAfter {
				e.saveAfter = false
				a.mufWriteOutputs()
			}
		}
	}
	// live pre-convert preview
	pk := e.previewKey()
	if pk != e.lastKey {
		e.lastKey, e.changedAt = pk, a.now
	}
	if e.prepKey != pk && (e.pjob == nil || e.pjob.key != pk) {
		if a.now-e.changedAt >= 150 {
			a.mufStart(true)
		} else {
			a.needAnim = true
		}
	}
}

func mufRGB(b []byte) []uint32 {
	out := make([]uint32, len(b)/3)
	for i := range out {
		out[i] = uint32(b[i*3])<<16 | uint32(b[i*3+1])<<8 | uint32(b[i*3+2])
	}
	return out
}

func (a *App) mufStart(preview bool) {
	e := a.mf
	in := e.input
	if e.raw != nil {
		in = e.raw
	}
	if in == nil {
		return
	}
	j := &mufJob{preview: preview, start: time.Now()}
	if preview {
		j.key = e.previewKey()
		if e.pjob != nil {
			e.pjob.cancel.Store(true)
		}
		e.pjob = j
	} else {
		j.key = e.key()
		if e.cjob != nil {
			e.cjob.cancel.Store(true)
		}
		e.cjob = j
	}
	o := e.options(preview)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				j.err = fmt.Errorf("%v", r)
			}
			j.done.Store(true)
		}()
		res, err := muf.Convert(in, o, func(p int) bool {
			j.pct.Store(int32(p))
			return j.cancel.Load()
		})
		j.res, j.err = res, err
		j.secs = time.Since(j.start).Seconds()
	}()
	a.needAnim = true
}

func (e *mufEditor) upToDate() bool { return e.res != nil && e.resKey == e.key() }

// mufConvertOrCancel: Convert & save (Ctrl+Enter).
func (a *App) mufConvertOrCancel() {
	e := a.mf
	if e.cjob != nil {
		e.cjob.cancel.Store(true)
		e.saveAfter = false
		return
	}
	if e.src == nil && e.raw == nil {
		a.host.Info(AppName, "Please open a picture first.")
		return
	}
	if e.upToDate() {
		a.mufWriteOutputs()
		return
	}
	e.saveAfter = true
	a.mufStart(false)
	a.mufStatus("Converting …")
}

// --- frame ------------------------------------------------------------------------------------

func (a *App) mufFrame() {
	e := a.mf
	a.edBegin(a.mufKeys)
	if !e.open {
		return
	}
	a.mufUpdate()
	L := a.edLayout()
	a.edCanvasBack(L.area)
	a.mufPreviews(L.area)
	a.edPanel("mf.left", L.left, true, a.mufLeft)
	a.edPanel("mf.right", L.right, false, a.mufRight)
	a.edTools(L.tools, a.mufToolBtns(), a.mufToolExtra)
	left := e.status
	if a.status != "" && a.now-a.statusTime < 5000 && a.statusTime > e.statusT {
		left = a.status
	}
	if left == "" {
		left = "Open a picture: File → Open picture, or drop a file onto the window"
	}
	mid := ""
	if e.hoverV > 0 {
		mid = fmt.Sprintf("x %3d  y %3d", e.hoverX, e.hoverY)
	}
	right := []string{"NUFLI", "MUIFLI"}[e.st.Tab]
	if j := e.cjob; j != nil {
		right = fmt.Sprintf("Converting … %d %%", j.pct.Load())
	} else if e.res != nil {
		right += T(fmt.Sprintf("  ·  overall error %.2f %%", e.res.ErrorPct))
		if !e.upToDate() {
			right += "  ·  " + T("outdated")
		}
	}
	a.edStatus(L.status, left, mid, right)
	a.edMenus("Mufflon 3.0", "mufflon", a.mufMenus(), "Close Mufflon", a.closeMufflon)
	a.edEnd()
	a.mufCommit()
}

func (a *App) mufKeys() {
	for _, k := range a.in.Keys {
		m := k.Mods
		switch {
		case m.Ctrl && k.Key == KeyEnter:
			a.mufConvertOrCancel()
		case m.Ctrl && k.Key == 'Z' && !m.Shift:
			a.mufUndo()
		case m.Ctrl && (k.Key == 'Y' || (k.Key == 'Z' && m.Shift)):
			a.mufRedo()
		case m.Ctrl && k.Key == 'O':
			a.later(a.mufOpenPicture)
		case m.Ctrl && k.Key == 'K':
			a.later(a.mufOpenCrop)
		case k.Key == KeyF1:
			a.openHelp("mufflon")
		case k.Key == KeyPlus:
			a.mufZoom(a.mf.focus, 1.25, nil)
		case k.Key == KeyMinus:
			a.mufZoom(a.mf.focus, 0.8, nil)
		}
	}
}

// --- previews ---------------------------------------------------------------------------------

func (e *mufEditor) aspectX() float64 {
	if e.st.PalA {
		return 0.9365
	}
	return 1
}

func (a *App) mufPreviews(area gfx.Rect) {
	e := a.mf
	area = area.Inset(8)
	ax := e.aspectX()
	const head = 26
	side := func(w, h int) float64 { return math.Min(float64(w)/(320*ax), float64(h-head)/200) }
	sideBySide := side((area.W-8)/2, area.H) >= side(area.W, (area.H-8)/2)
	switch a.mufSet().Layout {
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
		a.mufPreviewBox(i, e.boxes[i])
	}
	if !a.in.Down[0] && !a.in.Down[2] {
		e.dragV = 0
	}
}

func (a *App) mufImage(i int) ([]uint32, string) {
	e := a.mf
	if i == 0 {
		if e.src == nil && e.raw == nil {
			return nil, "Open or drop a picture (File → Open picture)"
		}
		if e.showOrig {
			if e.raw != nil {
				if e.rawPic != nil {
					if e.imgs[0] == nil || e.rawPal != e.tab().Dst {
						e.rawPal = e.tab().Dst
						e.imgs[0] = e.rawPic.Render(muf2fli(muf.Palettes[clampI(e.rawPal, 0, 4)]))
					}
					return e.imgs[0], ""
				}
				return e.prep, ""
			}
			return e.fitted, ""
		}
		if e.prep == nil {
			return nil, "Preparing …"
		}
		return e.prep, ""
	}
	if e.res == nil {
		if e.cjob != nil {
			return nil, "Converting …"
		}
		return nil, "Convert & save (Ctrl+Enter) shows the result here"
	}
	k := e.right + 1
	if k == 3 && e.res.FlickMap == nil {
		k = 1
	}
	if e.imgRes[k] != e.res {
		e.imgRes[k] = e.res
		switch k {
		case 1:
			e.imgs[1] = mufRGB(e.res.Rendered)
		case 2:
			e.imgs[2] = mufRGB(e.res.ErrorMap)
		default:
			e.imgs[3] = mufRGB(e.res.FlickMap)
		}
	}
	return e.imgs[k], ""
}

func muf2fli(p *muf.Palette) *fli.Palette {
	q := &fli.Palette{Name: p.Name}
	for i := 0; i < 16; i++ {
		q.RGB[i] = int(p.RGB[i][0])<<16 | int(p.RGB[i][1])<<8 | int(p.RGB[i][2])
	}
	return q
}

func (a *App) mufPreviewBox(i int, box gfx.Rect) {
	e := a.mf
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
		if radio("mf_vo", "Original", e.showOrig) {
			e.showOrig = true
		}
		if radio("mf_vp", "Pre-convert", !e.showOrig) {
			e.showOrig = false
		}
	} else {
		if radio("mf_vr", "Result", e.right == 0) {
			e.right = 0
		}
		if radio("mf_ve", "Error map", e.right == 1) {
			e.right = 1
		}
		if e.res != nil && e.res.FlickMap != nil || e.muifli() {
			if radio("mf_vf", "Flicker map", e.right == 2) {
				e.right = 2
			}
		} else if e.right == 2 {
			e.right = 0
		}
	}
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
	id := fmt.Sprintf("mf_z%d_", i)
	btn(id+"4", "4×", "4 screen pixels per C64 pixel", func() { a.mufSetZoom(i, 4) })
	btn(id+"f", "Fit", "Fit to the box (or double click)", func() { a.mufFitView(i) })
	btn(id+"i", "+", "Zoom in (or mouse wheel)", func() { a.mufZoom(i, 1.25, nil) })
	btn(id+"o", "−", "Zoom out", func() { a.mufZoom(i, 0.8, nil) })
	cr := gfx.Rect{X: box.X + 1, Y: hr.Bottom() + 1, W: box.W - 2, H: box.Bottom() - hr.Bottom() - 2}
	m.Fill(cr, th.Bg)
	px, msg := a.mufImage(i)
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
		if a.mufSet().Grid {
			a.fjGrid(cr, v, ax, 1)
		}
		if i == 1 && !e.upToDate() {
			m.FillA(gfx.Rect{X: cr.X, Y: cr.Y, W: cr.W, H: 18}, th.Panel, 200)
			m.TextL(font.UI, gfx.Rect{X: cr.X + 6, Y: cr.Y, W: cr.W - 12, H: 18}, "outdated – the settings have changed", th.TextDim)
		}
	}
	if j := e.cjob; j != nil && i == 1 {
		pr := gfx.Rect{X: cr.X + cr.W/2 - 100, Y: cr.Bottom() - 26, W: 200, H: 16}
		m.Fill(pr, th.PanelAlt)
		m.Fill(gfx.Rect{X: pr.X, Y: pr.Y, W: pr.W * int(j.pct.Load()) / 100, H: pr.H}, th.Accent)
		m.Frame(pr, th.Border)
		m.TextC(font.UI, pr, fmt.Sprintf("%d %%", j.pct.Load()), th.Text)
	}
	a.mufPreviewInput(i, cr, px != nil)
}

func (a *App) mufFitView(i int) {
	a.mf.views[i].fit = true
	a.mufLink(i)
}

func (a *App) mufSetZoom(i int, z float64) {
	v := &a.mf.views[i]
	if v.fit {
		v.cx, v.cy = 160, 100
	}
	v.fit, v.zoom = false, z
	a.mufLink(i)
}

func (a *App) mufZoom(i int, f float64, at *[2]int) {
	e := a.mf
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
	a.mufLink(i)
}

func (a *App) mufLink(i int) {
	e := a.mf
	e.focus = i
	if a.mufSet().Link {
		e.views[1-i] = e.views[i]
	}
}

func (a *App) mufPreviewInput(i int, cr gfx.Rect, has bool) {
	e := a.mf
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
	if u.blocked || !has {
		return
	}
	if over && in.Wheel != 0 && !u.wheelUsed {
		u.wheelUsed = true
		f := 1.25
		if in.Wheel < 0 {
			f = 0.8
		}
		a.mufZoom(i, f, &[2]int{in.MX, in.MY})
	}
	if over && in.Double {
		a.mufFitView(i)
		return
	}
	for b := 0; b <= 2; b += 2 {
		if over && in.Pressed[b] && e.dragV == 0 && u.active == "" {
			e.dragV, e.dragBtn, e.dragMoved, e.dragX, e.dragY = i+1, b, false, in.MX, in.MY
			e.focus = i
		}
	}
	if e.dragV == i+1 && in.Down[e.dragBtn] {
		dx, dy := in.MX-e.dragX, in.MY-e.dragY
		if abs(dx)+abs(dy) > 2 || e.dragMoved {
			if !e.dragMoved {
				dx, dy = 0, 0
			}
			e.dragMoved = true
			if v.fit {
				v.cx, v.cy = 160, 100
			}
			v.fit = false
			v.cx -= float64(dx) / (v.zoom * ax)
			v.cy -= float64(dy) / v.zoom
			a.mufLink(i)
			e.dragX, e.dragY = in.MX, in.MY
		}
	}
}

// --- panels -----------------------------------------------------------------------------------

func (a *App) mufLeft(x, y, w int) int {
	e := a.mf
	u := &a.ui
	m := a.img
	th := a.th
	t := e.tab()
	var open bool
	bw := (w - 4) / 2
	for i, l := range []string{"NUFLI", "MUIFLI"} {
		r := gfx.Rect{X: x + i*(bw+4), Y: y + 6, W: bw, H: 28}
		if u.ButtonEx("mf_tab"+itoa(i), r, l, e.st.Tab == i, true) {
			e.st.Tab = i
			if i == 0 && e.right == 2 {
				e.right = 0
			}
		}
		u.Tip("mf_tab"+itoa(i), r, []string{"NUFLI: hires FLI over sprites, one picture (.nuf)", "MUIFLI: two MUFLI pictures shown alternately (.mui)"}[i])
	}
	y += 40
	y = a.fjText(x, y, w, []string{
		"Hires FLI over x-expanded sprites: a third colour per 48-pixel strip, colours in the FLI bug area too. NUFLI Editor format (.nuf).",
		"Two hires FLI pictures over sprites shown alternately: interlaced mix colours, little flicker. MUIFLI Editor format (.mui).",
	}[e.st.Tab], true)
	y += 4
	if y, open = a.edSection("mf.Picture", "Picture", y, 0); open {
		if e.src == nil && e.raw == nil {
			y = a.fjText(x, y, w, "Any PC picture (PNG, JPEG, GIF, BMP) – other sizes are stretched to 320×200 – or an IFLI (Gunpaint .gun, Funpaint .fun / .fp2) or Drazlace (.drl) picture.", true)
		} else {
			m.Text(font.UIB, x, y, gfx.Elide(font.UIB, e.srcName, w), th.Text)
			y += font.UIB.Height + 4
			if e.raw != nil {
				name := "Drazlace"
				if e.rawType == muf.InIFLI {
					name = "IFLI (Gunpaint / Funpaint)"
				}
				y = a.fjText(x, y, w, name, true)
			} else {
				y = a.fjText(x, y, w, fmt.Sprintf("%d × %d", e.src.W, e.src.H), true)
			}
		}
		if u.Button("mf_open", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Open …") {
			a.later(a.mufOpenPicture)
		}
		u.Tip("mf_open", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Open a picture (Ctrl+O) – or drop a file onto the window")
		if u.Button("mf_take", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Paint picture") {
			a.later(a.mufTakePicture)
		}
		u.Tip("mf_take", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Convert the picture of the paint program")
		y += 26
		cr := gfx.Rect{X: x, Y: y, W: w, H: 22}
		if u.ButtonEx("mf_crop", cr, "Crop & scale …", false, e.src != nil) {
			a.later(a.mufOpenCrop)
		}
		u.Tip("mf_crop", cr, "Choose the part of the picture and how it is scaled to 320×200 (Ctrl+K). Mufflon itself stretches every picture with nearest neighbour.")
		y += 28
		if e.raw != nil {
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 20}, "Input interlace processing", th.Text)
			y += 20
			if u.Radio("mf_ras", gfx.Rect{X: x, Y: y, W: bw, H: 20}, "Rastered", !t.Blended) {
				t.Blended = false
			}
			if u.Radio("mf_ble", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 20}, "Blended", t.Blended) {
				t.Blended = true
			}
			u.Tip("mf_ras", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Rastered: the two frames in alternating pixel columns (best for NUFLI) · Blended: the frames mixed")
			y += 26
		}
	}
	if y, open = a.edSection("mf.Pal", "Palettes", y, 0); open {
		names := []string{}
		for _, p := range muf.Palettes {
			names = append(names, p.Name)
		}
		sw := func(i int) []uint32 {
			var out []uint32
			for k := 0; k < 16; k++ {
				c := muf.Palettes[i].RGB[k]
				out = append(out, uint32(c[0])<<16|uint32(c[1])<<8|uint32(c[2]))
			}
			return out
		}
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Source palette", th.Text)
		y += 20
		src := t.Src
		if e.raw != nil {
			src = t.Dst
		}
		a.fjChooser("mf_src", gfx.Rect{X: x, Y: y, W: w, H: 22}, names, src, sw, "Source palette", e.raw == nil, func(i int) { t.Src = i })
		u.Tip("mf_src_t", gfx.Rect{X: x, Y: y, W: w, H: 22}, "The palette the picture was made with (for interlace pictures it is the destination palette)")
		y += 28
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Destination palette", th.Text)
		y += 20
		a.fjChooser("mf_dst", gfx.Rect{X: x, Y: y, W: w, H: 22}, names, t.Dst, sw, "Destination palette", true, func(i int) { t.Dst = i })
		u.Tip("mf_dst_t", gfx.Rect{X: x, Y: y, W: w, H: 22}, "The palette the converter matches the C64 colours with, and that shows the result")
		y += 30
	}
	if y, open = a.edSection("mf.Prep", "Prepare", y, 0); open && e.raw != nil {
		y = a.fjText(x, y, w, "Interlace pictures already have C64 colours: Mufflon does not prepare them.", true)
		y += 4
	} else if open {
		t.Prepare = u.Checkbox("mf_prep", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Prepare", t.Prepare)
		u.Tip("mf_prep", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Fit a picture that is not in C64 colours to C64-like colour gradients (needed for photos)")
		y += 24
		lw := font.UI.Width(T("Mode")) + 10
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: lw, H: 20}, "Mode", th.TextDim)
		rx := x + lw
		for i, l := range []string{"RGB", "YUV", "HSL"} {
			r := gfx.Rect{X: rx, Y: y, W: (w - lw) / 3, H: 20}
			if u.Radio("mf_pm"+itoa(i), r, l, t.PrepMode == i) && t.Prepare {
				t.PrepMode = i
			}
			rx += r.W
		}
		u.Tip("mf_pm_t", gfx.Rect{X: x, Y: y, W: lw, H: 20}, "RGB and YUV: nearest colours · HSL: picks one of seven C64 colour gradients by hue")
		y += 24
		if v := u.Checkbox("mf_dith", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Dither", t.Dither); t.Prepare {
			t.Dither = v
		}
		u.Tip("mf_dith", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Floyd-Steinberg dithering while preparing")
		y += 22
		if v := u.Checkbox("mf_luma", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Respect luma ramp", t.LumaRamp); t.Prepare {
			t.LumaRamp = v
		}
		y += 24
		if t.Prepare && t.PrepMode == muf.PrepYUV {
			y = a.fjSlider("mf_wu", x, y, w, "Weight U", &t.WeightU, 0, 100, 25, "", "How much the U colour difference counts (YUV)")
			y = a.fjSlider("mf_wv", x, y, w, "Weight V", &t.WeightV, 0, 100, 50, "", "How much the V colour difference counts (YUV)")
		}
	}
	if y, open = a.edSection("mf.Adj", "Contrast & colours", y, 0); open {
		y = a.fjSlider("mf_con", x, y, w, "Contrast", &t.Contrast, -100, 100, 0, "", "")
		y = a.fjSlider("mf_bri", x, y, w, "Brightness", &t.Brightness, -100, 100, 0, "", "")
		y = a.fjSlider("mf_gam", x, y, w, "Gamma", &t.Gamma, 0, 200, 100, "", "100 = unchanged")
		y = a.fjSlider("mf_sat", x, y, w, "Saturation", &t.Saturation, 0, 200, 100, "", "100 = unchanged, 0 = grey")
		y = a.fjDefaults("mf_adjd", x, y, w, func() {
			d := defaultMufTab(e.muifli())
			t.Contrast, t.Brightness, t.Gamma, t.Saturation = d.Contrast, d.Brightness, d.Gamma, d.Saturation
			t.Prepare, t.PrepMode, t.Dither, t.LumaRamp, t.WeightU, t.WeightV = d.Prepare, d.PrepMode, d.Dither, d.LumaRamp, d.WeightU, d.WeightV
		})
	}
	return y
}

func (a *App) mufRight(x, y, w int) int {
	e := a.mf
	u := &a.ui
	m := a.img
	th := a.th
	t := e.tab()
	var open bool
	colNames := []string{}
	for c := 0; c < 16; c++ {
		colNames = append(colNames, fmt.Sprintf("%d %s", c, T(c64.ColorNames[c])))
	}
	dst := muf.Palettes[clampI(t.Dst, 0, 4)]
	swatch := func(i int) []uint32 {
		c := dst.RGB[i]
		return []uint32{uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])}
	}
	cb := func(id string, v *bool, label, tip string) {
		*v = u.Checkbox(id, gfx.Rect{X: x, Y: y, W: w, H: 20}, label, *v)
		if tip != "" {
			u.Tip(id, gfx.Rect{X: x, Y: y, W: w, H: 20}, tip)
		}
		y += 24
	}
	if !e.muifli() {
		if y, open = a.edSection("mf.NUFLI", "NUFLI", y, 0); open {
			cb("mf_bug", &t.FliBug, "Fill the FLI bug area", "Also fill the leftmost 24 pixels (the FLI bug area) with the extra sprites – highly recommended")
			cb("mf_mp", &t.Multipass, "FLI bug multiple passes (slow)", "Try all orders of the FLI bug sprite colours")
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Don't use for sprites", th.Text)
			y += 20
			names := append([]string{T("None")}, colNames...)
			a.fjChooser("mf_blk", gfx.Rect{X: x, Y: y, W: w, H: 22}, names, t.BlockSprite+1, func(i int) []uint32 {
				if i == 0 {
					return nil
				}
				return swatch(i - 1)
			}, "Don't use for sprites", true, func(i int) { t.BlockSprite = i - 1 })
			u.Tip("mf_blk_t", gfx.Rect{X: x, Y: y, W: w, H: 22}, "The sprites never get this colour (option --block-sprite-col)")
			y += 28
			cb("mf_deb", &t.Deblock, "Deblock (very slow)", "Spread the error between neighbouring pixels while choosing (option --deblock)")
		}
	} else if y, open = a.edSection("mf.MUIFLI", "MUIFLI", y, 0); open {
		m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Frame-individual colours", th.Text)
		y += 22
		cb("mf_2i", &t.Inks, "Different inks", "")
		cb("mf_2p", &t.Papers, "Different papers", "")
		cb("mf_2s", &t.Sprites, "Different sprites", "")
		y = a.fjText(x, y, w, "Checking these increases render time and flicker, but reduces bugs.", true)
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 100, H: 22}, "FLI bug colour", th.Text)
		a.fjChooser("mf_bc", gfx.Rect{X: x + 100, Y: y, W: w - 100, H: 22}, colNames, t.BugCol, swatch, "FLI bug colour", true, func(i int) { t.BugCol = i })
		y += 28
		cb("mf_defl", &t.Deflicker, "Deflicker", "Sort the pixel combinations of the two frames so that the picture flickers less")
		cb("mf_brute", &t.Brute, "Brute force sprite colours", "Try all sprite colours: slow, but better")
	}
	if y, open = a.edSection("mf.Out", "Output", y, 0); open {
		ext := []string{".nuf", ".mui"}[e.st.Tab]
		if e.src == nil && e.raw == nil {
			y = a.fjText(x, y, w, "The files get the name of the picture.", true)
		} else {
			y = a.fjText(x, y, w, gfx.Elide(font.UI, filepath.Join(e.outFolder(a), e.outName()+ext), w*2-20), false)
		}
		if u.ButtonEx("mf_outc", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Output file …", false, e.src != nil || e.raw != nil) {
			a.later(a.mufChooseOutput)
		}
		y += 28
		y = a.fjText(x, y, w, []string{"The NUFLI Editor file (.nuf) is always written. It starts with SYS 12288.", "The MUIFLI Editor file (.mui) is always written. It starts with SYS 12288."}[e.st.Tab], true)
		cb("mf_wprg", &e.st.Prg, "Runnable .prg (LOAD and RUN)", "The same file with a BASIC line in front, so that RUN starts it")
		cb("mf_wasm", &e.st.Asm, "ACME source (.asm)", "acme -f cbm -o name.prg name.asm gives exactly the .prg")
		y += 2
		label := "Convert & save"
		busy := e.cjob != nil
		if busy {
			label = "Cancel"
		}
		br := gfx.Rect{X: x, Y: y, W: w, H: 30}
		if u.ButtonEx("mf_go", br, label, !busy, e.src != nil || e.raw != nil) {
			a.mufConvertOrCancel()
		}
		u.Tip("mf_go", br, "Convert and write the files · Ctrl+Enter · this can take a while")
		y += 36
		if j := e.cjob; j != nil {
			pr := gfx.Rect{X: x, Y: y, W: w, H: 12}
			m.Fill(pr, th.PanelAlt)
			m.Fill(gfx.Rect{X: x, Y: y, W: w * int(j.pct.Load()) / 100, H: 12}, th.Accent)
			m.Frame(pr, th.Border)
			y += 18
		}
		if e.res != nil {
			y = a.fjText(x, y, w, fmt.Sprintf("Converted in %.1f s, overall error %.2f %%", e.resSecs, e.res.ErrorPct), true)
			y = a.fjText(x, y, w, fmt.Sprintf("Erroneous pixels (error > 10): %d", e.res.ErrPixels), true)
		}
	}
	if y, open = a.edSection("mf.Exp", "Export", y, 0); open {
		bw := (w - 4) / 2
		has := e.res != nil
		btn := func(i int, id, label, tip string, ok bool, f func()) {
			r := gfx.Rect{X: x + (i%2)*(bw+4), Y: y + (i/2)*26, W: bw, H: 22}
			if u.ButtonEx(id, r, label, false, ok) {
				a.later(f)
			}
			u.Tip(id, r, tip)
		}
		fileL := []string{".nuf …", ".mui …"}[e.resTab]
		btn(0, "mf_xf", fileL, "Save the editor file", has, func() { a.mufExport("file") })
		btn(1, "mf_xp", ".prg …", "Save the runnable program", has, func() { a.mufExport("prg") })
		btn(2, "mf_xa", "ACME .asm …", "Save the ACME source of the program", has, func() { a.mufExport("asm") })
		btn(3, "mf_xr", "PNG result …", "Save the result as PNG", has, func() { a.mufExport("result") })
		btn(4, "mf_xe", "PNG error map …", "Save the error map as PNG", has, func() { a.mufExport("error") })
		btn(5, "mf_xl", "PNG flicker map …", "Save the flicker map as PNG (MUIFLI)", has && e.res.FlickMap != nil, func() { a.mufExport("flicker") })
		btn(6, "mf_xc", "PNG pre-convert …", "Save the prepared picture as PNG", e.prep != nil, func() { a.mufExport("pre") })
		btn(7, "mf_cl", "Command line …", "The same settings as options of the command line", e.src != nil || e.raw != nil, func() { a.mufShowCmdLine() })
		y += 4*26 + 6
	}
	return y
}

// --- tools column -----------------------------------------------------------------------------

func (a *App) mufToolBtns() []toolBtn {
	e := a.mf
	set := a.mufSet()
	return []toolBtn{
		edToolBtn("mf_tconv", "play", "Convert & save (Ctrl+Enter)", func() bool { return e.cjob != nil }, a.mufConvertOrCancel),
		edToolBtn("mf_tcrop", "select", "Crop & scale … (Ctrl+K)", nil, func() { a.later(a.mufOpenCrop) }),
		edToolBtn("mf_terr", "eye", "Show the error map", func() bool { return e.right == 1 }, func() {
			if e.right == 1 {
				e.right = 0
			} else {
				e.right = 1
			}
		}),
		edToolBtn("mf_tgrid", "grid", "Pixel and cell grid when zoomed in", func() bool { return set.Grid }, func() { set.Grid = !set.Grid; a.saveSettings() }),
		toolBtn{},
		edToolBtn("mf_tzi", "zoomin", "Zoom in (+)", nil, func() { a.mufZoom(e.focus, 1.25, nil) }),
		edToolBtn("mf_tzo", "zoomout", "Zoom out (−)", nil, func() { a.mufZoom(e.focus, 0.8, nil) }),
		edToolBtn("mf_tlink", "symmetry", "Link: zoom and pan both previews together", func() bool { return set.Link }, func() {
			set.Link = !set.Link
			a.saveSettings()
			if set.Link {
				e.views[1-e.focus] = e.views[e.focus]
			}
		}),
		toolBtn{},
		edToolBtn("mf_tundo", "undo", "Undo (Ctrl+Z)", nil, a.mufUndo),
		edToolBtn("mf_tredo", "redo", "Redo (Ctrl+Y)", nil, a.mufRedo),
	}
}

func (a *App) mufToolExtra(x, y, w int) {
	e := a.mf
	u := &a.ui
	if u.Button("mf_tfit", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Fit") {
		a.mufFitView(e.focus)
	}
	y += 24
	if u.Button("mf_t4", gfx.Rect{X: x, Y: y, W: w, H: 22}, "4×") {
		a.mufSetZoom(e.focus, 4)
	}
}

// --- menus ------------------------------------------------------------------------------------

func (a *App) mufMenus() []*Menu {
	e := a.mf
	set := a.mufSet()
	has := func() bool { return e.src != nil || e.raw != nil }
	hasRes := func() bool { return e.res != nil }
	return []*Menu{
		{Title: "File", Items: []MenuItem{
			item("Open picture …", "Ctrl+O", func() { a.later(a.mufOpenPicture) }),
			item("Take the paint program's picture", "", func() { a.later(a.mufTakePicture) }),
			MenuItem{Label: "Crop & scale …", Key: "Ctrl+K", Action: func() { a.later(a.mufOpenCrop) }, Enabled: func() bool { return e.src != nil }},
			sep(),
			MenuItem{Label: "Convert & save", Key: "Ctrl+Enter", Action: a.mufConvertOrCancel, Enabled: has},
			sep(),
			head("Export"),
			MenuItem{Label: "Editor file (.nuf / .mui) …", Action: func() { a.later(func() { a.mufExport("file") }) }, Enabled: hasRes},
			MenuItem{Label: "C64 program (.prg) …", Action: func() { a.later(func() { a.mufExport("prg") }) }, Enabled: hasRes},
			MenuItem{Label: "ACME source (.asm) …", Action: func() { a.later(func() { a.mufExport("asm") }) }, Enabled: hasRes},
			MenuItem{Label: "PNG of the result …", Action: func() { a.later(func() { a.mufExport("result") }) }, Enabled: hasRes},
			MenuItem{Label: "PNG of the error map …", Action: func() { a.later(func() { a.mufExport("error") }) }, Enabled: hasRes},
			MenuItem{Label: "PNG of the flicker map …", Action: func() { a.later(func() { a.mufExport("flicker") }) }, Enabled: func() bool { return e.res != nil && e.res.FlickMap != nil }},
			MenuItem{Label: "PNG of the pre-converted picture …", Action: func() { a.later(func() { a.mufExport("pre") }) }, Enabled: func() bool { return e.prep != nil }},
			MenuItem{Label: "Command line …", Action: a.mufShowCmdLine, Enabled: has},
			sep(),
			item("Close Mufflon", "", func() { a.later(a.closeMufflon) }),
		}},
		{Title: "Edit", Items: []MenuItem{
			{Label: "Undo", Key: "Ctrl+Z", Action: a.mufUndo, Enabled: func() bool { return len(e.undo) > 0 }},
			{Label: "Redo", Key: "Ctrl+Y", Action: a.mufRedo, Enabled: func() bool { return len(e.redo) > 0 }},
			sep(),
			item("All settings of this tab to their defaults", "", func() { *e.tab() = defaultMufTab(e.muifli()) }),
		}},
		{Title: "View", Items: []MenuItem{
			check("NUFLI", "", func() bool { return e.st.Tab == 0 }, func() { e.st.Tab = 0 }),
			check("MUIFLI", "", func() bool { return e.st.Tab == 1 }, func() { e.st.Tab = 1 }),
			sep(),
			check("Original", "", func() bool { return e.showOrig }, func() { e.showOrig = true }),
			check("Pre-convert", "", func() bool { return !e.showOrig }, func() { e.showOrig = false }),
			check("Result", "", func() bool { return e.right == 0 }, func() { e.right = 0 }),
			check("Error map", "", func() bool { return e.right == 1 }, func() { e.right = 1 }),
			check("Flicker map", "", func() bool { return e.right == 2 }, func() { e.right = 2 }),
			sep(),
			check("Link the previews", "", func() bool { return set.Link }, func() { set.Link = !set.Link; a.saveSettings() }),
			check("Pixel grid when zoomed in", "", func() bool { return set.Grid }, func() { set.Grid = !set.Grid; a.saveSettings() }),
			check("PAL pixel aspect", "", func() bool { return e.st.PalA }, func() { e.st.PalA = !e.st.PalA }),
			sep(),
			check("Previews: automatic", "", func() bool { return set.Layout == 0 }, func() { set.Layout = 0; a.saveSettings() }),
			check("Previews side by side", "", func() bool { return set.Layout == 1 }, func() { set.Layout = 1; a.saveSettings() }),
			check("Previews one above the other", "", func() bool { return set.Layout == 2 }, func() { set.Layout = 2; a.saveSettings() }),
		}},
		{Title: "Help", Items: []MenuItem{
			item("Mufflon help", "F1", func() { a.openHelp("mufflon") }),
			sep(),
			item("About Mufflon …", "", func() { a.later(func() { a.modal = &mufAboutDialog{} }) }),
		}},
	}
}

// --- about ------------------------------------------------------------------------------------

type mufAboutDialog struct{}

func (d *mufAboutDialog) Title() string          { return "About Mufflon" }
func (d *mufAboutDialog) Size(a *App) (int, int) { return 720, 600 }
func (d *mufAboutDialog) Draw(a *App, r gfx.Rect) {
	defer a.trOff()()
	m := a.img
	th := a.th
	y := r.Y + 4
	center := func(f *font.Face, s string, c uint32, gap int) {
		m.Text(f, r.X+(r.W-f.Width(s))/2, y, s, c)
		y += f.Height + gap
	}
	center(font.H1, "Mufflon 3.0", th.Text, 4)
	center(font.Body, T("High Quality Commodore 64 Imageconverter (NUFLI and MUIFLI)"), th.Text, 12)
	para := func(s string, c uint32) {
		for _, ln := range wrapText(font.UI, T(s), r.W-20) {
			m.Text(font.UI, r.X+10, y, ln, c)
			y += font.UI.Height + 2
		}
		y += 6
	}
	credits := [][2]string{
		{"Bitbreaker/Metalvotze (Tobias Bindhammer)", "Mufflon converter code"},
		{"Crossbow/Crest (Roland Tögel)", "NUFLI and MUIFLI formats, C64 editors code"},
		{"DeeKay/Crest (Daniel Kottmair)", "idea, converter strategies, GUI design, sample pictures, readme"},
		{"enthusi/Onslaught (Martin Wendt)", "cross-platform Python GUI"},
		{"Mr.SID/HVSC", "MacOS X GUI code"},
		{"A Life in Hell", "Windows standalone EXE, CLI debugging"},
		{"daddlerTL (Tobias Laßmann)", "v3.0: palettes PALette, Colodore and custom, bug fix"},
	}
	col := 0
	for _, l := range credits {
		col = max(col, font.UIB.Width(l[0]))
	}
	col += 24
	for _, l := range credits {
		m.Text(font.UIB, r.X+10, y, l[0], th.Text)
		for i, ln := range wrapText(font.UI, T(l[1]), r.W-20-col) {
			if i > 0 {
				y += font.UI.Height + 1
			}
			m.Text(font.UI, r.X+10+col, y, ln, th.TextDim)
		}
		y += font.UI.Height + 4
	}
	y += 8
	para("Mufflon v2.0 (c) 2008-2014 by Crest & Metalvotze, GUI (c) 2010 Martin Wendt, v3.0 modified in 2023 by daddlerTL. Free to use (zlib-style license, see the folder Licenses).", th.Text)
	para("This is an altered version: C64 DPainter contains a port of the converter to Go that gives the same files as the original, a new window after the original GUI, and new: a runnable .prg and its ACME source for every picture.", th.Text)
	para("Thank you to Bitbreaker, Crossbow, DeeKay, enthusi, Mr.SID, A Life in Hell and daddlerTL for Mufflon and for making it free to use!", th.Text)
	by := r.Bottom() - 28
	if a.ui.ButtonEx("mfa_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "Close", true, true) {
		a.closeModal(false)
	}
}
