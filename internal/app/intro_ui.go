package app

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/c64emu"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
	"c64dpainter/internal/intro"
)

// --- Intro generator ---------------------------------------------------------------------------
//
// A logo made of characters, raster bars with a stable raster, a scroller with its own character set and
// SID music, built as a C64 program (.prg) and ACME source. The preview runs the generated program in a
// small C64 emulator (c64emu), so it shows what the C64 code really does.

// IntroSettings: lasting settings.
type IntroSettings struct {
	Init       bool   `json:"init"`
	LogoRow    int    `json:"logoRow"`
	ScrollRow  int    `json:"scrollRow"`
	Speed      int    `json:"speed"`
	BarPreset  int    `json:"bars"`
	BarsBorder bool   `json:"barsBorder"`
	BarStyle   int    `json:"barStyle"`   // pattern of a gradient bar
	BarGap     int    `json:"barGap"`     // black lines between gradient bars
	BarSpacing int    `json:"barSpacing"` // background lines between the colour lines
	BarsFixed  bool   `json:"barsFixed"`  // bars only BarRows rows high instead of up to the scroller
	BarRows    int    `json:"barRows"`
	Roll       int    `json:"roll"`
	Border     int    `json:"border"`
	ScrollCol  int    `json:"scrollSource"` // colour source of the scroller
	ScrollFade int    `json:"scrollFade"`   // columns of the edge fade
	ScrollLum  bool   `json:"scrollLum"`    // fade through all brightness levels
	ScrollAnim int    `json:"scrollAnim"`   // 0 still, otherwise the colours move with the text
	ScrollStep int    `json:"scrollStep"`   // frames per colour step
	PauseSec   int    `json:"pauseSec"`     // seconds of a {0} stop
	Text       string `json:"text"`
	Dir        string `json:"dir,omitempty"`
	Scale      int    `json:"previewScale"`
}

func (a *App) introSet() *IntroSettings {
	s := &a.set.Intro
	if !s.Init {
		*s = IntroSettings{Init: true, LogoRow: 1, ScrollRow: 22, Speed: 2, BarPreset: 0, BarsBorder: true, Roll: 2, BarGap: 2, BarRows: 8, ScrollFade: 4, ScrollStep: 3, PauseSec: 3,
			ScrollCol: 0, Text: "HELLO C64 FANS! THIS INTRO WAS MADE WITH THE C64 INTRO GENERATOR.   GREETINGS TO EVERYONE WHO STILL LOVES THE BREADBIN ...      "}
	}
	return s
}

type introKey struct {
	logo *intro.Logo
	font *[2048]byte
	sid  *intro.SID
	song int
	set  IntroSettings
}

type introEditor struct {
	open bool
	// logo
	src     *intro.Source
	srcName string
	img     image.Image // PNG source (to convert again for another mode)
	pngMC   bool
	area    image.Rectangle
	bg      int
	logo    *intro.Logo
	rep     *intro.LogoReport
	logoErr string
	// scroller
	font     *[2048]byte
	fontName string
	text     *introText
	// music
	sid     *intro.SID
	sidName string
	song    int
	// build and preview
	res       *intro.Result
	buildErr  string
	lastKey   introKey
	changedAt int64
	built     bool
	m         *c64emu.Machine
	paused    bool
	lastRun   time.Time
	view      int // 0 intro, 1 logo conversion
	status    string
	statusT   int64
	frameBuf  []uint32
}

// openIntro opens the window (standalone: the whole program).
func (a *App) openIntro() {
	a.menuOpen = -1
	if a.ig == nil {
		e := &introEditor{bg: 0, pngMC: true}
		set := a.introSet()
		e.text = &introText{text: []rune(set.Text)}
		f := [2048]byte{}
		copy(f[:], c64.CharsetUpper)
		e.font, e.fontName = &f, "C64 (upper case)"
		a.ig = e
		e.demoLogo(a)
	}
	a.ig.open = true
}

func (a *App) closeIntro() {
	a.ig.open = false
	a.introSet().Text = a.ig.text.String()
	a.saveSettings()
	if a.introOnly {
		a.host.Quit()
	}
}

// StartIntroOnly makes the program the stand-alone intro generator.
func (a *App) StartIntroOnly() {
	a.introOnly = true
	a.modal = nil // no mode window of the paint program
	a.openIntro()
}

func (a *App) introStatus(s string) { a.ig.status, a.ig.statusT = s, a.now }

// demoLogo: a small logo to start with, so the preview shows something right away: "C64 INTRO" in the
// large font of the program, doubled in height, with a colour ramp from top to bottom.
func (e *introEditor) demoLogo(a *App) {
	f := font.H1
	word := "C64 INTRO"
	tw := f.Width(word) + 4
	g := gfx.New(tw, f.Height+4)
	g.Text(f, 2, 2, word, 0xFFFFFF)
	px := make([]int, 320*200)
	ramp := []int{6, 4, 14, 14, 3, 3, 1, 1, 1, 3, 3, 14, 14, 4, 6}
	x0 := (320 - tw*2) / 2 &^ 1
	for y := 0; y < g.H*2 && y+8 < 200; y++ {
		col := ramp[min(len(ramp)-1, y*len(ramp)/(g.H*2))]
		for sx := 0; sx < tw; sx++ {
			if g.Pix[(y/2)*tw+sx]&0xFF > 110 {
				X := x0 + sx*2
				if X >= 0 && X+1 < 320 {
					px[(y+8)*320+X], px[(y+8)*320+X+1] = col, col
				}
			}
		}
	}
	e.src = &intro.Source{Px: px, MC: true, Name: "Demo logo", BG: 0}
	e.srcName = "Demo logo"
	e.bg = 0
	e.area = e.src.Bounds(0)
	e.convert(a)
}

// convert turns the logo area into characters.
func (e *introEditor) convert(a *App) {
	e.logo, e.rep, e.logoErr = nil, nil, ""
	if e.src == nil {
		return
	}
	r := e.area.Intersect(image.Rect(0, 0, 40, 25))
	if r.Dy() > 12 {
		r.Max.Y = r.Min.Y + 12
	}
	e.area = r
	lg, rep, err := intro.ConvertLogo(e.src, r, e.bg, a.pal)
	if err != nil {
		e.logoErr = err.Error()
		return
	}
	e.logo, e.rep = lg, rep
}

func (e *introEditor) key(a *App) introKey {
	s := *a.introSet()
	s.Text = e.text.String()
	s.Dir, s.Scale = "", 0
	return introKey{e.logo, e.font, e.sid, e.song, s}
}

