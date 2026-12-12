package fli

import (
	"fmt"
	"math"
)

// UFrame: one NUFLI or MUFLI frame: a hires FLI bitmap (two colours per 8×2 cell) over a layer of sprites.
// Cells: 40 columns × 100 line pairs; six x-expanded sprites ("strips" 1..6) cover columns 3..38 and can change
// colour every line pair (pair p = lines 2p−1 and 2p); MUFLI strips can be multicolour per pair. NUFLI only:
// the FLI bug area has its own hires and multicolour sprite. Sprite holds the sprite layer per pixel.
type UFrame struct {
	NUFLI       bool
	FG, BG      [100 * 40]int
	Bits        [W * H]bool
	Sprite      [W * H]int
	StripColour [7][upairs]int
	Multicolour [7][upairs]bool
	MC1, MC3    int
	BugHires    int
	BugMC1      int
	BugMC2      int
	BugMC3      int
}

const upairs = 101

// lastCellRow: lines 198 and 199 cannot have bad lines; they keep the cells of 196 and 197.
const lastCellRow = 98

func strip(cx int) int {
	if cx >= 3 && cx <= 38 {
		return (cx-3)/6 + 1
	}
	return 0
}

func upair(y int) int        { return (y + 1) >> 1 }
func ucell(y, cx int) int    { return min(y>>1, lastCellRow)*40 + cx }
func greyBugLine(y int) bool { return y >= 2 }

// Colour: palette index the VIC shows at (x, y).
func (f *UFrame) Colour(x, y int) int {
	cx := x >> 3
	if !f.NUFLI && cx < 3 {
		return 0
	}
	i := y*W + x
	k := ucell(y, cx)
	grey := f.NUFLI && cx < 3 && greyBugLine(y)
	fg, bg := f.FG[k], f.BG[k]
	if grey {
		fg, bg = 15, 15
	}
	if f.Bits[i] {
		return fg
	}
	s := f.Sprite[i]
	if f.NUFLI && cx < 3 {
		if s&1 != 0 {
			return f.BugHires
		}
		switch s >> 1 {
		case 1:
			return f.BugMC1
		case 2:
			return f.BugMC2
		case 3:
			return f.BugMC3
		}
		return bg
	}
	st := strip(cx)
	if st == 0 || s == 0 {
		return bg
	}
	p := upair(y)
	if f.Multicolour[st][p] {
		switch s {
		case 1:
			return f.MC1
		case 2:
			return f.StripColour[st][p]
		}
		return f.MC3
	}
	return f.StripColour[st][p]
}

type uout struct {
	frame *UFrame
	idx   []int
}

func convertUnderlay(t320 []float32, s *Settings, m *Matcher, p Progress) (*Result, error) {
	var file []byte
	var frames []*UFrame
	switch s.Mode {
	case NUFLI, MUFLI:
		o := convertUFrame(t320, s, m, s.Mode == NUFLI, p, 0, 1)
		if o == nil {
			return nil, fmt.Errorf("cancelled")
		}
		frames = []*UFrame{o.frame}
		file = BuildUnderlayFile(o.frame).Bytes
	default:
		ab := convertMuifli(t320, s, m, s.SourcePalette, p)
		if ab == nil {
			return nil, fmt.Errorf("cancelled")
		}
		frames = []*UFrame{ab[0].frame, ab[1].frame}
		file = MUIFLIFile(BuildUnderlayFile(ab[0].frame).Bytes, BuildUnderlayFile(ab[1].frame).Bytes)
	}
	pic, err := ReadC64("picture."+s.Mode.RawExtension(), file)
	if err != nil {
		return nil, fmt.Errorf("written %s file cannot be read back: %v", s.Mode, err)
	}
	idx := [][]int{pic.Frame1}
	if pic.Frame2 != nil {
		idx = append(idx, pic.Frame2)
	}
	p.Update("Done", 1)
	return &Result{Mode: s.Mode, RenderBug: true, Target: t320, indices: idx, EditorFile: file, Underlay: frames}, nil
}

