package app

import (
	"fmt"

	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
	"hash/fnv"
	"image"
	"path/filepath"
	"strings"

	"c64dpainter/internal/typo"
)

// --- Fonts of the text tool (1.1) -------------------------------------------------

// TextSettings are saved with the settings.
type TextSettings struct {
	Font    int          `json:"font"`    // up to 1.0: 0 wide, 1 tall, 2 narrow
	FontKey string       `json:"fontKey"` // see textFontEntries
	Lower   bool         `json:"lower"`
	Spacing int          `json:"spacing"`
	LineGap int          `json:"lineGap"`
	Align   int          `json:"align"`
	Bold    bool         `json:"bold"`
	Italic  bool         `json:"italic"`
	Size    int          `json:"size"`   // × 1 … 6
	Shape   int          `json:"shape"`  // multicolor: 0 even pixels, 1 wide pixels (one font pixel = one multicolor pixel)
	Effect  int          `json:"effect"` // up to 1.0: 0 none, 1 shadow, 2 outline
	Style   TextStyle    `json:"style"`
	StyleV  int          `json:"styleV"` // 1: Style is in use
	Last    string       `json:"last"`
	Fonts   []UserFont   `json:"fonts"`
	Styles  []NamedStyle `json:"styles"`
	Check   bool         `json:"check"` // show the C64 check
	Fit     bool         `json:"fit"`   // reduce the colors to the C64 rules
	Snap    bool         `json:"snap"`  // place the brush on the cell grid
	CellX   int          `json:"cellX"`
	CellY   int          `json:"cellY"`
	Preset  int          `json:"preset"`
	// hires (strict): only the text color and the background color
	StyleHi  TextStyle `json:"styleHi"`
	HiV      int       `json:"hiV"`
	HiFG     uint8     `json:"hiFG"`
	HiBG     uint8     `json:"hiBG"`
	HiNoGaps bool      `json:"hiNoGaps"` // gaps stay transparent
	PresetHi int       `json:"presetHi"`
}

// UserFont is a font the user added.
type UserFont struct {
	Kind  string         `json:"kind"` // "ttf", "sheet", "charset"
	Path  string         `json:"path"`
	Name  string         `json:"name"`
	Px    float64        `json:"px"`    // TrueType: pixel size
	Sheet typo.SheetSpec `json:"sheet"` // font sheets
	Multi bool           `json:"multi"` // character sets
}

// NamedStyle is a saved effect stack.
type NamedStyle struct {
	Name  string    `json:"name"`
	Style TextStyle `json:"style"`
}

func (s *TextSettings) clamp(fg, fg2 uint8) {
	if s.FontKey == "" {
		s.FontKey = []string{"rom", "rom-tall", "narrow"}[clampI(s.Font, 0, 2)]
		if s.Last != "" {
			s.Shape = 1 // the text tool of 1.0 used wide pixels
		}
	}
	if s.StyleV == 0 {
		s.StyleV = 1
		s.Style = defaultTextStyle(fg, fg2)
		s.Style.Fill.Amount = 100
		switch s.Effect {
		case 1:
			s.Style.Shadow.On, s.Style.ShDist = true, 2
			s.Style.Shadow.C1 = fg2
		case 2:
			s.Style.Out1.On, s.Style.Square, s.Style.PixelOut = true, true, true
			s.Style.Out1.C1 = fg2
		}
	}
	s.Size = clampI(s.Size, 1, 6)
	s.Spacing = clampI(s.Spacing, -4, 16)
	s.LineGap = clampI(s.LineGap, -8, 32)
	s.Align = clampI(s.Align, 0, 2)
	s.Shape = clampI(s.Shape, 0, 2)
	s.CellX = clampI(s.CellX, 0, 7)
	s.CellY = clampI(s.CellY, 0, 7)
	if s.HiV == 0 {
		s.HiV = 1
		s.StyleHi = defaultTextStyle(fg, fg2)
		s.StyleHi.Fill.Amount = 100
		s.HiFG, s.HiBG = fg&15, 0
		if s.HiFG == 0 {
			s.HiFG = 1
		}
	}
	s.HiFG &= 15
	s.HiBG &= 15
	s.Style.clamp()
	s.StyleHi.clamp()
}

