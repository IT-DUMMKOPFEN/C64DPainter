package fli

import (
	"fmt"
	"math"
	"sort"
)

// Mode: the supported FLI variants.
type Mode int

const (
	FLI    Mode = iota // multicolour, 160×200
	AFLI               // hires FLI, 320×200
	IFLI               // multicolour interlace, two frames
	NUFLI              // hires FLI over x-expanded sprites
	MUFLI              // hires FLI over hires or multicolour sprites, FLI bug area black
	MUIFLI             // two MUFLI frames shown alternately
)

// ModeNames in enum order.
var ModeNames = []string{"FLI", "AFLI", "IFLI", "NUFLI", "MUFLI", "MUIFLI"}

func (m Mode) String() string { return ModeNames[m] }

// Multicolor modes have 160 double-wide pixels.
func (m Mode) Multicolor() bool { return m == FLI || m == IFLI }

// Interlaced modes have two frames.
func (m Mode) Interlaced() bool { return m == IFLI || m == MUIFLI }

// Underlay: sprite layer under the bitmap; results are written as editor files.
func (m Mode) Underlay() bool { return m >= NUFLI }

// RawExtension of the raw / editor file.
func (m Mode) RawExtension() string { return []string{"fli", "afl", "ifl", "nuf", "muf", "mui"}[m] }

// HasPRG: MUIFLI has no displayer yet.
func (m Mode) HasPRG() bool { return m != MUIFLI }

// Settings of a conversion.
type Settings struct {
	Mode            Mode
	SourcePalette   *Palette
	Space           Space
	WeightU         int
	WeightV         int
	RespectLuma     bool
	Dither          Dither
	DitherStrength  int
	Bleeding        bool
	Serpentine      bool
	RenderBug       bool
	Passes          int
	FixedBackground int // -1 = automatic
}

// DefaultSettings as in FlipperJ.
func DefaultSettings() Settings {
	return Settings{FLI, Pepto, YUV, 25, 50, false, FloydSteinberg, 80, true, false, true, 2, -1}
}

func (s *Settings) matcher() *Matcher {
	return NewMatcher(s.SourcePalette, s.Space, s.WeightU, s.WeightV, s.RespectLuma)
}

func (s *Settings) ditherSettings() DitherSettings {
	return DitherSettings{s.Dither, s.DitherStrength, s.Serpentine, s.Bleeding}
}

// Progress reports the state of a conversion; Cancelled stops it.
type Progress interface {
	Update(msg string, fraction float64)
	Cancelled() bool
}

type noProgress struct{}

func (noProgress) Update(string, float64) {}
func (noProgress) Cancelled() bool        { return false }

// NoProgress ignores everything.
var NoProgress Progress = noProgress{}

// Frame: one FLI frame as it sits in C64 memory: bitmap, 8 screens (line y uses screen y&7), colour RAM, $D021.
type Frame struct {
	Bitmap     [8000]byte
	Screens    [8][1024]byte
	ColorRAM   [1000]byte
	Background int
}

// LastFLILine: last picture line that can be a bad line; lines 197..199 reuse the colours of line 196.
const LastFLILine = 196

func screenForLine(y int) int { return min(y, LastFLILine) & 7 }
func lineGroup(y int) int     { return min(y, LastFLILine) }

func (f *Frame) screenByte(y, cx int) int { return int(f.Screens[screenForLine(y)][(y>>3)*40+cx]) }
func (f *Frame) bitmapByte(y, cx int) int { return int(f.Bitmap[(y>>3)*320+cx*8+(y&7)]) }

func isBugCell(y, cx int, renderBug bool) bool { return renderBug && cx < 3 && y >= 1 }

