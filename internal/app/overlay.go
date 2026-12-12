package app

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Sprites over the picture (1.2) ----------------------------------------------------
//
// Up to 8 sprites of the sprite editor lie over the bitmap: hires sprites add
// fine detail to a multicolor picture, every sprite one more color. They are
// shown on the canvas and exported with the picture as a C64 program.

type ovlState struct {
	sprites []c64.OverlaySprite
	show    bool
}

func (a *App) ovl() *ovlState {
	if a.ovls[a.page] == nil {
		s := &ovlState{show: true}
		for i := 0; i < 8; i++ {
			s.sprites = append(s.sprites, c64.OverlaySprite{Sprite: i, X: 40 + i*30, Y: 80})
		}
		a.ovls[a.page] = s
	}
	return a.ovls[a.page]
}

// spriteBank: the bank of the sprite editor (made when needed).
func (a *App) spriteBank() *c64.SpriteBank {
	if a.spr == nil {
		a.spr = &sprEditor{bank: c64.NewSpriteBank(), slot: 1, grid: true, overlay: 1, pickSlot: -1}
	}
	return a.spr.bank
}

func (a *App) ovlActive() bool {
	s := a.ovls[a.page]
	if s == nil || !s.show {
		return false
	}
	for _, o := range s.sprites {
		if o.On {
			return true
		}
	}
	return false
}

// drawOverlaySprites draws the sprites at (ox, oy) with z screen pixels per
// hires pixel (lower sprite numbers in front, as on the C64).
func (a *App) drawOverlaySprites(ox, oy, z int, alpha int) {
	s := a.ovls[a.page]
	if s == nil {
		return
	}
	b := a.spriteBank()
	for n := len(s.sprites) - 1; n >= 0; n-- {
		o := s.sprites[n]
		if !o.On || o.Sprite < 0 || o.Sprite >= len(b.Sprites) {
			continue
		}
		sp := &b.Sprites[o.Sprite]
		zx, zy := z, z
		if sp.ExpandX {
			zx *= 2
		}
		if sp.ExpandY {
			zy *= 2
		}
		for py := 0; py < c64.SpriteH; py++ {
			for px := 0; px < c64.SpriteW; px++ {
				c := b.ColorAt(sp, px, py)
				if c < 0 {
					continue
				}
				r := gfx.Rect{X: ox + o.X*z + px*zx, Y: oy + o.Y*z + py*zy, W: zx, H: zy}
				if alpha >= 255 {
					a.img.Fill(r, a.pal.Colors[c])
				} else {
					a.img.FillA(r, a.pal.Colors[c], alpha)
				}
			}
		}
	}
}

// drawOverlayOnCanvas: the sprites on the picture.
func (a *App) drawOverlayOnCanvas() {
	if !a.ovlActive() {
		return
	}
	ox, oy := a.origin()
	old := a.img.SetClip(a.rCanvas.Intersect(a.img.Clip))
	a.drawOverlaySprites(ox, oy, a.zoom, 255)
	a.img.SetClip(old)
}

// --- dialog ------------------------------------------------------------------------------

type ovlDialog struct {
	drag     int // dragged sprite, -1 none
	gx, gy   int
	sx0, sy0 int
}

func (a *App) openOverlay() {
	a.commitOrCancelForHistory()
	a.ovl()
	a.modal = &ovlDialog{drag: -1}
}

func (d *ovlDialog) Title() string { return "Sprites over the picture" }
func (d *ovlDialog) Size(a *App) (int, int) {
	return min(1060, a.W-20), min(640, a.H-20)
}

