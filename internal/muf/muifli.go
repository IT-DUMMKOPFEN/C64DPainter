package muf

import "math"

// lumaAt: m->luma[c]. The original reads luma[-1] (before the array) in the deflicker step when a block has no
// sprite; with glibc that is the heap size field of the allocation, a tiny positive denormal.
func (m *ctx) lumaAt(c int) float64 {
	if c < 0 || c > 15 {
		return 144 * math.SmallestNonzeroFloat64
	}
	return m.luma[c]
}

func (m *ctx) compare(x, y, c1, c2 int) int {
	if c1 < 0 || c2 < 0 {
		return 65535 * 256
	}
	if x >= fliW && m.allowedMix[c1][c2] == -1 {
		return 65535 * 256
	}
	if y >= yres {
		return m.beyondLUT((y*xres+x-xres*yres)*256 + c1*16 + c2)
	}
	return int(m.iDiffLUT[(y*xres+x)*256+c1*16+c2])
}

// beyondLUT: the original reads line 200 (one past the end of i_diff_lut) when it chooses the sprite colours of
// the last line pair. What it gets are the next fields of its MufflonContext: last_errors (always 0 here),
// 4 bytes of padding, nine pointers, allowed_mix_map and used_colors (layout of a 64-bit build, checked against
// the original). Only used_colors can be reached (x >= 24).
func (m *ctx) beyondLUT(k int) int {
	const lastErrors, pointers, mixMap = 8 * yres * 3, 1 + 9*2, 16 * 16
	switch {
	case k < lastErrors:
		return 0
	case k < lastErrors+pointers:
		return 0
	case k < lastErrors+pointers+mixMap:
		k -= lastErrors + pointers
		return m.allowedMix[k/16][k%16]
	}
	k -= lastErrors + pointers + mixMap
	if k >= 200*40*16 {
		return 0
	}
	return m.usedColors[k/640][k/16%40][k%16]
}

func (m *ctx) evalFlick(f1, f2, ink1, ink2, paper1, paper2, sprite1, sprite2 int) int {
	lum := func(c int) int {
		if c >= 0 {
			return int(m.luma[c])
		}
		return 0
	}
	pair := func(f int) (int, int) {
		switch f {
		case combII:
			return lum(ink1), lum(ink2)
		case combIP:
			return lum(ink1), lum(paper2)
		case combPI:
			return lum(paper1), lum(ink2)
		case combPP:
			return lum(paper1), lum(paper2)
		case combPS:
			return lum(paper1), lum(sprite2)
		case combSP:
			return lum(sprite1), lum(paper2)
		case combSS:
			return lum(sprite1), lum(sprite2)
		case combIS:
			return lum(ink1), lum(sprite2)
		case combSI:
			return lum(sprite1), lum(ink2)
		}
		return 0, 0
	}
	l11, l12 := pair(f1)
	l21, l22 := pair(f2)
	return iabs(l11-l22) + iabs(l12-l21)
}

func (m *ctx) calcFlick(c1, c2, c3, c4 int) float64 {
	l1 := int((m.luma[c1] + m.luma[c3]) / 2)
	l2 := int((m.luma[c2] + m.luma[c4]) / 2)
	return float64(iabs(l1 - l2))
}

func (m *ctx) interlaceBestCombination(x, y, ink1, ink2, paper1, paper2, sprite1, sprite2 int) (int, int, int) {
	bestFlick := int64(-1)
	best := int64(-1)
	var f1, f2 int
	for comb := 0; comb < len(combinationsMuifli); comb += 2 {
		var diff int64
		for xx := 0; xx < 2; xx++ {
			var a, b int
			switch combinationsMuifli[comb+xx] {
			case combII:
				a, b = ink1, ink2
			case combPP:
				a, b = paper1, paper2
			case combSS:
				a, b = sprite1, sprite2
			case combIP:
				a, b = ink1, paper2
			case combPI:
				a, b = paper1, ink2
			case combIS:
				a, b = ink1, sprite2
			case combSI:
				a, b = sprite1, ink2
			case combPS:
				a, b = paper1, sprite2
			case combSP:
				a, b = sprite1, paper2
			}
			diff += int64(m.compare(x+xx, y, a, b))
		}
		if diff < best || best < 0 {
			best = diff
			f1, f2 = combinationsMuifli[comb], combinationsMuifli[comb+1]
		}
		if diff == best {
			fl := int64(m.evalFlick(combinationsMuifli[comb], combinationsMuifli[comb+1], ink1, ink2, paper1, paper2, sprite1, sprite2))
			if fl < bestFlick || bestFlick < 0 {
				bestFlick = fl
				f1, f2 = combinationsMuifli[comb], combinationsMuifli[comb+1]
			}
		}
	}
	return int(int32(best)), f1, f2
}