// renderFrame: palette indices as the VIC-II shows them with FlipperJ's displayer (width 160 or 320).
func renderFrame(f *Frame, multicolor, renderBug bool) []int {
	w := 320
	if multicolor {
		w = 160
	}
	out := make([]int, w*200)
	for y := 0; y < 200; y++ {
		for cx := 0; cx < 40; cx++ {
			scr := f.screenByte(y, cx)
			cram := int(f.ColorRAM[(y>>3)*40+cx]) & 15
			if isBugCell(y, cx, renderBug) {
				scr, cram = 0xFF, 15
			}
			bits := f.bitmapByte(y, cx)
			if multicolor {
				for p := 0; p < 4; p++ {
					var c int
					switch (bits >> (6 - 2*p)) & 3 {
					case 0:
						c = f.Background & 15
					case 1:
						c = scr >> 4
					case 2:
						c = scr & 15
					default:
						c = cram
					}
					out[y*w+cx*4+p] = c
				}
			} else {
				for p := 0; p < 8; p++ {
					if (bits>>(7-p))&1 == 1 {
						out[y*w+cx*8+p] = scr >> 4
					} else {
						out[y*w+cx*8+p] = scr & 15
					}
				}
			}
		}
	}
	return out
}

// Result of a conversion: C64 data plus what it shows.
type Result struct {
	Mode       Mode
	Frames     []*Frame
	RenderBug  bool
	Target     []float32 // 320×200 RGB that was converted
	indices    [][]int
	EditorFile []byte    // NUFLI / MUFLI / MUIFLI
	Underlay   []*UFrame // NUFLI / MUFLI / MUIFLI
}

func newResult(mode Mode, frames []*Frame, renderBug bool, target []float32) *Result {
	r := &Result{Mode: mode, Frames: frames, RenderBug: renderBug, Target: target}
	for _, f := range frames {
		r.indices = append(r.indices, renderFrame(f, mode.Multicolor(), renderBug))
	}
	return r
}

// ColorIndex: palette index of frame f at hires position x.
func (r *Result) ColorIndex(f, x, y int) int {
	if r.Mode.Multicolor() {
		return r.indices[f][y*160+(x>>1)]
	}
	return r.indices[f][y*320+x]
}

// FrameIndices: palette indices of frame f (160 or 320 wide).
func (r *Result) FrameIndices(f int) []int { return r.indices[f] }

// FrameCount: 1 or 2.
func (r *Result) FrameCount() int { return len(r.indices) }

// Perceived: RGB per pixel (320×200) with the palette; interlaced frames are averaged.
func (r *Result) Perceived(pal *Palette) []uint32 {
	out := make([]uint32, W*H)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			a := r.ColorIndex(0, x, y)
			if !r.Mode.Interlaced() {
				out[y*W+x] = uint32(pal.RGB[a])
				continue
			}
			var b int
			switch {
			case r.Mode != IFLI:
				b = r.ColorIndex(1, x, y)
			case x == 0:
				b = r.Frames[1].Background & 15
			default:
				b = r.ColorIndex(1, x-1, y)
			}
			rr := (pal.R(a) + pal.R(b)) / 2
			g := (pal.G(a) + pal.G(b)) / 2
			bl := (pal.B(a) + pal.B(b)) / 2
			out[y*W+x] = uint32(rr<<16 | g<<8 | bl)
		}
	}
	return out
}

func (r *Result) pixelError(i int, rgb uint32) float64 {
	dr := r.Target[i*3] - float32((rgb>>16)&255)
	dg := r.Target[i*3+1] - float32((rgb>>8)&255)
	db := r.Target[i*3+2] - float32(rgb&255)
	a, b, c := dr*dr, dg*dg, db*db
	return math.Sqrt(float64(a + b + c))
}

// ErrorMap: deviation between target and result as a heat map.
func (r *Result) ErrorMap(src *Palette) []uint32 {
	rgb := r.Perceived(src)
	out := make([]uint32, W*H)
	for i := range out {
		e := float32(r.pixelError(i, rgb[i])) / 160
		out[i] = heat(float32(math.Min(1, float64(e))))
	}
	return out
}

// MeanError: mean per-pixel RGB distance, a quality indicator.
func (r *Result) MeanError(src *Palette) float64 {
	rgb := r.Perceived(src)
	var sum float64
	for i := range rgb {
		sum += r.pixelError(i, rgb[i])
	}
	return sum / (W * H)
}

