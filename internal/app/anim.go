package app

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Animation (1.2) ------------------------------------------------------------------
//
// A page can hold several frames. The current frame is the picture you paint
// on; the others wait in the list. Onion skin shows the frame before (and
// after) faintly. The animation is exported as a C64 program.

type animState struct {
	frames  []*c64.Picture // frames[cur] is nil: the current frame is a.pic
	undos   [][]*c64.Picture
	redos   [][]*c64.Picture
	cur     int
	onion   bool
	fps     int
	playing bool
	playT   int64
	playAt  int
	scroll  int
}

func (a *App) an() *animState {
	if a.anims[a.page] == nil {
		a.anims[a.page] = &animState{frames: []*c64.Picture{nil}, undos: make([][]*c64.Picture, 1), redos: make([][]*c64.Picture, 1), fps: 8}
	}
	return a.anims[a.page]
}

func (a *App) animCount() int { return len(a.an().frames) }

// frameAt returns frame i (the current one is the picture itself).
func (a *App) frameAt(i int) *c64.Picture {
	s := a.an()
	if i == s.cur {
		return a.pic
	}
	return s.frames[i]
}

// animGoto makes frame i the current one.
func (a *App) animGoto(i int) {
	s := a.an()
	i = clampI(i, 0, len(s.frames)-1)
	if i == s.cur {
		return
	}
	a.commitOrCancelForHistory()
	s.frames[s.cur] = a.pic.Clone()
	s.undos[s.cur], s.redos[s.cur] = a.undos[a.page], a.redos[a.page]
	s.cur = i
	a.pic.CopyFrom(s.frames[i])
	s.frames[i] = nil
	a.undos[a.page], a.redos[a.page] = s.undos[i], s.redos[i]
	a.ditherRes = nil
	a.stampCache = nil
}

// animAdd inserts a frame after the current one: a copy or an empty picture.
func (a *App) animAdd(copyFrame bool) {
	s := a.an()
	if len(s.frames) >= 64 {
		a.setStatus("At most 64 frames")
		return
	}
	var n *c64.Picture
	if copyFrame {
		n = a.pic.Clone()
	} else {
		n = a.pic.Clone()
		for l := 0; l < n.LayerCount(); l++ {
			n.ClearLayer(l)
		}
		if n.LayerCount() == 0 {
			n.Clear()
		}
	}
	at := s.cur + 1
	s.frames = append(s.frames[:at], append([]*c64.Picture{n}, s.frames[at:]...)...)
	s.undos = append(s.undos[:at], append([][]*c64.Picture{nil}, s.undos[at:]...)...)
	s.redos = append(s.redos[:at], append([][]*c64.Picture{nil}, s.redos[at:]...)...)
	a.animGoto(at)
	a.markDirty()
	a.setStatus(fmt.Sprintf("Frame %d of %d", s.cur+1, len(s.frames)))
}

func (a *App) animDelete() {
	s := a.an()
	if len(s.frames) < 2 {
		return
	}
	del := s.cur
	next := del + 1
	if next >= len(s.frames) {
		next = del - 1
	}
	a.animGoto(next)
	s.frames = append(s.frames[:del], s.frames[del+1:]...)
	s.undos = append(s.undos[:del], s.undos[del+1:]...)
	s.redos = append(s.redos[:del], s.redos[del+1:]...)
	if s.cur > del {
		s.cur--
	}
	a.markDirty()
}

func (a *App) animMove(d int) {
	s := a.an()
	j := s.cur + d
	if j < 0 || j >= len(s.frames) {
		return
	}
	s.frames[s.cur], s.frames[j] = s.frames[j], s.frames[s.cur]
	s.undos[s.cur], s.undos[j] = s.undos[j], s.undos[s.cur]
	s.redos[s.cur], s.redos[j] = s.redos[j], s.redos[s.cur]
	s.cur = j
	a.markDirty()
}

func (a *App) animPlay() {
	s := a.an()
	if len(s.frames) < 2 {
		s.playing = false
		return
	}
	s.playing = !s.playing
	s.playT, s.playAt = a.now, s.cur
}

