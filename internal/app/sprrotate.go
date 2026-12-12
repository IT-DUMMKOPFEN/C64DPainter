package app

import (
	"fmt"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Sprite editor: rotate by any angle (1.1) --------------------------------------
//
// The direction and the angle (1–359°) are free. Optionally the turn becomes
// an animation: the following sprites get the sprite turned one, two, three …
// steps further, and the animation range is set to them.

type sprRotateDialog struct {
	cw    bool
	deg   int
	anim  bool
	steps int
}

func (a *App) sprOpenRotate() {
	d := &sprRotateDialog{cw: true, deg: 45}
	if a.spr.rotDeg > 0 {
		d.deg, d.cw = a.spr.rotDeg, a.spr.rotCW
	}
	d.steps = d.fullTurn(a.spr)
	a.modal = d
}

// maxSteps: how many sprites may follow the current one.
func (d *sprRotateDialog) maxSteps(e *sprEditor) int { return c64.MaxSprites - 1 - e.cur }

// fullTurn suggests the steps for one full turn.
func (d *sprRotateDialog) fullTurn(e *sprEditor) int {
	n := 360/d.deg - 1
	if 360%d.deg != 0 {
		n = 360 / d.deg
	}
	return clampI(n, 1, max(1, d.maxSteps(e)))
}

func (d *sprRotateDialog) angle() float64 {
	if d.cw {
		return float64(d.deg)
	}
	return -float64(d.deg)
}

// frames returns the new sprites (only the turned one without animation).
func (d *sprRotateDialog) frames(e *sprEditor) []c64.Sprite {
	src := *e.sp()
	if !d.anim {
		return []c64.Sprite{src.Rotated(d.angle())}
	}
	n := clampI(d.steps, 1, max(1, d.maxSteps(e)))
	out := make([]c64.Sprite, n)
	for k := range out {
		out[k] = src.Rotated(d.angle() * float64(k+1))
	}
	return out
}

func (d *sprRotateDialog) apply(a *App) {
	e := a.spr
	fr := d.frames(e)
	e.push()
	e.rotDeg, e.rotCW = d.deg, d.cw
	if !d.anim {
		*e.sp() = fr[0]
		a.setStatus(fmt.Sprintf("Sprite %d turned %d° %s", e.cur, d.deg, map[bool]string{true: "clockwise", false: "counter-clockwise"}[d.cw]))
		return
	}
	b := e.bank
	for k, s := range fr {
		i := e.cur + 1 + k
		if i < len(b.Sprites) {
			b.Sprites[i] = s
		} else {
			b.Sprites = append(b.Sprites, s)
		}
	}
	b.AnimFrom, b.AnimTo = e.cur, e.cur+len(fr)
	b.ClampAnim()
	a.setStatus(fmt.Sprintf("Animation: sprites %d–%d, %d° per step – Space plays it", b.AnimFrom, b.AnimTo, d.deg))
}

func (d *sprRotateDialog) Title() string          { return "Rotate sprite" }
func (d *sprRotateDialog) Size(a *App) (int, int) { return 700, 500 }

func (d *sprRotateDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		d.apply(a)
		a.closeModal(false)
	}
}