func heat(t float32) uint32 {
	r := int(255 * float32(math.Min(1, float64(t*3))))
	g := int(255 * float32(math.Max(0, math.Min(1, float64(t*3-1)))))
	b := int(255 * float32(math.Max(0, math.Min(1, float64(t*3-2)))))
	return uint32(r<<16 | g<<8 | b)
}

// Convert turns a prepared 320×200 picture (float RGB) into the chosen mode.
func Convert(target []float32, s Settings, p Progress) (*Result, error) {
	if p == nil {
		p = NoProgress
	}
	if s.SourcePalette == nil {
		s.SourcePalette = Pepto
	}
	m := s.matcher()
	var frames []*Frame
	switch s.Mode {
	case FLI:
		t := HalveWidth(target, 320, 200)
		frames = append(frames, convertMc(t, &s, m, nil, s.FixedBackground, s.Passes, p, 0, 1).frame)
	case AFLI:
		frames = append(frames, convertHires(target, &s, m, s.Passes, p).frame)
	case IFLI:
		frames = convertIfli(target, &s, m, s.SourcePalette, p)
	default:
		return convertUnderlay(target, &s, m, p)
	}
	if frames[0] == nil {
		return nil, fmt.Errorf("cancelled")
	}
	p.Update("Done", 1)
	return newResult(s.Mode, frames, s.RenderBug, target), nil
}

type frameOut struct {
	frame *Frame
	idx   []int
	seen  []float32
	cram  []int
}

func passCount(s *Settings, passes int) int {
	if s.Dither == DitherNone {
		return 1
	}
	return max(1, passes)
}

// convertMc: one multicolour FLI frame (fixedCram/fixedBg for IFLI).
func convertMc(t160 []float32, s *Settings, m *Matcher, fixedCram []int, fixedBg, passes int, p Progress, p0, p1 float64) *frameOut {
	const w = 160
	target := t160
	var best *frameOut
	bestErr := math.MaxFloat64
	n := passCount(s, passes)
	for pass := 0; pass < n; pass++ {
		if p.Cancelled() {
			break
		}
		p.Update(fmt.Sprintf("Selecting colours (pass %d/%d)", pass+1, n), p0+(p1-p0)*float64(pass)/float64(n))
		et := m.ErrorTable(target)
		bg := fixedBg
		if bg < 0 {
			bg = chooseBackgroundMc(et, s.RenderBug, fixedCram)
		}
		cram := make([]int, 1000)
		c1, c2 := make([]int, 200*40), make([]int, 200*40)
		parallel(1000, func(cell int) {
			fc := -1
			if fixedCram != nil {
				fc = fixedCram[cell]
			}
			solveCellMc(et, cell%40, cell/40, bg, s.RenderBug, fc, cram, c1, c2, true)
		})
		allowed := make([][]int, 200*40)
		for y := 0; y < 200; y++ {
			for cx := 0; cx < 40; cx++ {
				k := y*40 + cx
				if isBugCell(y, cx, s.RenderBug) {
					allowed[k] = []int{bg}
				} else {
					allowed[k] = []int{bg, c1[k], c2[k], cram[(y>>3)*40+cx]}
				}
			}
		}
		p.Update("Dithering", p0+(p1-p0)*(float64(pass)+0.6)/float64(n))
		seen := make([]float32, w*200*3)
		idx := RunDither(t160, w, 200, m, s.SourcePalette, s.ditherSettings(), &Cells{allowed, 4, 1, 4, 8}, seen)
		f := encodeMc(idx, bg, cram, c1, c2, s.RenderBug)
		e := blurredError(t160, idx, w, s.SourcePalette)
		if e < bestErr {
			bestErr = e
			best = &frameOut{f, idx, seen, cram}
		}
		target = seen
	}
	if best == nil {
		return &frameOut{}
	}
	return best
}