func (d *ovlDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	in := &a.in
	s := a.ovl()
	b := a.spriteBank()
	// preview
	listW := 330
	pa := gfx.Rect{X: r.X, Y: r.Y, W: r.W - listW - 16, H: r.H - 40}
	z := max(1, min(pa.W/320, pa.H/200))
	pr := gfx.Rect{X: pa.X + (pa.W-320*z)/2, Y: pa.Y + (pa.H-200*z)/2, W: 320 * z, H: 200 * z}
	m.Fill(pa, th.CanvasBg)
	for y := 0; y < c64.H; y++ {
		for x := 0; x < picW; x++ {
			m.Fill(gfx.Rect{X: pr.X + x*asp*z, Y: pr.Y + y*z, W: asp * z, H: z}, a.pal.Colors[a.pic.ColorAt(x, y)])
		}
	}
	old := m.SetClip(pa.Intersect(m.Clip))
	a.drawOverlaySprites(pr.X, pr.Y, z, 255)
	// frames around the sprites, numbers
	for n, o := range s.sprites {
		if !o.On || o.Sprite >= len(b.Sprites) {
			continue
		}
		sp := &b.Sprites[o.Sprite]
		w, h := c64.SpriteW*z, c64.SpriteH*z
		if sp.ExpandX {
			w *= 2
		}
		if sp.ExpandY {
			h *= 2
		}
		fr := gfx.Rect{X: pr.X + o.X*z, Y: pr.Y + o.Y*z, W: w, H: h}
		if d.drag == n {
			dashedFrame(m, fr, 0xFFFFFF, 0x000000, int(a.now/80)%8)
			a.needAnim = true
		} else {
			m.FrameA(fr, 0xFFFFFF, 90)
		}
		m.Text(font.UI, fr.X+2, fr.Y+1, itoa(n), 0xFFFFFF)
	}
	m.SetClip(old)
	m.Frame(pr.Inset(-1), th.Border)
	// drag a sprite (sprite 0 is in front)
	if d.drag < 0 && in.Pressed[0] && pa.Contains(in.MX, in.MY) {
		for n, o := range s.sprites {
			if !o.On || o.Sprite >= len(b.Sprites) {
				continue
			}
			sp := &b.Sprites[o.Sprite]
			w, h := c64.SpriteW*z, c64.SpriteH*z
			if sp.ExpandX {
				w *= 2
			}
			if sp.ExpandY {
				h *= 2
			}
			if (gfx.Rect{X: pr.X + o.X*z, Y: pr.Y + o.Y*z, W: w, H: h}).Contains(in.MX, in.MY) {
				d.drag, d.gx, d.gy, d.sx0, d.sy0 = n, in.MX, in.MY, o.X, o.Y
				break
			}
		}
	}
	if d.drag >= 0 {
		o := &s.sprites[d.drag]
		o.X = clampI(d.sx0+floorDiv(in.MX-d.gx, z), -24, 320+24)
		o.Y = clampI(d.sy0+floorDiv(in.MY-d.gy, z), -21, 200+21)
		if !in.Down[0] {
			d.drag = -1
			a.markDirty()
		}
	}
	m.Text(font.UI, pa.X, pa.Bottom()+8, "Drag the sprites. Sprite 0 is in front.", th.TextDim)
	// the list
	lx := r.Right() - listW
	y := r.Y
	for _, c := range []struct {
		x int
		t string
	}{{0, "On"}, {44, "Sprite"}, {138, "X"}, {236, "Y"}} {
		m.Text(font.UIB, lx+c.x, y+3, c.t, th.Text)
	}
	y += 24
	for n := range s.sprites {
		o := &s.sprites[n]
		o.On = u.Checkbox(fmt.Sprintf("ov_on%d", n), gfx.Rect{X: lx, Y: y, W: 40, H: 22}, itoa(n), o.On)
		if i, ch := selector(a, fmt.Sprintf("ov_sp%d", n), gfx.Rect{X: lx + 44, Y: y, W: 90, H: 22}, clampI(o.Sprite, 0, len(b.Sprites)-1), len(b.Sprites), func(i int) string { return itoa(i) }); ch {
			o.Sprite = i
			o.On = true
		}
		o.X = u.Spinner(fmt.Sprintf("ov_x%d", n), gfx.Rect{X: lx + 138, Y: y, W: 94, H: 22}, o.X, -24, 344, 1, "")
		o.Y = u.Spinner(fmt.Sprintf("ov_y%d", n), gfx.Rect{X: lx + 236, Y: y, W: 94, H: 22}, o.Y, -21, 221, 1, "")
		y += 26
	}
	y += 6
	s.show = u.Checkbox("ov_show", gfx.Rect{X: lx, Y: y, W: listW, H: 22}, "Show the sprites on the canvas", s.show)
	y += 30
	for _, ln := range wrapText(font.UI, "The sprites come from the sprite editor (Tools → Sprite editor). Colors, multicolor and expand are taken from there.", listW) {
		m.Text(font.UI, lx, y, ln, th.TextDim)
		y += font.UI.Height + 2
	}
	y += 8
	bw := (listW - 4) / 2
	if u.Button("ov_sprites", gfx.Rect{X: lx, Y: y, W: listW, H: 24}, "Open the sprite editor …") {
		a.closeModal(false)
		a.later(a.openSprites)
	}
	y += 30
	if u.Button("ov_prg", gfx.Rect{X: lx, Y: y, W: bw, H: 24}, "Export .prg …") {
		a.later(func() { a.ovlExport("prg") })
	}
	if u.Button("ov_asm", gfx.Rect{X: lx + bw + 4, Y: y, W: bw, H: 24}, "Export .asm …") {
		a.later(func() { a.ovlExport("asm") })
	}
	if u.Button("ov_close", gfx.Rect{X: r.Right() - 120, Y: r.Bottom() - 28, W: 120, H: 28}, "Close") {
		a.closeModal(false)
	}
}