func (e *introEditor) project(a *App) *intro.Project {
	s := a.introSet()
	p := &intro.Project{Logo: e.logo, LogoRow: s.LogoRow, ScrollRow: s.ScrollRow, Text: e.text.String(),
		Speed: s.Speed, Font: e.font[:], BarsBorder: s.BarsBorder, RollSpeed: s.Roll, Border: byte(s.Border),
		SID: e.sid, Song: e.song}
	p.Bars = introBarPattern(s)
	p.BarSpacing = clampI(s.BarSpacing, 0, 1)
	if s.BarsFixed && e.logo != nil {
		p.BarLines = 8 * clampI(s.BarRows, 1, max(1, s.ScrollRow-s.LogoRow-e.logo.H))
	}
	p.ScrollSeq = introScrollSeq(s, p.Bars, e.logoBG())
	p.ScrollFade, p.ScrollLum, p.ScrollStep = s.ScrollFade, s.ScrollLum, max(1, s.ScrollStep)
	p.ScrollAnim = min(1, max(0, s.ScrollAnim))
	p.Pause = 50 * clampI(s.PauseSec, 1, 10)
	return p
}

func (e *introEditor) logoBG() byte {
	if e.logo != nil {
		return e.logo.BG
	}
	return 0
}

// The scroller colour sources: fixed sequences, the gradients, the raster bar colours.
func introScrollNames() []string {
	var names []string
	for _, p := range intro.ScrollSources {
		names = append(names, T(p.Name))
	}
	for _, g := range intro.Gradients {
		names = append(names, T("Gradient")+": "+T(g.Name))
	}
	return append(names, T("Colours of the raster bars"))
}

func introScrollSource(i int, bars []byte, bg byte) []byte {
	n := len(intro.ScrollSources)
	switch {
	case i >= 0 && i < n:
		return intro.ScrollSources[i].Colors
	case i >= n && i < n+len(intro.Gradients):
		return intro.GradientScroll(intro.Gradients[i-n].Colors)
	}
	if b := intro.BarScroll(bars, bg); len(b) > 0 {
		return b
	}
	return []byte{1}
}

func introScrollSeq(s *IntroSettings, bars []byte, bg byte) []byte {
	return introScrollSource(clampI(s.ScrollCol, 0, len(introScrollNames())-1), bars, bg)
}

// The bar chooser: the fixed patterns, then the gradients, "No bars" last.
func introBarNames() []string {
	var names []string
	n := len(intro.BarPresets) - 1
	for _, p := range intro.BarPresets[:n] {
		names = append(names, T(p.Name))
	}
	for _, g := range intro.Gradients {
		names = append(names, T("Gradient")+": "+T(g.Name))
	}
	return append(names, T(intro.BarPresets[n].Name))
}

// introGradient: the gradient of chooser entry i, nil for a fixed pattern.
func introGradient(i int) []byte {
	i -= len(intro.BarPresets) - 1
	if i >= 0 && i < len(intro.Gradients) {
		return intro.Gradients[i].Colors
	}
	return nil
}

func introFixedBars(i int) []byte {
	n := len(intro.BarPresets) - 1
	if i >= 0 && i < n {
		return intro.BarPresets[i].Colors
	}
	return nil // "No bars"
}

func introBarPattern(s *IntroSettings) []byte {
	if g := introGradient(s.BarPreset); g != nil {
		return intro.GradientBars(g, s.BarStyle, s.BarGap)
	}
	return introFixedBars(s.BarPreset)
}

// fixRows keeps logo and scroller on the screen with a free row between them.
func (e *introEditor) fixRows(a *App) {
	s := a.introSet()
	h := 1
	if e.logo != nil {
		h = e.logo.H
	}
	s.LogoRow = clampI(s.LogoRow, 0, max(0, 23-h))
	s.ScrollRow = clampI(s.ScrollRow, s.LogoRow+h+1, 24)
}

func (e *introEditor) rebuild(a *App) {
	e.built = true
	e.res, e.buildErr = nil, ""
	if e.logo == nil {
		e.buildErr = "Open a logo first."
		if e.logoErr != "" {
			e.buildErr = e.logoErr
		}
		e.m = nil
		return
	}
	r, err := intro.Build(e.project(a))
	if err != nil {
		e.buildErr = err.Error()
		e.m = nil
		return
	}
	e.res = r
	e.restart()
}

func (e *introEditor) restart() {
	if e.res == nil {
		return
	}
	e.m = c64emu.New(e.res.PRG, uint16(e.res.Start))
	e.m.Run(2)
	e.lastRun = time.Now()
}

func (a *App) introUpdate() {
	e := a.ig
	e.fixRows(a)
	k := e.key(a)
	if k != e.lastKey {
		e.lastKey, e.changedAt = k, a.now
		e.built = false
	}
	if !e.built && a.now-e.changedAt >= 250 {
		e.rebuild(a)
	}
	if !e.built {
		a.needAnim = true
	}
	// the emulator runs at 50 frames per second
	if e.m != nil && !e.paused && !e.m.Stopped {
		n := int(time.Since(e.lastRun) / (20 * time.Millisecond))
		if n > 0 {
			e.m.Run(min(n, 6))
			e.lastRun = e.lastRun.Add(time.Duration(n) * 20 * time.Millisecond)
		}
		a.needAnim = true
	}
}

// --- frame -------------------------------------------------------------------------------------

func (a *App) introFrame() {
	e := a.ig
	a.edBegin(a.introKeys)
	if !e.open {
		return
	}
	a.introUpdate()
	L := a.edLayout()
	a.edCanvasBack(L.area)
	a.introPreview(L.area)
	a.edPanel("ig.left", L.left, true, a.introLeft)
	a.edPanel("ig.right", L.right, false, a.introRight)
	a.edTools(L.tools, a.introToolBtns(), nil)
	left := e.status
	if left == "" || a.now-e.statusT > 8000 {
		left = "Space in the preview ends the intro (on the C64 also the fire button in port 2) · the intro restarts by itself"
	}
	right := ""
	if e.res != nil {
		right = fmt.Sprintf(T("%d bytes  ·  $0801–$%04X"), len(e.res.PRG)-2, 0x0801+len(e.res.PRG)-3)
	} else if e.buildErr != "" {
		right = T("Not built")
	}
	a.edStatus(L.status, left, "", right)
	title := AppName
	if !a.introOnly {
		title = "Intro generator"
	}
	closeLabel := "Close the intro generator"
	if a.introOnly {
		closeLabel = "Quit"
	}
	a.edMenus(title, "intro", a.introMenus(), closeLabel, a.closeIntro)
	a.edEnd()
}

func (a *App) introKeys() {
	e := a.ig
	if e.text.focus {
		for _, r := range a.in.Chars {
			e.text.insert(r)
		}
	}
	for _, k := range a.in.Keys {
		m := k.Mods
		switch {
		case m.Ctrl && k.Key == 'O':
			a.later(a.introOpenLogo)
		case m.Ctrl && k.Key == 'S':
			a.later(func() { a.introSave("prg") })
		case m.Ctrl && k.Key == 'Q' && a.introOnly:
			a.later(a.closeIntro)
		case k.Key == KeyF1:
			a.modal = &introAboutDialog{}
		case e.text.focus:
			e.text.key(k)
		case k.Key == KeyEsc:
			e.text.focus = false
		}
	}
}

// --- preview -----------------------------------------------------------------------------------