func chooseBackgroundMc(et []float32, bug bool, fixedCram []int) int {
	n := len(et) / 16
	var count [16]int64
	for i := 0; i < n; i++ {
		b := 0
		bd := float32(math.MaxFloat32)
		for k := 0; k < 16; k++ {
			if et[i*16+k] < bd {
				bd, b = et[i*16+k], k
			}
		}
		count[b]++
	}
	order := make([]int, 16)
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return count[order[a]] > count[order[b]] })
	best := order[0]
	bestCost := math.MaxFloat64
	for ci := 0; ci < 5; ci++ {
		bg := order[ci]
		costs := make([]float64, 1000)
		parallel(1000, func(cell int) {
			fc := -1
			if fixedCram != nil {
				fc = fixedCram[cell]
			}
			costs[cell] = solveCellMc(et, cell%40, cell/40, bg, bug, fc, nil, nil, nil, false)
		})
		cost := kahanSum(costs)
		if cost < bestCost {
			bestCost, best = cost, bg
		}
	}
	return best
}

// kahanSum: compensated sum like Java's DoubleStream.sum().
func kahanSum(v []float64) float64 {
	var sum, c, simple float64
	for _, x := range v {
		simple += x
		y := x - c
		t := sum + y
		c = (t - sum) - y
		sum = t
	}
	if math.IsNaN(sum) && math.IsInf(simple, 0) {
		return simple
	}
	return sum
}