func (d *sprRotateDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	e := a.spr
	b := e.bank
	src := e.sp()
	fr := d.frames(e)
	// previews
	z := 4
	box := func(x, y int, title string, s *c64.Sprite) {
		m.Text(font.UIB, x, y, title, th.Text)
		zx, zy := z, z
		if s.ExpandX {
			zx = z * 2
		}
		if s.ExpandY {
			zy = z * 2
		}
		pr := gfx.Rect{X: x, Y: y + 22, W: 48*z + 8, H: 42*z + 8}
		m.Fill(pr, a.pal.Colors[b.BG])
		a.drawSprite(b, s, pr.X+4+(48*z-24*zx)/2, pr.Y+4+(42*z-21*zy)/2, zx, zy, 255)
		m.Frame(pr.Inset(-1), th.Border)
	}
	box(r.X, r.Y, "Before", src)
	after := "After"
	if d.anim {
		after = fmt.Sprintf("Step 1 (sprite %d)", e.cur+1)
	}
	box(r.X, r.Y+42*z+44, after, &fr[0])
	// settings
	x := r.X + 48*z + 30
	w := r.Right() - x
	y := r.Y
	m.Text(font.UIB, x, y+4, "Direction", th.Text)
	y += 24
	bw := (w - 4) / 2
	if u.ButtonEx("rt_cw", gfx.Rect{X: x, Y: y, W: bw, H: 26}, "↻  Clockwise", d.cw, true) {
		d.cw = true
	}
	if u.ButtonEx("rt_ccw", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 26}, "↺  Counter-clockwise", !d.cw, true) {
		d.cw = false
	}
	y += 38
	m.Text(font.UIB, x, y+4, "Angle", th.Text)
	y += 24
	old := d.deg
	d.deg = u.Slider("rt_deg", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Degrees", d.deg, 1, 359, "°")
	y += 28
	qs := []int{15, 30, 45, 90, 180}
	qw := (w - 4*4) / len(qs)
	for i, q := range qs {
		if u.ButtonEx("rt_q"+itoa(q), gfx.Rect{X: x + i*(qw+4), Y: y, W: qw, H: 24}, itoa(q)+"°", d.deg == q, true) {
			d.deg = q
		}
	}
	if d.deg != old && d.anim {
		d.steps = d.fullTurn(e)
	}
	y += 38
	m.Text(font.UIB, x, y+4, "Animation", th.Text)
	y += 24
	maxS := d.maxSteps(e)
	if v := u.Checkbox("rt_anim", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Also as animation in the next sprites", d.anim); v != d.anim {
		d.anim = v
		if v {
			d.steps = d.fullTurn(e)
		}
	}
	y += 28
	if d.anim && maxS < 1 {
		m.Text(font.UI, x, y, "No room: this is sprite 63, the last one.", gfx.RGB(240, 140, 40))
		d.anim = false
		y += 22
	}
	if d.anim {
		m.Text(font.UI, x, y+5, "Steps", th.Text)
		d.steps = u.Spinner("rt_steps", gfx.Rect{X: x + 70, Y: y, W: 150, H: 22}, clampI(d.steps, 1, maxS), 1, maxS, 1, "")
		if u.Button("rt_full", gfx.Rect{X: x + 228, Y: y, W: w - 228, H: 22}, "One full turn") {
			d.steps = d.fullTurn(e)
		}
		y += 30
		first, last := e.cur+1, e.cur+d.steps
		newN := max(0, last-(len(b.Sprites)-1))
		over := d.steps - newN
		info := fmt.Sprintf("Writes sprites %d–%d (%d° … %d°)", first, last, d.deg, d.deg*d.steps)
		m.Text(font.UI, x, y, info, th.Text)
		y += 18
		var parts []string
		if over > 0 {
			parts = append(parts, fmt.Sprintf("%d overwritten", over))
		}
		if newN > 0 {
			parts = append(parts, fmt.Sprintf("%d new", newN))
		}
		col := th.TextDim
		if over > 0 {
			col = gfx.RGB(240, 140, 40)
		}
		m.Text(font.UI, x, y, joinDot(parts)+fmt.Sprintf(" · animation range %d–%d", e.cur, last), col)
		y += 26
		// strip of all frames
		tz := 1
		tw := 24 + 6
		cols := max(1, w/tw)
		for k := -1; k < len(fr) && k < cols*3-1; k++ {
			s := src
			if k >= 0 {
				s = &fr[k]
			}
			tx := x + ((k+1)%cols)*tw
			ty := y + ((k+1)/cols)*27
			tr := gfx.Rect{X: tx, Y: ty, W: 26, H: 23}
			m.Fill(tr, a.pal.Colors[b.BG])
			a.drawSprite(b, s, tr.X+1, tr.Y+1, tz, tz, 255)
		}
	} else {
		m.Text(font.UI, x, y, "Turns the current sprite. Pixels that leave", th.TextDim)
		m.Text(font.UI, x, y+18, "the 24 × 21 area are cut off.", th.TextDim)
	}
	by := r.Bottom() - 30
	if u.Button("rt_cancel", gfx.Rect{X: r.Right() - 250, Y: by, W: 120, H: 30}, "Cancel") {
		a.closeModal(true)
	}
	label := "Rotate"
	if d.anim {
		label = "Make animation"
	}
	if u.ButtonEx("rt_ok", gfx.Rect{X: r.Right() - 124, Y: by, W: 124, H: 30}, label, true, true) {
		d.apply(a)
		a.closeModal(false)
	}
}

func joinDot(p []string) string {
	s := ""
	for i, x := range p {
		if i > 0 {
			s += ", "
		}
		s += x
	}
	if s == "" {
		return "nothing overwritten"
	}
	return s
}