func (m *ctx) interlaceFindUsedColors() {
	m.iDiffLUT = make([]int32, xres*yres*256)
	for y := 0; y < yres; y++ {
		if y&15 == 0 {
			m.status(y * 5 / yres)
		}
		for x := 0; x < xres; x++ {
			best := -1
			besta, bestb := 0, 0
			for a := 0; a < 16; a++ {
				for b := 0; b < 16; b++ {
					diff := m.compareCols(x, y,
						toByte((m.dest[a][0]+m.dest[b][0])/2),
						toByte((m.dest[a][1]+m.dest[b][1])/2),
						toByte((m.dest[a][2]+m.dest[b][2])/2))
					m.iDiffLUT[(y*xres+x)*256+a*16+b] = int32(diff * diff * diff)
					if (diff < best || best < 0) && m.allowedMix[a][b] >= 0 {
						best = diff
						besta, bestb = a, b
					}
				}
			}
			m.usedColors[y/2][x/8][besta]++
			m.usedColors[y/2][x/8][bestb]++
		}
	}
}

func (m *ctx) convertMuifli() {
	m.result = [64000]byte{}
	m.slSizeX = xres - 8
	m.interlaceFindUsedColors()
	if m.o.Bruteforce {
		m.findSpriteColorsBruteforce()
	} else {
		m.findSpriteColors()
	}
	if m.cancelled {
		return
	}
	m.findHiresColors()
	if m.cancelled {
		return
	}
	m.interlaceRender()
	m.makeFlickResultMap()
	m.interlaceFindFreeRegisterSwitches()
	r := &m.result
	for f := 0; f < 2; f++ {
		o := f * 0x8000
		for i, a := range []int{0x02f8, 0x06f8, 0x0af8, 0x0ef8, 0x22f8, 0x26f8, 0x2af8, 0x2ef8, 0x32f8, 0x36f8, 0x3af8, 0x3ef8} {
			copy(r[a+o:a+o+8], muifliSpritePointers[i*8:i*8+8])
		}
		for i := 0; i < 0x40; i++ {
			r[0x5500+o+i] = 0xff
			r[0x1e40+o+i] = 0xff
		}
		for y := 0; y <= yres/2; y++ {
			r[0x0300+y+o] = m.spriteColTab[f][y*6+0]
			r[0x0380+y+o] = m.spriteColTab[f][y*6+1]
			r[0x0700+y+o] = m.spriteColTab[f][y*6+2]
			r[0x0780+y+o] = m.spriteColTab[f][y*6+3]
			r[0x0b00+y+o] = m.spriteColTab[f][y*6+4]
			r[0x0b80+y+o] = m.spriteColTab[f][y*6+5]
		}
		copy(r[0x3f00+o:], m.hiresBitmap[f][:0x1400])
		copy(r[0x1300+o:], m.hiresBitmap[f][0x1400:0x1400+0x0b40])
		for y := 0; y < yres/2; y++ {
			copy(r[muifliScram[y]+o:muifliScram[y]+o+0x28], m.colormap[f][y*columns:y*columns+0x28])
		}
		row := 5
		for y := 0; y < yres; y++ {
			for x := 0; x < (m.slSizeX-fliW)/8/2; x++ {
				srow := (row + x%3) & 0x3f
				var a int
				if x >= 5*3 && y < 128 {
					a = 0x5300 + (((y/2)&7)^7)*0x40 + srow + o
				} else {
					a = muifliSpram[y/2] + srow + x/3*0x40 + o
				}
				r[a] = m.spriteBitmap[f][y*3*6+x]
			}
			if y&1 == 0 {
				row += 3
			}
			if row > 0x3f {
				row &= 0x3f
			} else if row == 0x3f {
				row = 0
			}
		}
		copy(r[0x1ef8+o:0x1ef8+o+8], spriteConf)
	}
	r[0x7fff] = 0xf
	copy(r[0x0f00:], muifliDisplayer1[:0x300])
	copy(r[0x8f00:], muifliDisplayer2[:0x300])
	copy(r[0x4fe0-0x2100:], m.switchY[0][:])
	copy(r[0x4fe8-0x2100:], m.switchX[0][:])
	copy(r[0xcfe0-0x2100:], m.switchY[1][:])
	copy(r[0xcfe8-0x2100:], m.switchX[1][:])
	copy(r[0x5600:0x5600+0x2a00], r[0xac00:0xac00+0x2a00])
	for _, a := range []int{0x10f1, 0x10f7, 0x10f8, 0x10f9, 0x10fa, 0x10fb, 0x10fc, 0x10fd, 0x10fe, 0x10ff} {
		r[a] = byte(m.o.BugCol)
	}
}