// solveCellMc picks the colour RAM value of a cell and two screen colours per line group; returns the error.
func solveCellMc(et []float32, cx, cy, bg int, bug bool, fixedCram int, cramOut, c1Out, c2Out []int, write bool) float64 {
	const w = 160
	var groups [][]int
	for y := cy * 8; y < cy*8+8; y++ {
		if lineGroup(y) != y {
			continue
		}
		if y == LastFLILine {
			groups = append(groups, []int{196, 197, 198, 199})
		} else {
			groups = append(groups, []int{y})
		}
	}
	ng := len(groups)
	bestTotal := math.MaxFloat64
	bestCram := 0
	bestA, bestB, curA, curB := make([]int, ng), make([]int, ng), make([]int, ng), make([]int, ng)
	cramFrom, cramTo := 0, 15
	if fixedCram >= 0 {
		cramFrom, cramTo = fixedCram, fixedCram
	}
	var base [16]float32
	for cram := cramFrom; cram <= cramTo; cram++ {
		total := 0.0
		for gi := 0; gi < ng && total < bestTotal; gi++ {
			lines := groups[gi]
			if isBugCell(lines[0], cx, bug) {
				for _, y := range lines {
					for px := 0; px < 4; px++ {
						total += float64(et[(y*w+cx*4+px)*16+bg])
					}
				}
				curA[gi], curB[gi] = 15, 15
				continue
			}
			q := 0
			for _, y := range lines {
				for px := 0; px < 4; px++ {
					i := (y*w + cx*4 + px) * 16
					base[q] = min32(et[i+bg], et[i+cram])
					q++
				}
			}
			bestPair := float32(math.MaxFloat32)
			ba, bb := 0, 0
			for a := 0; a < 16; a++ {
				for b := a; b < 16; b++ {
					var c float32
					q = 0
					for _, y := range lines {
						for px := 0; px < 4; px++ {
							i := (y*w + cx*4 + px) * 16
							v := base[q]
							q++
							if ea := et[i+a]; ea < v {
								v = ea
							}
							if eb := et[i+b]; eb < v {
								v = eb
							}
							c += v
						}
					}
					if c < bestPair {
						bestPair, ba, bb = c, a, b
					}
				}
			}
			total += float64(bestPair)
			curA[gi], curB[gi] = ba, bb
		}
		if total < bestTotal {
			bestTotal, bestCram = total, cram
			copy(bestA, curA)
			copy(bestB, curB)
		}
	}
	if write {
		cramOut[cy*40+cx] = bestCram
		for gi := 0; gi < ng; gi++ {
			for _, y := range groups[gi] {
				c1Out[y*40+cx] = bestA[gi]
				c2Out[y*40+cx] = bestB[gi]
			}
		}
	}
	return bestTotal
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func encodeMc(idx []int, bg int, cram, c1, c2 []int, bug bool) *Frame {
	f := &Frame{Background: bg}
	for i := 0; i < 1000; i++ {
		f.ColorRAM[i] = byte(cram[i])
	}
	for y := 0; y < 200; y++ {
		for cx := 0; cx < 40; cx++ {
			k := y*40 + cx
			bugCell := isBugCell(y, cx, bug)
			if y <= LastFLILine {
				v := byte(c1[k]<<4 | c2[k])
				if bugCell {
					v = 0xFF
				}
				f.Screens[y&7][(y>>3)*40+cx] = v
			}
			bv := 0
			for px := 0; px < 4; px++ {
				col := idx[y*160+cx*4+px]
				var bits int
				switch {
				case bugCell:
					if col != bg {
						bits = 1
					}
				case col == bg:
					bits = 0
				case col == c1[k]:
					bits = 1
				case col == c2[k]:
					bits = 2
				default:
					bits = 3
				}
				bv |= bits << (6 - 2*px)
			}
			f.Bitmap[(y>>3)*320+cx*8+(y&7)] = byte(bv)
		}
	}
	return f
}

// convertHires: AFLI.
func convertHires(t320 []float32, s *Settings, m *Matcher, passes int, p Progress) *frameOut {
	const w = 320
	target := t320
	var best *frameOut
	bestErr := math.MaxFloat64
	n := passCount(s, passes)
	for pass := 0; pass < n; pass++ {
		if p.Cancelled() {
			break
		}
		p.Update(fmt.Sprintf("Selecting colours (pass %d/%d)", pass+1, n), float64(pass)/float64(n))
		et := m.ErrorTable(target)
		fg, bk := make([]int, 200*40), make([]int, 200*40)
		parallel(200*40, func(k int) {
			y, cx := k/40, k%40
			if lineGroup(y) != y {
				return
			}
			lines := []int{y}
			if y == LastFLILine {
				lines = []int{196, 197, 198, 199}
			}
			if isBugCell(y, cx, s.RenderBug) {
				for _, ly := range lines {
					fg[ly*40+cx], bk[ly*40+cx] = 15, 15
				}
				return
			}
			bestC := float32(math.MaxFloat32)
			ba, bb := 0, 0
			for a := 0; a < 16; a++ {
				for b := a; b < 16; b++ {
					var c float32
					for _, ly := range lines {
						for px := 0; px < 8; px++ {
							i := (ly*w + cx*8 + px) * 16
							c += min32(et[i+a], et[i+b])
						}
					}
					if c < bestC {
						bestC, ba, bb = c, a, b
					}
				}
			}
			for _, ly := range lines {
				fg[ly*40+cx], bk[ly*40+cx] = ba, bb
			}
		})
		allowed := make([][]int, 200*40)
		for k := range allowed {
			if fg[k] == bk[k] {
				allowed[k] = []int{fg[k]}
			} else {
				allowed[k] = []int{fg[k], bk[k]}
			}
		}
		p.Update("Dithering", (float64(pass)+0.6)/float64(n))
		seen := make([]float32, w*200*3)
		idx := RunDither(t320, w, 200, m, s.SourcePalette, s.ditherSettings(), &Cells{allowed, 8, 1, 8, 8}, seen)
		f := &Frame{}
		for y := 0; y < 200; y++ {
			for cx := 0; cx < 40; cx++ {
				k := y*40 + cx
				if y <= LastFLILine {
					f.Screens[y&7][(y>>3)*40+cx] = byte(fg[k]<<4 | bk[k])
				}
				v := 0
				for px := 0; px < 8; px++ {
					if fg[k] != bk[k] && idx[y*w+cx*8+px] == fg[k] {
						v |= 0x80 >> px
					}
				}
				f.Bitmap[(y>>3)*320+cx*8+(y&7)] = byte(v)
			}
		}
		e := blurredError(t320, idx, w, s.SourcePalette)
		if e < bestErr {
			bestErr = e
			best = &frameOut{f, idx, seen, nil}
		}
		target = seen
	}
	if best == nil {
		return &frameOut{}
	}
	return best
}

// convertIfli: two multicolour frames, the second shifted by one hires pixel; colour RAM is shared.
func convertIfli(t320 []float32, s *Settings, m *Matcher, pal *Palette, p Progress) []*Frame {
	rounds := max(1, min(4, s.Passes))
	tA := HalveWidth(t320, 320, 200)
	a := convertMc(tA, s, m, nil, s.FixedBackground, 1, p, 0, 0.25)
	if a.frame == nil {
		return []*Frame{nil}
	}
	cram := a.cram
	b := convertMc(complementTarget(t320, a, pal, true), s, m, cram, -1, 1, p, 0.25, 0.5)
	if b.frame == nil {
		return []*Frame{nil}
	}
	bestErr := ifliError(t320, a, b, pal)
	bestA, bestB := a, b
	for r := 1; r < rounds && !p.Cancelled(); r++ {
		base := 0.5 + 0.5*float64(r-1)/float64(max(1, rounds-1))
		a = convertMc(complementTarget(t320, b, pal, false), s, m, cram, a.frame.Background, 1, p, base, base+0.1)
		if a.frame == nil {
			break
		}
		b = convertMc(complementTarget(t320, a, pal, true), s, m, cram, b.frame.Background, 1, p, base+0.1, base+0.2)
		if b.frame == nil {
			break
		}
		if e := ifliError(t320, a, b, pal); e < bestErr {
			bestErr, bestA, bestB = e, a, b
		}
	}
	return []*Frame{bestA.frame, bestB.frame}
}

func hiresRGB(f *frameOut, pal *Palette, shifted bool) []float32 {
	out := make([]float32, 320*200*3)
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			var c int
			switch {
			case !shifted:
				c = f.idx[y*160+(x>>1)]
			case x == 0:
				c = f.frame.Background
			default:
				c = f.idx[y*160+((x-1)>>1)]
			}
			i := (y*320 + x) * 3
			out[i], out[i+1], out[i+2] = float32(pal.R(c)), float32(pal.G(c)), float32(pal.B(c))
		}
	}
	return out
}