func convertUFrame(t320 []float32, s *Settings, m *Matcher, nufli bool, p Progress, p0, p1 float64) *uout {
	target := t320
	var best *uout
	bestErr := math.MaxFloat64
	n := passCount(s, s.Passes)
	for pass := 0; pass < n && !p.Cancelled(); pass++ {
		p.Update(fmt.Sprintf("Selecting colours (pass %d/%d)", pass+1, n), p0+(p1-p0)*float64(pass)/float64(n))
		et := m.ErrorTable(target)
		f := &UFrame{NUFLI: nufli}
		selectColours(f, et)
		p.Update("Dithering", p0+(p1-p0)*(float64(pass)+0.6)/float64(n))
		seen := make([]float32, W*H*3)
		wanted := RunDither(t320, W, H, m, s.SourcePalette, s.ditherSettings(), &Cells{uallowed(f), 8, 1, 8, 8}, seen)
		uencode(f, m.ErrorTable(seen), wanted)
		idx := make([]int, W*H)
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				idx[y*W+x] = f.Colour(x, y)
			}
		}
		e := blurredError(t320, idx, W, s.SourcePalette)
		if e < bestErr {
			bestErr = e
			best = &uout{f, idx}
		}
		target = seen
	}
	return best
}

func ue(et []float32, x, y, c int) float32 { return et[(y*W+x)*16+c] }

// underColours: colours a pixel can get from the sprite layer.
func underColours(f *UFrame, x, y int) []int {
	cx := x >> 3
	if f.NUFLI && cx < 3 {
		return []int{f.BugHires, f.BugMC1, f.BugMC2, f.BugMC3}
	}
	st := strip(cx)
	if st == 0 || (!f.NUFLI && cx < 3) {
		return nil
	}
	p := upair(y)
	if f.Multicolour[st][p] {
		return []int{f.MC1, f.StripColour[st][p], f.MC3}
	}
	return []int{f.StripColour[st][p]}
}

func fixedGrey(f *UFrame, y, cx int) bool { return f.NUFLI && cx < 3 && greyBugLine(y) }

func selectColours(f *UFrame, et []float32) {
	chooseCells(f, et, false)
	for round := 0; round < 3; round++ {
		chooseStrips(f, et)
		if !f.NUFLI {
			chooseMulticolour(f, et)
		} else {
			chooseBugSprites(f, et)
		}
		limitChanges(f, et)
		chooseCells(f, et, true)
	}
}

func chooseCells(f *UFrame, et []float32, withSprites bool) {
	parallel(100*40, func(k int) {
		r, cx := k/40, k%40
		if r > lastCellRow {
			return
		}
		y0, nl := r*2, 2
		if r == lastCellRow {
			nl = 4
		}
		if !f.NUFLI && cx < 3 {
			f.FG[k], f.BG[k] = 0, 0
			return
		}
		if fixedGrey(f, y0, cx) {
			f.FG[k], f.BG[k] = 15, 15
			return
		}
		var under [32]float32
		for ly := 0; ly < nl; ly++ {
			for px := 0; px < 8; px++ {
				u := float32(math.MaxFloat32)
				if withSprites {
					for _, c := range underColours(f, cx*8+px, y0+ly) {
						u = min32(u, ue(et, cx*8+px, y0+ly, c))
					}
				}
				under[ly*8+px] = u
			}
		}
		bestC := float32(math.MaxFloat32)
		ba, bb := 0, 0
		for a := 0; a < 16; a++ {
			for b := a; b < 16; b++ {
				var c float32
				for ly := 0; ly < nl && c < bestC; ly++ {
					for px := 0; px < 8; px++ {
						x, y := cx*8+px, y0+ly
						c += min32(min32(ue(et, x, y, a), ue(et, x, y, b)), under[ly*8+px])
					}
				}
				if c < bestC {
					bestC, ba, bb = c, a, b
				}
			}
		}
		f.FG[k], f.BG[k] = ba, bb
	})
}