func (m *ctx) interlaceFindFreeRegisterSwitches() {
	offsets := []byte{0x06, 0x0b, 0x10, 0x15, 0x1a}
	for f := 0; f < 2; f++ {
		last := -1
		pos := 0
		for b := 0; b < 5; b++ {
			for y := 0x3d; y <= 0x52; y++ {
				t := int(m.spriteColTab[f][y*6+b])
				if last == t && y > 0x3d && pos < 7 {
					m.switchY[f][pos] = byte(y)
					m.switchX[f][pos] = offsets[b]
					pos++
				}
				last = t
			}
		}
	}
}

func (m *ctx) makeFlickResultMap() {
	var col1, col2, col3, col4 int
	var sb1, sb2 byte
	for y := 0; y < yres; y++ {
		for x := 0; x < xres/8; x++ {
			ink1 := int(m.colormap[0][y/2*xres/8+x] >> 4)
			ink2 := int(m.colormap[1][y/2*xres/8+x] >> 4)
			paper1 := int(m.colormap[0][y/2*xres/8+x] & 0xf)
			paper2 := int(m.colormap[1][y/2*xres/8+x] & 0xf)
			sprite1, sprite2 := -1, -1
			if x >= fliW/8 && x < m.slSizeX/8 {
				sprite1 = int(m.spriteColTab[0][((y+1)/2)*6+(x-3)/6])
				sprite2 = int(m.spriteColTab[1][((y+1)/2)*6+(x-3)/6])
			}
			b1 := m.hiresBitmap[0][y/8*0x140+x*8+(y&7)]
			b2 := m.hiresBitmap[1][y/8*0x140+x*8+(y&7)]
			if x >= fliW/8 && x < m.slSizeX/8 {
				sb1 = m.spriteBitmap[0][y*3*6+(x-3)/2]
				sb2 = m.spriteBitmap[1][y*3*6+(x-3)/2]
				if x&1 == 1 {
					sb1 >>= 4
					sb2 >>= 4
				} else {
					sb1 &= 0xf
					sb2 &= 0xf
				}
			}
			pick := func(b, sb byte, in, sp, pa int) int {
				switch {
				case b&1 == 1:
					return in
				case sb&1 == 1:
					return sp
				}
				return pa
			}
			for shift := 0; shift < 8; shift++ {
				p := (y*xres + x*8 + 7 - shift) * 3
				if shift&1 == 0 {
					col1 = pick(b1, sb1, ink1, sprite1, paper1)
					col2 = pick(b2, sb2, ink2, sprite2, paper2)
					for c := 0; c < 3; c++ {
						m.resultMap[p+c] = toByte((m.destAt(col1, c) + m.destAt(col2, c)) / 2)
					}
				} else {
					col3 = pick(b1, sb1, ink1, sprite1, paper1)
					col4 = pick(b2, sb2, ink2, sprite2, paper2)
					for c := 0; c < 3; c++ {
						m.resultMap[p+c] = toByte((m.destAt(col3, c) + m.destAt(col4, c)) / 2)
					}
					fl := toByte(m.calcFlickSafe(col1, col2, col3, col4))
					for c := 0; c < 3; c++ {
						// like the original, the left pixel of a pair is the pixel before it (for x = 0 the
						// last pixel of the line above; before the picture for the first line)
						if p-3+c >= 0 {
							m.flickMap[p-3+c] = fl
						}
						m.flickMap[p+c] = fl
					}
					sb1 >>= 1
					sb2 >>= 1
				}
				b1 >>= 1
				b2 >>= 1
			}
		}
	}
}

func (m *ctx) destAt(c, ch int) float64 {
	if c < 0 || c > 15 {
		c = 0
	}
	return m.dest[c][ch]
}

