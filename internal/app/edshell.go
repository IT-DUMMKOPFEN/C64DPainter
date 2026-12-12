package app

import (
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- The look of the main window for the full-window tools (1.1) -------------------
//
// The PETSCII, sprite and font editor use the same parts as the paint
// program: a menu bar with drop-down menus, the light / dark switch and the
// help button, side panels with foldable sections, a column of tool icons on
// the right and the status bar.

const edMenuH, edStatusH, edToolsW, edLeftW, edRightW = 24, 24, 70, 236, 300

// edRects is the layout of a full-window tool.
type edRects struct {
	menu, left, right, tools, area, status gfx.Rect
}

func (a *App) edLayout() edRects {
	var r edRects
	bodyY := edMenuH
	bodyH := a.H - edMenuH - edStatusH
	r.menu = gfx.Rect{X: 0, Y: 0, W: a.W, H: edMenuH}
	r.status = gfx.Rect{X: 0, Y: a.H - edStatusH, W: a.W, H: edStatusH}
	r.left = gfx.Rect{X: 0, Y: bodyY, W: edLeftW, H: bodyH}
	r.tools = gfx.Rect{X: a.W - edToolsW, Y: bodyY, W: edToolsW, H: bodyH}
	r.right = gfx.Rect{X: r.tools.X - edRightW, Y: bodyY, W: edRightW, H: bodyH}
	r.area = gfx.Rect{X: r.left.Right(), Y: bodyY, W: r.right.X - r.left.Right(), H: bodyH}
	return r
}

// edBegin starts the frame of a full-window tool: keys (unless a dialog or a
// menu is open), Esc closes an open menu.
func (a *App) edBegin(keys func()) {
	switch {
	case a.modal != nil:
		a.handleKeys()
	case a.menuOpen >= 0:
		for _, k := range a.in.Keys {
			if k.Key == KeyEsc {
				a.menuOpen = -1
			}
		}
	default:
		keys()
	}
	a.ui.blocked = a.modal != nil || a.menuOpen >= 0
}

// edMenus draws the menu bar of a tool (and later its open menu, see edEnd).
func (a *App) edMenus(title, help string, menus []*Menu, closeLabel string, close func()) {
	a.curMenus = menus
	a.menuTitle, a.menuHelp = title, help
	a.menuClose, a.menuCloseFn = closeLabel, close
	a.ui.blocked = a.modal != nil
	a.drawMenuBar()
}

// edEnd draws an open menu and an open dialog on top.
func (a *App) edEnd() {
	a.ui.blocked = a.modal != nil
	if a.menuOpen >= 0 && a.menuOpen < len(a.curMenus) {
		a.drawMenuDropdown()
	}
	if a.modal != nil {
		a.ui.blocked = false
		a.drawModal()
	}
	a.curMenus, a.menuTitle, a.menuHelp, a.menuClose, a.menuCloseFn = nil, "", "", "", nil
}

// edPanel draws a scrollable side panel; body draws the sections from y
// and returns the y below them.
func (a *App) edPanel(id string, r gfx.Rect, left bool, body func(x, y, w int) int) {
	th := a.th
	m := a.img
	m.Fill(r, th.Panel)
	if left {
		m.VLine(r.Right()-1, r.Y, r.Bottom()-1, th.Border)
	} else {
		m.VLine(r.X, r.Y, r.Bottom()-1, th.Border)
	}
	if a.edScroll == nil {
		a.edScroll = map[string]int{}
		a.edContent = map[string]int{}
	}
	old := m.SetClip(r)
	defer m.SetClip(old)
	maxScroll := max(0, a.edContent[id]-r.H)
	scroll := clampI(a.edScroll[id], 0, maxScroll)
	x := r.X + 10
	if !left {
		x = r.X + 12
	}
	w := r.W - 22
	a.edPanelR = r
	y := body(x, r.Y-scroll, w)
	a.edContent[id] = y + scroll - r.Y + 8
	if a.edContent[id] > r.H {
		track := gfx.Rect{X: r.Right() - 8, Y: r.Y + 2, W: 5, H: r.H - 4}
		if !left {
			track.X = r.Right() - 7
		}
		m.Fill(track, th.PanelAlt)
		h := track.H * r.H / a.edContent[id]
		ty := track.Y + (track.H-h)*scroll/max(1, a.edContent[id]-r.H)
		m.Fill(gfx.Rect{X: track.X, Y: ty, W: track.W, H: h}, th.Track)
	}
	if a.ui.hover(r) && a.in.Wheel != 0 && !a.ui.wheelUsed {
		scroll -= a.in.Wheel * 40
		a.ui.wheelUsed = true
	}
	a.edScroll[id] = clampI(scroll, 0, max(0, a.edContent[id]-r.H))
}

// edSection draws a foldable section header in the current panel. key keeps
// the folded state apart from the paint program's sections; ctrlW is the
// width of controls on the right of the header. It returns the y below the
// header and whether the section is open.
func (a *App) edSection(key, title string, y, ctrlW int) (int, bool) {
	r := a.edPanelR
	hr := gfx.Rect{X: r.X, Y: y, W: r.W - 1, H: 24}
	if r.X > 0 {
		hr.X++
	}
	if a.collapsed == nil {
		a.collapsed = map[string]bool{}
	}
	shut := a.collapsed[key]
	arrow := "▾ "
	if shut {
		arrow = "▸ "
	}
	a.ui.Header(hr, arrow+title)
	cr := hr
	cr.W -= ctrlW
	if c, _ := a.ui.press("esec_"+key, cr, 0); c {
		a.collapsed[key] = !shut
		shut = !shut
	}
	if shut {
		a.ui.Tip("esec_"+key, cr, "Click to show this section")
		return y + 26, false
	}
	a.ui.Tip("esec_"+key, cr, "Click to fold this section in")
	return y + 30, true
}

// edTools draws the column of tool icons on the right; extra draws more
// below the icons (from y) and may be nil.
func (a *App) edTools(r gfx.Rect, btns []toolBtn, extra func(x, y, w int)) {
	th := a.th
	m := a.img
	m.Fill(r, th.Panel)
	m.VLine(r.X, r.Y, r.Bottom()-1, th.Border)
	old := m.SetClip(r)
	defer m.SetClip(old)
	x0 := r.X + 5
	y := r.Y + 6
	const bw, bh = 30, 26
	col := 0
	for _, tb := range btns {
		if tb.id == "" { // gap: next row
			if col != 0 {
				y += bh + 1
				col = 0
			}
			y += 6
			continue
		}
		br := gfx.Rect{X: x0 + col*(bw+1), Y: y, W: bw, H: bh}
		a.toolButton(tb, br)
		col++
		if col == 2 {
			col = 0
			y += bh + 1
		}
	}
	if col != 0 {
		y += bh + 1
	}
	if extra != nil {
		extra(x0, y+8, r.W-10)
	}
}

// edToolBtn makes an icon button for a tool of an editor.
func edToolBtn(id, icon, tip string, active func() bool, action func()) toolBtn {
	return toolBtn{id: id, icon: icon, tool: -1, alt2: -1, tip: tip, active: active, action: action}
}

// edStatus draws the status bar: left text, a middle part (position …) and
// grey fields on the right.
func (a *App) edStatus(r gfx.Rect, left, mid, right string) {
	th := a.th
	m := a.img
	m.Fill(r, th.Header)
	m.HLine(r.X, r.Right()-1, r.Y, th.Border)
	f := font.UI
	rw := f.Width(right)
	m.TextL(f, gfx.Rect{X: r.Right() - rw - 10, Y: r.Y, W: rw, H: r.H}, right, th.TextDim)
	end := r.Right() - rw - 24
	if mid != "" {
		mw := font.Mono.Width(mid)
		m.TextL(font.Mono, gfx.Rect{X: end - mw, Y: r.Y, W: mw, H: r.H}, mid, th.Text)
		end -= mw + 16
	}
	m.TextL(f, gfx.Rect{X: r.X + 8, Y: r.Y, W: end - r.X - 8, H: r.H}, gfx.Elide(f, left, end-r.X-18), th.Text)
}

// edCanvasBack fills the work area like the paint program's background.
func (a *App) edCanvasBack(r gfx.Rect) {
	a.img.Fill(r, a.th.Bg)
}

// edBox draws a framed box with a header line inside the work area (for
// the test text and the preview).
func (a *App) edBox(r gfx.Rect, title string) gfx.Rect {
	th := a.th
	m := a.img
	m.Fill(r, th.Panel)
	m.Frame(r, th.Border)
	a.ui.Header(gfx.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: 22}, title)
	return gfx.Rect{X: r.X + 10, Y: r.Y + 30, W: r.W - 20, H: r.H - 38}
}