func cellError(f *UFrame, et []float32, x, y int) float32 {
	k := ucell(y, x>>3)
	return min32(ue(et, x, y, f.FG[k]), ue(et, x, y, f.BG[k]))
}

func pairLines(p int) []int {
	switch p {
	case 0:
		return []int{0}
	case 100:
		return []int{199}
	}
	return []int{2*p - 1, 2 * p}
}

func chooseStrips(f *UFrame, et []float32) {
	parallel(6*upairs, func(k int) {
		st, p := k/upairs+1, k%upairs
		x0 := 24 + (st-1)*48
		bestC := float32(math.MaxFloat32)
		best := 0
		for c := 0; c < 16; c++ {
			var sum float32
			for _, y := range pairLines(p) {
				for x := x0; x < x0+48; x++ {
					sum += min32(cellError(f, et, x, y), ue(et, x, y, c))
				}
			}
			if sum < bestC {
				bestC, best = sum, c
			}
		}
		f.StripColour[st][p] = best
		f.Multicolour[st][p] = false
	})
}

func mcUnitCost(f *UFrame, et []float32, x, y, colour int) float32 {
	u := float32(math.MaxFloat32)
	for _, v := range []int{-1, f.MC1, colour, f.MC3} {
		var c float32
		for i := 0; i < 4; i++ {
			ce := cellError(f, et, x+i, y)
			if v < 0 {
				c += ce
			} else {
				c += min32(ue(et, x+i, y, f.FG[ucell(y, (x+i)>>3)]), ue(et, x+i, y, v))
			}
		}
		u = min32(u, c)
	}
	return u
}

func stripCost(f *UFrame, et []float32, st, p int, mc bool, colour int) float32 {
	x0 := 24 + (st-1)*48
	var sum float32
	for _, y := range pairLines(p) {
		if !mc {
			for x := x0; x < x0+48; x++ {
				sum += min32(cellError(f, et, x, y), ue(et, x, y, colour))
			}
			continue
		}
		for x := x0; x < x0+48; x += 4 {
			sum += mcUnitCost(f, et, x, y, colour)
		}
	}
	return sum
}

// limitChanges: where the displayer has no time for all colour changes of a line pair, the changes that help
// least keep the setting of the pair before.
func limitChanges(f *UFrame, et []float32) {
	for p := 1; p < upairs; p++ {
		for !Fits(f, p) {
			bestSt := -1
			bestLoss := float32(math.MaxFloat32)
			for st := 1; st <= 6; st++ {
				mcNow, mcBefore := f.Multicolour[st][p], f.Multicolour[st][p-1]
				now, before := f.StripColour[st][p], f.StripColour[st][p-1]
				if now == before && mcNow == mcBefore {
					continue
				}
				loss := stripCost(f, et, st, p, mcBefore, before) - stripCost(f, et, st, p, mcNow, now)
				if loss < bestLoss {
					bestLoss, bestSt = loss, st
				}
			}
			if bestSt < 0 {
				panic(fmt.Sprintf("line pair %d does not fit the displayer", p))
			}
			f.StripColour[bestSt][p] = f.StripColour[bestSt][p-1]
			f.Multicolour[bestSt][p] = f.Multicolour[bestSt][p-1]
		}
	}
}