func (m *ctx) calcFlickSafe(c1, c2, c3, c4 int) float64 {
	fix := func(c int) int {
		if c < 0 || c > 15 {
			return 0
		}
		return c
	}
	return m.calcFlick(fix(c1), fix(c2), fix(c3), fix(c4))
}

func (m *ctx) resortCombinations(x, y int, f1, f2 *int, ink1, ink2, paper1, paper2, sprite1, sprite2 int) {
	L := m.lumaAt
	defl := 0
	is := func(a, b int, pairs ...int) bool {
		for i := 0; i < len(pairs); i += 2 {
			if a == pairs[i] && b == pairs[i+1] {
				return true
			}
		}
		return false
	}
	in := func(v int, set ...int) bool {
		for _, s := range set {
			if v == s {
				return true
			}
		}
		return false
	}
	if ink1 == ink2 && sprite1 == sprite2 {
		dith := y & 1
		if L(sprite1) > L(ink1) {
			dith ^= 1
		}
		if *f1 == combSI || *f1 == combIS {
			if dith == 0 {
				if in(*f2, combIS, combSI, combII, combSS, combIP) {
					*f1 = combSI
				}
			} else if in(*f2, combIS, combSI, combII, combSS, combPI) {
				*f1 = combIS
			}
		}
	}
	if ink1 == ink2 && paper1 == paper2 {
		dith := y & 1
		if L(paper1) > L(ink1) {
			dith ^= 1
		}
		if *f1 == combPI || *f1 == combIP {
			if dith == 0 {
				if in(*f2, combIP, combPI, combII, combPP, combIS) {
					*f1 = combPI
				}
			} else if in(*f2, combIP, combPI, combII, combPP, combSI) {
				*f1 = combIP
			}
		}
	}
	if ink1 == ink2 && sprite1 == sprite2 {
		dith := y & 1
		if L(sprite1) > L(ink1) {
			dith ^= 1
		}
		if *f2 == combSI || *f2 == combIS {
			if dith == 0 {
				if in(*f1, combIS, combSI, combII, combSS, combPI) {
					*f2 = combIS
				}
			} else if in(*f1, combIS, combSI, combII, combSS, combIP) {
				*f2 = combSI
			}
		}
	}
	if ink1 == ink2 && paper1 == paper2 {
		dith := y & 1
		if L(paper1) > L(ink1) {
			dith ^= 1
		}
		if *f2 == combPI || *f2 == combIP {
			if dith == 0 {
				if in(*f1, combIP, combPI, combII, combPP, combSI) {
					*f2 = combIP
				}
			} else if in(*f1, combIP, combPI, combII, combPP, combIS) {
				*f2 = combPI
			}
		}
	}
	if ink1 == ink2 && paper1 == paper2 {
		if *f1 == combPI && *f2 == combII {
			if L(paper1) > L(ink1) {
				*f1, *f2 = combIP, combII
			}
			return
		}
		if *f1 == combIP && *f2 == combII {
			if L(ink1) > L(paper1) {
				*f1, *f2 = combPI, combII
			}
			return
		}
		if *f1 == combII && *f2 == combIP {
			if L(paper1) > L(ink1) {
				*f1, *f2 = combII, combPI
			}
			return
		}
		if *f1 == combII && *f2 == combPI {
			if L(ink1) > L(paper1) {
				*f1, *f2 = combII, combIP
			}
			return
		}
	}
	if ink1 == ink2 && paper1 == paper2 {
		if *f1 == combPI && *f2 == combPP {
			if L(paper1) > L(ink1) {
				*f1, *f2 = combIP, combPP
			}
			return
		}
		if *f1 == combIP && *f2 == combPP {
			if L(ink1) > L(paper1) {
				*f1, *f2 = combPI, combPP
			}
			return
		}
		if *f1 == combPP && *f2 == combIP {
			if L(paper1) > L(ink1) {
				*f1, *f2 = combPP, combPI
			}
			return
		}
		if *f1 == combPP && *f2 == combPI {
			if L(ink1) > L(paper1) {
				*f1, *f2 = combPP, combIP
			}
			return
		}
	}
	if ink1 == ink2 && sprite1 == sprite2 {
		if *f1 == combSI && *f2 == combII {
			if L(sprite1) > L(ink1) {
				*f1, *f2 = combIS, combII
			}
			return
		}
		if *f1 == combIS && *f2 == combII {
			if L(ink1) > L(sprite1) {
				*f1, *f2 = combSI, combII
			}
			return
		}
		if *f1 == combII && *f2 == combIS {
			if L(sprite1) > L(ink1) {
				*f1, *f2 = combII, combSI
			}
			return
		}
		if *f1 == combII && *f2 == combSI {
			if L(ink1) > L(sprite1) {
				*f1, *f2 = combII, combIS
			}
			return
		}
	}
	if ink1 == ink2 && sprite1 == sprite2 {
		if *f1 == combSI && *f2 == combSS {
			if L(sprite1) > L(ink1) {
				*f1, *f2 = combIS, combSS
			}
			return
		}
		if *f1 == combIS && *f2 == combSS {
			if L(ink1) > L(sprite1) {
				*f1, *f2 = combSI, combSS
			}
			return
		}
		if *f1 == combSS && *f2 == combIS {
			if L(sprite1) > L(ink1) {
				*f1, *f2 = combSS, combSI
			}
			return
		}
		if *f1 == combSS && *f2 == combSI {
			if L(ink1) > L(sprite1) {
				*f1, *f2 = combSS, combIS
			}
			return
		}
	}
	if is(*f1, *f2, combPP, combPP, combII, combII, combPP, combII, combII, combPP) && ink1 == paper2 && paper1 == ink2 {
		dith := y & 1
		if L(paper1) > L(ink1) {
			dith ^= 1
		}
		if dith == 0 {
			*f1, *f2 = combPP, combII
		} else {
			*f1, *f2 = combII, combPP
		}
		return
	}
	if is(*f1, *f2, combSS, combSS, combII, combII, combSS, combII, combII, combSS) && ink1 == sprite2 && sprite1 == ink2 {
		dith := y & 1
		if L(sprite1) > L(ink1) {
			dith ^= 1
		}
		if dith == 0 {
			*f1, *f2 = combSS, combII
		} else {
			*f1, *f2 = combII, combSS
		}
		return
	}
	if is(*f1, *f2, combPP, combPP, combPP, combSS, combSS, combPP, combSS, combSS) && paper1 == sprite2 && paper2 == sprite1 {
		dith := y & 1
		if L(paper1) > L(sprite1) {
			dith ^= 1
		}
		dith ^= (x >> 1) & 1
		if dith == 0 {
			*f1, *f2 = combPP, combPP
		} else {
			*f1, *f2 = combSS, combSS
		}
		return
	}
	if is(*f1, *f2, combSP, combPS, combPS, combSP, combPS, combPS, combSP, combSP) && paper1 == paper2 && sprite1 == sprite2 {
		dith := y & 1
		if L(paper1) > L(sprite1) {
			dith ^= 1
		}
		dith ^= (x >> 1) & 1
		if dith == 0 {
			*f1, *f2 = combPS, combPS
		} else {
			*f1, *f2 = combSP, combSP
		}
		return
	}
	cross := func(cond bool, a, b int, lumCmp bool, useLum bool) bool {
		if !cond || !is(*f1, *f2, a, b, b, a, b, b, a, a) {
			return false
		}
		dith := (y << defl) & 1
		dith ^= (x >> 1) & 1
		if useLum && lumCmp {
			dith ^= 1
		}
		if dith == 0 {
			*f1, *f2 = a, b
		} else {
			*f1, *f2 = b, a
		}
		return true
	}
	if cross(ink1 == paper2 && paper1 == sprite2, combIS, combPP, L(ink1) > L(paper1), true) {
		return
	}
	if cross(ink1 == paper2 && sprite1 == ink2, combII, combSP, L(ink1) > L(sprite1), true) {
		return
	}
	if cross(ink1 == paper2 && sprite1 == sprite2, combIS, combSP, L(ink1) > L(sprite1), true) {
		return
	}
	if cross(ink1 == sprite2 && paper1 == paper2, combIP, combPS, L(ink1) > L(paper1), true) {
		return
	}
	if cross(ink1 == sprite2 && paper1 == ink2, combII, combPS, false, false) {
		return
	}
	if cross(ink1 == sprite2 && sprite1 == paper2, combIP, combSS, L(ink1) > L(sprite1), true) {
		return
	}
	if cross(ink1 == ink2 && paper1 == sprite2, combIS, combPI, L(ink1) > L(paper1), true) {
		return
	}
	if cross(ink1 == ink2 && sprite1 == paper2, combIP, combSI, L(ink1) > L(sprite1), true) {
		return
	}
	if ink1 == ink2 && sprite1 == sprite2 && (ink1 == 0 || sprite1 == 0) {
		dith := y & 1
		dith ^= (x >> 1) & 1
		if L(sprite1) > L(ink1) {
			dith ^= 1
		}
		if is(*f1, *f2, combSI, combIS, combSI, combSI, combIS, combIS, combIS, combSI) {
			if dith == 0 {
				*f1, *f2 = combSI, combSI
			} else {
				*f1, *f2 = combIS, combIS
			}
			return
		}
	}
	if ink1 == ink2 && paper1 == paper2 && (ink1 == 0 || paper1 == 0) {
		dith := y & 1
		dith ^= (x >> 1) & 1
		if L(paper1) > L(ink1) {
			dith ^= 1
		}
		if is(*f1, *f2, combPI, combIP, combPI, combPI, combIP, combIP, combIP, combPI) {
			if dith == 0 {
				*f1, *f2 = combPI, combPI
			} else {
				*f1, *f2 = combIP, combIP
			}
			return
		}
	}
}