func complementTarget(t320 []float32, known *frameOut, pal *Palette, forShifted bool) []float32 {
	k := hiresRGB(known, pal, !forShifted)
	out := make([]float32, 160*200*3)
	for y := 0; y < 200; y++ {
		for j := 0; j < 160; j++ {
			x0 := 2 * j
			if forShifted {
				x0++
			}
			for c := 0; c < 3; c++ {
				var sum float32
				cnt := 0
				for x := x0; x < x0+2 && x < 320; x++ {
					i := (y*320+x)*3 + c
					sum += clampF(2*t320[i] - k[i])
					cnt++
				}
				out[(y*160+j)*3+c] = sum / float32(cnt)
			}
		}
	}
	return out
}

func ifliError(t320 []float32, a, b *frameOut, pal *Palette) float64 {
	ra, rb := hiresRGB(a, pal, false), hiresRGB(b, pal, true)
	mix := make([]float32, len(ra))
	for i := range mix {
		mix[i] = (ra[i] + rb[i]) * 0.5
	}
	return blurredErrorRGB(t320, mix, 320)
}

// blurredError: error after a light 3×3 blur (rates dithering the way the eye averages it).
func blurredError(target []float32, idx []int, w int, pal *Palette) float64 {
	res := make([]float32, w*200*3)
	for i := 0; i < w*200; i++ {
		res[i*3], res[i*3+1], res[i*3+2] = float32(pal.R(idx[i])), float32(pal.G(idx[i])), float32(pal.B(idx[i]))
	}
	return blurredErrorRGB(target, res, w)
}

func blurredErrorRGB(a, b []float32, w int) float64 {
	ba, bb := blur(a, w), blur(b, w)
	var sum float64
	for i := range ba {
		d := float64(ba[i] - bb[i])
		sum += d * d
	}
	return sum / float64(len(ba))
}

func blur(src []float32, w int) []float32 {
	const h = 200
	out := make([]float32, len(src))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			for c := 0; c < 3; c++ {
				var sum float32
				n := 0
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						nx, ny := x+dx, y+dy
						if nx < 0 || ny < 0 || nx >= w || ny >= h {
							continue
						}
						sum += src[(ny*w+nx)*3+c]
						n++
					}
				}
				out[(y*w+x)*3+c] = sum / float32(n)
			}
		}
	}
	return out
}