// animTick advances the playback.
func (a *App) animTick() {
	s := a.anims[a.page]
	if s == nil || !s.playing {
		return
	}
	if a.in.Pressed[0] || a.in.Pressed[1] || a.modal != nil {
		s.playing = false
		return
	}
	n := len(s.frames)
	i := (s.playAt + int((a.now-s.playT)*int64(max(1, s.fps))/1000)) % n
	if i != s.cur {
		a.animGoto(i)
	}
	a.needAnim = true
}

// drawOnion shows the frames before and after faintly where they differ.
func (a *App) drawOnion() {
	s := a.anims[a.page]
	if s == nil || !s.onion || s.playing || len(s.frames) < 2 {
		return
	}
	m := a.img
	z := a.zoom
	pw := asp * z
	old := m.SetClip(a.rCanvas.Intersect(m.Clip))
	defer m.SetClip(old)
	show := func(p *c64.Picture, al int) {
		for y := 0; y < c64.H; y++ {
			for x := 0; x < picW; x++ {
				c := p.ColorAt(x, y)
				if c == a.pic.ColorAt(x, y) || c == p.BG {
					continue
				}
				sx, sy := a.picToScreen(x, y)
				m.FillA(gfx.Rect{X: sx, Y: sy, W: pw, H: z}, a.pal.Colors[c], al)
			}
		}
	}
	if s.cur+1 < len(s.frames) {
		show(s.frames[s.cur+1], 50)
	}
	if s.cur > 0 {
		show(s.frames[s.cur-1], 90)
	}
}

// panelAnim: the frames in the side panel (when there are more than one).
func (a *App) panelAnim(x, y, w int) int {
	s := a.anims[a.page]
	if s == nil || len(s.frames) < 2 {
		return y
	}
	u := &a.ui
	m := a.img
	th := a.th
	y = a.section(x, y, w, "Animation")
	if a.collapsed["Animation"] {
		return y
	}
	bw := (w - 12) / 4
	btn := func(i int, id, label, tip string, f func()) {
		r := gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}
		if u.Button(id, r, label) {
			f()
		}
		u.Tip(id, r, tip)
	}
	btn(0, "an_prev", "<", "Previous frame (Page up)", func() { a.animGoto(s.cur - 1) })
	play := "Play"
	if s.playing {
		play = "Stop"
	}
	btn(1, "an_play", play, "Play the animation", a.animPlay)
	btn(2, "an_next", ">", "Next frame (Page down)", func() { a.animGoto(s.cur + 1) })
	btn(3, "an_add", "+", "New frame (copy of this one)", func() { a.animAdd(true) })
	y += 28
	// thumbnails
	tw := (w - 6) / 3
	th2 := tw * 5 / 8
	for i := range s.frames {
		r := gfx.Rect{X: x + (i%3)*(tw+3), Y: y + (i/3)*(th2+16), W: tw, H: th2}
		p := a.frameAt(i)
		for yy := 0; yy < r.H; yy++ {
			py := yy * c64.H / r.H
			for xx := 0; xx < r.W; xx++ {
				m.Set(r.X+xx, r.Y+yy, a.pal.Colors[p.ColorAt(xx*picW/r.W, py)])
			}
		}
		if i == s.cur {
			m.Frame(r.Inset(-1), th.Accent)
			m.Frame(r.Inset(-2), th.Accent)
		} else {
			m.Frame(r.Inset(-1), th.Border)
		}
		m.Text(font.UI, r.X, r.Bottom()+1, itoa(i+1), th.TextDim)
		if c, _ := u.press(fmt.Sprintf("an_f%d", i), r, 0); c {
			s.playing = false
			a.animGoto(i)
		}
	}
	y += ((len(s.frames)+2)/3)*(th2+16) + 4
	s.onion = u.Checkbox("an_onion", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Onion skin", s.onion)
	y += 26
	m.Text(font.UI, x, y+4, "Speed", th.Text)
	s.fps = u.Spinner("an_fps", gfx.Rect{X: x + 60, Y: y, W: w - 60, H: 22}, clampI(s.fps, 1, 25), 1, 25, 1, " fps")
	return y + 32
}

// --- export -----------------------------------------------------------------------------

func (a *App) animFrames() ([]c64.AnimFrame, error) {
	s := a.an()
	var out []c64.AnimFrame
	mode := a.pic.Mode
	for i := range s.frames {
		p := a.frameAt(i)
		if p.Mode != mode {
			return nil, fmt.Errorf("frame %d has another graphics mode", i+1)
		}
		bm, scr, col, _ := p.RawParts(a.pal, "frame")
		out = append(out, c64.AnimFrame{Bitmap: bm, Screen: scr, Color: col})
	}
	return out, nil
}