// fontEntry is one line of the font list.
type fontEntry struct {
	key, name, group, note string
	user                   int  // index into Fonts, -1 = built in
	mc                     bool // a multicolor font (only listed in multicolor)
}

func (a *App) textFontEntries() []fontEntry {
	mcPic := !a.hires()
	e := []fontEntry{
		{"rom", "C64 ROM", "C64", "8 × 8, upper / lower case", -1, false},
		{"rom-tall", "C64 ROM tall", "C64", "8 × 16", -1, false},
		{"narrow", "Narrow", "C64", "3 × 7, one multicolor cell", -1, true},
	}
	if a.fnt != nil && a.fnt.f != nil {
		e = append(e, fontEntry{"editor", "Font editor set", "C64", "the character set of the font editor", -1, a.fnt.f.Multi})
	}
	e = append(e,
		fontEntry{"tiny", "Tiny 3×5", "C64 DPainter", "upper case", -1, false},
		fontEntry{"classic", "Classic 5×7", "C64 DPainter", "with lower case", -1, false})
	for _, b := range typo.BundledFonts {
		g := "Pixel fonts (TrueType)"
		if b.Kind == "bdf" || b.Kind == "hex" || b.Kind == "sheet" {
			g = "Bitmap fonts"
		}
		e = append(e, fontEntry{"ttf:" + b.File, b.Name, g, b.Note, -1, false})
	}
	for i, u := range a.set.Text.Fonts {
		e = append(e, fontEntry{"user:" + u.Path, u.Name, "Your fonts", userFontNote(u), i, u.Kind == "charset" && u.Multi})
	}
	// only the fonts of the picture mode: hires lists no multicolor fonts,
	// multicolor lists the multicolor versions of all fonts
	out := e[:0]
	for _, x := range e {
		if x.mc && !mcPic {
			continue
		}
		if mcPic && !x.mc {
			x.note += " – multicolor version"
		}
		out = append(out, x)
	}
	return out
}

func userFontNote(u UserFont) string {
	switch u.Kind {
	case "ttf":
		return fmt.Sprintf("TrueType, %g px", u.Px)
	case "sheet":
		return fmt.Sprintf("font sheet, %d × %d", u.Sheet.CellW, u.Sheet.CellH)
	case "charset":
		if u.Multi {
			return "C64 character set, multicolor"
		}
		return "C64 character set"
	}
	return ""
}

// textFont loads the font of a key (cached).
func (a *App) textFont(key string) (*typo.Font, error) {
	s := &a.set.Text
	ck := key
	if key == "rom" || key == "rom-tall" || key == "editor" || strings.HasPrefix(key, "user:") {
		ck += fmt.Sprintf("/%v", s.Lower)
	}
	if u := a.userFont(key); u != nil {
		ck += fmt.Sprintf("/%g/%+v/%v", u.Px, u.Sheet, u.Multi)
	}
	if key == "editor" && a.fnt != nil && a.fnt.f != nil {
		h := fnv.New64a()
		h.Write(a.fnt.f.Data[:])
		ck += fmt.Sprintf("/%x/%v/%d%d%d", h.Sum64(), a.fnt.f.Multi, a.fnt.f.MC1, a.fnt.f.MC2, a.fnt.f.FG)
	}
	if a.textFonts == nil {
		a.textFonts = map[string]*typo.Font{}
		a.textMC = nil
	}
	if f, ok := a.textFonts[ck]; ok {
		return f, nil
	}
	f, err := a.loadTextFont(key)
	if err != nil {
		return nil, err
	}
	a.textFonts[ck] = f
	return f, nil
}

func (a *App) userFont(key string) *UserFont {
	if !strings.HasPrefix(key, "user:") {
		return nil
	}
	p := strings.TrimPrefix(key, "user:")
	for i := range a.set.Text.Fonts {
		if a.set.Text.Fonts[i].Path == p {
			return &a.set.Text.Fonts[i]
		}
	}
	return nil
}

