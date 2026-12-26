package app

import (
	"fmt"
	"path/filepath"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Sprite editor: window in the look of the paint program (1.1) ----------------

func (a *App) sprFrame() {
	e := a.spr
	a.edBegin(a.sprKeys)
	if !e.open {
		return
	}
	e.cur = clampI(e.cur, 0, len(e.bank.Sprites)-1)
	if !e.slotOK(e.slot) {
		e.slot = 1
	}
	L := a.edLayout()
	a.edCanvasBack(L.area)
	ca := L.area.Inset(20)
	e.bank.ClampGroup()
	if e.groupActive() {
		gw, gh := e.groupSize()
		e.z = max(2, min(ca.W/gw, ca.H/gh))
		e.canvas = gfx.Rect{X: ca.X + (ca.W-gw*e.z)/2, Y: ca.Y + (ca.H-gh*e.z)/2, W: gw * e.z, H: gh * e.z}
		a.sprGroupInput()
		a.sprGroupDraw()
	} else {
		e.z = max(2, min(ca.W/c64.SpriteW, ca.H/c64.SpriteH))
		e.canvas = gfx.Rect{X: ca.X + (ca.W-c64.SpriteW*e.z)/2, Y: ca.Y + (ca.H-c64.SpriteH*e.z)/2, W: c64.SpriteW * e.z, H: c64.SpriteH * e.z}
		a.sprCanvasInput()
		a.sprDrawCanvas()
	}
	a.edPanel("spr.left", L.left, true, a.sprLeft)
	a.edPanel("spr.right", L.right, false, a.sprRight)
	a.edTools(L.tools, a.sprToolBtns(), nil)
	s := e.sp()
	left := sprToolNames[e.tool] + ": " + sprToolTips[e.tool]
	if a.status != "" && a.now-a.statusTime < 4000 {
		left = a.status
	}
	mid := ""
	if e.hx >= 0 && e.groupActive() {
		if gs, lx, ly, ok := e.groupAt(e.hx, e.hy); ok {
			mid = fmt.Sprintf("X %2d  Y %2d   sprite pixel %d, %d   %s", e.hx, e.hy, lx, ly, sprSlotNames[gs.Get(lx, ly)])
		}
	} else if e.hx >= 0 {
		mid = fmt.Sprintf("X %2d  Y %2d   %s", e.hx, e.hy, sprSlotNames[s.Get(e.hx, e.hy)])
	}
	mode := "hires 24 × 21"
	if s.Multi {
		mode = "multicolor 12 × 21"
	}
	a.edStatus(L.status, left, mid, fmt.Sprintf("Sprite %d of %d   ·   %s   ·   Zoom %d×", e.cur, len(e.bank.Sprites), mode, e.z))
	a.edMenus("Sprite editor", "sprites", a.sprMenus(), "Close sprite editor", a.closeSprites)
	a.edEnd()
}

var sprToolTips = [sprToolCount]string{
	"left button: color, right button: transparent, Shift: straight line",
	"drag a line",
	"drag a rectangle",
	"drag a filled box",
	"fill an area",
}

func (a *App) sprToolBtns() []toolBtn {
	e := a.spr
	t := func(id, icon string, tool int) toolBtn {
		return edToolBtn(id, icon, sprToolNames[tool]+" ("+sprToolKeys[tool]+")", func() bool { return e.tool == tool }, func() { e.tool = tool })
	}
	edit := func(f func(s *c64.Sprite)) func() { return func() { e.edit(f) } }
	return []toolBtn{
		t("sp_t0", "draw", sprPencil), t("sp_t1", "line", sprLine),
		t("sp_t2", "rect", sprRect), t("sp_t3", "rectf", sprBox),
		t("sp_t4", "fill", sprFill),
		{},
		edToolBtn("sp_mir", "symmetry", "Mirror left/right (M)", func() bool { return e.mirror }, func() { e.mirror = !e.mirror }),
		edToolBtn("sp_grid", "grid", "Grid (G)", func() bool { return e.grid }, func() { e.grid = !e.grid }),
		edToolBtn("sp_ov", "layer", "Overlay sprite (O)", func() bool { return e.overlayOn }, func() { e.overlayOn = !e.overlayOn }),
		edToolBtn("sp_play", "play", "Play the animation (Space)", func() bool { return e.playing }, func() { e.togglePlay(a) }),
		{},
		edToolBtn("sp_fh", "flipx", "Flip left ↔ right (X)", nil, edit(func(s *c64.Sprite) { s.FlipH() })),
		edToolBtn("sp_fv", "flipy", "Flip top ↕ bottom (Y)", nil, edit(func(s *c64.Sprite) { s.FlipV() })),
		edToolBtn("sp_rot", "rotate", "Rotate … (any angle, also as animation) – Shift+R", nil, func() { a.later(a.sprOpenRotate) }),
		edToolBtn("sp_inv", "invert", "Invert (I)", nil, edit(func(s *c64.Sprite) { s.Invert() })),
		{},
		edToolBtn("sp_undo", "undo", "Undo (Ctrl+Z)", nil, e.doUndo),
		edToolBtn("sp_redo", "redo", "Redo (Ctrl+Y)", nil, e.doRedo),
	}
}

func (a *App) sprMenus() []*Menu {
	e := a.spr
	b := e.bank
	edit := func(f func(s *c64.Sprite)) func() { return func() { e.edit(f) } }
	hasClip := func() bool { return e.clip != nil }
	full := func() bool { return len(b.Sprites) < c64.MaxSprites }
	return []*Menu{
		{Title: "File", Items: []MenuItem{
			item("New sprite bank", "", func() { a.later(a.sprNew) }),
			item("Open … (.c64sprites, .spm, .spd)", "Ctrl+O", func() { a.later(a.sprOpen) }),
			{Label: "Add sprites from a file …", Action: func() { a.later(func() { a.sprOpenFile(true) }) }, Enabled: full},
			item("Save …", "Ctrl+S", func() { a.later(a.sprSave) }),
			item("Import from the picture or an image …", "", func() { a.later(a.sprOpenImport) }),
			sep(),
			head("Export"),
			item("ACME source (.asm) …", "", func() { a.later(func() { a.sprExport("asm") }) }),
			item("Raw data (.bin, 64 bytes per sprite) …", "", func() { a.later(func() { a.sprExport("bin") }) }),
			item("PNG sheet of all sprites …", "", func() { a.later(func() { a.sprExport("png") }) }),
			sep(),
			item("Close sprite editor", "", func() { a.later(a.closeSprites) }),
		}},
		{Title: "Edit", Items: []MenuItem{
			item("Undo", "Ctrl+Z", e.doUndo),
			item("Redo", "Ctrl+Y", e.doRedo),
			sep(),
			item("Copy sprite", "Ctrl+C", func() { c := *e.sp(); e.clip = &c }),
			{Label: "Paste sprite", Key: "Ctrl+V", Action: edit(func(s *c64.Sprite) { *s = *e.clip }), Enabled: hasClip},
			item("Clear", "Del", edit(func(s *c64.Sprite) { s.Data = [c64.SpriteBytes]byte{} })),
			item("Invert", "I", edit(func(s *c64.Sprite) { s.Invert() })),
			sep(),
			item("Flip left ↔ right", "X", edit(func(s *c64.Sprite) { s.FlipH() })),
			item("Flip top ↕ bottom", "Y", edit(func(s *c64.Sprite) { s.FlipV() })),
			item("Rotate … (any angle, also as animation)", "Shift+R", func() { a.later(a.sprOpenRotate) }),
			item("Shift left", "Alt+←", edit(func(s *c64.Sprite) { s.Shift(-1, 0) })),
			item("Shift right", "Alt+→", edit(func(s *c64.Sprite) { s.Shift(1, 0) })),
			item("Shift up", "Alt+↑", edit(func(s *c64.Sprite) { s.Shift(0, -1) })),
			item("Shift down", "Alt+↓", edit(func(s *c64.Sprite) { s.Shift(0, 1) })),
			sep(),
			{Label: "Use as brush in the picture", Action: func() { a.later(a.sprUseAsBrush) }, Enabled: func() bool { return e.sp().Multi || a.hires() }},
		}},
		{Title: "Sprite", Items: []MenuItem{
			{Label: "Add", Action: func() { e.addSprite(false) }, Enabled: full},
			{Label: "Duplicate", Action: func() { e.addSprite(true) }, Enabled: full},
			item("Delete", "", e.deleteSprite),
			{Label: "Move left", Action: func() { e.moveSprite(-1) }, Enabled: func() bool { return e.cur > 0 }},
			{Label: "Move right", Action: func() { e.moveSprite(1) }, Enabled: func() bool { return e.cur < len(b.Sprites)-1 }},
			sep(),
			item("Previous sprite", ",", func() { e.selectSprite(e.cur - 1) }),
			item("Next sprite", ".", func() { e.selectSprite(e.cur + 1) }),
			sep(),
			check("Multicolor", "C", func() bool { return e.sp().Multi }, edit(func(s *c64.Sprite) { s.Multi = !s.Multi })),
			check("Expand X", "", func() bool { return e.sp().ExpandX }, edit(func(s *c64.Sprite) { s.ExpandX = !s.ExpandX })),
			check("Expand Y", "", func() bool { return e.sp().ExpandY }, edit(func(s *c64.Sprite) { s.ExpandY = !s.ExpandY })),
		}},
		{Title: "View", Items: []MenuItem{
			check("Grid", "G", func() bool { return e.grid }, func() { e.grid = !e.grid }),
			check("Mirror left/right while painting", "M", func() bool { return e.mirror }, func() { e.mirror = !e.mirror }),
			check("Overlay sprite", "O", func() bool { return e.overlayOn }, func() { e.overlayOn = !e.overlayOn }),
			check("Play the animation", "Space", func() bool { return e.playing }, func() { e.togglePlay(a) }),
			sep(),
			{Label: "Edit the sprite group", Key: "", Check: func() bool { return e.groupActive() }, Action: func() { e.groupView = !e.groupView }, Enabled: func() bool { return e.bank.GroupW > 0 }},
			item("Sprite group 2 × 2 from the current sprite", "", func() { e.setGroup(2, 2) }),
		}},
		{Title: "Help", Items: []MenuItem{
			item("Sprite editor help", "F1", func() { a.openHelp("sprites") }),
		}},
	}
}

// sprLeft: sprite settings, preview and animation.
func (a *App) sprLeft(x, y, w int) int {
	e := a.spr
	u := &a.ui
	m := a.img
	th := a.th
	b := e.bank
	s := e.sp()
	var open bool
	if y, open = a.edSection("spr.Sprite", "Sprite "+itoa(e.cur), y, 0); open {
		bw := (w - 4) / 2
		for i, n := range []string{"Hires", "Multicolor"} {
			if u.ButtonEx("sp_mode"+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}, n, s.Multi == (i == 1), true) && s.Multi != (i == 1) {
				e.edit(func(s *c64.Sprite) { s.Multi = i == 1 })
			}
		}
		u.Tip("sp_mode0", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "C: switch (the bits stay, as on the C64)")
		y += 28
		if v := u.Checkbox("sp_ex", gfx.Rect{X: x, Y: y, W: bw, H: 20}, "Expand X", s.ExpandX); v != s.ExpandX {
			e.edit(func(s *c64.Sprite) { s.ExpandX = v })
		}
		if v := u.Checkbox("sp_ey", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 20}, "Expand Y", s.ExpandY); v != s.ExpandY {
			e.edit(func(s *c64.Sprite) { s.ExpandY = v })
		}
		y += 26
		if e.overlayOn {
			m.Text(font.UI, x, y+4, "Overlay", th.Text)
			e.overlay = u.Spinner("sp_ovn", gfx.Rect{X: x + 70, Y: y, W: w - 70, H: 22}, clampI(e.overlay, 0, len(b.Sprites)-1), 0, len(b.Sprites)-1, 1, "")
			y += 28
		}
		y += 4
	}
	if y, open = a.edSection("spr.Edit", "Edit", y, 0); open {
		bw := (w - 4) / 2
		ops := []struct {
			id, label, tip string
			f              func()
			ok             bool
		}{
			{"sp_sl", "Shift ←", "Alt+←", func() { e.edit(func(s *c64.Sprite) { s.Shift(-1, 0) }) }, true},
			{"sp_sr", "Shift →", "Alt+→", func() { e.edit(func(s *c64.Sprite) { s.Shift(1, 0) }) }, true},
			{"sp_su", "Shift ↑", "Alt+↑", func() { e.edit(func(s *c64.Sprite) { s.Shift(0, -1) }) }, true},
			{"sp_sd", "Shift ↓", "Alt+↓", func() { e.edit(func(s *c64.Sprite) { s.Shift(0, 1) }) }, true},
			{"sp_clr", "Clear", "Del", func() { e.edit(func(s *c64.Sprite) { s.Data = [c64.SpriteBytes]byte{} }) }, true},
			{"sp_rotb", "Rotate …", "Any angle, clockwise or counter-clockwise, also as animation (Shift+R)", func() { a.later(a.sprOpenRotate) }, true},
			{"sp_cp", "Copy", "Ctrl+C", func() { c := *e.sp(); e.clip = &c }, true},
			{"sp_pa", "Paste", "Ctrl+V", func() { e.edit(func(s *c64.Sprite) { *s = *e.clip }) }, e.clip != nil},
		}
		for i, o := range ops {
			br := gfx.Rect{X: x + (i%2)*(bw+4), Y: y + (i/2)*26, W: bw, H: 22}
			if u.ButtonEx(o.id, br, o.label, false, o.ok) {
				o.f()
			}
			u.Tip(o.id, br, o.tip)
		}
		y += (len(ops)+1)/2*26 + 2
		br := gfx.Rect{X: x, Y: y, W: w, H: 24}
		if u.ButtonEx("sp_brush", br, "Use as brush", false, s.Multi || a.hires()) {
			a.later(a.sprUseAsBrush)
		}
		u.Tip("sp_brush", br, "Paint with this sprite in the picture (hires sprites only in hires pictures)")
		y += 32
	}
	if y, open = a.edSection("spr.Preview", "Preview", y, 0); open {
		box := gfx.Rect{X: x, Y: y, W: min(w, 24+96+20), H: 84 + 10}
		m.Fill(box, a.pal.Colors[b.BG])
		a.drawSpriteComposite(e.cur, box.X+5, box.Y+5, 1)
		a.drawSpriteComposite(e.cur, box.X+39, box.Y+5, 2)
		m.Frame(box.Inset(-1), th.Border)
		y = box.Bottom() + 6
		m.Text(font.UI, x, y, "1× and 2× (expand X/Y)", th.TextDim)
		y += 26
	}
	if y, open = a.edSection("spr.Anim", "Animation", y, 0); open {
		ab := gfx.Rect{X: x, Y: y, W: 96 + 10, H: 84 + 10}
		m.Fill(ab, a.pal.Colors[b.BG])
		frames := e.animFrames()
		fi := 0
		if e.playing && len(frames) > 0 {
			fi = int((a.now-e.playStart)*int64(b.AnimFPS)/1000) % len(frames)
			a.needAnim = true
		}
		if len(frames) > 0 {
			a.drawSpriteComposite(frames[fi], ab.X+5, ab.Y+5, 2)
		}
		m.Frame(ab.Inset(-1), th.Border)
		label := "Play"
		if e.playing {
			label = "Stop"
		}
		pr := gfx.Rect{X: ab.Right() + 10, Y: ab.Y, W: w - ab.W - 10, H: 26}
		if u.ButtonEx("sp_playb", pr, label, e.playing, true) {
			e.togglePlay(a)
		}
		u.Tip("sp_playb", pr, "Space")
		if e.playing && len(frames) > 0 {
			m.Text(font.UI, pr.X, pr.Bottom()+8, fmt.Sprintf("Sprite %d", frames[fi]), th.TextDim)
		}
		y = ab.Bottom() + 10
		n := len(b.Sprites)
		lbl := func(s string) { m.Text(font.UI, x, y+5, s, th.Text) }
		lbl("From sprite")
		b.AnimFrom = u.Spinner("sp_af", gfx.Rect{X: x + 96, Y: y, W: w - 96, H: 22}, b.AnimFrom, 0, n-1, 1, "")
		y += 26
		lbl("To sprite")
		b.AnimTo = u.Spinner("sp_at", gfx.Rect{X: x + 96, Y: y, W: w - 96, H: 22}, b.AnimTo, 0, n-1, 1, "")
		y += 26
		lbl("Speed")
		b.AnimFPS = u.Spinner("sp_fps", gfx.Rect{X: x + 96, Y: y, W: w - 96, H: 22}, b.AnimFPS, 1, 50, 1, " fps")
		y += 26
		b.AnimPingPong = u.Checkbox("sp_pp", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Ping-pong", b.AnimPingPong)
		y += 30
	}
	if e.path != "" {
		y += 4
		for _, ln := range wrapText(font.UI, filepath.Base(e.path), w) {
			m.Text(font.UI, x, y, ln, th.TextDim)
			y += font.UI.Height + 2
		}
	}
	return y
}

