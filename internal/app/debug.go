package app

import "c64dpainter/internal/c64"

// Hilfsfunktionen für das automatische Testprogramm.

// PicToScreenCenter liefert die Bildschirmmitte eines Bildpunkts.
func (a *App) PicToScreenCenter(x, y int) (int, int) {
	sx, sy := a.picToScreen(x, y)
	return sx + asp*a.zoom/2, sy + a.zoom/2
}

// Debug setzt interne Zustände für Tests.
func (a *App) Debug(what string, v int) {
	switch what {
	case "sidedemo":
		if !a.sideOn() {
			a.toggleSideBorder()
		}
		cols := []uint8{2, 10, 8, 7, 13, 5, 3, 14, 6, 4}
		a.pic.Side.MC1, a.pic.Side.MC2 = 11, 15
		for side := 0; side < 2; side++ {
			for y := 1; y < c64.H; y++ {
				for sx := 0; sx < c64.SideW; sx++ {
					c := cols[(y/c64.SpriteH+side*5)%10]
					switch {
					case sx == 1 || sx == 10:
						c = 15
					case sx == 0 || sx == 11:
						c = 11
					case (sx+y)%2 == 0 && (y%c64.SpriteH < 3 || y%c64.SpriteH > 17):
						c = 11
					}
					a.pic.PlotSide(side, sx, y, c, c64.ConflictReplace, a.pal)
				}
			}
		}
	case "sideprg":
		a.cmdExportSide(false)
	case "sidepng":
		a.cmdExport(exportPNGBorder)
	case "bg":
		a.setBG(uint8(v))
	case "fg":
		a.fg = uint8(v)
	case "fg2":
		a.fg2 = uint8(v)
	case "pattern":
		a.pattern = v
	case "rotate":
		if a.selEnsureFloating() {
			a.sel.xf.angle = float64(v)
			a.selRender()
		}
	case "theme":
		if v == 1 {
			a.set.Theme = "dark"
		} else {
			a.set.Theme = "light"
		}
		a.applyTheme()
	case "help":
		a.openHelp("rules")
	case "exportpng":
		a.later(func() { a.cmdExport(exportPNG320) })
		a.RunDeferred()
	case "loadtpl":
		a.later(a.loadTemplateDialog)
		a.RunDeferred()
	case "helptopic":
		a.openHelp(activeHelp()[v].id)
	case "helpscroll":
		if h, ok := a.modal.(*helpDialog); ok {
			h.scroll = v
		}
	case "importdither":
		if d, ok := a.modal.(*importDialog); ok {
			d.opts.Dither = c64.DitherMode(v)
			d.opts.Strength = 70
			d.opts.Adjust.Contrast = 15
			d.opts.Adjust.Saturation = 20
		}
	case "importview":
		if d, ok := a.modal.(*importDialog); ok {
			d.view = v
		}
	case "ditherview":
		if d, ok := a.modal.(*autoDitherDialog); ok {
			d.view = v
		}
	case "ditherstyle":
		if d, ok := a.modal.(*autoDitherDialog); ok {
			d.opts.Style = c64.DitherStyle(v)
		}
	case "importok":
		if d, ok := a.modal.(*importDialog); ok {
			a.setFlatPicture(d.preview)
			a.closeModal(false)
		}
	case "clear":
		a.clearPicture()
	case "open":
		// v unused: opens the file the host returns
		a.later(a.cmdOpen)
		a.RunDeferred()
	case "swapdlg": // v = from<<4 | to
		a.openSwapDialog(false)
		if d, ok := a.modal.(*swapDialog); ok {
			d.from, d.to = uint8(v>>4), uint8(v&15)
		}
	case "transformdlg":
		a.openTransformDialog()
	case "palettedlg":
		a.openPaletteDialog()
	case "about":
		a.openAbout()
	case "helpdither":
		a.openHelp("dither")
	case "dithersettings": // brush: v = style
		a.set.DitherBrush.Style = c64.DitherStyle(v)
	case "smearstrength":
		a.set.SmearStrength = v
	case "gradientdlg": // v = group
		a.setTool(ToolGradient)
		a.openGradientDialog()
		if d, ok := a.modal.(*gradientDialog); ok {
			d.g.Group = v
		}
	case "gradient": // v = shape | dither<<4 | group<<8 | ramp<<12 | dir<<20
		a.set.Gradient = GradientSettings{Version: 2, Shape: v & 15, Dither: v>>4&1 == 1, Group: v >> 8 & 15, Ramp: v >> 12 & 255, Dir: v >> 20 & 15}
	case "mybrushes":
		a.openStamps()
	case "symmode":
		a.set.Sym.Mode = v
	case "panelscroll":
		a.panelScroll = v
	}
}