// animExport saves the animation as C64 program (kind "prg") or ACME source.
func (a *App) animExport(kind string) {
	s := a.an()
	frames, err := a.animFrames()
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	delay := max(1, 50/max(1, s.fps))
	p0 := a.frameAt(0)
	prg, src, err := c64.AnimationPRG(frames, a.pic.Hires(), p0.Border, p0.BG, delay)
	if err != nil {
		a.host.Info(AppName, "The animation cannot be exported:\n"+err.Error())
		return
	}
	flt := []Filter{{Name: "C64 program (*.prg)", Pattern: "*.prg"}}
	data := prg
	if kind == "asm" {
		flt = []Filter{{Name: "ACME source (*.asm)", Pattern: "*.asm"}}
		data = []byte(src)
	}
	base := trimExt(filepath.Base(a.filePath[a.page]))
	if base == "" || base == "." {
		base = "animation"
	}
	p, ok := a.host.SaveFile("Export animation", flt, a.workDir(), base+"-anim."+kind, kind)
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	if !strings.HasSuffix(strings.ToLower(p), "."+kind) {
		p += "." + kind
	}
	if err := a.host.WriteFile(p, data); err != nil {
		a.host.Info(AppName, "Export failed:\n"+err.Error())
		return
	}
	a.setStatus(fmt.Sprintf("Animation exported: %s (%d frames, %d bytes)", filepath.Base(p), len(frames), len(data)))
}

// --- project file --------------------------------------------------------------------------

// projectAnim is stored in the project file when a page has more frames.
type projectAnim struct {
	Current int      `json:"current"`
	FPS     int      `json:"fps"`
	Onion   bool     `json:"onion,omitempty"`
	Frames  [][]byte `json:"frames"` // every frame as a project file (the current one too)
}

func (a *App) encodeAnim() (*projectAnim, error) {
	s := a.anims[a.page]
	if s == nil || len(s.frames) < 2 {
		return nil, nil
	}
	pa := &projectAnim{Current: s.cur, FPS: s.fps, Onion: s.onion}
	for i := range s.frames {
		data, err := a.encodeFrame(a.frameAt(i))
		if err != nil {
			return nil, err
		}
		pa.Frames = append(pa.Frames, data)
	}
	return pa, nil
}

// encodeFrame: one frame without template and animation.
func (a *App) encodeFrame(p *c64.Picture) ([]byte, error) {
	tpl := a.tpl.src
	a.tpl.src = nil
	defer func() { a.tpl.src = tpl }()
	a.noAnim = true
	defer func() { a.noAnim = false }()
	return a.encodeProjectOf(p)
}

// loadAnim restores the frames of a project.
func (a *App) loadAnim(pa *projectAnim) {
	a.anims[a.page] = nil
	if pa == nil || len(pa.Frames) < 2 {
		return
	}
	s := a.an()
	s.frames = nil
	for _, data := range pa.Frames {
		p, _, _, err := decodeProject(data)
		if err != nil {
			a.anims[a.page] = nil
			return
		}
		s.frames = append(s.frames, p)
	}
	s.undos = make([][]*c64.Picture, len(s.frames))
	s.redos = make([][]*c64.Picture, len(s.frames))
	s.fps, s.onion = clampI(pa.FPS, 1, 25), pa.Onion
	s.cur = clampI(pa.Current, 0, len(s.frames)-1)
	a.pic.CopyFrom(s.frames[s.cur])
	s.frames[s.cur] = nil
}

// readExtras reads the animation and the sprites over the picture of a
// project file.
func readExtras(data []byte) (*projectAnim, *projectOverlay) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, nil
	}
	js, err := io.ReadAll(io.LimitReader(zr, 256<<20))
	if err != nil {
		return nil, nil
	}
	var f struct {
		Anim    *projectAnim    `json:"animation"`
		Overlay *projectOverlay `json:"spriteOverlay"`
	}
	if json.Unmarshal(js, &f) != nil {
		return nil, nil
	}
	return f.Anim, f.Overlay
}