// sprRight: the sprites and the colors.
func (a *App) sprRight(x, y, w int) int {
	e := a.spr
	u := &a.ui
	m := a.img
	th := a.th
	b := e.bank
	var open bool
	if y, open = a.edSection("spr.Sprites", fmt.Sprintf("Sprites  %d / %d", len(b.Sprites), c64.MaxSprites), y, 0); open {
		bw := (w - 8) / 3
		full := len(b.Sprites) >= c64.MaxSprites
		if u.ButtonEx("sp_add", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Add", false, !full) {
			e.addSprite(false)
		}
		if u.ButtonEx("sp_dup", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Duplicate", false, !full) {
			e.addSprite(true)
		}
		if u.Button("sp_del", gfx.Rect{X: x + 2*(bw+4), Y: y, W: bw, H: 22}, "Delete") {
			e.deleteSprite()
		}
		y += 26
		hw := (w - 4) / 2
		if u.ButtonEx("sp_ml", gfx.Rect{X: x, Y: y, W: hw, H: 22}, "← Move", false, e.cur > 0) {
			e.moveSprite(-1)
		}
		if u.ButtonEx("sp_mr", gfx.Rect{X: x + hw + 4, Y: y, W: hw, H: 22}, "Move →", false, e.cur < len(b.Sprites)-1) {
			e.moveSprite(1)
		}
		y += 30
		// thumbnails, 4 per row, 4 rows visible
		cols := 4
		tw := w / cols
		th2 := 42 + 14
		rows := (len(b.Sprites) + cols - 1) / cols
		gh := min(rows, 4) * th2
		gr := gfx.Rect{X: x, Y: y, W: w, H: gh}
		maxScroll := max(0, rows*th2-gh)
		if u.hover(gr) && a.in.Wheel != 0 && !u.wheelUsed {
			e.thumbScrl -= a.in.Wheel * th2
			u.wheelUsed = true
		}
		e.thumbScrl = clampI(e.thumbScrl, 0, maxScroll)
		m.Fill(gr, th.Popup)
		old := m.SetClip(gr.Intersect(m.Clip))
		for i := range b.Sprites {
			cx := gr.X + (i%cols)*tw
			cy := gr.Y + (i/cols)*th2 - e.thumbScrl
			if cy+th2 < gr.Y || cy > gr.Bottom() {
				continue
			}
			br := gfx.Rect{X: cx + 2, Y: cy + 2, W: tw - 4, H: th2 - 4}
			inner := gfx.Rect{X: br.X + (br.W-48)/2, Y: br.Y + 1, W: 48, H: 42}
			m.Fill(inner, a.pal.Colors[b.BG])
			a.drawSprite(b, &b.Sprites[i], inner.X, inner.Y, 2, 2, 255)
			m.Text(font.UI, br.X+2, inner.Bottom()-2, itoa(i), th.TextDim)
			if i == e.cur {
				m.Frame(br, th.Accent)
				m.Frame(br.Inset(1), th.Accent)
			}
			if b.AnimFrom <= i && i <= b.AnimTo && b.AnimTo > b.AnimFrom {
				m.Fill(gfx.Rect{X: br.Right() - 7, Y: br.Bottom() - 7, W: 5, H: 5}, th.Accent)
			}
			if gr.Contains(a.in.MX, a.in.MY) {
				if c, _ := u.press(fmt.Sprintf("sp_th%d", i), br, 0); c {
					e.groupPick(i)
					e.selectSprite(i)
				}
			}
		}
		m.SetClip(old)
		m.Frame(gr.Inset(-1), th.Border)
		y += gh + 6
		if rows > 4 {
			m.Text(font.UI, x, y, "Mouse wheel: more sprites", th.TextDim)
			y += 18
		}
		y += 6
		y = a.sprGroupPanel(x, y, w)
	}
	if y, open = a.edSection("spr.Colors", "Colors", y, 0); open {
		s := e.sp()
		for slot := 0; slot < 4; slot++ {
			br := gfx.Rect{X: x, Y: y, W: w, H: 23}
			ok := e.slotOK(slot)
			c := int(b.BG)
			if slot > 0 {
				c = b.SlotColor(s, slot)
			}
			label := fmt.Sprintf("%d  %s", slot, sprSlotNames[slot])
			if slot == 0 {
				label = "0  Transparent (background)"
			}
			if u.ButtonEx("sp_slot"+itoa(slot), br, "", e.slot == slot, ok) && ok {
				e.slot = slot
			}
			u.Tip("sp_slot"+itoa(slot), br, "Key "+itoa(slot))
			sw := gfx.Rect{X: br.X + 4, Y: br.Y + 4, W: 26, H: br.H - 8}
			m.Fill(sw, a.pal.Colors[c])
			m.Frame(sw, th.BtnBorder)
			tc := th.Text
			if e.slot == slot && ok {
				tc = th.AccentText
			} else if !ok {
				tc = th.TextDim
			}
			m.TextL(font.UI, gfx.Rect{X: br.X + 38, Y: br.Y, W: br.W - 40, H: br.H}, label, tc)
			m.TextR(font.UI, gfx.Rect{X: br.X, Y: br.Y, W: br.W - 6, H: br.H}, sprSlotRegs[slot], tc)
			y += 26
		}
		y += 4
		cur := int(b.BG)
		if e.slot > 0 {
			cur = b.SlotColor(s, e.slot)
		}
		y += a.toolPalette("sp_pal", x, y, w, cur, func(c int) {
			e.push()
			switch e.slot {
			case 0:
				b.BG = uint8(c)
			case 1:
				e.sp().Color = uint8(c)
			case 2:
				b.MC1 = uint8(c)
			case 3:
				b.MC2 = uint8(c)
			}
		})
		y += 8
	}
	return y
}