func chooseMulticolour(f *UFrame, et []float32) {
	cur := make([]float32, W*H)
	for y := 0; y < H; y++ {
		for x := 24; x < 312; x++ {
			st := strip(x >> 3)
			cur[y*W+x] = min32(cellError(f, et, x, y), ue(et, x, y, f.StripColour[st][upair(y)]))
		}
	}
	bestGain := 0.0
	b1, b3 := 0, 0
	rows := make([]float64, H)
	for a := 0; a < 16; a++ {
		for b := a + 1; b < 16; b++ {
			parallel(H, func(y int) {
				g := 0.0
				for x := 24; x < 312; x++ {
					v := cur[y*W+x] - min32(ue(et, x, y, a), ue(et, x, y, b))
					if v < 0 {
						v = 0
					}
					g += float64(v)
				}
				rows[y] = g
			})
			if gain := kahanSum(rows); gain > bestGain {
				bestGain, b1, b3 = gain, a, b
			}
		}
	}
	f.MC1, f.MC3 = b1, b3
	parallel(6*upairs, func(k int) {
		st, p := k/upairs+1, k%upairs
		x0 := 24 + (st-1)*48
		var hires float32
		for _, y := range pairLines(p) {
			for x := x0; x < x0+48; x++ {
				hires += cur[y*W+x]
			}
		}
		bestC := float32(math.MaxFloat32)
		best := 0
		for c := 0; c < 16; c++ {
			var sum float32
			for _, y := range pairLines(p) {
				for x := x0; x < x0+48; x += 4 {
					sum += mcUnitCost(f, et, x, y, c)
				}
			}
			if sum < bestC {
				bestC, best = sum, c
			}
		}
		if bestC < hires*0.97 {
			f.Multicolour[st][p] = true
			f.StripColour[st][p] = best
		}
	})
}

func chooseBugSprites(f *UFrame, et []float32) {
	var chosen [4]int
	cur := make([]float32, 24*H)
	for y := 0; y < H; y++ {
		for x := 0; x < 24; x++ {
			if fixedGrey(f, y, x>>3) {
				cur[y*24+x] = ue(et, x, y, 15)
			} else {
				cur[y*24+x] = cellError(f, et, x, y)
			}
		}
	}
	for n := 0; n < 4; n++ {
		bestGain := -1.0
		best := 0
		for c := 0; c < 16; c++ {
			g := 0.0
			for y := 0; y < H; y++ {
				for x := 0; x < 24; x++ {
					v := cur[y*24+x] - ue(et, x, y, c)
					if v < 0 {
						v = 0
					}
					g += float64(v)
				}
			}
			if g > bestGain {
				bestGain, best = g, c
			}
		}
		chosen[n] = best
		for y := 0; y < H; y++ {
			for x := 0; x < 24; x++ {
				cur[y*24+x] = min32(cur[y*24+x], ue(et, x, y, best))
			}
		}
	}
	f.BugHires, f.BugMC1, f.BugMC2, f.BugMC3 = chosen[0], chosen[1], chosen[2], chosen[3]
}

// uallowed: colours each pixel may get from the ditherer: its cell's two and its line's sprite colours.
func uallowed(f *UFrame) [][]int {
	a := make([][]int, H*40)
	for y := 0; y < H; y++ {
		for cx := 0; cx < 40; cx++ {
			var set []int
			add := func(c int) {
				for _, v := range set {
					if v == c {
						return
					}
				}
				set = append(set, c)
			}
			if !f.NUFLI && cx < 3 {
				add(0)
			} else {
				k := ucell(y, cx)
				grey := fixedGrey(f, y, cx)
				if grey {
					add(15)
					add(15)
				} else {
					add(f.FG[k])
					add(f.BG[k])
				}
				for _, c := range underColours(f, cx*8, y) {
					add(c)
				}
			}
			a[y*40+cx] = set
		}
	}
	return a
}

// uencode: sprite layer and bitmap bits that show the dithered picture as well as possible.
func uencode(f *UFrame, es []float32, wanted []int) {
	parallel(upairs, func(p int) {
		lines := pairLines(p)
		for x := 0; x < W; {
			cx := x >> 3
			if !f.NUFLI && cx < 3 {
				x += 8
				continue
			}
			if f.NUFLI && cx < 3 {
				bugUnit(f, es, lines, x)
				x += 2
				continue
			}
			st := strip(cx)
			if st == 0 {
				x += 8
				continue
			}
			mc := f.Multicolour[st][p]
			unit, values := 2, []int{0, 1}
			if mc {
				unit, values = 4, []int{0, 1, 2, 3}
			}
			bestV := 0
			bestC := float32(math.MaxFloat32)
			for _, v := range values {
				var c float32
				for _, y := range lines {
					for i := 0; i < unit; i++ {
						c += pixelCost(f, es, x+i, y, v)
					}
				}
				if c < bestC {
					bestC, bestV = c, v
				}
			}
			for _, y := range lines {
				for i := 0; i < unit; i++ {
					f.Sprite[y*W+x+i] = bestV
				}
			}
			x += unit
		}
	})
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			i := y*W + x
			f.Bits[i] = false
			under := f.Colour(x, y)
			cx := x >> 3
			if !f.NUFLI && cx < 3 {
				continue
			}
			fgc := f.FG[ucell(y, cx)]
			if fixedGrey(f, y, cx) {
				fgc = 15
			}
			f.Bits[i] = es[i*16+fgc] < es[i*16+under]
		}
	}
}