func (a *App) introPreview(area gfx.Rect) {
	e := a.ig
	u := &a.ui
	m := a.img
	th := a.th
	area = area.Inset(10)
	// header with the view switch and the play controls
	hr := gfx.Rect{X: area.X, Y: area.Y, W: area.W, H: 26}
	x := hr.X
	radio := func(id, label string, on bool) bool {
		w := font.UI.Width(T(label)) + 26
		c := u.Radio(id, gfx.Rect{X: x, Y: hr.Y + 3, W: w, H: 20}, label, on)
		x += w + 8
		return c
	}
	if radio("ig_vi", "Intro (running)", e.view == 0) {
		e.view = 0
	}
	if radio("ig_vl", "Logo conversion", e.view == 1) {
		e.view = 1
	}
	box := gfx.Rect{X: area.X, Y: area.Y + 32, W: area.W, H: area.H - 32}
	m.Fill(box, th.Bg)
	if e.view == 1 {
		a.introLogoView(box)
		return
	}
	if e.m == nil {
		msg := e.buildErr
		if msg == "" {
			msg = "Building …"
		}
		for i, ln := range wrapText(font.UI, T(msg), box.W-40) {
			m.TextC(font.UI, gfx.Rect{X: box.X, Y: box.Y + box.H/2 - 20 + i*20, W: box.W, H: 20}, ln, th.TextDim)
		}
		return
	}
	if e.m.Stopped {
		e.restart()
	}
	// C64 picture, scaled with whole numbers when possible
	sw, sh := c64emu.ScreenW, c64emu.ScreenH
	sc := float64(min(box.W*100/sw, box.H*100/sh)) / 100
	if sc >= 3 {
		sc = float64(int(sc))
	}
	dw, dh := int(float64(sw)*sc), int(float64(sh)*sc)
	dx, dy := box.X+(box.W-dw)/2, box.Y+(box.H-dh)/2
	pal := a.pal
	for y := 0; y < dh; y++ {
		Y := dy + y
		if Y < m.Clip.Y || Y >= m.Clip.Y+m.Clip.H {
			continue
		}
		sy := int(float64(y) / sc)
		row := e.m.Pixels[sy*sw : sy*sw+sw]
		for x := 0; x < dw; x++ {
			X := dx + x
			if X < m.Clip.X || X >= m.Clip.X+m.Clip.W {
				continue
			}
			m.Pix[Y*m.W+X] = pal.Colors[row[int(float64(x)/sc)]&15]
		}
	}
	m.Frame(gfx.Rect{X: dx - 1, Y: dy - 1, W: dw + 2, H: dh + 2}, th.Border)
}

// introLogoView: the converted logo, cells whose colours had to change marked.
func (a *App) introLogoView(box gfx.Rect) {
	e := a.ig
	m := a.img
	th := a.th
	if e.src == nil {
		m.TextC(font.UI, box, T("Open a logo (File → Open logo)"), th.TextDim)
		return
	}
	px := append([]int(nil), e.src.Px...)
	if e.logo != nil {
		for i := range px {
			px[i] = e.bg
		}
		e.logo.Render(px, e.area.Min.X, e.area.Min.Y)
	}
	img := make([]uint32, len(px))
	for i, c := range px {
		img[i] = a.pal.Colors[c&15]
	}
	sc := max(1, min(box.W/320, box.H/200))
	dw, dh := 320*sc, 200*sc
	dx, dy := box.X+(box.W-dw)/2, box.Y+(box.H-dh)/2
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			m.Set(dx+x, dy+y, img[(y/sc)*320+x/sc])
		}
	}
	// area and changed cells
	ar := gfx.Rect{X: dx + e.area.Min.X*8*sc, Y: dy + e.area.Min.Y*8*sc, W: e.area.Dx() * 8 * sc, H: e.area.Dy() * 8 * sc}
	m.Frame(ar, th.Accent)
	if e.rep != nil {
		for _, i := range e.rep.ChangedCells {
			cx, cy := e.area.Min.X+i%e.area.Dx(), e.area.Min.Y+i/e.area.Dx()
			m.FrameA(gfx.Rect{X: dx + cx*8*sc, Y: dy + cy*8*sc, W: 8 * sc, H: 8 * sc}, 0xE03030, 220)
		}
	}
	m.Frame(gfx.Rect{X: dx - 1, Y: dy - 1, W: dw + 2, H: dh + 2}, th.Border)
}

// --- panels ------------------------------------------------------------------------------------

func (a *App) introLeft(x, y, w int) int {
	e := a.ig
	u := &a.ui
	m := a.img
	th := a.th
	s := a.introSet()
	var open bool
	bw := (w - 4) / 2
	if y, open = a.edSection("ig.logo", "Logo", y, 0); open {
		m.Text(font.UIB, x, y, gfx.Elide(font.UIB, e.srcName, w), th.Text)
		y += font.UIB.Height + 4
		if e.src != nil {
			kind := "Multicolour"
			if !e.src.MC {
				kind = "Hires"
			}
			y = a.fjText(x, y, w, T(kind)+" · "+fmt.Sprintf(T("area %d × %d characters"), e.area.Dx(), e.area.Dy()), true)
		}
		if e.logo != nil {
			y = a.fjText(x, y, w, fmt.Sprintf(T("Characters: %d of 255"), e.logo.Used), false)
			if e.rep.Changed > 0 {
				y = a.fjText(x, y, w, fmt.Sprintf(T("%d cells had to change colours (red in the logo conversion)"), e.rep.Changed), true)
			}
			if e.rep.Merged > 0 {
				y = a.fjText(x, y, w, fmt.Sprintf(T("%d similar characters merged to fit"), e.rep.Merged), true)
			}
		}
		if e.logoErr != "" {
			y = a.fjText(x, y, w, e.logoErr, false)
		}
		r := gfx.Rect{X: x, Y: y, W: w, H: 24}
		if u.Button("ig_open", r, "Open logo …") {
			a.later(a.introOpenLogo)
		}
		u.Tip("ig_open", r, "Koala (.kla), Art Studio (.art) or another C64 picture, or a PNG/JPEG/GIF/BMP (320 × 200) – Ctrl+O")
		y += 30
		if !a.introOnly && a.pic != nil {
			r := gfx.Rect{X: x, Y: y, W: w, H: 24}
			if u.Button("ig_usepic", r, "Use the current picture") {
				a.later(a.introUsePicture)
			}
			u.Tip("ig_usepic", r, "The picture you are painting becomes the logo")
			y += 30
		}
		if e.img != nil {
			if u.Radio("ig_pmc", gfx.Rect{X: x, Y: y, W: bw, H: 20}, "Multicolour", e.pngMC) && !e.pngMC {
				e.pngMC = true
				a.later(func() { e.loadImage(a) })
			}
			if u.Radio("ig_phr", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 20}, "Hires", !e.pngMC) && e.pngMC {
				e.pngMC = false
				a.later(func() { e.loadImage(a) })
			}
			u.Tip("ig_pmc", gfx.Rect{X: x, Y: y, W: w, H: 20}, "How the PNG is converted: like a Koala picture (colourful) or like an Art Studio picture (sharp)")
			y += 26
		}
	}
	if e.src != nil {
		if y, open = a.edSection("ig.area", "Logo area", y, 0); open {
			y = a.fjText(x, y, w, "The part of the picture that becomes the logo, in characters (at most 40 × 12).", true)
			spin := func(id, label string, v *int, lo, hi int) {
				m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 90, H: 22}, label, th.Text)
				n := u.Spinner(id, gfx.Rect{X: x + 92, Y: y, W: w - 92, H: 22}, *v, lo, hi, 1, "")
				if n != *v {
					*v = n
					a.later(func() { e.convert(a) })
				}
				y += 26
			}
			x0, y0, cw, ch := e.area.Min.X, e.area.Min.Y, e.area.Dx(), e.area.Dy()
			spin("ig_ax", "Left", &x0, 0, 39)
			spin("ig_ay", "Top", &y0, 0, 24)
			spin("ig_aw", "Width", &cw, 1, 40-x0)
			spin("ig_ah", "Height", &ch, 1, min(12, 25-y0))
			e.area = image.Rect(x0, y0, x0+cw, y0+ch)
			r := gfx.Rect{X: x, Y: y, W: w, H: 22}
			if u.Button("ig_aauto", r, "Find the logo automatically") {
				e.area = e.src.Bounds(e.bg)
				a.later(func() { e.convert(a) })
			}
			y += 28
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Background colour", th.Text)
			y += 20
			a.fjChooser("ig_bg", gfx.Rect{X: x, Y: y, W: w, H: 22}, introColorNames(), e.bg, a.introSwatch, "Background colour", true, func(i int) {
				e.bg = i
				e.convert(a)
			})
			y += 30
		}
	}
	if y, open = a.edSection("ig.pos", "Position on the screen", y, 0); open {
		h := 1
		if e.logo != nil {
			h = e.logo.H
		}
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Logo row", th.Text)
		s.LogoRow = u.Spinner("ig_lr", gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}, s.LogoRow, 0, max(0, 23-h), 1, "")
		y += 26
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Scroller row", th.Text)
		s.ScrollRow = u.Spinner("ig_sr", gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}, s.ScrollRow, s.LogoRow+h+1, 24, 1, "")
		y += 26
		s.BarsFixed = !u.Checkbox("ig_bfull", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Raster bars up to the scroller", !s.BarsFixed)
		y += 24
		if s.BarsFixed {
			free := max(1, s.ScrollRow-s.LogoRow-h)
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Bar rows", th.Text)
			s.BarRows = u.Spinner("ig_brows", gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}, clampI(s.BarRows, 1, free), 1, free, 1, "")
			y += 26
			y = a.fjText(x, y, w, "Rows 0–24. The raster bars start below the logo; the rows down to the scroller stay free.", true)
		} else {
			y = a.fjText(x, y, w, "Rows 0–24. The raster bars fill the rows between logo and scroller.", true)
		}
	}
	return y
}

