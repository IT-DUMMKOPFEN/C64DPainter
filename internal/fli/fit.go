package fli

import "math"

// ScaleMode for pictures that are not 320×200.
type ScaleMode int

const (
	Stretch  ScaleMode = iota
	Fit                // letterbox
	Fill               // crop
	OneToOne           // a 320×200 frame of source pixels, no scaling
)

// ScaleModeNames in enum order.
var ScaleModeNames = []string{"Stretch", "Fit (letterbox)", "Fill (crop)", "1:1 (320×200 frame)"}

// Filter: how pixels are recalculated.
type Filter int

const (
	Nearest Filter = iota
	Bilinear
	Bicubic
	Area
)

// FilterNames in enum order.
var FilterNames = []string{"Nearest neighbour", "Bilinear", "Bicubic", "Area average (smooth)"}

// Aspect: display aspect of the target picture; PAL pixels are slightly narrower than tall.
type Aspect int

const (
	AspectPAL Aspect = iota
	AspectSquare
	AspectNTSC
	AspectFree
)

// AspectNames in enum order.
var AspectNames = []string{"C64 PAL (≈1.50:1)", "Square pixels (1.60:1)", "C64 NTSC (≈1.20:1)", "Free"}

// Ratio of an aspect (0 = free).
func (a Aspect) Ratio() float64 {
	switch a {
	case AspectPAL:
		return 320 * 0.9365 / 200
	case AspectSquare:
		return 1.6
	case AspectNTSC:
		return 320 * 0.75 / 200
	}
	return 0
}

// Rect: crop frame in source pixels.
type Rect struct{ X, Y, W, H int }

// FitSettings: Crop nil = whole picture.
type FitSettings struct {
	Crop   *Rect
	Mode   ScaleMode
	Filter Filter
	Aspect Aspect
	Fill   uint32
}

// DefaultFit: fit (letterbox), area average, PAL, black border.
func DefaultFit() FitSettings { return FitSettings{nil, Fit, Area, AspectPAL, 0} }

// IsNativeSize: 320×200 (hires) or 160×200 (multicolour).
func IsNativeSize(w, h int) bool { return (w == 320 || w == 160) && h == 200 }

// isWholeNumberScale: 320×200 or 160×200 scaled by a whole number (up or down), e.g. 160×100, 640×400.
func isWholeNumberScale(w, h int) bool {
	for _, bw := range []int{W, W / 2} {
		if w*H != h*bw {
			continue
		}
		if (h >= H && h%H == 0) || (h < H && H%h == 0) {
			return true
		}
	}
	return false
}

// CanTakeExactly: the picture can be taken without choosing a frame.
func CanTakeExactly(w, h int) bool { return IsNativeSize(w, h) || isWholeNumberScale(w, h) }

// SuggestedFit: the largest centred frame in the PAL aspect, filled into 320×200; pixel art that fits by a
// whole-number factor is taken completely with nearest neighbour.
func SuggestedFit(w, h int) FitSettings {
	d := DefaultFit()
	if isWholeNumberScale(w, h) {
		return FitSettings{nil, Stretch, Nearest, AspectFree, d.Fill}
	}
	a := d.Aspect.Ratio()
	cw, ch := w, h
	if float64(w)/float64(h) > a {
		cw = max(1, int(math.Round(float64(h)*a)))
	} else {
		ch = max(1, int(math.Round(float64(w)/a)))
	}
	f := Bicubic
	if ch >= H {
		f = Area
	}
	return FitSettings{&Rect{(w - cw) / 2, (h - ch) / 2, cw, ch}, Fill, f, d.Aspect, d.Fill}
}

// OneToOneFit: a centred 320×200 frame of source pixels.
func OneToOneFit(w, h int) FitSettings {
	return FitSettings{&Rect{(w - W) / 2, (h - H) / 2, W, H}, OneToOne, Nearest, AspectSquare, 0}
}

// TakeExactly: the picture at 320×200 without filtering.
func TakeExactly(s *Source) []uint32 {
	out := make([]uint32, W*H)
	for y := 0; y < H; y++ {
		sy := int((float64(y) + 0.5) * float64(s.H) / H)
		for x := 0; x < W; x++ {
			out[y*W+x] = s.Px[sy*s.W+int((float64(x)+0.5)*float64(s.W)/W)]
		}
	}
	return out
}

// FitPicture crops and scales a picture to 320×200.
func FitPicture(src *Source, s FitSettings) []uint32 {
	if s.Crop == nil && IsNativeSize(src.W, src.H) {
		return scaleTo(src, Rect{0, 0, src.W, src.H}, W, H, Nearest)
	}
	out := make([]uint32, W*H)
	for i := range out {
		out[i] = s.Fill
	}
	if s.Mode == OneToOne {
		c := Rect{(src.W - W) / 2, (src.H - H) / 2, W, H}
		if s.Crop != nil {
			c = *s.Crop
		}
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				sx, sy := x+c.X, y+c.Y
				if sx >= 0 && sy >= 0 && sx < src.W && sy < src.H {
					out[y*W+x] = src.Px[sy*src.W+sx]
				}
			}
		}
		return out
	}
	c := Rect{0, 0, src.W, src.H}
	if s.Crop != nil {
		c = intersect(*s.Crop, c)
	}
	c.W, c.H = max(1, c.W), max(1, c.H)
	target := s.Aspect.Ratio()
	if target <= 0 {
		target = float64(W) / H
	}
	pixelAspect := target * H / W
	if s.Mode == Stretch {
		return scaleTo(src, c, W, H, s.Filter)
	}
	screenW := W * pixelAspect
	scW, scH := screenW/float64(c.W), float64(H)/float64(c.H)
	sc := math.Max(scW, scH)
	if s.Mode == Fit {
		sc = math.Min(scW, scH)
	}
	dw := max(1, int(math.Round(float64(c.W)*sc/pixelAspect)))
	dh := max(1, int(math.Round(float64(c.H)*sc)))
	scaled := scaleTo(src, c, dw, dh, s.Filter)
	ox, oy := (W-dw)/2, (H-dh)/2
	for y := 0; y < dh; y++ {
		ty := oy + y
		if ty < 0 || ty >= H {
			continue
		}
		for x := 0; x < dw; x++ {
			tx := ox + x
			if tx >= 0 && tx < W {
				out[ty*W+tx] = scaled[y*dw+x]
			}
		}
	}
	return out
}