func pixelCost(f *UFrame, es []float32, x, y, v int) float32 {
	i := y*W + x
	old, oldBit := f.Sprite[i], f.Bits[i]
	f.Sprite[i], f.Bits[i] = v, false
	under := f.Colour(x, y)
	f.Sprite[i], f.Bits[i] = old, oldBit
	cx := x >> 3
	fgc := f.FG[ucell(y, cx)]
	if fixedGrey(f, y, cx) {
		fgc = 15
	}
	return min32(es[i*16+fgc], es[i*16+under])
}

func bugUnit(f *UFrame, es []float32, lines []int, x int) {
	bestC := float32(math.MaxFloat32)
	bestV := 0
	for v := 0; v < 16; v++ {
		mc := v >> 2
		var c float32
		for _, y := range lines {
			for i := 0; i < 2; i++ {
				c += pixelCost(f, es, x+i, y, (v>>i&1)|(mc<<1))
			}
		}
		if c < bestC {
			bestC, bestV = c, v
		}
	}
	for _, y := range lines {
		for i := 0; i < 2; i++ {
			f.Sprite[y*W+x+i] = (bestV >> i & 1) | ((bestV >> 2) << 1)
		}
	}
}

func convertMuifli(t320 []float32, s *Settings, m *Matcher, pal *Palette, p Progress) []*uout {
	rounds := max(1, min(4, s.Passes))
	a := convertUFrame(t320, s, m, false, p, 0, 0.25)
	if a == nil {
		return nil
	}
	b := convertUFrame(ucomplement(t320, a, pal), s, m, false, p, 0.25, 0.5)
	if b == nil {
		return nil
	}
	bestErr := mixError(t320, a, b, pal)
	bestA, bestB := a, b
	for r := 1; r < rounds && !p.Cancelled(); r++ {
		base := 0.5 + 0.5*float64(r-1)/float64(max(1, rounds-1))
		a = convertUFrame(ucomplement(t320, b, pal), s, m, false, p, base, base+0.1)
		if a == nil {
			break
		}
		b = convertUFrame(ucomplement(t320, a, pal), s, m, false, p, base+0.1, base+0.2)
		if b == nil {
			break
		}
		if e := mixError(t320, a, b, pal); e < bestErr {
			bestErr, bestA, bestB = e, a, b
		}
	}
	return []*uout{bestA, bestB}
}

func ucomplement(t []float32, known *uout, pal *Palette) []float32 {
	out := make([]float32, len(t))
	for i := 0; i < W*H; i++ {
		c := known.idx[i]
		out[i*3] = clampF(2*t[i*3] - float32(pal.R(c)))
		out[i*3+1] = clampF(2*t[i*3+1] - float32(pal.G(c)))
		out[i*3+2] = clampF(2*t[i*3+2] - float32(pal.B(c)))
	}
	return out
}

func mixError(t []float32, a, b *uout, pal *Palette) float64 {
	mix := make([]float32, len(t))
	for i := 0; i < W*H; i++ {
		ca, cb := a.idx[i], b.idx[i]
		mix[i*3] = float32(pal.R(ca)+pal.R(cb)) * 0.5
		mix[i*3+1] = float32(pal.G(ca)+pal.G(cb)) * 0.5
		mix[i*3+2] = float32(pal.B(ca)+pal.B(cb)) * 0.5
	}
	return blurredErrorRGB(t, mix, W)
}