func (a *App) loadTextFont(key string) (*typo.Font, error) {
	s := &a.set.Text
	switch key {
	case "rom":
		return typo.ROMFont(s.Lower, false), nil
	case "rom-tall":
		return typo.ROMFont(s.Lower, true), nil
	case "narrow":
		return typo.NarrowFont(), nil
	case "tiny":
		return typo.TinyFont(), nil
	case "classic":
		return typo.ClassicFont(), nil
	case "editor":
		if a.fnt == nil || a.fnt.f == nil {
			return nil, fmt.Errorf("the font editor has no character set")
		}
		f := a.fnt.f
		data := f.Data[:]
		return typo.CharsetFont("Font editor set", data, f.Multi, s.Lower,
			[4]int8{-1, int8(f.MC1 & 15), int8(f.MC2 & 15), int8(f.FG & 7)}), nil
	}
	if strings.HasPrefix(key, "ttf:") {
		file := strings.TrimPrefix(key, "ttf:")
		for _, b := range typo.BundledFonts {
			if b.File == file {
				return typo.BundledFont(b, a.nearestC64)
			}
		}
		return nil, fmt.Errorf("unknown font")
	}
	u := a.userFont(key)
	if u == nil {
		return nil, fmt.Errorf("unknown font")
	}
	data, err := a.host.ReadFile(u.Path)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %v", filepath.Base(u.Path), err)
	}
	switch u.Kind {
	case "ttf":
		t, err := typo.ParseTTF(data)
		if err != nil {
			return nil, err
		}
		f := t.Font(u.Px)
		f.Name = u.Name
		return f, nil
	case "sheet":
		img, err := decodeImage(data, u.Path)
		if err != nil {
			return nil, err
		}
		return typo.SheetFont(u.Name, img, u.Sheet, a.nearestC64), nil
	case "charset":
		cs := charsetBytes(data)
		if cs == nil {
			return nil, fmt.Errorf("%s is not a character set (2048 bytes)", filepath.Base(u.Path))
		}
		return typo.CharsetFont(u.Name, cs, u.Multi, s.Lower, [4]int8{-1, 11, 12, 1}), nil
	}
	return nil, fmt.Errorf("unknown font type")
}

// charsetBytes returns the 2048 bytes of a character set file (with or
// without a load address; 1 KB sets are fine too).
func charsetBytes(d []byte) []byte {
	switch {
	case len(d) == 2048 || len(d) == 1024:
		return d
	case len(d) == 2050 || len(d) == 1026:
		return d[2:]
	case len(d) > 2050:
		return d[2:2050]
	}
	return nil
}

// nearestC64 maps a color to the nearest C64 color of the palette.
func (a *App) nearestC64(r, g, b uint8) int8 {
	best, bd := 0, 1<<30
	for i, c := range a.pal.Colors {
		cr, cg, cb := int(c>>16&255), int(c>>8&255), int(c&255)
		d := (cr-int(r))*(cr-int(r))*3 + (cg-int(g))*(cg-int(g))*4 + (cb-int(b))*(cb-int(b))*2
		if d < bd {
			best, bd = i, d
		}
	}
	return int8(best)
}

// addTextFont asks for a font file and adds it to the list.
func (a *App) addTextFont(after func(key string)) {
	p, ok := a.host.OpenFile("Add a font", []Filter{
		{Name: "Fonts (*.ttf, *.otf, *.png, *.gif, *.bmp, *.64c, *.bin)", Pattern: "*.ttf;*.otf;*.png;*.gif;*.bmp;*.64c;*.bin;*.chr"},
		{Name: "TrueType / OpenType (*.ttf, *.otf)", Pattern: "*.ttf;*.otf"},
		{Name: "Font sheet image (*.png, *.gif, *.bmp)", Pattern: "*.png;*.gif;*.bmp"},
		{Name: "C64 character set (*.64c, *.bin, *.chr)", Pattern: "*.64c;*.bin;*.chr"},
	}, a.workDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, "Cannot read the file:\n"+err.Error())
		return
	}
	s := &a.set.Text
	name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	u := UserFont{Path: p, Name: name}
	switch strings.ToLower(filepath.Ext(p)) {
	case ".ttf", ".otf":
		t, err := typo.ParseTTF(data)
		if err != nil {
			a.host.Info(AppName, "This is not a TrueType / OpenType font:\n"+err.Error())
			return
		}
		u.Kind, u.Px = "ttf", 16
		if t.Name != "" {
			u.Name = t.Name
		}
	case ".png", ".gif", ".bmp":
		img, err := decodeImage(data, p)
		if err != nil {
			a.host.Info(AppName, "Cannot read the image:\n"+err.Error())
			return
		}
		u.Kind = "sheet"
		u.Sheet = typo.GuessSheet(filepath.Base(p), img)
		a.addUserFont(u)
		a.rememberDir(p)
		a.openSheetDialog(len(s.Fonts)-1, img, after)
		return
	default:
		if charsetBytes(data) == nil {
			a.host.Info(AppName, "This is not a C64 character set (2048 bytes, optionally with a load address).")
			return
		}
		u.Kind = "charset"
	}
	a.addUserFont(u)
	a.rememberDir(p)
	if after != nil {
		after("user:" + p)
	}
}