func render1x1(h1, h2, s1, s2 *byte, f int) {
	switch f {
	case combIP:
		*h1 |= 1
	case combPI:
		*h2 |= 1
	case combII:
		*h1 |= 1
		*h2 |= 1
	case combIS:
		*h1 |= 1
		*s2 |= 1
	case combSI:
		*h2 |= 1
		*s1 |= 1
	case combPS:
		*s2 |= 1
	case combSP:
		*s1 |= 1
	case combSS:
		*s1 |= 1
		*s2 |= 1
	}
}

func (m *ctx) interlaceRender() {
	for y := 0; y < yres; y++ {
		var s1, s2 byte
		for bx := 0; bx < xres; bx += 8 {
			ink1 := m.inks[0][y/2*xres/8+bx/8]
			ink2 := m.inks[1][y/2*xres/8+bx/8]
			paper1 := m.papers[0][y/2*xres/8+bx/8]
			paper2 := m.papers[1][y/2*xres/8+bx/8]
			sprite1, sprite2 := -1, -1
			if bx >= fliW && bx < m.slSizeX {
				sprite1 = m.sprites[0][((y+1)/2)*6+(bx-fliW)/48]
				sprite2 = m.sprites[1][((y+1)/2)*6+(bx-fliW)/48]
			}
			var h1, h2 byte
			if (bx-fliW)&0xf == 0 {
				s1, s2 = 0, 0
			}
			for x := bx; x < bx+8; x += 2 {
				_, f1, f2 := m.interlaceBestCombination(x, y, ink1, ink2, paper1, paper2, sprite1, sprite2)
				if m.o.Deflicker {
					m.resortCombinations(x, y, &f1, &f2, ink1, ink2, paper1, paper2, sprite1, sprite2)
				}
				s1 <<= 1
				s2 <<= 1
				h1 <<= 1
				h2 <<= 1
				render1x1(&h1, &h2, &s1, &s2, f1)
				h1 <<= 1
				h2 <<= 1
				render1x1(&h1, &h2, &s1, &s2, f2)
			}
			if bx >= fliW && bx < m.slSizeX && (bx-fliW)&0x8 != 0 {
				m.spriteBitmap[0][y*3*6+(bx-fliW)/16] = s1
				m.spriteBitmap[1][y*3*6+(bx-fliW)/16] = s2
			}
			m.hiresBitmap[0][y/8*0x140+bx+(y&7)] = h1
			m.hiresBitmap[1][y/8*0x140+bx+(y&7)] = h2
		}
	}
}

