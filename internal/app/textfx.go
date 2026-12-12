package app

import (
	"math"

	"c64dpainter/internal/typo"
)

// --- Text effects (1.1) -----------------------------------------------------------
//
// The text is a mask in picture pixels. On top of it a stack of effects is
// built, from the bottom: shadow, outline 2, outline 1, fill, inline, bevel.
// Every layer has its own "look": a color, optionally a second color, mixed,
// faded or a color ramp – each with any of the dither methods of the gradient
// fill. Distances are measured on the screen, so outlines are even although
// multicolor pixels are twice as wide.

// TextLook is the coloring of one effect layer.
type TextLook struct {
	On     bool    `json:"on"`
	C1     uint8   `json:"c1"`
	C2     uint8   `json:"c2"`
	Blend  int     `json:"blend"`  // see lookBlends
	Amount int     `json:"amount"` // density (solid) or share of color 2 (mix), percent
	Method int     `json:"method"` // dither method (gradMethods)
	Width  int     `json:"width"`  // transition width of fades and ramps, percent
	Ramp   []uint8 `json:"ramp"`
	Rev    bool    `json:"rev"`
}

const (
	blendSolid = iota
	blendMix
	blendFade
	blendFadeOut
	blendRamp
	blendCount
)

var lookBlends = [blendCount]string{"Solid", "Mix with color 2", "Fade to color 2", "Fade out", "Color ramp"}

// TextStyle is the whole effect stack.
type TextStyle struct {
	Fill       TextLook `json:"fill"`
	FillDir    int      `json:"fillDir"` // see fillDirs
	FontColors bool     `json:"fontColors"`

	Inline  TextLook `json:"inline"`
	InGap   int      `json:"inGap"`
	InWidth int      `json:"inWidth"`

	Bevel      bool  `json:"bevel"`
	BevelWidth int   `json:"bevelWidth"`
	BevelLight uint8 `json:"bevelLight"`
	BevelDark  uint8 `json:"bevelDark"`
	BevelDir   int   `json:"bevelDir"` // light from: 0 top left, 1 top right, 2 bottom left, 3 bottom right

	Out1      TextLook `json:"out1"`
	Out1Gap   int      `json:"out1Gap"`
	Out1Width int      `json:"out1Width"`
	Out2      TextLook `json:"out2"`
	Out2Gap   int      `json:"out2Gap"`
	Out2Width int      `json:"out2Width"`
	Square    bool     `json:"square"`   // square corners (otherwise round)
	PixelOut  bool     `json:"pixelOut"` // count in picture pixels, not on the screen

	Shadow   TextLook `json:"shadow"`
	ShType   int      `json:"shType"`  // see shadowTypes
	ShAngle  int      `json:"shAngle"` // degrees, 0 = right, 90 = down
	ShDist   int      `json:"shDist"`  // distance / length in screen pixels (perspective: percent of the height)
	ShSlant  int      `json:"shSlant"` // perspective: sideways lean in percent
	ShBehind bool     `json:"shBehind"`

	gapOn  bool // hires: gaps and holes of the silhouette get gapCol
	gapCol int8
}

var fillDirs = []string{"Top → bottom", "Top → bottom, every line", "Left → right", "Diagonal", "Edge → middle"}
var shadowTypes = []string{"Drop shadow", "Long shadow (3D)", "Perspective shadow"}
var bevelDirs = []string{"Light top left", "Light top right", "Light bottom left", "Light bottom right"}

func (s *TextStyle) clamp() {
	looks := []*TextLook{&s.Fill, &s.Inline, &s.Out1, &s.Out2, &s.Shadow}
	for _, l := range looks {
		l.Blend = clampI(l.Blend, 0, blendCount-1)
		l.Amount = clampI(l.Amount, 0, 100)
		l.Method = clampI(l.Method, 0, len(gradMethods)-1)
		l.Width = clampI(l.Width, 0, 100)
		l.C1 &= 15
		l.C2 &= 15
		if len(l.Ramp) < 2 {
			l.Ramp = []uint8{1, 15, 12, 11}
		}
	}
	s.FillDir = clampI(s.FillDir, 0, len(fillDirs)-1)
	s.InGap = clampI(s.InGap, 0, 8)
	s.InWidth = clampI(s.InWidth, 1, 8)
	s.BevelWidth = clampI(s.BevelWidth, 1, 4)
	s.BevelDir = clampI(s.BevelDir, 0, 3)
	s.Out1Gap = clampI(s.Out1Gap, 0, 8)
	s.Out1Width = clampI(s.Out1Width, 1, 8)
	s.Out2Gap = clampI(s.Out2Gap, 0, 8)
	s.Out2Width = clampI(s.Out2Width, 1, 8)
	s.ShType = clampI(s.ShType, 0, len(shadowTypes)-1)
	s.ShAngle = ((s.ShAngle % 360) + 360) % 360
	s.ShDist = clampI(s.ShDist, 1, 200)
	s.ShSlant = clampI(s.ShSlant, -200, 200)
}