func (a *App) addUserFont(u UserFont) {
	s := &a.set.Text
	for i, f := range s.Fonts {
		if f.Path == u.Path {
			s.Fonts[i] = u
			a.textFonts = nil
			a.saveSettings()
			return
		}
	}
	s.Fonts = append(s.Fonts, u)
	a.saveSettings()
}

// --- Cutting a font sheet ---------------------------------------------------------

// sheetDialog sets how a font sheet image is cut into characters.
type sheetDialog struct {
	idx   int
	img   image.Image
	order int // index into typo.SheetOrders, -1 = custom
	tf    *textField
	after func(key string)
	back  Modal // the text dialog
}

func (a *App) openSheetDialog(idx int, img image.Image, after func(key string)) {
	u := &a.set.Text.Fonts[idx]
	if img == nil {
		data, err := a.host.ReadFile(u.Path)
		if err == nil {
			img, err = decodeImage(data, u.Path)
		}
		if err != nil {
			a.host.Info(AppName, "Cannot read the font sheet:\n"+err.Error())
			return
		}
	}
	d := &sheetDialog{idx: idx, img: img, tf: newTextField(u.Sheet.Order, 400), after: after, order: -1, back: a.modal}
	for i, o := range typo.SheetOrders {
		if o.Chars == u.Sheet.Order {
			d.order = i
		}
	}
	a.modal = d
}

func (d *sheetDialog) Title() string          { return "Cut the font sheet into characters" }
func (d *sheetDialog) Size(a *App) (int, int) { return min(1000, a.W-40), min(720, a.H-30) }
func (d *sheetDialog) Char(a *App, r rune) {
	if r != '\n' {
		d.tf.Char(r)
	}
}
func (d *sheetDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		d.done(a)
		return
	}
	d.tf.Key(k)
}

func (d *sheetDialog) done(a *App) {
	u := &a.set.Text.Fonts[d.idx]
	u.Sheet.Order = d.tf.String()
	a.textFonts = nil
	a.saveSettings()
	a.modal = d.back
	if d.after != nil {
		d.after("user:" + u.Path)
	}
}

