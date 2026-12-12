package app

import (
	"fmt"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Undo history with thumbnails (1.2) -------------------------------------------------

type historyDialog struct {
	scroll int
	thumbs map[*c64.Picture]*gfx.Image
}

func (a *App) openHistory() {
	a.commitOrCancelForHistory()
	a.modal = &historyDialog{thumbs: map[*c64.Picture]*gfx.Image{}}
}

func (d *historyDialog) Title() string { return "Undo history" }
func (d *historyDialog) Size(a *App) (int, int) {
	return min(900, a.W-40), min(620, a.H-40)
}

const histTW, histTH = 128, 80

func (a *App) thumbOf(p *c64.Picture) *gfx.Image {
	img := gfx.New(histTW, histTH)
	for y := 0; y < histTH; y++ {
		py := y * c64.H / histTH
		for x := 0; x < histTW; x++ {
			px := x * picW / histTW
			img.Set(x, y, a.pal.Colors[p.ColorAt(px, py)])
		}
	}
	return img
}

func (d *historyDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	undos, redos := a.undos[a.page], a.redos[a.page]
	// the states: oldest first, then the current one, then what redo brings back
	type state struct {
		p    *c64.Picture
		kind int // 0 undo, 1 current, 2 redo
	}
	var st []state
	for _, p := range undos {
		st = append(st, state{p, 0})
	}
	st = append(st, state{a.pic, 1})
	for i := len(redos) - 1; i >= 0; i-- {
		st = append(st, state{redos[i], 2})
	}
	m.Text(font.UI, r.X, r.Y+2, "Click a state to go back (or forward) to it. Grey: undone steps you can redo.", th.TextDim)
	area := gfx.Rect{X: r.X, Y: r.Y + 24, W: r.W, H: r.H - 24 - 40}
	m.Fill(area, th.Popup)
	m.Frame(area, th.Border)
	cw, ch := histTW+16, histTH+28
	cols := max(1, (area.W-8)/cw)
	rows := (len(st) + cols - 1) / cols
	maxScroll := max(0, rows*ch-area.H+8)
	if u.hover(area) && a.in.Wheel != 0 && !u.wheelUsed {
		d.scroll -= a.in.Wheel * ch
		u.wheelUsed = true
	}
	d.scroll = clampI(d.scroll, 0, maxScroll)
	old := m.SetClip(area.Inset(1).Intersect(m.Clip))
	cur := len(undos)
	target := -1
	for i, s := range st {
		x := area.X + 8 + (i%cols)*cw
		y := area.Y + 8 + (i/cols)*ch - d.scroll
		if y+ch < area.Y || y > area.Bottom() {
			continue
		}
		box := gfx.Rect{X: x, Y: y, W: histTW + 8, H: histTH + 24}
		if s.kind == 1 {
			m.Fill(box, th.Accent)
		} else if u.hover(box) && area.Contains(a.in.MX, a.in.MY) {
			m.Fill(box, th.BtnHover)
		}
		t := d.thumbs[s.p]
		if t == nil || s.kind == 1 {
			t = a.thumbOf(s.p)
			if s.kind != 1 {
				d.thumbs[s.p] = t
			}
		}
		m.Blit(t, x+4, y+4)
		if s.kind == 2 {
			m.FillA(gfx.Rect{X: x + 4, Y: y + 4, W: histTW, H: histTH}, 0x808080, 140)
		}
		label := fmt.Sprintf("Step %d", i+1)
		switch {
		case s.kind == 1:
			label = "Now"
		case i == 0 && len(undos) > 0:
			label = "Oldest"
		}
		tc := th.Text
		if s.kind == 1 {
			tc = th.AccentText
		}
		m.TextC(font.UI, gfx.Rect{X: x, Y: y + histTH + 6, W: box.W, H: 16}, label, tc)
		if area.Contains(a.in.MX, a.in.MY) {
			if c, _ := u.press(fmt.Sprintf("hist%d", i), box, 0); c && s.kind != 1 {
				target = i
			}
		}
	}
	m.SetClip(old)
	if target >= 0 {
		for target < cur {
			a.undo()
			cur--
		}
		for target > cur {
			a.redo()
			cur++
		}
		a.setStatus(fmt.Sprintf("History: step %d", target+1))
	}
	by := r.Bottom() - 30
	m.Text(font.UI, r.X, by+6, fmt.Sprintf("%d steps back, %d forward", len(a.undos[a.page]), len(a.redos[a.page])), th.TextDim)
	if u.Button("hist_close", gfx.Rect{X: r.Right() - 120, Y: by, W: 120, H: 28}, "Close") {
		a.closeModal(false)
	}
}