func (a *App) introRight(x, y, w int) int {
	e := a.ig
	u := &a.ui
	m := a.img
	th := a.th
	s := a.introSet()
	var open bool
	if y, open = a.edSection("ig.text", "Scroll text", y, 0); open {
		bw := (w - 6*3) / 7
		tips := []string{"Stop the text (pause length below)", "Normal speed", "2× as fast", "3× as fast", "4× as fast", "5× as fast", "6× as fast"}
		for k, tok := range intro.SpeedTokens {
			br := gfx.Rect{X: x + k*(bw+3), Y: y, W: bw, H: 22}
			label := strings.Trim(tok, "{}")
			if u.Button("ig_tok"+label, br, label) {
				e.text.insertString(tok)
				e.text.focus = true
			}
			u.Tip("ig_tok"+label, br, T(tips[k])+" · "+tok)
		}
		y += 28
		tr := gfx.Rect{X: x, Y: y, W: w, H: 150}
		e.text.draw(a, "ig_text", tr)
		y += tr.H + 4
		n := 0
		for _, c := range intro.ScreenCodes(e.text.String()) {
			if c < intro.CodePause {
				n++
			}
		}
		y = a.fjText(x, y, w, fmt.Sprintf(T("%d characters · one pass about %d s"), n, (n*8+320)/max(1, s.Speed)/50), true)
		y = a.fjText(x, y, w, "Typed letters become capitals. Ä Ö Ü ß become AE OE UE SS.", true)
		y = a.fjText(x, y, w, "The buttons insert speed codes: 0 stops the text, 1 is the normal speed, +1 … +5 are faster. A code acts when it enters the screen at the right.", true)
		y = a.fjSlider("ig_pause", x, y, w, "Stop", &s.PauseSec, 1, 10, 3, " s", "How long the text stops at a {0} code")
		r := gfx.Rect{X: x, Y: y, W: w, H: 22}
		if u.Button("ig_tload", r, "Load text file …") {
			a.later(a.introLoadText)
		}
		y += 30
	}
	if y, open = a.edSection("ig.scroll", "Scroller", y, 0); open {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Font", th.Text)
		y += 20
		r := gfx.Rect{X: x, Y: y, W: w - 70, H: 22}
		m.Fill(r, th.PanelAlt)
		m.Frame(r, th.Border)
		m.TextL(font.UI, gfx.Rect{X: r.X + 6, Y: r.Y, W: r.W - 12, H: r.H}, gfx.Elide(font.UI, e.fontName, r.W-12), th.Text)
		if u.Button("ig_font", gfx.Rect{X: x + w - 66, Y: y, W: 66, H: 22}, "Load …") {
			a.later(a.introLoadFont)
		}
		u.Tip("ig_font", gfx.Rect{X: x + w - 66, Y: y, W: 66, H: 22}, "A font made with C64 DPainter (.c64font) or a C64 character set (.64c, .bin, .chr)")
		y += 28
		y = a.fjSlider("ig_speed", x, y, w, "Speed", &s.Speed, 1, 4, 2, " px", "Pixels per frame (50 frames per second)")
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Colours", th.Text)
		y += 20
		names := introScrollNames()
		bars := introBarPattern(s)
		a.fjChooser("ig_scol", gfx.Rect{X: x, Y: y, W: w, H: 22}, names, clampI(s.ScrollCol, 0, len(names)-1), func(i int) []uint32 {
			c := introScrollSource(i, bars, e.logoBG())
			return a.introSwatches(c, max(1, (len(c)+15)/16))
		}, "Scroller colours", true, func(i int) { s.ScrollCol = i })
		y += 28
		y = a.fjSlider("ig_sfade", x, y, w, "Edge fade", &s.ScrollFade, 0, 12, 4, "", "Columns at the left and right edge that fade to black")
		fades := []string{T("Keep the hue"), T("All brightness levels")}
		a.fjChooser("ig_slum", gfx.Rect{X: x, Y: y, W: w, H: 22}, fades, map[bool]int{true: 1}[s.ScrollLum], func(i int) []uint32 {
			col := intro.ScrollColumns([]byte{1}, 0, 12, i == 1)
			return a.introSwatches(col[:13], 1)
		}, "Edge fade", s.ScrollFade > 0, func(i int) { s.ScrollLum = i == 1 })
		y += 30
		if u.Checkbox("ig_sanim", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Colour movement", s.ScrollAnim > 0) {
			s.ScrollAnim = 1
		} else {
			s.ScrollAnim = 0
		}
		y += 24
		if s.ScrollAnim > 0 {
			y = a.fjSlider("ig_sstep", x, y, w, "Step every", &s.ScrollStep, 1, 10, 3, "", "Frames per step of the colours (50 frames per second)")
		}
		y = a.fjText(x, y, w, "The colours move in the direction of the text. Moving colours need a colour source with several colours, e.g. the colours of the raster bars.", true)
		y += 4
	}
	if y, open = a.edSection("ig.bars", "Raster bars", y, 0); open {
		names := introBarNames()
		a.fjChooser("ig_bars", gfx.Rect{X: x, Y: y, W: w, H: 22}, names, clampI(s.BarPreset, 0, len(names)-1), func(i int) []uint32 {
			if g := introGradient(i); g != nil {
				return a.introSwatches(intro.GradientBars(g, 0, 0), 1)
			}
			return a.introSwatches(introFixedBars(i), 1)
		}, "Raster bars", true, func(i int) { s.BarPreset = i })
		y += 28
		if g := introGradient(s.BarPreset); g != nil {
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Pattern", th.Text)
			y += 20
			styles := []string{}
			for _, st := range intro.BarStyles {
				styles = append(styles, T(st.Name))
			}
			a.fjChooser("ig_bstyle", gfx.Rect{X: x, Y: y, W: w, H: 22}, styles, clampI(s.BarStyle, 0, len(styles)-1), func(i int) []uint32 {
				b := intro.GradientBars(g, i, 0)
				return a.introSwatches(b, (len(b)+15)/16)
			}, "Pattern", true, func(i int) { s.BarStyle = i })
			y += 28
			y = a.fjSlider("ig_bgap", x, y, w, "Gap", &s.BarGap, 0, 16, 2, "", "Black raster lines between two bars")
			y = a.fjText(x, y, w, "Gradients and patterns after Daniel Krajzewicz, “Stretching the c64 Palette” (CC BY 4.0).", true)
		}
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Between the colour lines", th.Text)
		y += 20
		a.fjChooser("ig_bsp", gfx.Rect{X: x, Y: y, W: w, H: 22}, []string{T("No empty line"), T("1 line background colour")}, clampI(s.BarSpacing, 0, 1), nil,
			"Between the colour lines", true, func(i int) { s.BarSpacing = i })
		y += 26
		y = a.fjText(x, y, w, "With an empty line the bars become twice as high.", true)
		s.BarsBorder = u.Checkbox("ig_bb", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Bars also in the border", s.BarsBorder)
		y += 24
		y = a.fjSlider("ig_roll", x, y, w, "Rolling", &s.Roll, 0, 10, 2, "", "Frames per step of the rolling bars · 0 = still")
		y = a.fjText(x, y, w, "Stable raster: every line changes its colour in the same clock cycle, also on badlines.", true)
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Border colour", th.Text)
		y += 20
		a.fjChooser("ig_border", gfx.Rect{X: x, Y: y, W: w, H: 22}, introColorNames(), s.Border, a.introSwatch, "Border colour", true, func(i int) { s.Border = i })
		y += 30
	}
	if y, open = a.edSection("ig.music", "Music", y, 0); open {
		if e.sid == nil {
			y = a.fjText(x, y, w, "No music. A .sid file (PSID) that is played once per frame (1x speed).", true)
		} else {
			m.Text(font.UIB, x, y, gfx.Elide(font.UIB, e.sid.Title, w), th.Text)
			y += font.UIB.Height + 4
			y = a.fjText(x, y, w, e.sid.Author+" · "+e.sid.Released, true)
			y = a.fjText(x, y, w, fmt.Sprintf(T("$%04X–$%04X · init $%04X · play $%04X"), e.sid.Load, e.sid.Load+len(e.sid.Data)-1, e.sid.Init, e.sid.Play), true)
			if e.sid.Songs > 1 {
				m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 90, H: 22}, "Song", th.Text)
				e.song = u.Spinner("ig_song", gfx.Rect{X: x + 92, Y: y, W: w - 92, H: 22}, e.song+1, 1, e.sid.Songs, 1, fmt.Sprintf(T(" / %d"), e.sid.Songs)) - 1
				y += 26
			}
			y = a.fjText(x, y, w, "The preview has no sound.", true)
		}
		bw := (w - 4) / 2
		if u.Button("ig_sid", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Load SID …") {
			a.later(a.introLoadSID)
		}
		if u.ButtonEx("ig_nosid", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "No music", false, e.sid != nil) {
			e.sid, e.sidName = nil, ""
		}
		y += 30
	}
	if y, open = a.edSection("ig.out", "Save", y, 0); open {
		if e.buildErr != "" {
			y = a.fjText(x, y, w, e.buildErr, false)
		} else if e.res != nil {
			l := e.res.Layout
			y = a.fjText(x, y, w, fmt.Sprintf(T("Screen $%04X · logo characters $%04X · scroller characters $%04X · program $%04X–$%04X"),
				l.Screen, l.LogoChr, l.ScrChr, l.Code, e.res.CodeEnd-1), true)
		}
		bw := (w - 4) / 2
		if u.ButtonEx("ig_sprg", gfx.Rect{X: x, Y: y, W: bw, H: 28}, "Save .prg …", true, e.res != nil) {
			a.later(func() { a.introSave("prg") })
		}
		u.Tip("ig_sprg", gfx.Rect{X: x, Y: y, W: bw, H: 28}, "The intro as a C64 program: LOAD and RUN · Ctrl+S")
		if u.ButtonEx("ig_sasm", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 28}, "ACME .asm …", false, e.res != nil) {
			a.later(func() { a.introSave("asm") })
		}
		u.Tip("ig_sasm", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 28}, "acme -f cbm -o intro.prg intro.asm gives exactly the .prg")
		y += 36
	}
	return y
}