// defaultLook: full density, mixes in the middle, fades over the whole width.
func defaultLook(c1, c2 uint8) TextLook {
	return TextLook{C1: c1, C2: c2, Amount: 100, Method: 3, Width: 100, Ramp: []uint8{1, 15, 12, 11}}
}

func defaultTextStyle(fg, fg2 uint8) TextStyle {
	s := TextStyle{
		Fill: defaultLook(fg, fg2), Inline: defaultLook(1, 15), Out1: defaultLook(fg2, 0), Out2: defaultLook(0, 11),
		Shadow: defaultLook(fg2, 0), InWidth: 1, BevelWidth: 1, BevelLight: 1, BevelDark: 11,
		Out1Width: 1, Out2Width: 1, Out2Gap: 1, ShAngle: 45, ShDist: 3, ShSlant: 60,
	}
	s.Fill.On = true
	s.Fill.Amount = 50
	s.Shadow.Amount = 100
	return s
}

// fxCanvas is the work area of the effects.
type fxCanvas struct {
	w, h   int
	ax     int // screen pixels per picture pixel across
	text   []bool
	fcol   []int8 // colors of a colored font, -1 elsewhere
	out    []int8 // result, -1 empty
	dOut   []float64
	dIn    []float64
	lines  [][2]int
	ox, oy int
}

func (c *fxCanvas) in(x, y int) bool { return x >= 0 && y >= 0 && x < c.w && y < c.h }

func (c *fxCanvas) isText(x, y int) bool { return c.in(x, y) && c.text[y*c.w+x] }

// metric: distance of an offset on the screen (or in picture pixels).
func fxDist(dx, dy, ax int, square bool) float64 {
	hx := float64(abs(dx))
	if ax > 1 && dx != 0 {
		hx = float64(abs(dx)*ax - (ax - 1)) // a single wide pixel counts as one step
	}
	vy := float64(abs(dy))
	if square {
		return math.Max(hx, vy)
	}
	return math.Hypot(hx, vy)
}

// distances computes, for every pixel, the distance to the text (outside)
// and to the nearest pixel outside the text (inside), up to rOut / rIn.
func (c *fxCanvas) distances(rOut, rIn int, square bool, ax int) {
	n := c.w * c.h
	c.dOut = make([]float64, n)
	c.dIn = make([]float64, n)
	for i := range c.dOut {
		c.dOut[i] = math.Inf(1)
		c.dIn[i] = math.Inf(1)
	}
	type off struct {
		dx, dy int
		d      float64
	}
	mk := func(r int) []off {
		var o []off
		rx := r/max(ax, 1) + 1
		for dy := -r; dy <= r; dy++ {
			for dx := -rx; dx <= rx; dx++ {
				if dx == 0 && dy == 0 {
					continue
				}
				if d := fxDist(dx, dy, ax, square); d <= float64(r) {
					o = append(o, off{dx, dy, d})
				}
			}
		}
		return o
	}
	oo, oi := mk(rOut), mk(rIn)
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			i := y*c.w + x
			if c.text[i] {
				c.dOut[i] = 0
				best := math.Inf(1)
				for _, o := range oi {
					if o.d < best && !c.isText(x+o.dx, y+o.dy) {
						best = o.d
					}
				}
				c.dIn[i] = best
				continue
			}
			best := math.Inf(1)
			for _, o := range oo {
				if o.d < best && c.isText(x+o.dx, y+o.dy) {
					best = o.d
				}
			}
			c.dOut[i] = best
		}
	}
}

