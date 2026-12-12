package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Color cycling: panels, menus and files ----------------------------------------------

func (a *App) cycMenus() []*Menu {
	e := a.cyc
	hasR := func() bool { return e.cur() != nil }
	presets := []MenuItem{}
	for i := range c64.CyclePresets {
		p := &c64.CyclePresets[i]
		presets = append(presets, item(p.En, "", func() { e.addRegion(p) }))
	}
	return []*Menu{
		{Title: "File", Items: []MenuItem{
			item("Take the paint program's picture (keep the regions)", "", func() { a.cycTakePicture(true) }),
			item("New project from the paint program's picture", "", func() { a.cycTakePicture(false) }),
			item("Load Koala picture (.kla) …", "", func() { a.later(a.cycLoadKoala) }),
			sep(),
			item("Open project (.d64cc) …", "Ctrl+O", func() { a.later(a.cycOpenProject) }),
			item("Save project (.d64cc) …", "Ctrl+S", func() { a.later(a.cycSaveProject) }),
			sep(),
			head("Export"),
			{Label: "C64 program (.prg) …", Action: func() { a.later(func() { a.cycExport("prg") }) }, Enabled: func() bool { return e.gen != nil }},
			{Label: "ACME source (.asm) …", Action: func() { a.later(func() { a.cycExport("asm") }) }, Enabled: func() bool { return e.gen != nil }},
			sep(),
			item("Put the picture back into the paint program", "", a.cycApplyPicture),
			item("Close color cycling", "", func() { a.later(a.closeCycling) }),
		}},
		{Title: "Edit", Items: []MenuItem{
			item("Undo", "Ctrl+Z", e.doUndo),
			item("Redo", "Ctrl+Y", e.doRedo),
			sep(),
			item("Repair conflicts (picture stays the same)", "", a.cycRepair),
			{Label: "Expand the region (add pixels that move anyway)", Action: a.cycExpand, Enabled: hasR},
			item("Force (frees a slot, changes a few pixels)", "", a.cycForce),
			item("Back to the original picture", "", a.cycRevert),
		}},
		{Title: "Regions", Items: append([]MenuItem{
			{Label: "New region", Action: func() { e.addRegion(nil) }, Enabled: func() bool { return len(e.p.Regions) < c64.MaxCycleRegions }},
			{Label: "Delete region", Action: e.deleteRegion, Enabled: hasR},
			{Label: "Clear the mask", Action: func() {
				if r := e.cur(); r != nil {
					e.push()
					for i := range r.Mask {
						r.Mask[i] = 0
					}
					e.changed()
				}
			}, Enabled: hasR},
			sep(),
			head("New region from a preset"),
		}, presets...)},
		{Title: "View", Items: []MenuItem{
			check("Play", "Space", func() bool { return e.playing }, a.cycTogglePlay),
			check("Show the masks", "", func() bool { return e.masks }, func() { e.masks = !e.masks }),
			check("Show the conflicts", "", func() bool { return e.conflicts }, func() { e.conflicts = !e.conflicts }),
			check("Cell grid", "", func() bool { return e.grid }, func() { e.grid = !e.grid }),
			check("Original picture", "", func() bool { return e.showOrig }, func() { e.showOrig = !e.showOrig }),
		}},
		{Title: "Help", Items: []MenuItem{
			item("Color cycling help", "F1", func() { a.openHelp("cycling") }),
		}},
	}
}

// --- left panel: regions -----------------------------------------------------------------