func introColorNames() []string {
	var n []string
	for c := 0; c < 16; c++ {
		n = append(n, fmt.Sprintf(T("%d %s"), c, T(c64.ColorNames[c])))
	}
	return n
}

func (a *App) introSwatch(i int) []uint32 { return []uint32{a.pal.Colors[i&15]} }

func (a *App) introSwatches(cols []byte, step int) []uint32 {
	var out []uint32
	for i := 0; i < len(cols) && len(out) < 16; i += step {
		out = append(out, a.pal.Colors[cols[i]&15])
	}
	if len(out) == 0 {
		out = []uint32{a.pal.Colors[0]}
	}
	return out
}

// --- tools and menus ---------------------------------------------------------------------------

func (a *App) introToolBtns() []toolBtn {
	e := a.ig
	return []toolBtn{
		edToolBtn("ig_tplay", "play", "Pause / play the preview", func() bool { return !e.paused }, func() {
			e.paused = !e.paused
			e.lastRun = time.Now()
		}),
		edToolBtn("ig_trest", "redo", "Start the intro again", nil, e.restart),
		toolBtn{},
		edToolBtn("ig_tview", "eye", "Show the logo conversion", func() bool { return e.view == 1 }, func() { e.view = 1 - e.view }),
		edToolBtn("ig_thelp", "help", "How it works (F1)", nil, func() { a.modal = &introAboutDialog{} }),
	}
}