func (m *ctx) blockDiff(bx, by, ink1, ink2, paper1, paper2 int, sprite1, sprite2 []int, best int) int {
	d := 0
	for x := bx; x < bx+8; x += 2 {
		v, _, _ := m.interlaceBestCombination(x, by, ink1, ink2, paper1, paper2, sprite1[0], sprite2[0])
		d += v
		if best >= 0 && d > best {
			return d
		}
		v, _, _ = m.interlaceBestCombination(x, by+1, ink1, ink2, paper1, paper2, sprite1[1], sprite2[1])
		d += v
		if best >= 0 && d > best {
			return d
		}
	}
	return d
}

func (m *ctx) findHiresColors() {
	sprite1 := make([]int, 2)
	sprite2 := make([]int, 2)
	for y := 0; y < yres; y += 2 {
		m.status(50 + 50*y/yres)
		if m.cancelled {
			return
		}
		for bx := 0; bx < xres; bx += 8 {
			paper1, paper2, ink1, ink2 := -1, -1, -1, -1
			best := -1
			if bx >= fliW && bx < m.slSizeX {
				sprite1[0] = m.sprites[0][((1+y)/2)*6+(bx-fliW)/48]
				sprite1[1] = m.sprites[0][((2+y)/2)*6+(bx-fliW)/48]
				sprite2[0] = m.sprites[1][((1+y)/2)*6+(bx-fliW)/48]
				sprite2[1] = m.sprites[1][((2+y)/2)*6+(bx-fliW)/48]
			} else {
				sprite1[0], sprite1[1], sprite2[0], sprite2[1] = -1, -1, -1, -1
			}
			limit := 15
			if bx < fliW {
				limit = 1
			}
			used := m.usedColors[y/2][bx/8]
			for icc1 := limit; icc1 >= -1; icc1-- {
				ic1 := icc1
				for icc2 := m.secondInk; icc2 >= -1; icc2-- {
					ic2 := icc2
					if m.secondInk == -1 {
						ic2 = ic1
					}
					for pcc1 := limit; pcc1 >= -1; pcc1-- {
						pc1 := pcc1
						for pcc2 := m.secondPaper; pcc2 >= -1; pcc2-- {
							pc2 := pcc2
							if m.secondPaper == -1 {
								pc2 = pcc1
							}
							if bx < fliW {
								sprite1[0], sprite1[1], sprite2[0], sprite2[1] = -1, -1, -1, -1
								pc1, pc2 = m.o.BugCol, m.o.BugCol
								ic1, ic2 = 15, 15
							}
							if ((ic1 == -1 || used[ic1] > 0) && (ic2 == -1 || used[ic2] > 0) && (pc1 == -1 || used[pc1] > 0) && (pc2 == -1 || used[pc2] > 0)) || bx < fliW {
								d := m.blockDiff(bx, y, ic1, ic2, pc1, pc2, sprite1, sprite2, best)
								if d < best || best < 0 {
									ink1, ink2, paper1, paper2 = ic1, ic2, pc1, pc2
									best = d
								}
							}
						}
					}
				}
			}
			if bx >= fliW {
				if ink1 == paper1 {
					paper1 = paper2
				}
				if ink2 == paper2 {
					paper2 = paper1
				}
				if ink1 == paper1 {
					ink1 = ink2
				}
				if sprite1[0] == sprite1[1] && sprite1[0] == sprite2[0] && sprite2[0] == sprite2[1] {
					if paper1 == sprite1[0] {
						paper1 = paper2
					}
					if paper2 == sprite1[0] {
						paper2 = paper1
					}
					if ink1 == paper2 && ink2 == paper1 {
						ink2 = ink1
						paper2 = paper1
					}
				}
				if ink2 < 0 {
					ink2 = ink1
				}
				if ink1 < 0 {
					ink1 = ink2
				}
				if paper2 < 0 {
					paper2 = paper1
				}
				if paper1 < 0 {
					paper1 = paper2
				}
			}
			m.inks[0][y/2*xres/8+bx/8] = ink1
			m.inks[1][y/2*xres/8+bx/8] = ink2
			m.papers[0][y/2*xres/8+bx/8] = paper1
			m.papers[1][y/2*xres/8+bx/8] = paper2
			if paper1 < 0 {
				paper1 = 0
			}
			if paper2 < 0 {
				paper2 = 0
			}
			if ink1 < 0 {
				ink1 = 0
			}
			if ink2 < 0 {
				ink2 = 0
			}
			m.colormap[0][(y/2)*columns+bx/8] = byte(ink1<<4 | paper1)
			m.colormap[1][(y/2)*columns+bx/8] = byte(ink2<<4 | paper2)
		}
	}
}