// paint colors the pixels pts (canvas indexes) with a look; ts are the
// positions along the fade (0 … 1).
func (c *fxCanvas) paint(l *TextLook, pts []int, ts []float64) {
	if len(pts) == 0 {
		return
	}
	const none = 16
	var cols []uint8
	t := make([]float64, len(pts))
	width := l.Width
	switch l.Blend {
	case blendSolid:
		cols = []uint8{none, l.C1}
		for k := range t {
			t[k] = float64(l.Amount) / 100
		}
		width = 100
	case blendMix:
		cols = []uint8{l.C1, l.C2}
		for k := range t {
			t[k] = float64(l.Amount) / 100
		}
		width = 100
	case blendFade:
		cols = []uint8{l.C1, l.C2}
		copy(t, ts)
	case blendFadeOut:
		cols = []uint8{l.C1, none}
		copy(t, ts)
	case blendRamp:
		cols = append([]uint8(nil), l.Ramp...)
		copy(t, ts)
	}
	if l.Rev && l.Blend >= blendFade {
		for k := range t {
			t[k] = 1 - t[k]
		}
	}
	// whole numbers of the ramp index sit in the middle of a band; scale so
	// that t = 0 and 1 hit the first and the last color exactly
	if l.Blend == blendSolid || l.Blend == blendMix {
		for k := range t {
			t[k] = 0.25 + t[k]*0.5 // two bands: 0.25 … 0.75 spans the mix
		}
	} else {
		n := float64(len(cols))
		for k := range t {
			t[k] = (0.5 + t[k]*(n-1)) / n
		}
	}
	res := gradientRender(cols, l.Method, width, pts, t, c.w)
	for k, i := range pts {
		if res[k] != none {
			c.out[i] = int8(res[k])
		}
	}
}

// renderTextFX builds the brush from a rendered text in picture pixels.
func renderTextFX(r *typo.Raster, st TextStyle, ax int) *CustomBrush {
	st.clamp()
	if r == nil || r.W == 0 || r.H == 0 {
		return nil
	}
	ext1, ext2 := 0, 0
	if st.Out1.On {
		ext1 = st.Out1Gap + st.Out1Width
	}
	if st.Out2.On {
		ext2 = ext1 + st.Out2Gap + st.Out2Width
	}
	extO := max(ext1, ext2)
	// room around the text
	mx, my := extO/max(ax, 1)+1, extO+1
	sl, sr, st2, sb := mx, mx, my, my
	if st.Shadow.On {
		rad := float64(st.ShAngle) * math.Pi / 180
		switch st.ShType {
		case 0, 1:
			dx := int(math.Ceil(math.Abs(float64(st.ShDist)*math.Cos(rad)) / float64(ax)))
			dy := int(math.Ceil(math.Abs(float64(st.ShDist) * math.Sin(rad))))
			if math.Cos(rad) > 0 {
				sr += dx
			} else {
				sl += dx
			}
			if math.Sin(rad) > 0 {
				sb += dy
			} else {
				st2 += dy
			}
		case 2:
			hh := (r.H + 2*my) * st.ShDist / 100
			if st.ShBehind {
				st2 += hh
			} else {
				sb += hh
			}
			lean := hh * abs(st.ShSlant) / 100 / max(ax, 1)
			sl += lean
			sr += lean
		}
	}
	c := &fxCanvas{w: r.W + sl + sr, h: r.H + st2 + sb, ax: ax, ox: sl, oy: st2}
	n := c.w * c.h
	c.text = make([]bool, n)
	c.fcol = make([]int8, n)
	c.out = make([]int8, n)
	for i := range c.out {
		c.out[i] = -1
		c.fcol[i] = -1
	}
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			if v := r.Pix[y*r.W+x]; v >= 0 {
				i := (y+c.oy)*c.w + x + c.ox
				c.text[i] = true
				if r.Colored {
					c.fcol[i] = v
				}
			}
		}
	}
	for _, l := range r.Lines {
		c.lines = append(c.lines, [2]int{l[0] + c.oy, l[1] + c.oy})
	}
	metricAx := ax
	if st.PixelOut {
		metricAx = 1
	}
	rIn := 1
	if st.Inline.On {
		rIn = st.InGap + st.InWidth + 1
	}
	if st.FillDir == 4 {
		rIn = max(rIn, 12)
	}
	c.distances(extO+1, rIn, st.Square, metricAx)
	// the silhouette: text, outlines and the gaps between them
	sil := make([]bool, n)
	for i := range sil {
		sil[i] = c.dOut[i] <= float64(extO)
	}
	// 1. shadow
	if st.Shadow.On {
		c.shadow(&st, sil)
	}
	// 2. outlines
	ring := func(l *TextLook, from, w int) {
		var pts []int
		var ts []float64
		for i := 0; i < n; i++ {
			d := c.dOut[i]
			if d > float64(from) && d <= float64(from+w) {
				pts = append(pts, i)
				ts = append(ts, (d-float64(from)-1)/math.Max(1, float64(w-1)))
			}
		}
		c.paint(l, pts, ts)
	}
	if st.Out2.On {
		ring(&st.Out2, ext1+st.Out2Gap, st.Out2Width)
	}
	if st.Out1.On {
		ring(&st.Out1, st.Out1Gap, st.Out1Width)
	}
	// 3. fill
	c.fill(&st)
	// 4. inline
	if st.Inline.On {
		var pts []int
		var ts []float64
		for i := 0; i < n; i++ {
			d := c.dIn[i]
			if c.text[i] && d > float64(st.InGap) && d <= float64(st.InGap+st.InWidth) {
				pts = append(pts, i)
				ts = append(ts, (d-float64(st.InGap)-1)/math.Max(1, float64(st.InWidth-1)))
			}
		}
		c.paint(&st.Inline, pts, ts)
	}
	// 5. bevel
	if st.Bevel {
		c.bevel(&st)
	}
	// hires: the gaps between the layers become the background color
	if st.gapOn {
		for i := range sil {
			if (sil[i] || c.text[i]) && c.out[i] < 0 {
				c.out[i] = st.gapCol
			}
		}
	}
	return c.brush()
}