func (a *App) ovlExport(kind string) {
	bm, scr, col, _ := a.pic.RawParts(a.pal, "picture")
	prg, src, err := c64.OverlayPRG(c64.AnimFrame{Bitmap: bm, Screen: scr, Color: col}, a.pic.Hires(), a.pic.Border, a.pic.BG, a.ovl().sprites, a.spriteBank())
	if err != nil {
		a.host.Info(AppName, "Export failed:\n"+err.Error())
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
		base = "picture"
	}
	p, ok := a.host.SaveFile("Export picture with sprites", flt, a.workDir(), base+"-sprites."+kind, kind)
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
	a.setStatus(fmt.Sprintf("Exported: %s (%d bytes)", filepath.Base(p), len(data)))
}

// --- project file --------------------------------------------------------------------------

type projectOverlay struct {
	Show    bool                `json:"show"`
	Sprites []c64.OverlaySprite `json:"sprites"`
	Bank    json.RawMessage     `json:"bank"`
}

func (a *App) encodeOverlay() *projectOverlay {
	s := a.ovls[a.page]
	if s == nil || !a.ovlUsed() {
		return nil
	}
	bank, err := a.spriteBank().Marshal()
	if err != nil {
		return nil
	}
	return &projectOverlay{Show: s.show, Sprites: s.sprites, Bank: bank}
}

func (a *App) ovlUsed() bool {
	s := a.ovls[a.page]
	if s == nil {
		return false
	}
	for _, o := range s.sprites {
		if o.On {
			return true
		}
	}
	return false
}

func (a *App) loadOverlay(po *projectOverlay) {
	a.ovls[a.page] = nil
	if po == nil {
		return
	}
	s := a.ovl()
	s.show = po.Show
	s.sprites = append([]c64.OverlaySprite(nil), po.Sprites...)
	for len(s.sprites) < 8 {
		s.sprites = append(s.sprites, c64.OverlaySprite{})
	}
	s.sprites = s.sprites[:8]
	if b, err := c64.LoadSpriteBank(po.Bank); err == nil {
		a.spriteBank()
		a.spr.bank = b
	}
}