func (a *App) introMenus() []*Menu {
	e := a.ig
	has := func() bool { return e.res != nil }
	file := []MenuItem{
		item("Open logo …", "Ctrl+O", func() { a.later(a.introOpenLogo) }),
		{Label: "Use the current picture", Action: func() { a.later(a.introUsePicture) }, Enabled: func() bool { return !a.introOnly && a.pic != nil }},
		item("Load scroll text …", "", func() { a.later(a.introLoadText) }),
		item("Load scroller font …", "", func() { a.later(a.introLoadFont) }),
		item("Load SID music …", "", func() { a.later(a.introLoadSID) }),
		sep(),
		{Label: "Save intro (.prg) …", Key: "Ctrl+S", Action: func() { a.later(func() { a.introSave("prg") }) }, Enabled: has},
		{Label: "Save ACME source (.asm) …", Action: func() { a.later(func() { a.introSave("asm") }) }, Enabled: has},
		{Label: "Save preview picture (.png) …", Action: func() { a.later(a.introSavePNG) }, Enabled: func() bool { return e.m != nil }},
	}
	if !a.introOnly {
		file = append(file, sep(), item("Close the intro generator", "", func() { a.later(a.closeIntro) }))
	}
	return []*Menu{
		{Title: "File", Items: file},
		{Title: "View", Items: []MenuItem{
			check("Intro (running)", "", func() bool { return e.view == 0 }, func() { e.view = 0 }),
			check("Logo conversion", "", func() bool { return e.view == 1 }, func() { e.view = 1 }),
			sep(),
			check("Pause", "", func() bool { return e.paused }, func() { e.paused = !e.paused; e.lastRun = time.Now() }),
			item("Start the intro again", "", e.restart),
		}},
		{Title: "Help", Items: []MenuItem{
			item("How it works", "F1", func() { a.modal = &introAboutDialog{} }),
		}},
	}
}

// --- files -------------------------------------------------------------------------------------

func (a *App) introDir() string {
	if d := a.introSet().Dir; d != "" {
		return d
	}
	return a.workDir()
}

func (a *App) introOpenLogo() {
	pats := []string{"*.png", "*.jpg", "*.jpeg", "*.gif", "*.bmp"}
	for _, x := range []string{"kla", "koa", "art", "ocp", "aas", "hpi", "drz", "gig", "mpic"} {
		pats = append(pats, "*."+x)
	}
	p, ok := a.host.OpenFile("Open logo", []Filter{
		{Name: "Logos (Koala, Art Studio, PNG …)", Pattern: strings.Join(pats, ";")},
		{Name: "All files", Pattern: "*"},
	}, a.introDir())
	if !ok {
		return
	}
	a.introLoadLogo(p)
}

// introUsePicture takes the picture of the paint program as the logo source.
func (a *App) introUsePicture() {
	if a.pic == nil {
		return
	}
	name, data := T("Picture")+".kla", a.pic.SaveKLA()
	if a.pic.Hires() {
		name, data = T("Picture")+".art", a.pic.SaveART(a.pal)
	}
	src, err := intro.SourceFromC64(name, data)
	if err != nil {
		a.host.Info(AppName, T("Could not read picture: ")+err.Error())
		return
	}
	e := a.ig
	e.img = nil
	e.src, e.srcName = src, name
	e.bg = src.Background()
	e.area = src.Bounds(e.bg)
	e.convert(a)
}

func (a *App) introLoadLogo(p string) {
	e := a.ig
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, T("Could not read picture: ")+err.Error())
		return
	}
	a.introSet().Dir = filepath.Dir(p)
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(p), "."))
	switch ext {
	case "png", "jpg", "jpeg", "gif", "bmp":
		img, err := decodeImage(data, p)
		if err != nil {
			a.host.Info(AppName, T("Could not read picture: ")+err.Error())
			return
		}
		e.img = img
		e.srcName = filepath.Base(p)
		e.loadImage(a)
		return
	}
	src, err := intro.SourceFromC64(p, data)
	if err != nil {
		a.host.Info(AppName, T("Could not read picture: ")+filepath.Base(p)+": "+err.Error())
		return
	}
	e.img = nil
	e.src, e.srcName = src, filepath.Base(p)
	e.bg = src.Background()
	e.area = src.Bounds(e.bg)
	e.convert(a)
	e.view = 1
	a.introStatus(T("Logo loaded: ") + e.srcName)
}

func (e *introEditor) loadImage(a *App) {
	e.src = intro.SourceFromImage(e.img, a.pal, e.pngMC)
	e.bg = e.src.Background()
	e.area = e.src.Bounds(e.bg)
	e.convert(a)
	e.view = 1
	a.introStatus(T("Logo loaded: ") + e.srcName)
}