func (m *ctx) findSpriteColorsBruteforce() {
	sprite1 := make([]int, 2)
	sprite2 := make([]int, 2)
	for by := 0; by < yres; by += 2 {
		m.status(50 * by / yres)
		if m.cancelled {
			return
		}
		for bx := fliW; bx < m.slSizeX; bx += 48 {
			sprite2[1], sprite1[1] = -1, -1
			bestcol1, bestcol2 := -1, -1
			unused := false
			if by > 0 {
				sprite1[0] = m.sprites[0][(by/2)*6+(bx-fliW)/48]
				sprite2[0] = m.sprites[1][(by/2)*6+(bx-fliW)/48]
				if sprite1[0] == -1 && sprite2[0] == -1 {
					unused = true
				}
			} else {
				sprite1[0], sprite2[0] = 0, 0
			}
			best := -1
			usedAny := func(c int) bool {
				for k := 0; k < 6; k++ {
					if m.usedColors[by/2][bx/8+k][c] > 0 {
						return true
					}
				}
				return false
			}
			for spr1 := 15; spr1 >= -1; spr1-- {
				for sprc2 := m.secondSprite; sprc2 >= -1; sprc2-- {
					spr2 := sprc2
					if m.secondSprite == -1 {
						spr2 = spr1
					}
					if (spr1 == -1 || usedAny(spr1)) && (spr2 == -1 || usedAny(spr2)) {
						sprite1[1], sprite2[1] = spr1, spr2
						if unused {
							sprite1[0], sprite2[0] = spr1, spr2
						}
						blockdiff := 0
						for x := bx; x < bx+48 && x < m.slSizeX; x += 8 {
							subbest := -1
							used := m.usedColors[by/2][x/8]
							for ic1 := 15; ic1 >= -1; ic1-- {
								for icc2 := m.secondInk; icc2 >= -1; icc2-- {
									ic2 := icc2
									if m.secondInk == -1 {
										ic2 = ic1
									}
									for pc1 := 15; pc1 >= -1; pc1-- {
										for pcc2 := m.secondPaper; pcc2 >= -1; pcc2-- {
											pc2 := pcc2
											if m.secondPaper == -1 {
												pc2 = pc1
											}
											if (ic1 == -1 || used[ic1] > 0) && (ic2 == -1 || used[ic2] > 0) && (pc1 == -1 || used[pc1] > 0) && (pc2 == -1 || used[pc2] > 0) {
												d := m.blockDiff(x, by, ic1, ic2, pc1, pc2, sprite1, sprite2, subbest)
												if d < subbest || subbest < 0 {
													subbest = d
												}
											}
										}
									}
								}
							}
							blockdiff += subbest
						}
						if blockdiff < best || best < 0 {
							best = blockdiff
							bestcol1, bestcol2 = spr1, spr2
						}
					}
				}
			}
			if bestcol1 == -1 {
				bestcol1 = bestcol2
			}
			if bestcol2 == -1 {
				bestcol2 = bestcol1
			}
			m.sprites[0][(by/2+1)*6+(bx-fliW)/48] = bestcol1
			m.sprites[1][(by/2+1)*6+(bx-fliW)/48] = bestcol2
			if bestcol1 < 0 {
				bestcol1 = 0
			}
			if bestcol2 < 0 {
				bestcol2 = 0
			}
			m.spriteColTab[0][(by/2+1)*6+(bx-fliW)/48] = byte(bestcol1)
			m.spriteColTab[1][(by/2+1)*6+(bx-fliW)/48] = byte(bestcol2)
		}
	}
}

func (m *ctx) findSpriteColors() {
	for by := -1; by < yres; by += 2 {
		m.status(50 * max(0, by) / yres)
		if m.cancelled {
			return
		}
		for bx := fliW; bx < m.slSizeX; bx += 48 {
			best := -1
			for c := 15; c >= -1; c-- {
				for d := 15; d >= -1; d-- {
					col1, col2 := c, d
					if m.secondSprite == -1 {
						col2 = c
					}
					blockdiff := 0
					for y := by; y < by+2; y++ {
						if y >= 0 {
							for x := bx; x < bx+48 && x < m.slSizeX; x++ {
								if best != -1 && blockdiff > best {
									break
								}
								blockdiff += m.compare(x, y, col1, col2)
							}
						}
					}
					if blockdiff < best || best < 0 {
						best = blockdiff
						i := (by+1)/2*6 + (bx-fliW)/48
						m.sprites[0][i], m.sprites[1][i] = col1, col2
						m.spriteColTab[0][i], m.spriteColTab[1][i] = byte(col1), byte(col2)
					}
				}
			}
		}
	}
}
