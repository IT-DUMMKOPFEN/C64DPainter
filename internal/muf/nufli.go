package muf

const big = 256 * 256 * 256

func (m *ctx) convertNufli() {
	m.result = [64000]byte{}
	m.findUsedColors()
	m.findBestColorsNormalColumns()
	if m.cancelled {
		return
	}
	m.findFreeRegisterSwitches()
	if m.o.FliBug {
		m.findBestColorsFlibug()
		if m.cancelled {
			return
		}
	}
	m.set8Switches()
	m.render()
	r := &m.result
	for y := 0; y < yres/2+1; y++ {
		for b := 0; b < 6; b++ {
			if m.finalSpriteTab[0][y*6+b] == 0xff {
				m.finalSpriteTab[0][y*6+b] = 0
			}
		}
	}
	for y := 0; y < yres/2+1; y++ {
		r[0x0400+y] = byte(m.finalSpriteTab[0][y*6+0])
		r[0x0480+y] = byte(m.finalSpriteTab[0][y*6+1])
		r[0x0800+y] = byte(m.finalSpriteTab[0][y*6+2])
		r[0x0880+y] = byte(m.finalSpriteTab[0][y*6+3])
		r[0x0c00+y] = byte(m.finalSpriteTab[0][y*6+4])
		r[0x0c80+y] = byte(m.finalSpriteTab[0][y*6+5])
	}
	copy(r[0x4000:], m.hiresBitmap[0][:0x1400])
	copy(r[0x1400:], m.hiresBitmap[0][0x1400:0x1400+0x0b40])
	for y := 0; y < yres; y += 2 {
		for x := 0; x < xres/8; x++ {
			i := m.inks[0][y*xres/8+x]
			p := m.papers[0][y*xres/8+x]
			if i < 0 {
				i = 0
			}
			if p < 0 {
				p = 0
			}
			r[nufliScram[y/2]+x] = byte(i<<4 | p)
		}
	}
	row := 5
	for y := 0; y < 200; y++ {
		for x := 0; x < (xres-8-fliW)/8/2; x++ {
			srow := (row + x%3) & 0x3f
			var a int
			if x >= 5*3 && y < 128 {
				a = 0x5400 + (((y/2)&7)^7)*0x40 + srow
			} else {
				a = nufliSpram[y/2] + srow + x/3*0x40
			}
			r[a] = m.spriteBitmap[0][y*3*6+x]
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
	row = 5
	for y := 0; y < 200; y++ {
		for x := 0; x < 3; x++ {
			srow := (row + x%3) & 0x3f
			r[flibugHiresSpram[y/2]+srow] = byte(m.fbHSpriteBmp[0][y*3+x])
			r[flibugMultiSpram[y/2]+srow] = byte(m.fbMSpriteBmp[0][y*3+x])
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
	for i, a := range []int{0x03f8, 0x07f8, 0x0bf8, 0x0ff8, 0x23f8, 0x27f8, 0x2bf8, 0x2ff8, 0x33f8, 0x37f8, 0x3bf8, 0x3ff8} {
		copy(r[a:a+8], nufliSpritePointers[i*8:i*8+8])
	}
	r[0x1ff7] = byte(m.fbSpriteCol[0][0][0] & 0xf)
	r[0x1ff1] = byte(m.fbSpriteCol[0][1][0] & 0xf)
	r[0x1ff0] = byte(m.fbSpriteCol[0][2][0] & 0xf)
	r[0x1ff6] = byte(m.fbSpriteCol[0][3][0] & 0xf)
	copy(r[0x1000:], nufliDisplayer1[:0x1f5])
	copy(r[0x1300:], nufliDisplayer2[:0xd6])
	copy(r[0x1fc0:], nufliDisplayer3[:0x30])
	copy(r[0x1f40:], nufliDisplayer4[:0x25])
	copy(r[0x23c0:], nufliDisplayer5[:0x1e])
	copy(r[0x27c0:], nufliDisplayer6[:0x1e])
	copy(r[0x2bc0:], nufliDisplayer7[:0x1e])
}

func (m *ctx) setFreeRegister(y int, reg int) {
	if y == 0 {
		return
	}
	for a := 5; a >= 0; a-- {
		if m.freeSwitches[0][y][a] != 0 {
			m.finalSpriteTab[0][y*6+a] = reg
			m.freeSwitches[0][y][a] = 0
			m.freeSum[0][y]--
			m.freeFlibug[0][y] = m.freeSum[0][y] - m.freeSwitches[0][y][0]
			return
		}
	}
}

func (m *ctx) findFreeRegisterSwitches() {
	src, dest := 0, 0
	for src < yres {
		for b := 0; b < 6; b++ {
			if m.sprites[0][src*6+b] < 0 {
				m.finalSpriteTab[0][dest*6+b] = 0xff
			} else {
				m.finalSpriteTab[0][dest*6+b] = m.sprites[0][src*6+b]
			}
		}
		dest++
		src += 2
		if src == 2 {
			src = 1
		}
	}
	for y := 0; y < yres/2+1; y++ {
		sum := 0
		for b := 0; b < 6; b++ {
			if y == 0 {
				m.freeSwitches[0][y][b] = 1
				sum++
			} else if m.finalSpriteTab[0][y*6+b] == m.finalSpriteTab[0][(y-1)*6+b] || m.finalSpriteTab[0][y*6+b] == 0xff {
				m.freeSwitches[0][y][b] = 1
				sum++
			} else {
				m.freeSwitches[0][y][b] = 0
			}
		}
		m.freeSum[0][y] = sum
		m.freeFlibug[0][y] = sum - m.freeSwitches[0][y][0]
	}
	m.freeMax = 0
	for y := splitEnd; y >= splitStart; y-- {
		m.freeMax += m.freeSum[0][y]
	}
}

func (m *ctx) set8Switches() {
	reg := 0x11
	for b := 6; b > 0; b-- {
		for y := splitEnd; y >= splitStart; y-- {
			if reg < 0x20 && b == m.freeSum[0][y] {
				m.setFreeRegister(y, reg)
				reg += 2
			}
		}
	}
}

func (m *ctx) findBestCombinations(block, y int, cols []int, lastErr []int) uint64 {
	return m.findBestCombinationsX(block, y, cols, lastErr, false)
}

// findBestCombinationsX: dry = only the error, nothing is stored.
func (m *ctx) findBestCombinationsX(block, y int, cols []int, lastErr []int, dry bool) uint64 {
	combos := combinationsNormal
	if block < fliW {
		combos = combinationsFlibug
	}
	if !m.o.Deblock {
		return m.findBestCombinationsFast(block, y, cols, combos, dry)
	}
	var blkBest uint64
	for x := block; x < block+8; x += 2 {
		best := uint64(big)
		res0, res1 := -1, -1
		p0, p1 := y*xres+x, y*xres+x+1
		for c := 0; c < len(combos); c += 2 {
			c0, c1 := cols[combos[c]], cols[combos[c+1]]
			if c0 >= 0 && c1 >= 0 && !(c0 == c1 && combos[c] != combos[c+1]) {
				if !m.o.Deblock {
					delta := uint64(m.absLUT[p0*16+c0] + m.absLUT[p1*16+c1])
					if delta < best {
						best = delta
						res0, res1 = combos[c], combos[c+1]
					}
					if best == 0 {
						break
					}
					continue
				}
				var dr0, dg0, db0, dr1, dg1, db1 int
				if m.o.Deblock {
					dr0 = m.diff(p0, c0, 0) + lastErr[0]
					dg0 = m.diff(p0, c0, 1) + lastErr[1]
					db0 = m.diff(p0, c0, 2) + lastErr[2]
					dr1 = m.diff(p1, c1, 0) + dr0/2
					dg1 = m.diff(p1, c1, 1) + dg0/2
					db1 = m.diff(p1, c1, 2) + db0/2
				} else {
					dr0, dg0, db0 = m.diff(p0, c0, 0), m.diff(p0, c0, 1), m.diff(p0, c0, 2)
					dr1, dg1, db1 = m.diff(p1, c1, 0), m.diff(p1, c1, 1), m.diff(p1, c1, 2)
				}
				delta := uint64(iabs(dr0) + iabs(dr1) + iabs(dg0) + iabs(dg1) + iabs(db0) + iabs(db1))
				if delta < best {
					best = delta
					res0, res1 = combos[c], combos[c+1]
				}
			}
			if best == 0 {
				break
			}
		}
		if res0 >= 0 && cols[res0] == cols[ink] {
			res0 = ink
		}
		if res1 >= 0 && cols[res1] == cols[ink] {
			res1 = ink
		}
		if x < fliW {
			if res0 >= 0 && cols[res0] == cols[fliSprite] {
				res0 = fliSprite
			}
			if res1 >= 0 && cols[res1] == cols[fliSprite] {
				res1 = fliSprite
			}
		}
		if !dry {
			m.combinations[0][p0] = res0
			m.combinations[0][p1] = res1
		}
		blkBest += best
		if m.o.Deblock {
			if res1 >= 0 {
				lastErr[0] = m.diff(p1, cols[res1], 0) / 2
				lastErr[1] = m.diff(p1, cols[res1], 1) / 2
				lastErr[2] = m.diff(p1, cols[res1], 2) / 2
			} else {
				lastErr[0], lastErr[1], lastErr[2] = 0, 0, 0
			}
		}
	}
	return blkBest
}

func (m *ctx) findBestColorsLine(column, block, y, width int, cols1, cols2 []int) uint64 {
	return m.findBestColorsLineX(column, block, y, width, cols1, cols2, false)
}

func (m *ctx) findBestColorsLineX(column, block, y, width int, cols1, cols2 []int, dry bool) uint64 {
	var delta uint64
	var row1, row2 [10]int
	bestPaper, bestInk := -1, -1
	le1 := []int{m.lastErrors[column][y][0], m.lastErrors[column][y][1], m.lastErrors[column][y][2]}
	le2 := []int{m.lastErrors[column][y+1][0], m.lastErrors[column][y+1][1], m.lastErrors[column][y+1][2]}
	for x := block; x < block+width; x += 8 {
		blkBest := uint64(big)
		inkStart, paperEnd := -1, 15
		if x < fliW && y&7 >= 2 {
			inkStart, paperEnd = 15, -1
		}
		for in := 15; in >= inkStart; in-- {
			for pa := paperEnd; pa >= -1; pa-- {
				copy(row1[:], cols1)
				row1[ink], row1[paper] = in, pa
				copy(row2[:], cols2)
				row2[ink], row2[paper] = in, pa
				d := m.findBestCombinationsX(x, y, row1[:], le1, dry)
				d += m.findBestCombinationsX(x, y+1, row2[:], le2, dry)
				if d < blkBest {
					for a := 0; a < 10; a++ {
						if row2[a] >= 0 {
							blkBest = d
							bestPaper, bestInk = row1[paper], row1[ink]
							break
						}
					}
				}
			}
			if blkBest == 0 {
				break
			}
		}
		delta += blkBest
		if bestPaper == row1[ink] && bestPaper == row2[ink] {
			bestPaper = -1
		}
		if x >= fliW && bestInk == row1[sprite] && bestInk == row2[sprite] {
			bestInk, bestPaper = bestPaper, -1
		}
		if x >= fliW && bestPaper == row1[sprite] && bestPaper == row2[sprite] {
			bestPaper = -1
		}
		if x < fliW && bestInk == row1[fliSprite] && bestInk == row2[fliSprite] {
			bestInk, bestPaper = bestPaper, -1
		}
		if x < fliW && bestPaper == row1[fliSprite] && bestPaper == row2[fliSprite] {
			bestPaper = -1
		}
		if dry {
			continue
		}
		m.papers[0][y*xres/8+x/8] = bestPaper
		m.inks[0][y*xres/8+x/8] = bestInk
		if y < yres-1 {
			m.papers[0][(y+1)*xres/8+x/8] = bestPaper
			m.inks[0][(y+1)*xres/8+x/8] = bestInk
		}
	}
	if dry {
		return delta
	}
	for c := 0; c < 3; c++ {
		m.lastErrors[column+1][y][c] = le1[c]
		m.lastErrors[column+1][y+1][c] = le2[c]
	}
	return delta
}

func (m *ctx) findBestColorsNormalColumns() {
	const width, offset = 48, fliW
	factor := 100
	if m.o.FliBug {
		factor = 50
	}
	var row1, row2 [10]int
	for column := 0; column < 6; column++ {
		bestSpr1, bestSpr2 := -1, -1
		for y := 0; y < yres; y += 2 {
			m.status(factor*column/6 + factor*y/yres/6)
			if m.cancelled {
				return
			}
			spr2s, spr2e := -1, 15
			spr1s, spr1e := -1, 15
			m.findFreeRegisterSwitches()
			if y/2 >= splitStart && y/2 <= splitEnd && m.freeMax <= 8 {
				v := m.sprites[0][y*6+column]
				spr1s, spr1e, spr2s, spr2e = v, v, v, v
			} else if y != 0 && m.sprites[0][y*6+column] >= 0 {
				v := m.sprites[0][y*6+column]
				spr1s, spr1e = v, v
			}
			// all sprite colours are tried (NOSPEEDUPSPRITE in the original); the tries run in parallel and are
			// then looked at in the original order
			var cands [][2]int
			for s1 := spr1e; s1 >= spr1s; s1-- {
				for s2 := spr2e; s2 >= spr2s; s2-- {
					if s1 != m.o.BlockSpriteCol && s2 != m.o.BlockSpriteCol {
						cands = append(cands, [2]int{s1, s2})
					}
				}
			}
			deltas := parallel(len(cands), func(i int) uint64 {
				var r1, r2 [10]int
				for a := range r1 {
					r1[a], r2[a] = -1, -1
				}
				r1[sprite], r2[sprite] = cands[i][0], cands[i][1]
				return m.findBestColorsLineX(column, column*width+offset, y, width, r1[:], r2[:], true)
			})
			bestLine := uint64(big)
			k := 0
			for s1 := spr1e; s1 >= spr1s; s1-- {
				for s2 := spr2e; s2 >= spr2s; s2-- {
					if s1 != m.o.BlockSpriteCol && s2 != m.o.BlockSpriteCol {
						if d := deltas[k]; d < bestLine {
							bestLine = d
							bestSpr1, bestSpr2 = s1, s2
						}
						k++
					}
				}
				if bestLine == 0 {
					break
				}
			}
			for a := 0; a < 10; a++ {
				row1[a], row2[a] = -1, -1
			}
			row1[sprite], row2[sprite] = bestSpr1, bestSpr2
			m.findBestColorsLine(column, column*width+offset, y, width, row1[:], row2[:])
			if spr1s != spr1e {
				if y != 0 {
					m.sprites[0][(y-1)*6+column] = bestSpr1
				}
				m.sprites[0][y*6+column] = bestSpr1
			}
			m.sprites[0][(y+1)*6+column] = bestSpr2
			if y < yres-2 {
				m.sprites[0][(y+2)*6+column] = bestSpr2
			}
		}
	}
	for y := 0; y < yres; y += 2 {
		for a := 0; a < 10; a++ {
			row1[a], row2[a] = -1, -1
		}
		m.findBestColorsLine(6, xres-8, y, 8, row1[:], row2[:])
	}
}

func (m *ctx) flibugOptimizeColors(y int, row []int, testCol []int, best uint64) {
	pass := func() {
		for i := 0; i < 4; i++ {
			temp := row[fliSprite+i]
			row[fliSprite+i] = -1
			if m.findBestColorsLine(0, 0, y, 24, row, row) > best {
				row[fliSprite+i] = temp
			} else {
				testCol[i] = 0
			}
			row[fliSprite+i] = m.fbSpriteCol[0][i][y]
			if m.findBestColorsLine(0, 0, y, 24, row, row) > best {
				row[fliSprite+i] = temp
			} else {
				testCol[i] = 0
			}
		}
	}
	pass()
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if i != j && row[fliSprite+i] == m.fbSpriteCol[0][j][y] {
				if testCol[i] == 0 || testCol[j] == 0 {
					continue
				}
				row[fliSprite+i], row[fliSprite+j] = row[fliSprite+j], row[fliSprite+i]
				if m.findBestColorsLine(0, 0, y, 24, row, row) > best {
					row[fliSprite+i], row[fliSprite+j] = row[fliSprite+j], row[fliSprite+i]
				} else if testCol[i] != 0 && testCol[j] != 0 {
					testCol[i], testCol[j] = testCol[j], testCol[i]
				}
			}
		}
	}
	pass()
}

func (m *ctx) findLastAvailableSwitch(y, column int) (int, int) {
	newy := y + 2
	for ypos := y; ypos >= 0; ypos -= 2 {
		if ypos != y && m.fbSpriteCol[0][column][ypos] >= 0 {
			break
		}
		if m.freeTemp[0][ypos/2] > 0 {
			newy = ypos
		}
	}
	if newy > y {
		return 0, newy
	}
	return 1, newy
}

var testPattern = [24][4]int{
	{0, 1, 2, 3}, {0, 1, 3, 2}, {0, 2, 1, 3}, {0, 2, 3, 1}, {0, 3, 1, 2}, {0, 3, 2, 1},
	{1, 2, 3, 0}, {1, 2, 0, 3}, {1, 3, 2, 0}, {1, 3, 0, 2}, {1, 0, 2, 3}, {1, 0, 3, 2},
	{2, 3, 0, 1}, {2, 3, 1, 0}, {2, 0, 3, 1}, {2, 0, 1, 3}, {2, 1, 3, 0}, {2, 1, 0, 3},
	{3, 0, 1, 2}, {3, 0, 2, 1}, {3, 1, 0, 2}, {3, 1, 2, 0}, {3, 2, 0, 1}, {3, 2, 1, 0},
}

func (m *ctx) flibugColIsUsed(y, col int) bool {
	if col < 0 {
		return true
	}
	for k := 0; k < 3; k++ {
		if m.usedColors[y][k][col] != 0 || m.usedColors[y+1][k][col] != 0 {
			return true
		}
	}
	return false
}

func (m *ctx) findBestColorsFlibug() {
	var sprStart, sprEnd, colPreset [4]int
	testCol := make([]int, 4)
	var freeYpos, bestFreeYpos, best [4]int
	bestRow1 := make([]int, 10)
	for y := 0; y < yres; y += 2 {
		m.status(50 + 50*y/yres)
		if m.cancelled {
			return
		}
		bestFreeCols := 0
		bestLine := uint64(big)
		for test := 0; test < 24; test++ {
			freeCols := 0
			for j := 0; j < yres/2; j++ {
				m.freeTemp[0][j] = m.freeFlibug[0][j]
			}
			for k := 0; k < 4; k++ {
				i := testPattern[test][k]
				testCol[i], freeYpos[i] = m.findLastAvailableSwitch(y, i)
				if testCol[i] != 0 {
					if m.freeMax-freeCols > 8 {
						m.freeTemp[0][freeYpos[i]/2]--
						freeCols++
					}
				}
				if y == 0 {
					colPreset[i] = -1
				} else {
					colPreset[i] = m.fbSpriteCol[0][i][y]
				}
				if testCol[i] > 0 {
					if y&7 == 0 {
						sprStart[i] = 15
					} else {
						sprStart[i] = 14
					}
					sprEnd[i] = -1
				} else if y&7 >= 2 && colPreset[i] == 15 {
					sprStart[i], sprEnd[i] = -1, -1
				} else {
					sprStart[i], sprEnd[i] = colPreset[i], colPreset[i]
				}
			}
			bestTest := m.flibugBrute(y, sprStart, sprEnd, &best)
			if bestTest < bestLine {
				bestLine = bestTest
				bestRow1[fliSprite], bestRow1[fliSpriteM1], bestRow1[fliSpriteM2], bestRow1[fliSpriteM3] = best[0], best[1], best[2], best[3]
				bestFreeYpos = freeYpos
				bestFreeCols = freeCols
				m.flibugOptimizeColors(y, bestRow1, testCol, bestTest)
			}
			if !m.o.Multipass || bestFreeCols == 4 || bestFreeCols == 0 || bestTest == 0 {
				break
			}
		}
		for i := 0; i < 4; i++ {
			if bestRow1[fliSprite+i] >= 0 && bestRow1[fliSprite+i] != m.fbSpriteCol[0][i][y] && y > 0 {
				if bestFreeCols > 0 && m.freeFlibug[0][bestFreeYpos[i]/2] > 0 {
					if bestFreeYpos[i]/2 >= splitStart && bestFreeYpos[i]/2 <= splitEnd {
						m.freeMax--
					}
					if bestFreeYpos[i]/2 != 0 {
						m.setFreeRegister(bestFreeYpos[i]/2, (bestRow1[fliSprite+i]&0xf)|switchVals[i])
					}
					bestFreeCols--
					for j := bestFreeYpos[i]; j < yres; j++ {
						m.fbSpriteCol[0][i][j] = bestRow1[fliSprite+i]
					}
				}
			}
		}
	}
}

func (m *ctx) render() {
	var bmpMask, sprMask, hsprMask, msprMask byte
	cols := make([]int, 10)
	for i := range cols {
		cols[i] = -1
	}
	lastErr := make([]int, 3)
	start := 0
	if !m.o.FliBug {
		start = fliW
	}
	for y := 0; y < yres; y++ {
		for x := 0; x < xres; x++ {
			if x&7 == 0 {
				for a := range cols {
					cols[a] = -1
				}
				cols[ink] = m.inks[0][y*xres/8+x/8]
				cols[paper] = m.papers[0][y*xres/8+x/8]
				if x < fliW {
					cols[fliSprite] = m.fbSpriteCol[0][0][y]
					cols[fliSpriteM1] = m.fbSpriteCol[0][1][y]
					cols[fliSpriteM2] = m.fbSpriteCol[0][2][y]
					cols[fliSpriteM3] = m.fbSpriteCol[0][3][y]
				} else if x-fliW < 6*48 {
					cols[sprite] = m.sprites[0][y*6+(x-fliW)/48]
				}
				m.findBestCombinations(x, y, cols, lastErr)
			}
			col := 0
			if c := m.combinations[0][y*xres+x]; c >= 0 {
				col = cols[c]
			}
			if col < 0 || col > 15 {
				col = 0
			}
			p := (y*xres + x) * 3
			for c := 0; c < 3; c++ {
				m.resultMap[p+c] = toByte(m.dest[col][c])
			}
		}
		for x := start; x < xres; x++ {
			bmpMask <<= 1
			hsprMask <<= 1
			if x&1 == 0 {
				sprMask <<= 1
				msprMask <<= 2
			}
			switch m.combinations[0][y*xres+x] {
			case ink:
				bmpMask |= 1
			case sprite:
				sprMask |= 1
			case fliSpriteM1:
				msprMask |= 1
			case fliSpriteM2:
				msprMask |= 3
			case fliSpriteM3:
				msprMask |= 2
			case fliSprite:
				hsprMask |= 1
			}
			if x&7 == 7 {
				m.hiresBitmap[0][y/8*xres+(x-7)+(y&7)] = bmpMask
				bmpMask = 0
			}
			if (x-fliW)&15 == 15 && x >= fliW && x < xres-8 {
				m.spriteBitmap[0][y*3*6+(x-fliW-15)/16] = sprMask
				sprMask = 0
			}
			if x&7 == 7 && x < fliW {
				m.fbHSpriteBmp[0][y*3+(x-7)/8] = int(hsprMask)
				m.fbMSpriteBmp[0][y*3+(x-7)/8] = int(msprMask)
				hsprMask, msprMask = 0, 0
			}
		}
	}
}

// flibugBrute tries all colours of the four FLI bug sprites. The tries run in parallel (one slab per hires sprite
// colour) and are looked at in the order of the original, including its early stop at a perfect match; the last
// try the original would have made is repeated so that the stored colours are the same.
func (m *ctx) flibugBrute(y int, sprStart, sprEnd [4]int, best *[4]int) uint64 {
	used := func(c int) bool { return m.flibugColIsUsed(y, c) }
	fixed := sprStart[0] == sprEnd[0] || sprStart[1] == sprEnd[1] || sprStart[2] == sprEnd[2] || sprStart[3] == sprEnd[3]
	bestTest := uint64(big)
	var last []int
	zero := false
	for s := sprStart[0]; s >= sprEnd[0] && !zero; s-- {
		var cands [][4]int
		for m1 := sprStart[1]; m1 >= sprEnd[1]; m1-- {
			for m2 := sprStart[2]; m2 >= sprEnd[2]; m2-- {
				for m3 := sprStart[3]; m3 >= sprEnd[3]; m3-- {
					if fixed || (used(s) && used(m1) && used(m2) && used(m3)) {
						cands = append(cands, [4]int{s, m1, m2, m3})
					}
				}
			}
		}
		deltas := parallel(len(cands), func(i int) uint64 {
			row := make([]int, 10)
			c := cands[i]
			row[fliSprite], row[fliSpriteM1], row[fliSpriteM2], row[fliSpriteM3] = c[0], c[1], c[2], c[3]
			return m.findBestColorsLineX(0, 0, y, 24, row, row, true)
		})
		var group [3]int
		for i, c := range cands {
			if zero {
				// after a perfect match only the rest of the innermost loop runs, and the start values are -2
				if [3]int{c[0], c[1], c[2]} != group || !(used(c[0]) && used(c[1]) && used(c[2]) && used(c[3])) {
					continue
				}
			}
			d := deltas[i]
			if d <= bestTest {
				if d < bestTest || (c[0] != 15 && c[1] != 15 && c[2] != 15 && c[3] != 15 && y&7 >= 2) {
					bestTest = d
					*best = c
				}
			}
			last = c[:]
			if bestTest == 0 && !zero {
				zero = true
				group = [3]int{c[0], c[1], c[2]}
			}
		}
	}
	if last != nil {
		row := make([]int, 10)
		row[fliSprite], row[fliSpriteM1], row[fliSpriteM2], row[fliSpriteM3] = last[0], last[1], last[2], last[3]
		m.findBestColorsLine(0, 0, y, 24, row, row)
	}
	return bestTest
}

// findBestCombinationsFast is findBestCombinations without deblocking: the error of a combination is the sum of
// the two pixel errors (|r|+|g|+|b| each).
func (m *ctx) findBestCombinationsFast(block, y int, cols []int, combos []int, dry bool) uint64 {
	var k0, k1, c0s, c1s [24]int
	n := 0
	for c := 0; c < len(combos); c += 2 {
		c0, c1 := cols[combos[c]], cols[combos[c+1]]
		if c0 >= 0 && c1 >= 0 && !(c0 == c1 && combos[c] != combos[c+1]) {
			k0[n], k1[n], c0s[n], c1s[n] = combos[c], combos[c+1], c0, c1
			n++
		}
	}
	ci, cf := cols[ink], -2
	if block < fliW {
		cf = cols[fliSprite]
	}
	var blkBest uint64
	lut := m.absLUT
	for x := block; x < block+8; x += 2 {
		best := int32(big)
		res0, res1 := -1, -1
		p0 := (y*xres + x) * 16
		a0 := lut[p0 : p0+32 : p0+32]
		for i := 0; i < n; i++ {
			d := a0[c0s[i]&15] + a0[16+c1s[i]&15]
			if d < best {
				best = d
				res0, res1 = k0[i], k1[i]
				if d == 0 {
					break
				}
			}
		}
		if res0 >= 0 && cols[res0] == ci {
			res0 = ink
		}
		if res1 >= 0 && cols[res1] == ci {
			res1 = ink
		}
		if block < fliW {
			if res0 >= 0 && cols[res0] == cf {
				res0 = fliSprite
			}
			if res1 >= 0 && cols[res1] == cf {
				res1 = fliSprite
			}
		}
		if !dry {
			m.combinations[0][y*xres+x] = res0
			m.combinations[0][y*xres+x+1] = res1
		}
		blkBest += uint64(best)
	}
	return blkBest
}