func intersect(a, b Rect) Rect {
	x0, y0 := max(a.X, b.X), max(a.Y, b.Y)
	x1, y1 := min(a.X+a.W, b.X+b.W), min(a.Y+a.H, b.Y+b.H)
	if x1 < x0 {
		x1 = x0
	}
	if y1 < y0 {
		y1 = y0
	}
	return Rect{x0, y0, x1 - x0, y1 - y0}
}

// scaleTo scales the frame c of the source to w×h.
func scaleTo(src *Source, c Rect, w, h int, f Filter) []uint32 {
	out := make([]uint32, w*h)
	fx := float64(c.W) / float64(w)
	fy := float64(c.H) / float64(h)
	ch := func(v uint32, s uint) float64 { return float64((v >> s) & 0xFF) }
	pack := func(r, g, b float64) uint32 {
		cl := func(v float64) uint32 {
			v = math.Round(v)
			if v < 0 {
				return 0
			}
			if v > 255 {
				return 255
			}
			return uint32(v)
		}
		return cl(r)<<16 | cl(g)<<8 | cl(b)
	}
	if f == Area && (fx < 1 || fy < 1) {
		f = Bilinear // area averaging only makes sense when shrinking
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			switch f {
			case Nearest:
				sx := c.X + int((float64(x)+0.5)*fx)
				sy := c.Y + int((float64(y)+0.5)*fy)
				out[y*w+x] = src.at(sx, sy)
			case Area:
				x0, x1 := float64(c.X)+float64(x)*fx, float64(c.X)+float64(x+1)*fx
				y0, y1 := float64(c.Y)+float64(y)*fy, float64(c.Y)+float64(y+1)*fy
				var r, g, b, wsum float64
				for sy := int(y0); float64(sy) < y1; sy++ {
					wy := math.Min(y1, float64(sy+1)) - math.Max(y0, float64(sy))
					if wy <= 0 {
						continue
					}
					for sx := int(x0); float64(sx) < x1; sx++ {
						wx := math.Min(x1, float64(sx+1)) - math.Max(x0, float64(sx))
						if wx <= 0 {
							continue
						}
						v := src.at(sx, sy)
						wt := wx * wy
						r += ch(v, 16) * wt
						g += ch(v, 8) * wt
						b += ch(v, 0) * wt
						wsum += wt
					}
				}
				out[y*w+x] = pack(r/wsum, g/wsum, b/wsum)
			case Bilinear:
				sx := float64(c.X) + (float64(x)+0.5)*fx - 0.5
				sy := float64(c.Y) + (float64(y)+0.5)*fy - 0.5
				ix, iy := int(math.Floor(sx)), int(math.Floor(sy))
				tx, ty := sx-float64(ix), sy-float64(iy)
				var r, g, b float64
				for j := 0; j < 2; j++ {
					for i := 0; i < 2; i++ {
						wt := (1 - math.Abs(float64(i)-tx)) * (1 - math.Abs(float64(j)-ty))
						v := src.at(clampI(ix+i, c.X, c.X+c.W-1), clampI(iy+j, c.Y, c.Y+c.H-1))
						r += ch(v, 16) * wt
						g += ch(v, 8) * wt
						b += ch(v, 0) * wt
					}
				}
				out[y*w+x] = pack(r, g, b)
			default: // bicubic (Catmull-Rom)
				sx := float64(c.X) + (float64(x)+0.5)*fx - 0.5
				sy := float64(c.Y) + (float64(y)+0.5)*fy - 0.5
				ix, iy := int(math.Floor(sx)), int(math.Floor(sy))
				tx, ty := sx-float64(ix), sy-float64(iy)
				var r, g, b float64
				for j := -1; j <= 2; j++ {
					wy := cubic(float64(j) - ty)
					for i := -1; i <= 2; i++ {
						wt := cubic(float64(i)-tx) * wy
						v := src.at(clampI(ix+i, c.X, c.X+c.W-1), clampI(iy+j, c.Y, c.Y+c.H-1))
						r += ch(v, 16) * wt
						g += ch(v, 8) * wt
						b += ch(v, 0) * wt
					}
				}
				out[y*w+x] = pack(r, g, b)
			}
		}
	}
	return out
}

func clampI(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func cubic(t float64) float64 {
	t = math.Abs(t)
	const a = -0.5
	if t <= 1 {
		return (a+2)*t*t*t - (a+3)*t*t + 1
	}
	if t < 2 {
		return a*t*t*t - 5*a*t*t + 8*a*t - 4*a
	}
	return 0
}