func (d *sheetDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	f := &a.set.Text.Fonts[d.idx]
	sp := &f.Sheet
	if d.order >= 0 {
		sp.Order = typo.SheetOrders[d.order].Chars
		if d.tf.String() != sp.Order {
			d.tf = newTextField(sp.Order, 400)
		}
	} else {
		sp.Order = d.tf.String()
	}
	// settings on the right
	cw := 330
	x := r.Right() - cw
	y := r.Y
	m.Text(font.UIB, x, y+3, gfx.Elide(font.UIB, f.Name, cw), th.Text)
	y += 26
	b := d.img.Bounds()
	m.Text(font.UI, x, y, fmt.Sprintf("Image %d × %d pixels", b.Dx(), b.Dy()), th.TextDim)
	y += 24
	spin := func(id, label string, v *int, lo, hi int) {
		m.Text(font.UI, x, y+4, label, th.Text)
		*v = u.Spinner(id, gfx.Rect{X: x + 150, Y: y, W: cw - 150, H: 22}, clampI(*v, lo, hi), lo, hi, 1, " px")
		y += 28
	}
	spin("sh_cw", "Character width", &sp.CellW, 2, 128)
	spin("sh_ch", "Character height", &sp.CellH, 2, 128)
	spin("sh_ox", "Start X", &sp.OffX, 0, 64)
	spin("sh_oy", "Start Y", &sp.OffY, 0, 64)
	sp.Proportional = u.Checkbox("sh_prop", gfx.Rect{X: x, Y: y, W: cw, H: 22}, "Proportional (trim empty columns)", sp.Proportional)
	y += 32
	m.Text(font.UIB, x, y, "Order of the characters", th.Text)
	y += 22
	for i, o := range typo.SheetOrders {
		if u.ButtonEx("sh_o"+itoa(i), gfx.Rect{X: x, Y: y, W: cw, H: 22}, o.Name, d.order == i, true) {
			d.order = i
		}
		y += 25
	}
	if u.ButtonEx("sh_oc", gfx.Rect{X: x, Y: y, W: cw, H: 22}, "Custom (type the characters below)", d.order < 0, true) {
		d.order = -1
	}
	y += 30
	d.tf.focus = d.order < 0
	d.tf.Draw(a, "sh_tf", gfx.Rect{X: x, Y: y, W: cw, H: 26})
	y += 32
	m.Text(font.UI, x, y, "The characters from the top left, row by row.", th.TextDim)
	y += 18
	m.Text(font.UI, x, y, "The color of the top left pixel is transparent.", th.TextDim)
	// the sheet with the grid and the characters
	pr := gfx.Rect{X: r.X, Y: r.Y, W: r.W - cw - 20, H: r.H - 140}
	sc := max(1, min(pr.W/max(1, b.Dx()), pr.H/max(1, b.Dy())))
	ox, oy := pr.X, pr.Y
	m.Fill(pr, th.Popup)
	old := m.SetClip(pr.Intersect(m.Clip))
	for yy := 0; yy < b.Dy() && yy*sc < pr.H; yy++ {
		for xx := 0; xx < b.Dx() && xx*sc < pr.W; xx++ {
			cr, cg, cb, _ := d.img.At(b.Min.X+xx, b.Min.Y+yy).RGBA()
			m.Fill(gfx.Rect{X: ox + xx*sc, Y: oy + yy*sc, W: sc, H: sc}, gfx.RGB(uint8(cr>>8), uint8(cg>>8), uint8(cb>>8)))
		}
	}
	cwp, chp := max(1, sp.CellW), max(1, sp.CellH)
	cols := max(1, (b.Dx()-sp.OffX)/cwp)
	rows := max(1, (b.Dy()-sp.OffY)/chp)
	ord := []rune(sp.Order)
	for i := 0; i < cols*rows; i++ {
		cr := gfx.Rect{X: ox + (sp.OffX+(i%cols)*cwp)*sc, Y: oy + (sp.OffY+(i/cols)*chp)*sc, W: cwp * sc, H: chp * sc}
		col := uint32(0x60FF60)
		if i >= len(ord) {
			col = 0x806060
		}
		m.FrameA(cr, col, 150)
		if i < len(ord) && sc*cwp >= 12 {
			m.Text(font.UI, cr.X+2, cr.Y+1, string(ord[i]), 0xFFFF60)
		}
	}
	m.SetClip(old)
	// sample text with the font
	sr := gfx.Rect{X: r.X, Y: pr.Bottom() + 10, W: pr.W, H: r.Bottom() - pr.Bottom() - 50}
	m.Fill(sr, a.pal.Colors[a.pic.BG])
	a.textFonts = nil
	if fnt, err := a.textFont("user:" + f.Path); err == nil {
		rs := typo.Render("ABC abc 0123 !?", fnt, typo.Layout{})
		z := max(1, min(3, sr.H/max(1, rs.H)))
		for yy := 0; yy < rs.H; yy++ {
			for xx := 0; xx < rs.W && (xx+1)*z < sr.W; xx++ {
				v := rs.At(xx, yy)
				if v < 0 {
					continue
				}
				c := a.pal.Colors[1]
				if rs.Colored {
					c = a.pal.Colors[v&15]
				}
				m.Fill(gfx.Rect{X: sr.X + 4 + xx*z, Y: sr.Y + (sr.H-rs.H*z)/2 + yy*z, W: z, H: z}, c)
			}
		}
	}
	by := r.Bottom() - 28
	if u.ButtonEx("sh_ok", gfx.Rect{X: r.Right() - 140, Y: by, W: 140, H: 28}, "Use font", true, true) {
		d.done(a)
	}
}