func (c *fxCanvas) fill(st *TextStyle) {
	var pts []int
	var ts []float64
	x0, y0, x1, y1 := c.w, c.h, -1, -1
	for i, t := range c.text {
		if t {
			x, y := i%c.w, i/c.w
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	if x1 < 0 {
		return
	}
	maxIn := 1.0
	if st.FillDir == 4 {
		for i, t := range c.text {
			if t && !math.IsInf(c.dIn[i], 1) {
				maxIn = math.Max(maxIn, c.dIn[i])
			}
		}
	}
	for i, t := range c.text {
		if !t {
			continue
		}
		if st.FontColors && c.fcol[i] >= 0 {
			c.out[i] = c.fcol[i]
			continue
		}
		x, y := i%c.w, i/c.w
		var v float64
		switch st.FillDir {
		case 0:
			v = float64(y-y0) / math.Max(1, float64(y1-y0))
		case 1:
			v = 0
			for _, l := range c.lines {
				if y >= l[0] && y <= l[1] {
					v = float64(y-l[0]) / math.Max(1, float64(l[1]-l[0]))
				}
			}
		case 2:
			v = float64(x-x0) / math.Max(1, float64(x1-x0))
		case 3:
			v = (float64((x-x0)*c.ax) + float64(y-y0)) / math.Max(1, float64((x1-x0)*c.ax+y1-y0))
		case 4:
			d := c.dIn[i]
			if math.IsInf(d, 1) {
				d = maxIn
			}
			v = (d - 1) / math.Max(1, maxIn-1)
		}
		pts = append(pts, i)
		ts = append(ts, v)
	}
	if st.Fill.On {
		c.paint(&st.Fill, pts, ts)
	}
}

func (c *fxCanvas) bevel(st *TextStyle) {
	dirs := [4][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}}
	lx, ly := dirs[st.BevelDir][0], dirs[st.BevelDir][1]
	w := st.BevelWidth
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			if !c.text[y*c.w+x] {
				continue
			}
			for k := 1; k <= w; k++ {
				// a step toward the light (also straight up / sideways)
				if !c.isText(x+lx*k, y+ly*k) || !c.isText(x, y+ly*k) || !c.isText(x+lx*k, y) {
					c.out[y*c.w+x] = int8(st.BevelLight)
					break
				}
				if !c.isText(x-lx*k, y-ly*k) || !c.isText(x, y-ly*k) || !c.isText(x-lx*k, y) {
					c.out[y*c.w+x] = int8(st.BevelDark)
					break
				}
			}
		}
	}
}