func (a *App) cycLeft(x, y, w int) int {
	e := a.cyc
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	p := e.p
	var open bool
	if y, open = a.edSection("cyc.Regions", fmt.Sprintf("Regions  %d / %d", len(p.Regions), c64.MaxCycleRegions), y, 0); open {
		for i, r := range p.Regions {
			rr := gfx.Rect{X: x, Y: y, W: w, H: 24}
			if i == e.sel {
				m.Fill(rr, th.Accent)
			} else if u.hover(rr) {
				m.Fill(rr, th.BtnHover)
			}
			m.Fill(gfx.Rect{X: x + 4, Y: y + 7, W: 10, H: 10}, hexRGB(r.Overlay))
			tc := th.Text
			if i == e.sel {
				tc = th.AccentText
			}
			if !r.Enabled {
				tc = th.TextDim
			}
			m.Text(font.UI, x+20, y+4, gfx.Elide(font.UI, r.Name, w-110), tc)
			list := r.Chain
			if r.Mode == "steps" {
				list = r.Colors
			}
			for k, c := range list {
				if k >= 8 {
					break
				}
				m.Fill(gfx.Rect{X: x + w - 86 + k*8, Y: y + 8, W: 7, H: 8}, pal[c&15])
			}
			eye := gfx.Rect{X: x + w - 20, Y: y + 2, W: 20, H: 20}
			if u.ButtonEx(fmt.Sprintf("cy_en%d", i), eye, "", false, true) {
				e.push()
				r.Enabled = !r.Enabled
				e.changed()
			}
			if r.Enabled {
				circle(m, eye.X+eye.W/2, eye.Y+eye.H/2, 5, th.Text)
				m.Fill(gfx.Rect{X: eye.X + eye.W/2 - 3, Y: eye.Y + eye.H/2 - 3, W: 7, H: 7}, th.Text)
			} else {
				circle(m, eye.X+eye.W/2, eye.Y+eye.H/2, 5, th.TextDim)
			}
			u.Tip(fmt.Sprintf("cy_en%d", i), eye, "Region on / off")
			sel := gfx.Rect{X: x, Y: y, W: w - 24, H: 24}
			if c, _ := u.press(fmt.Sprintf("cy_r%d", i), sel, 0); c {
				e.sel = i
			}
			y += 26
		}
		bw := (w - 4) / 2
		if u.ButtonEx("cy_add", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "New region", false, len(p.Regions) < c64.MaxCycleRegions) {
			e.addRegion(nil)
		}
		if u.ButtonEx("cy_del", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Delete", false, e.cur() != nil) {
			e.deleteRegion()
		}
		y += 30
	}
	r := e.cur()
	if r == nil {
		for _, ln := range wrapText(font.UI, "Make a region, then mark the area that should move with the tools on the right.", w) {
			m.Text(font.UI, x, y, ln, th.TextDim)
			y += font.UI.Height + 2
		}
		return y
	}
	if y, open = a.edSection("cyc.Region", "Region", y, 0); open {
		if u.Button("cy_ren", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Rename: "+r.Name) {
			back := a.modal
			a.later(func() {
				a.modal = &promptDialog{title: "Rename region", label: "Name", tf: newTextField(r.Name, 40), ok: func(s string) {
					a.modal = back
					if s = strings.TrimSpace(s); s != "" {
						e.push()
						r.Name = s
						e.changed()
					}
				}}
			})
		}
		y += 28
		bw := (w - 4) / 2
		for i, md := range []string{"cycle", "steps"} {
			lab := []string{"Color chain", "Steps"}[i]
			if u.ButtonEx("cy_md"+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}, lab, r.Mode == md, true) && r.Mode != md {
				e.push()
				r.Mode = md
				if md == "steps" && len(r.Colors) == 0 {
					a.cycStartSteps(r)
				}
				e.changed()
			}
		}
		u.Tip("cy_md0", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Classic color cycling: the colors run through a chain")
		u.Tip("cy_md1", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Fixed states with their own length: blink, flicker, chase …")
		y += 30
	}
	if r.Mode == "steps" {
		y = a.cycStepsPanel(x, y, w, r)
	} else {
		y = a.cycChainPanel(x, y, w, r)
	}
	if y, open = a.edSection("cyc.Offset", "Offsets", y, 0); open {
		spin := func(id, label string, v *int, lo, hi int, tip string) {
			m.Text(font.UI, x, y+4, label, th.Text)
			n := u.Spinner(id, gfx.Rect{X: x + 110, Y: y, W: w - 110, H: 22}, *v, lo, hi, 1, "")
			if n != *v {
				e.push()
				*v = n
				e.changed()
			}
			u.Tip(id, gfx.Rect{X: x, Y: y, W: w, H: 22}, tip)
			y += 26
		}
		spin("cy_row", "Per cell row", &r.RowOffset, -16, 16, "Offset per cell row: the chain starts a step later in every row (waves, falling water)")
		spin("cy_col", "Per cell column", &r.ColOffset, -16, 16, "Offset per cell column (running light from left to right)")
		spin("cy_start", "Start offset", &r.StartOffset, 0, 255, "The region starts at this phase (e.g. alternating blinking)")
		if v := u.Checkbox("cy_streak", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Streaks (random offset per column)", r.Streaks); v != r.Streaks {
			e.push()
			r.Streaks = v
			e.changed()
		}
		y += 26
		if r.Streaks {
			spin("cy_seed", "Random seed", &r.Seed, 1, 65535, "Another number gives other streaks")
		}
		y += 4
	}
	if y, open = a.edSection("cyc.Mask", "Mask", y, 0); open {
		m.Text(font.UI, x, y+4, "Brush size", th.Text)
		e.brush = u.Spinner("cy_bs", gfx.Rect{X: x + 110, Y: y, W: w - 110, H: 22}, e.brush, 1, 32, 1, "")
		y += 26
		e.cellsMode = u.Checkbox("cy_cells", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Brush marks whole cells", e.cellsMode)
		y += 26
		bw := (w - 4) / 2
		if u.Button("cy_clean", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Clean up") {
			e.push()
			n := c64.CleanupMask(r.Mask, 6, 6)
			e.changed()
			a.setStatus(fmt.Sprintf("%d scattered pixels removed from \"%s\"", n, r.Name))
		}
		u.Tip("cy_clean", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Removes small islands and nearly empty cells")
		if u.Button("cy_snap", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Snap to cells") {
			e.push()
			ad, rm := c64.SnapMaskToCells(r.Mask, 16)
			e.changed()
			a.setStatus(fmt.Sprintf("Snapped to cells: %d pixels added, %d removed", ad, rm))
		}
		u.Tip("cy_snap", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Cells that are at least half marked become full, the others empty")
		y += 30
	}
	return y
}

func (a *App) cycChainPanel(x, y, w int, r *c64.CycleRegion) int {
	e := a.cyc
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	var open bool
	if y, open = a.edSection("cyc.Chain", "Color chain", y, 0); open {
		sw := (w - 4) / 8
		if len(r.Chain) == 0 {
			m.Text(font.UI, x, y+4, "empty – click colors below", th.TextDim)
			y += 26
		}
		for i, c := range r.Chain {
			br := gfx.Rect{X: x + (i%8)*sw, Y: y + (i/8)*(sw+2), W: sw - 2, H: sw - 2}
			m.Fill(br, pal[c&15])
			m.Frame(br, th.BtnBorder)
			m.TextC(font.UI, br, itoa(c), contrastText(pal[c&15]))
			id := fmt.Sprintf("cy_ch%d", i)
			if cl, _ := u.press(id, br, 0); cl {
				e.push()
				r.Chain = append(r.Chain[:i:i], r.Chain[i+1:]...)
				e.changed()
			}
			if cl, _ := u.press(id+"r", br, 1); cl && i > 0 {
				e.push()
				r.Chain[i], r.Chain[i-1] = r.Chain[i-1], r.Chain[i]
				e.changed()
			}
			u.Tip(id, br, c64.ColorNames[c&15]+" – click removes, right click moves it left")
		}
		if len(r.Chain) > 0 {
			y += ((len(r.Chain)+7)/8)*(sw+2) + 4
		}
		m.Text(font.UI, x, y, "Add a color:", th.TextDim)
		y += 18
		y += a.toolPalette("cy_pal", x, y, w, -1, func(c int) {
			if len(r.Chain) < 32 {
				e.push()
				r.Chain = append(r.Chain, c)
				e.changed()
			}
		}) + 6
		m.Text(font.UI, x, y+4, "Preset", th.Text)
		ps := c64.CyclePresets
		e.chainPreset = clampI(e.chainPreset, 0, len(ps)-1)
		if i, ch := selector(a, "cy_pre", gfx.Rect{X: x + 60, Y: y, W: w - 60, H: 22}, e.chainPreset, len(ps), func(i int) string { return ps[i].En }); ch {
			e.chainPreset = i
		}
		y += 26
		if u.Button("cy_preuse", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Use the preset") {
			p := ps[e.chainPreset]
			e.push()
			r.Chain = append([]int(nil), p.Chain...)
			r.Direction = p.Direction
			if p.Speed > 0 {
				r.Speed = p.Speed
			}
			r.Streaks = p.Streaks
			e.changed()
		}
		y += 28
		// preview strip of the preset
		pc := ps[e.chainPreset].Chain
		k := int(a.now/150) % max(1, len(pc))
		for i, c := range pc {
			m.Fill(gfx.Rect{X: x + i*(w/len(pc)), Y: y, W: w/len(pc) - 1, H: 8}, pal[pc[(i+k)%len(pc)]&15])
			_ = c
		}
		a.needAnim = true
		y += 14
		dirs := []string{"forward", "backward", "pingpong", "flicker"}
		names := []string{"Forward", "Backward", "Ping-pong", "Flicker (fire)"}
		di := max(0, indexOfStr(dirs, r.Direction))
		m.Text(font.UI, x, y+4, "Direction", th.Text)
		if i, ch := selector(a, "cy_dir", gfx.Rect{X: x + 70, Y: y, W: w - 70, H: 22}, di, len(dirs), func(i int) string { return names[i] }); ch {
			e.push()
			r.Direction = dirs[i]
			e.changed()
		}
		y += 26
		m.Text(font.UI, x, y+4, "Speed", th.Text)
		if n := u.Spinner("cy_speed", gfx.Rect{X: x + 70, Y: y, W: w - 70, H: 22}, r.Speed, 1, 255, 1, " fr"); n != r.Speed {
			e.push()
			r.Speed = n
			e.changed()
		}
		u.Tip("cy_speed", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Frames per step (50 frames = 1 second on PAL)")
		y += 26
		ph, total := c64.RegionTiming(r)
		hz := e.hz()
		info := fmt.Sprintf("%d steps, one every %d ms · cycle %.2f s", ph, r.Speed*1000/hz, float64(total)/float64(hz))
		if r.Direction == "flicker" {
			info = fmt.Sprintf("%d random steps · cycle %.2f s", ph, float64(total)/float64(hz))
		}
		m.Text(font.UI, x, y, gfx.Elide(font.UI, info, w), th.TextDim)
		y += 24
	}
	return y
}

func (a *App) cycStepsPanel(x, y, w int, r *c64.CycleRegion) int {
	e := a.cyc
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	var open bool
	if y, open = a.edSection("cyc.Steps", "Steps", y, 0); open {
		m.Text(font.UI, x, y, "Animated colors (click removes):", th.TextDim)
		y += 18
		sw := (w - 4) / 8
		for i, c := range r.Colors {
			br := gfx.Rect{X: x + (i%8)*sw, Y: y, W: sw - 2, H: sw - 2}
			m.Fill(br, pal[c&15])
			m.Frame(br, th.BtnBorder)
			if cl, _ := u.press(fmt.Sprintf("cy_sc%d", i), br, 0); cl {
				e.push()
				r.Colors = append(r.Colors[:i:i], r.Colors[i+1:]...)
				for k := range r.Steps {
					if i < len(r.Steps[k].Targets) {
						r.Steps[k].Targets = append(r.Steps[k].Targets[:i:i], r.Steps[k].Targets[i+1:]...)
					}
				}
				e.changed()
			}
		}
		y += sw + 4
		y += a.toolPalette("cy_spal", x, y, w, -1, func(c int) {
			if indexOf(r.Colors, c) >= 0 {
				return
			}
			e.push()
			r.Colors = append(r.Colors, c)
			if len(r.Steps) == 0 {
				r.Steps = c64.StepPreset("blink", r.Colors, r.Speed, 0)
			} else {
				for k := range r.Steps {
					r.Steps[k].Targets = append(r.Steps[k].Targets, c)
				}
			}
			e.changed()
		}) + 6
		if len(r.Colors) > 0 {
			// template
			kinds := c64.StepPresetKinds
			e.stepPreset = clampI(e.stepPreset, 0, len(kinds)-1)
			m.Text(font.UI, x, y+4, "Template", th.Text)
			if i, ch := selector(a, "cy_spre", gfx.Rect{X: x + 70, Y: y, W: w - 70, H: 22}, e.stepPreset, len(kinds), func(i int) string { return c64.StepPresetNames[kinds[i]] }); ch {
				e.stepPreset = i
			}
			y += 26
			if u.Button("cy_spuse", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Use the template") {
				e.push()
				r.Steps = c64.StepPreset(kinds[e.stepPreset], r.Colors, r.Speed, 0)
				e.changed()
			}
			y += 30
			// the steps: frames and the target colors (click: next color, right click: back to the start color)
			for si := range r.Steps {
				st := &r.Steps[si]
				m.Text(font.UI, x, y+4, itoa(si+1), th.TextDim)
				if n := u.Spinner(fmt.Sprintf("cy_sf%d", si), gfx.Rect{X: x + 18, Y: y, W: 80, H: 22}, st.Frames, 1, 255, 1, ""); n != st.Frames {
					e.push()
					st.Frames = n
					e.changed()
				}
				tx := x + 102
				tw := min(18, (w-102-44)/max(1, len(r.Colors)))
				for ci, c := range r.Colors {
					t := c
					if ci < len(st.Targets) && st.Targets[ci] >= 0 {
						t = st.Targets[ci]
					}
					br := gfx.Rect{X: tx + ci*tw, Y: y + 2, W: tw - 2, H: 18}
					m.Fill(br, pal[t&15])
					if t == c {
						m.Frame(br, th.BtnBorder)
					} else {
						m.Frame(br, th.Accent)
					}
					id := fmt.Sprintf("cy_st%d_%d", si, ci)
					if cl, _ := u.press(id, br, 0); cl {
						e.push()
						for len(st.Targets) <= ci {
							st.Targets = append(st.Targets, -1)
						}
						st.Targets[ci] = (t + 1) & 15
						e.changed()
					}
					if cl, _ := u.press(id+"r", br, 1); cl {
						e.push()
						for len(st.Targets) <= ci {
							st.Targets = append(st.Targets, -1)
						}
						st.Targets[ci] = c64.Darker[t&15]
						if st.Targets[ci] == c {
							st.Targets[ci] = c
						}
						e.changed()
					}
					u.Tip(id, br, fmt.Sprintf("%s → %s – click: next color, right click: one step darker", c64.ColorNames[c&15], c64.ColorNames[t&15]))
				}
				bx := x + w - 40
				if u.Button(fmt.Sprintf("cy_sdup%d", si), gfx.Rect{X: bx, Y: y, W: 20, H: 22}, "+") {
					e.push()
					cp := c64.CycleStep{Frames: st.Frames, Targets: append([]int(nil), st.Targets...)}
					r.Steps = append(r.Steps[:si+1], append([]c64.CycleStep{cp}, r.Steps[si+1:]...)...)
					e.changed()
					break
				}
				if u.ButtonEx(fmt.Sprintf("cy_sdel%d", si), gfx.Rect{X: bx + 20, Y: y, W: 20, H: 22}, "✕", false, len(r.Steps) > 1) && len(r.Steps) > 1 {
					e.push()
					r.Steps = append(r.Steps[:si], r.Steps[si+1:]...)
					e.changed()
					break
				}
				y += 24
			}
			ph, total := c64.RegionTiming(r)
			m.Text(font.UI, x, y+2, fmt.Sprintf("%d steps · cycle %d frames = %.2f s", ph, total, float64(total)/float64(e.hz())), th.TextDim)
			y += 24
		}
	}
	return y
}

// cycStartSteps: a sensible start for the steps mode – the colors in the region.
func (a *App) cycStartSteps(r *c64.CycleRegion) {
	img := &a.cyc.p.Image
	found := map[int]bool{}
	for i, v := range r.Mask {
		if v != 0 {
			found[img.PixelColor(i%160, i/160)] = true
		}
	}
	luma := []int{1, 7, 13, 15, 3, 10, 12, 5, 8, 14, 4, 2, 11, 9, 6}
	r.Colors = nil
	for _, c := range luma {
		if found[c] && len(r.Colors) < 8 {
			r.Colors = append(r.Colors, c)
		}
	}
	if r.Speed < 8 {
		r.Speed = 15
	}
	if len(r.Colors) > 0 {
		r.Steps = c64.StepPreset("blink", r.Colors, r.Speed, 0)
	}
}

func indexOf(s []int, v int) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

func indexOfStr(s []string, v string) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

func contrastText(c uint32) uint32 {
	r, g, b := c>>16&255, c>>8&255, c&255
	if r*3+g*6+b < 1100 {
		return 0xFFFFFF
	}
	return 0x000000
}

// --- right panel: preview, analysis, export -------------------------------------------------

func (a *App) cycRight(x, y, w int) int {
	e := a.cyc
	u := &a.ui
	m := a.img
	th := a.th
	p := e.p
	var open bool
	if y, open = a.edSection("cyc.Preview", "Preview", y, 0); open {
		bw := (w - 8) / 3
		play := "Play"
		if e.playing {
			play = "Pause"
		}
		if u.ButtonEx("cy_pl", gfx.Rect{X: x, Y: y, W: bw, H: 24}, play, e.playing, true) {
			a.cycTogglePlay()
		}
		if u.Button("cy_stop", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 24}, "Stop") {
			e.playing, e.frame = false, 0
		}
		m.TextL(font.Mono, gfx.Rect{X: x + 2*(bw+4) + 4, Y: y, W: bw, H: 24}, fmt.Sprintf("Frame %d", e.frame), th.Text)
		y += 30
		for i, v := range []string{"PAL", "NTSC"} {
			if u.ButtonEx("cy_vid"+itoa(i), gfx.Rect{X: x + i*((w-4)/2+4), Y: y, W: (w - 4) / 2, H: 22}, []string{"PAL 50 Hz", "NTSC 60 Hz"}[i], p.Video == v, true) && p.Video != v {
				p.Video = v
				e.changed()
			}
		}
		y += 28
		e.showOrig = u.Checkbox("cy_orig", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Original picture", e.showOrig)
		y += 24
		e.masks = u.Checkbox("cy_masks", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Show the masks", e.masks)
		y += 24
		e.conflicts = u.Checkbox("cy_conf", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Show the conflicts (red cells)", e.conflicts)
		y += 30
	}
	if y, open = a.edSection("cyc.Analysis", "Analysis", y, 0); open && e.an != nil && len(e.an.Stats) == len(p.Regions) {
		an := e.an
		line := func(s string, c uint32) {
			for _, ln := range wrapText(font.UI, s, w) {
				m.Text(font.UI, x, y, ln, c)
				y += font.UI.Height + 3
			}
		}
		warn := gfx.RGB(230, 140, 40)
		ok := gfx.RGB(60, 170, 80)
		for i, r := range p.Regions {
			st := an.Stats[i]
			m.Fill(gfx.Rect{X: x, Y: y + 4, W: 8, H: 8}, hexRGB(r.Overlay))
			var msg string
			col := th.TextDim
			switch {
			case !r.Enabled:
				msg = "off"
			case !c64.RegionActive(r):
				msg, col = "no colors / steps", warn
			case st.MaskPixels == 0:
				msg, col = "region empty", warn
			case st.Slots == 0:
				msg, col = "no animated color in the region", warn
			default:
				msg, col = fmt.Sprintf("%d slots in %d cells", st.Slots, st.Cells), ok
			}
			m.Text(font.UI, x+14, y, gfx.Elide(font.UI, r.Name, w/2-14), th.Text)
			m.TextR(font.UI, gfx.Rect{X: x + w/2, Y: y, W: w / 2, H: 16}, gfx.Elide(font.UI, msg, w/2), col)
			y += font.UI.Height + 5
		}
		cells := func(t string) (n, cn int) {
			seen := map[int]bool{}
			for _, is := range an.Issues {
				if is.Type == t {
					n++
					seen[is.Cell] = true
				}
			}
			return n, len(seen)
		}
		nl, cl := cells("leak")
		nb, cb := cells("bg")
		nd, _ := cells("double")
		if len(an.Issues) == 0 && len(p.Regions) > 0 {
			line("No conflicts ✓", ok)
		}
		if nl > 0 {
			line(fmt.Sprintf("%d cells: pixels outside the region would move too", cl), warn)
		}
		if nb > 0 {
			line(fmt.Sprintf("%d cells: background color in the region ($D021 is the same for the whole screen)", cb), warn)
		}
		if nd > 0 {
			line(fmt.Sprintf("%d slots are in two regions – they follow the upper one", nd), warn)
		}
		fix := 0
		for _, is := range an.Issues {
			if is.Fixable {
				fix++
			}
		}
		if len(an.Issues) > 0 {
			line(fmt.Sprintf("%d of %d can be repaired without visible change", fix, len(an.Issues)), th.TextDim)
		}
		y += 4
		bw := (w - 4) / 2
		if u.ButtonEx("cy_rep", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Repair", false, fix > 0) && fix > 0 {
			a.cycRepair()
		}
		u.Tip("cy_rep", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Moves pixels to free color slots – the picture looks the same")
		canExp := false
		for _, is := range an.Issues {
			if is.Type == "leak" && is.Region == e.sel {
				canExp = true
			}
		}
		if u.ButtonEx("cy_exp", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Expand", false, canExp) && canExp {
			a.cycExpand()
		}
		u.Tip("cy_exp", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Adds the pixels that would move anyway to the region – ideal for water")
		y += 26
		if u.ButtonEx("cy_force", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Force", false, len(an.Issues)-nd > 0) && len(an.Issues)-nd > 0 {
			a.cycForce()
		}
		u.Tip("cy_force", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Frees a slot in full cells – a few pixels get a similar cell color")
		if u.Button("cy_revert", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Original") {
			a.cycRevert()
		}
		u.Tip("cy_revert", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Back to the picture as it was loaded (the regions stay)")
		y += 32
	}
	if y, open = a.edSection("cyc.Export", "Export", y, 0); open {
		if e.genErr != "" {
			for _, ln := range wrapText(font.UI, "✕ "+e.genErr, w) {
				m.Text(font.UI, x, y, ln, th.Danger)
				y += font.UI.Height + 2
			}
			y += 4
		} else if g := e.gen; g != nil {
			kv := func(k, v string) {
				m.Text(font.UI, x, y, k, th.TextDim)
				m.TextR(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 16}, v, th.Text)
				y += font.UI.Height + 4
			}
			kv("PRG", fmt.Sprintf("%.1f KB (%d bytes)", float64(g.Info.PRGSize)/1024, g.Info.PRGSize))
			kv("Picture data", fmt.Sprintf("%d → %d bytes", g.Info.RawSize, g.Info.PackedSize))
			kv("Cycle code", fmt.Sprintf("%d groups · %d bytes/frame", g.Info.Groups, g.Info.CycledScreen+g.Info.CycledColor))
			// raster time
			ms := e.meas
			bar := gfx.Rect{X: x, Y: y + 2, W: w, H: 8}
			m.Fill(bar, th.PanelAlt)
			bc := gfx.RGB(60, 170, 80)
			if !ms.FitsInBorder {
				bc = gfx.RGB(230, 140, 40)
				if ms.WorstPercent > 60 {
					bc = th.Danger
				}
			}
			m.Fill(gfx.Rect{X: bar.X, Y: bar.Y, W: min(bar.W, int(float64(bar.W)*ms.WorstPercent*3/100)), H: bar.H}, bc)
			y += 14
			info := fmt.Sprintf("Raster time (measured): max %.1f lines = %.1f %% CPU · idle %.1f lines", ms.WorstLines, ms.WorstPercent, ms.IdleLines)
			if ms.FitsInBorder {
				info += fmt.Sprintf(" · fits into the border (%d Hz)", e.hz())
			} else {
				info += " · runs into the visible picture (slight flicker possible)"
			}
			for _, ln := range wrapText(font.UI, info, w) {
				m.Text(font.UI, x, y, ln, th.TextDim)
				y += font.UI.Height + 2
			}
			y += 6
		}
		if v := u.Checkbox("cy_comp", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Pack the picture data (CCPack)", p.Compress); v != p.Compress {
			p.Compress = v
			e.changed()
		}
		y += 26
		m.Text(font.UI, x, y+4, "Border", th.Text)
		bi := p.Border + 1
		if i, ch := selector(a, "cy_border", gfx.Rect{X: x + 60, Y: y, W: w - 60, H: 22}, bi, 17, func(i int) string {
			if i == 0 {
				return "like the background"
			}
			return c64.ColorNames[i-1]
		}); ch {
			p.Border = i - 1
			e.changed()
		}
		y += 28
		bw := (w - 4) / 2
		if u.ButtonEx("cy_xprg", gfx.Rect{X: x, Y: y, W: bw, H: 24}, "Export .prg …", false, e.gen != nil) {
			a.later(func() { a.cycExport("prg") })
		}
		if u.ButtonEx("cy_xasm", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 24}, "Export .asm …", false, e.gen != nil) {
			a.later(func() { a.cycExport("asm") })
		}
		y += 30
		if u.Button("cy_save", gfx.Rect{X: x, Y: y, W: bw, H: 24}, "Save project …") {
			a.later(a.cycSaveProject)
		}
		if u.Button("cy_open", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 24}, "Open project …") {
			a.later(a.cycOpenProject)
		}
		y += 30
		if u.Button("cy_back", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Put the picture into the paint program") {
			a.cycApplyPicture()
		}
		u.Tip("cy_back", gfx.Rect{X: x, Y: y, W: w, H: 24}, "After a repair the cell colors changed: take this picture over into the paint program")
		y += 32
	}
	return y
}

// --- actions ----------------------------------------------------------------------------

func (a *App) cycRepair() {
	e := a.cyc
	e.push()
	r := e.p.Repair(false)
	e.changed()
	msg := fmt.Sprintf("%d conflicts repaired", r.Fixed)
	if r.Failed > 0 {
		msg += fmt.Sprintf(", %d not possible (no free color slot in the cell)", r.Failed)
	}
	a.setStatus(msg + ". The picture looks the same.")
}

func (a *App) cycForce() {
	e := a.cyc
	e.push()
	r := e.p.Repair(true)
	e.changed()
	msg := fmt.Sprintf("%d conflicts solved, %d pixels got a similar cell color", r.Fixed, r.ChangedPixels)
	if r.Failed > 0 {
		msg += fmt.Sprintf(", %d not possible", r.Failed)
	}
	a.setStatus(msg + ". Undo with Ctrl+Z.")
}

func (a *App) cycExpand() {
	e := a.cyc
	r := e.cur()
	if r == nil {
		return
	}
	e.push()
	n := e.p.ExpandMasks(e.sel)
	e.changed()
	a.setStatus(fmt.Sprintf("%d pixels added to \"%s\" – the picture stays the same", n, r.Name))
}

func (a *App) cycRevert() {
	e := a.cyc
	e.push()
	e.p.Image = e.p.Original
	e.changed()
	a.setStatus("Back to the original picture (the regions stay)")
}

// cycApplyPicture puts the (repaired) picture into the paint program.
func (a *App) cycApplyPicture() {
	pic, err := c64.LoadKLA(a.cyc.p.Image.KoalaBytes())
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	a.pushUndo(a.pic.Clone())
	pic.Border = a.pic.Border
	a.setFlatPicture(pic)
	a.syncMode()
	a.setStatus("The picture of the color cycling is now in the paint program (undo there with Ctrl+Z)")
}

var cycFilters = []Filter{{Name: "Color cycling project (*.d64cc)", Pattern: "*.d64cc"}}

func (a *App) cycSaveProject() {
	e := a.cyc
	name := e.p.Name + ".d64cc"
	if e.path != "" {
		name = filepath.Base(e.path)
	}
	p, ok := a.host.SaveFile("Save color cycling project", cycFilters, a.workDir(), name, "d64cc")
	if !ok {
		return
	}
	p = FixDoubleExt(p)
	data, err := e.p.Marshal()
	if err == nil {
		err = a.host.WriteFile(p, data)
	}
	if err != nil {
		a.host.Info(AppName, "Saving failed:\n"+err.Error())
		return
	}
	e.path, e.dirty = p, false
	a.setStatus("Saved: " + filepath.Base(p))
}

func (a *App) cycOpenProject() {
	p, ok := a.host.OpenFile("Open color cycling project", cycFilters, a.workDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	cp, err := c64.LoadCycleProject(data)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	e := a.cyc
	e.p, e.path, e.sel = cp, p, min(0, len(cp.Regions)-1)
	if len(cp.Regions) > 0 {
		e.sel = 0
	}
	e.undo, e.redo = nil, nil
	e.changed()
	e.dirty = false
	a.setStatus("Opened: " + filepath.Base(p))
}

func (a *App) cycLoadKoala() {
	p, ok := a.host.OpenFile("Load Koala picture", []Filter{{Name: "Koala Painter (*.kla, *.koa)", Pattern: "*.kla;*.koa"}}, a.workDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	img, err := c64.ParseCycleKoala(data)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	e := a.cyc
	e.push()
	e.p.Image, e.p.Original = img, img
	if len(e.p.Regions) == 0 {
		e.p.Name = strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	}
	e.changed()
}

func (a *App) cycExport(kind string) {
	e := a.cyc
	a.cycUpdate()
	if e.gen == nil {
		a.host.Info(AppName, "The program cannot be made:\n"+e.genErr)
		return
	}
	flt := []Filter{{Name: "C64 program (*.prg)", Pattern: "*.prg"}}
	data := e.gen.PRG
	if kind == "asm" {
		flt = []Filter{{Name: "ACME source (*.asm)", Pattern: "*.asm"}}
		data = []byte(e.gen.ASM)
	}
	p, ok := a.host.SaveFile("Export color cycling", flt, a.workDir(), e.gen.Name+"."+kind, kind)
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