func (a *App) introLoadText() {
	p, ok := a.host.OpenFile("Load scroll text", []Filter{{Name: "Text (*.txt)", Pattern: "*.txt"}, {Name: "All files", Pattern: "*"}}, a.introDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	a.ig.text.set(string(data))
}

func (a *App) introLoadFont() {
	p, ok := a.host.OpenFile("Load scroller font", []Filter{{Name: "Character sets (*.c64font, *.64c, *.bin, *.chr)", Pattern: "*.c64font;*.64c;*.bin;*.chr;*.font"}, {Name: "All files", Pattern: "*"}}, a.introDir())
	if !ok {
		return
	}
	a.introLoadFontFile(p)
}

// introLoadFontFile reads a C64 DPainter font (.c64font) or a raw character set and asks
// which characters the scroller should use.
func (a *App) introLoadFontFile(p string) {
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	d := &introFontDialog{name: filepath.Base(p)}
	if strings.EqualFold(filepath.Ext(p), ".c64font") {
		f, err := c64.LoadFont(data)
		if err != nil {
			a.host.Info(AppName, filepath.Base(p)+": "+T(err.Error()))
			return
		}
		copy(d.data[:], f.Data[:])
		d.multi, d.tile = f.Multi, f.Tile
	} else {
		switch {
		case len(data) == 2050 || len(data) == 1026 || len(data) == 4098:
			data = data[2:]
		case len(data) == 2048 || len(data) == 1024 || len(data) == 4096:
		default:
			a.host.Info(AppName, T("A character set has 2048 bytes (or 1024 for 128 characters), with or without load address."))
			return
		}
		copy(d.data[:], data)
	}
	a.later(func() { a.modal = d })
}

// introImportant: the screen codes of letters, digits and the usual punctuation
// (space ! " # $ % & ' ( ) + , - . / : ; = ?).
func introImportant(c int) bool {
	switch {
	case c >= 1 && c <= 26, c >= 48 && c <= 57:
		return true
	}
	return strings.ContainsRune(` !"#$%&'()+,-./:;=?`, rune(c))
}

// introFontDialog asks whether the whole character set or only the important characters are used.
type introFontDialog struct {
	name  string
	data  [2048]byte
	multi bool
	tile  int
}

func (d *introFontDialog) Title() string          { return T("Scroller font") }
func (d *introFontDialog) Size(a *App) (int, int) { return 600, 360 }
func (d *introFontDialog) Draw(a *App, r gfx.Rect) {
	m := a.img
	th := a.th
	y := r.Y + 6
	m.Text(font.UIB, r.X+12, y, gfx.Elide(font.UIB, d.name, r.W-24), th.Text)
	y += font.UIB.Height + 8
	for _, ln := range wrapText(font.UI, T("Which characters should the scroller use? The scroll text can show the first 64 characters (letters, digits, punctuation); the other characters of the set are not needed for it."), r.W-24) {
		m.Text(font.UI, r.X+12, y, ln, th.Text)
		y += font.UI.Height + 2
	}
	y += 8
	// the 64 characters, the important ones bright, the others dim
	const sc = 3
	x0 := r.X + (r.W-16*(8*sc+4))/2
	for c := 0; c < 64; c++ {
		cx, cy := x0+(c%16)*(8*sc+4), y+(c/16)*(8*sc+4)
		fg, bg := uint32(0xA5A5FF), uint32(0x4040E0)
		if !introImportant(c) {
			fg, bg = 0x707070, 0x303030
		}
		m.Fill(gfx.Rect{X: cx, Y: cy, W: 8 * sc, H: 8 * sc}, bg)
		for yy := 0; yy < 8; yy++ {
			b := d.data[c*8+yy]
			for xx := 0; xx < 8; xx++ {
				if b&(0x80>>xx) != 0 {
					m.Fill(gfx.Rect{X: cx + xx*sc, Y: cy + yy*sc, W: sc, H: sc}, fg)
				}
			}
		}
	}
	y += 4*(8*sc+4) + 6
	note := T("Blue: the important characters (letters, digits and + - ( ) . , : ; # ! \" $ % & / = ? ').")
	if d.multi {
		note += " " + T("This is a multicolour font; the scroller shows it in hires.")
	}
	if d.tile != 0 {
		note += " " + T("The font uses tiles of several characters; the scroller shows single characters.")
	}
	for _, ln := range wrapText(font.UI, note, r.W-24) {
		m.Text(font.UI, r.X+12, y, ln, th.TextDim)
		y += font.UI.Height + 2
	}
	by := r.Bottom() - 30
	use := func(important bool) {
		f := [2048]byte{}
		for c := 0; c < 64; c++ {
			if !important || introImportant(c) {
				copy(f[c*8:c*8+8], d.data[c*8:c*8+8])
			}
		}
		for i := 0; i < 8; i++ { // character 32 must be empty: it fills the free rows
			f[32*8+i] = 0
		}
		e := a.ig
		e.font, e.fontName = &f, d.name
		if important {
			e.fontName += " · " + T("important characters")
		}
		a.closeModal(false)
	}
	if a.ui.ButtonEx("igf_all", gfx.Rect{X: r.X + 12, Y: by, W: 200, H: 28}, "Whole character set", false, true) {
		use(false)
	}
	if a.ui.ButtonEx("igf_imp", gfx.Rect{X: r.X + 220, Y: by, W: 220, H: 28}, "Only the important characters", true, true) {
		use(true)
	}
	if a.ui.ButtonEx("igf_cancel", gfx.Rect{X: r.Right() - 110, Y: by, W: 98, H: 28}, "Cancel", false, true) {
		a.closeModal(true)
	}
}

func (a *App) introLoadSID() {
	p, ok := a.host.OpenFile("Load SID music", []Filter{{Name: "SID music (*.sid)", Pattern: "*.sid"}, {Name: "All files", Pattern: "*"}}, a.introDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	s, err := intro.ParseSID(data)
	if err != nil {
		a.host.Info(AppName, filepath.Base(p)+": "+err.Error())
		return
	}
	a.ig.sid, a.ig.sidName, a.ig.song = s, filepath.Base(p), s.StartSong-1
	if s.SongUsesCIA(data, a.ig.song) {
		a.host.Info(AppName, T("Note: this song is marked as timed by a CIA timer; in the intro it is played once per frame."))
	}
}

func (a *App) introSave(kind string) {
	e := a.ig
	if e.res == nil {
		return
	}
	name := "intro"
	if e.srcName != "" && e.srcName != "Demo logo" {
		name = fjSafeName(strings.TrimSuffix(e.srcName, filepath.Ext(e.srcName))) + "_intro"
	}
	flt := Filter{Name: "C64 program (*.prg)", Pattern: "*.prg"}
	if kind == "asm" {
		flt = Filter{Name: "ACME source (*.asm)", Pattern: "*.asm"}
	}
	p, ok := a.host.SaveFile("Save intro", []Filter{flt}, a.introDir(), name+"."+kind, kind)
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	if !strings.EqualFold(filepath.Ext(p), "."+kind) {
		p += "." + kind
	}
	data := e.res.PRG
	if kind == "asm" {
		data = []byte(e.res.Source)
	}
	if err := a.host.WriteFile(p, data); err != nil {
		a.host.Info(AppName, T("Writing failed: ")+err.Error())
		return
	}
	a.introSet().Dir = filepath.Dir(p)
	a.introStatus(T("Saved: ") + filepath.Base(p))
}

func (a *App) introSavePNG() {
	e := a.ig
	if e.m == nil {
		return
	}
	p, ok := a.host.SaveFile("Save preview picture", []Filter{{Name: "PNG (*.png)", Pattern: "*.png"}}, a.introDir(), "intro.png", "png")
	if !ok {
		return
	}
	px := make([]uint32, len(e.m.Pixels))
	for i, c := range e.m.Pixels {
		px[i] = a.pal.Colors[c&15]
	}
	img := image.NewRGBA(image.Rect(0, 0, c64emu.ScreenW, c64emu.ScreenH))
	for i, c := range px {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = byte(c>>16), byte(c>>8), byte(c), 255
	}
	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	if err == nil {
		err = a.host.WriteFile(FixDoubleExt(p), buf.Bytes())
	}
	if err != nil {
		a.host.Info(AppName, T("Writing failed: ")+err.Error())
	}
}

func (a *App) introDropped(p string) {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".sid":
		data, err := os.ReadFile(p)
		if err == nil {
			if s, err := intro.ParseSID(data); err == nil {
				a.ig.sid, a.ig.sidName, a.ig.song = s, filepath.Base(p), s.StartSong-1
			} else {
				a.host.Info(AppName, filepath.Base(p)+": "+err.Error())
			}
		}
	case ".txt":
		if data, err := os.ReadFile(p); err == nil {
			a.ig.text.set(string(data))
		}
	case ".c64font", ".64c", ".chr", ".bin":
		a.introLoadFontFile(p)
	default:
		a.introLoadLogo(p)
	}
}

// --- scroll text editor ------------------------------------------------------------------------

// introText: a small multi-line text editor; letters become capitals as they are typed.
type introText struct {
	text  []rune
	cur   int
	focus bool
	top   int // first visible line
	lines [][2]int
}

func (t *introText) String() string { return string(t.text) }

func (t *introText) set(s string) {
	s = strings.ToUpper(strings.ReplaceAll(s, "\r", ""))
	t.text, t.cur = []rune(s), 0
}

func (t *introText) insert(r rune) {
	if r < 32 || r == 127 {
		return
	}
	r = unicode.ToUpper(r)
	t.text = append(t.text[:t.cur], append([]rune{r}, t.text[t.cur:]...)...)
	t.cur++
}

func (t *introText) insertString(s string) {
	for _, r := range s {
		t.insert(r)
	}
}

func (t *introText) key(k KeyEvent) {
	switch k.Key {
	case KeyLeft:
		t.cur = max(0, t.cur-1)
	case KeyRight:
		t.cur = min(len(t.text), t.cur+1)
	case KeyHome:
		t.cur = t.lineStart()
	case KeyEnd:
		li := t.lineOf(t.cur)
		if li >= 0 {
			t.cur = t.lines[li][1]
		}
	case KeyUp, KeyDown:
		li := t.lineOf(t.cur)
		if li < 0 {
			return
		}
		col := t.cur - t.lines[li][0]
		if k.Key == KeyUp {
			li--
		} else {
			li++
		}
		if li >= 0 && li < len(t.lines) {
			t.cur = min(t.lines[li][0]+col, t.lines[li][1])
		}
	case KeyBackspace:
		if t.cur > 0 {
			t.text = append(t.text[:t.cur-1], t.text[t.cur:]...)
			t.cur--
		}
	case KeyDelete:
		if t.cur < len(t.text) {
			t.text = append(t.text[:t.cur], t.text[t.cur+1:]...)
		}
	case KeyEnter:
		t.text = append(t.text[:t.cur], append([]rune{'\n'}, t.text[t.cur:]...)...)
		t.cur++
	}
}

func (t *introText) lineOf(i int) int {
	for k, l := range t.lines {
		if i >= l[0] && i <= l[1] {
			return k
		}
	}
	return len(t.lines) - 1
}

func (t *introText) lineStart() int {
	if li := t.lineOf(t.cur); li >= 0 {
		return t.lines[li][0]
	}
	return 0
}

// wrap breaks the text into lines of at most w pixels.
func (t *introText) wrap(f *font.Face, w int) {
	t.lines = t.lines[:0]
	start := 0
	for start <= len(t.text) {
		end := start
		lastSpace := -1
		for end < len(t.text) && t.text[end] != '\n' {
			if f.Width(string(t.text[start:end+1])) > w {
				break
			}
			if t.text[end] == ' ' {
				lastSpace = end
			}
			end++
		}
		if end < len(t.text) && t.text[end] != '\n' && lastSpace > start {
			end = lastSpace + 1
		}
		t.lines = append(t.lines, [2]int{start, end})
		if end < len(t.text) && t.text[end] == '\n' {
			end++
		}
		if end == start {
			end++
		}
		start = end
		if start > len(t.text) {
			break
		}
	}
}

func (t *introText) draw(a *App, id string, r gfx.Rect) {
	m := a.img
	th := a.th
	u := &a.ui
	f := font.UI
	m.Fill(r, th.Popup)
	if t.focus {
		m.Frame(r, th.Accent)
	} else {
		m.Frame(r, th.BtnBorder)
	}
	inner := r.Inset(6)
	t.wrap(f, inner.W-4)
	lh := f.Height + 3
	vis := max(1, inner.H/lh)
	cl := t.lineOf(t.cur)
	if cl < t.top {
		t.top = cl
	}
	if cl >= t.top+vis {
		t.top = cl - vis + 1
	}
	if u.hover(r) && a.in.Wheel != 0 && !u.wheelUsed {
		t.top = clampI(t.top-a.in.Wheel*2, 0, max(0, len(t.lines)-vis))
		u.wheelUsed = true
	}
	in := &a.in
	if !u.blocked && in.Pressed[0] {
		if r.Contains(in.MX, in.MY) {
			t.focus = true
			li := clampI(t.top+(in.MY-inner.Y)/lh, 0, len(t.lines)-1)
			l := t.lines[li]
			best := l[0]
			for i := l[0]; i <= l[1]; i++ {
				if f.Width(string(t.text[l[0]:i])) <= in.MX-inner.X {
					best = i
				}
			}
			t.cur = best
		} else {
			t.focus = false
		}
	}
	old := m.SetClip(inner.Intersect(m.Clip))
	for k := t.top; k < len(t.lines) && k < t.top+vis; k++ {
		l := t.lines[k]
		y := inner.Y + (k-t.top)*lh
		s := strings.ReplaceAll(string(t.text[l[0]:min(l[1], len(t.text))]), "\n", "")
		m.Text(f, inner.X, y, s, th.Text)
		if t.focus && k == cl && (a.now/500)%2 == 0 {
			cx := inner.X + f.Width(string(t.text[l[0]:t.cur]))
			m.VLine(cx, y, y+f.Height, th.Text)
		}
	}
	m.SetClip(old)
	if t.focus {
		a.needAnim = true
	}
	u.Tip(id, r, "Click and type · Enter = new line (a space in the scroller)")
}

// --- about -------------------------------------------------------------------------------------

type introAboutDialog struct{}

func (d *introAboutDialog) Title() string          { return "C64 Intro Generator" }
func (d *introAboutDialog) Size(a *App) (int, int) { return 640, 500 }
func (d *introAboutDialog) Draw(a *App, r gfx.Rect) {
	m := a.img
	th := a.th
	y := r.Y + 4
	m.Text(font.H1, r.X+10, y, "C64 Intro Generator", th.Text)
	y += font.H1.Height + 8
	para := func(s string) {
		for _, ln := range wrapText(font.UI, T(s), r.W-20) {
			m.Text(font.UI, r.X+10, y, ln, th.Text)
			y += font.UI.Height + 2
		}
		y += 8
	}
	para("1. Open a logo: a Koala (multicolour) or Art Studio (hires) picture, or a PNG of 320 × 200. The logo becomes a character set; cells that need other colours are marked red in the logo conversion.")
	para("2. Type the scroll text, choose the font, the raster bars and a SID tune (1x speed).")
	para("3. The preview runs the generated C64 program in an emulator, as it will run on the C64 (without sound).")
	para("4. Save the .prg (LOAD and RUN) or the ACME source. On the C64 the space key or the fire button of the joystick in port 2 ends the intro; then the C64 makes a reset.")
	para("Stable raster: the colour of every raster line changes in the same clock cycle, also on badlines. Please check the intro in VICE or on a real C64 before you publish it.")
	para("Gradients and bar patterns after Daniel Krajzewicz: “Stretching the c64 Palette”, Dilettante Habits, 14.08.2017 – krajzewicz.de/blog/stretching-the-c64-palette.php (CC BY 4.0).")
	para("Created by IT-Dummköpfen · free for private use · part of C64 DPainter.")
	by := r.Bottom() - 28
	if a.ui.ButtonEx("iga_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "Close", true, true) {
		a.closeModal(false)
	}
}

// openIntroTool opens the intro generator from the Tools menu of the paint program.
func (a *App) openIntroTool() {
	a.commitOrCancelForHistory()
	a.openIntro()
	a.setStatus(T("Intro generator"))
}