func (c *fxCanvas) shadow(st *TextStyle, sil []bool) {
	n := c.w * c.h
	silAt := func(x, y int) bool { return c.in(x, y) && sil[y*c.w+x] }
	rad := float64(st.ShAngle) * math.Pi / 180
	cs, sn := math.Cos(rad), math.Sin(rad)
	var pts []int
	var ts []float64
	switch st.ShType {
	case 0: // drop shadow: the silhouette moved once
		dx := int(math.Round(float64(st.ShDist) * cs / float64(c.ax)))
		dy := int(math.Round(float64(st.ShDist) * sn))
		y0, y1 := c.h, 0
		for i, s := range sil {
			if s {
				y0, y1 = min(y0, i/c.w), max(y1, i/c.w)
			}
		}
		for i := 0; i < n; i++ {
			x, y := i%c.w, i/c.w
			if silAt(x-dx, y-dy) {
				pts = append(pts, i)
				ts = append(ts, float64(y-dy-y0)/math.Max(1, float64(y1-y0)))
			}
		}
	case 1: // long shadow: the silhouette moved step by step
		best := make([]float64, n)
		for i := range best {
			best[i] = -1
		}
		L := st.ShDist
		for k := L; k >= 1; k-- {
			dx := int(math.Round(float64(k) * cs / float64(c.ax)))
			dy := int(math.Round(float64(k) * sn))
			for i := 0; i < n; i++ {
				x, y := i%c.w, i/c.w
				if silAt(x-dx, y-dy) {
					best[i] = float64(k-1) / math.Max(1, float64(L-1))
				}
			}
		}
		for i, b := range best {
			if b >= 0 {
				pts = append(pts, i)
				ts = append(ts, b)
			}
		}
	case 2: // perspective: the silhouette laid onto the ground
		base := -1 // bottom of the silhouette
		top := c.h
		for i, s := range sil {
			if s {
				base = max(base, i/c.w)
				top = min(top, i/c.w)
			}
		}
		if base < 0 {
			return
		}
		hh := float64(base-top+1) * float64(st.ShDist) / 100
		if hh < 1 {
			return
		}
		scale := hh / float64(base-top+1)
		lean := float64(st.ShSlant) / 100
		for i := 0; i < n; i++ {
			x, y := i%c.w, i/c.w
			var dy float64
			if st.ShBehind {
				dy = float64(base - y) // upward from the base
			} else {
				dy = float64(y - base) // downward from the base
			}
			if dy < 0 || dy > hh {
				continue
			}
			sy := base - int(math.Round(dy/scale))
			sx := x - int(math.Round(dy*lean/float64(c.ax)))
			if silAt(sx, sy) {
				pts = append(pts, i)
				ts = append(ts, dy/hh)
			}
		}
	}
	c.paint(&st.Shadow, pts, ts)
}

// brush crops the result to its used area.
func (c *fxCanvas) brush() *CustomBrush {
	x0, y0, x1, y1 := c.w, c.h, -1, -1
	for i, v := range c.out {
		if v >= 0 {
			x, y := i%c.w, i/c.w
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	if x1 < 0 {
		return nil
	}
	w, h := x1-x0+1, y1-y0+1
	b := &CustomBrush{W: w, H: h, Pix: make([]int8, w*h)}
	for y := 0; y < h; y++ {
		copy(b.Pix[y*w:y*w+w], c.out[(y+y0)*c.w+x0:(y+y0)*c.w+x0+w])
	}
	return b
}

// hiresStyle maps a style to the two colors of a hires cell: everything in
// the text color, the inline in the background color.
func hiresStyle(st TextStyle, fg, bg uint8, gaps bool) TextStyle {
	two := func(l *TextLook, c, o uint8) {
		l.C1, l.C2 = c, o
		if l.Blend == blendRamp {
			l.Blend = blendFade
		}
	}
	two(&st.Fill, fg, bg)
	two(&st.Out1, fg, bg)
	two(&st.Out2, fg, bg)
	two(&st.Shadow, fg, bg)
	two(&st.Inline, bg, fg)
	st.Bevel, st.FontColors, st.PixelOut = false, false, false
	st.gapOn, st.gapCol = gaps, int8(bg)
	return st
}
