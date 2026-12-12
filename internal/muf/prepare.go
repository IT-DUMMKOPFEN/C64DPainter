package muf

func compare2Cols(c1, c2, w []float64) int {
	return int(float64(cabs(c1[0]-c2[0]))*w[0] + float64(cabs(c1[1]-c2[1]))*w[1] + float64(cabs(c1[2]-c2[2]))*w[2])
}

func (m *ctx) compareCols(x, y int, r2, g2, b2 byte) int {
	p := (y*xres + x) * 3
	src := []float64{float64(m.data[p]), float64(m.data[p+1]), float64(m.data[p+2])}
	tgt := []float64{float64(r2), float64(g2), float64(b2)}
	return compare2Cols(src, tgt, weightsRGB[:])
}

func changePixel24(data []float64, x, y int, errs []float64, factor float64) {
	if x < 0 || x >= xres || y < 0 || y >= yres {
		return
	}
	for i := 0; i < 3; i++ {
		data[(y*xres+x)*3+i] = data[(y*xres+x)*3+i] + factor*errs[i]
	}
}

func changePixelHSL(data []float64, x, y int, errs []float64, factor float64) {
	if x < 0 || x >= xres || y < 0 || y >= yres {
		return
	}
	v := data[(y*xres+x)*3+2] + factor*errs[2]
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	data[(y*xres+x)*3+2] = v
}

func (m *ctx) closestRGB(palette []float64, n int, vals, prev, res []float64) int {
	best := -1
	errv := -1
	prevLuma := rgbToLuma(prev)
	currLuma := 0.0
	rgb := make([]float64, 3)
	for i := 0; i < n; i++ {
		p := palette[i*3 : i*3+3]
		var delta int
		if m.o.LumaRamp {
			currLuma = rgbToLuma(p)
			if prevLuma < currLuma {
				for c := 0; c < 3; c++ {
					rgb[c] = prev[c] + float64(cabs(p[c]-prev[c]))*0.5
				}
			} else {
				for c := 0; c < 3; c++ {
					rgb[c] = p[c] + float64(cabs(prev[c]-p[c]))*0.25
				}
			}
			delta = compare2Cols(vals, rgb, weightsRGB[:])
		} else {
			delta = compare2Cols(vals, p, weightsRGB[:])
		}
		if errv < 0 || delta < errv {
			errv = delta
			best = i
			if m.o.LumaRamp {
				if prevLuma < currLuma {
					for c := 0; c < 3; c++ {
						res[c] = prev[c] + float64(cabs(p[c]-prev[c]))
					}
				} else {
					for c := 0; c < 3; c++ {
						res[c] = p[c] + float64(cabs(prev[c]-p[c]))*0.5
					}
				}
			} else {
				copy(res, p)
			}
		}
	}
	return best
}

func (m *ctx) closestYUV(palette []float64, n int, vals, prev, res []float64) int {
	best := -1
	errv := -1
	yuv := make([]float64, 3)
	for i := 0; i < n; i++ {
		p := palette[i*3 : i*3+3]
		var delta int
		if m.o.LumaRamp {
			if prev[0] < p[0] {
				yuv[0] = prev[0] + float64(cabs(p[0]-prev[0]))*0.5
			} else {
				yuv[0] = p[0] + float64(cabs(prev[0]-p[0]))*0.25
			}
			yuv[1], yuv[2] = p[1], p[2]
			delta = compare2Cols(vals, yuv, m.o.Weights[:])
		} else {
			delta = compare2Cols(vals, p, m.o.Weights[:])
		}
		if errv < 0 || delta < errv {
			errv = delta
			best = i
			if m.o.LumaRamp {
				if prev[0] < p[0] {
					res[0] = prev[0] + float64(cabs(p[0]-prev[0]))
				} else {
					res[0] = p[0] + float64(cabs(prev[0]-p[0]))*0.5
				}
			} else {
				res[0] = p[0]
			}
			res[1], res[2] = p[1], p[2]
		}
	}
	return best
}

func (m *ctx) closestHSL(palette []float64, n int, vals, prev, res []float64) int {
	best := -1
	errv := -1
	for i := 0; i < n; i++ {
		p := palette[i*3 : i*3+3]
		var delta int
		if m.o.LumaRamp {
			var luma float64
			if prev[2] < p[2] {
				luma = prev[2] + float64(cabs(p[2]-prev[2]))*0.5
			} else {
				luma = p[2] + float64(cabs(prev[2]-p[2]))*0.25
			}
			delta = cabs(vals[2] - luma)
		} else {
			delta = cabs(vals[2] - p[2])
		}
		if errv < 0 || delta < errv {
			errv = delta
			best = i
			if m.o.LumaRamp {
				if prev[2] < p[2] {
					res[2] = prev[2] + float64(cabs(p[2]-prev[2]))
				} else {
					res[2] = p[2] + float64(cabs(prev[2]-p[2]))*0.5
				}
			} else {
				res[2] = p[2]
			}
			res[0], res[1] = p[0], p[1]
		}
	}
	return best
}

func adjustColorsRGB(rgb []float64, brightness, contrast, gamma, saturation float64, cache map[float64]float64) {
	lum := rgbToLuma(rgb)
	for c := 0; c < 3; c++ {
		rgb[c] /= 255.0
	}
	lum /= 255.0
	for c := 0; c < 3; c++ {
		rgb[c] = lum + (rgb[c]-lum)*saturation
	}
	for c := 0; c < 3; c++ {
		if rgb[c] < 0 {
			rgb[c] = 0
		}
	}
	var g float64
	if gamma > 1 {
		g = 2.0 - gamma
	} else {
		g = 1.0 / gamma
	}
	for c := 0; c < 3; c++ {
		v, ok := cache[rgb[c]]
		if !ok {
			v = cpow(rgb[c], g)
			cache[rgb[c]] = v
		}
		rgb[c] = v
	}
	for c := 0; c < 3; c++ {
		rgb[c] += brightness
	}
	k := cpow(10.0, contrast)
	for c := 0; c < 3; c++ {
		rgb[c] = (rgb[c]-0.5)*k + 0.5
	}
	for c := 0; c < 3; c++ {
		if rgb[c] < 0 {
			rgb[c] = 0
		}
		if rgb[c] > 1 {
			rgb[c] = 1
		}
		rgb[c] *= 255.0
	}
}

type lineSet struct {
	rgb, hsl []float64
	size     int
}

func (m *ctx) prepare() {
	data := make([]float64, xres*yres*3)
	o := &m.o
	powCache := map[float64]float64{}
	for y := 0; y < yres; y++ {
		for x := 0; x < xres; x++ {
			p := (y*xres + x) * 3
			d := data[p : p+3]
			d[0], d[1], d[2] = float64(m.data[p]), float64(m.data[p+1]), float64(m.data[p+2])
			adjustColorsRGB(d, o.Brightness, o.Contrast, o.Gamma, o.Saturation, powCache)
			if o.Prepare {
				switch o.PrepMode {
				case PrepHSL:
					rgbToHSL(d, d)
				case PrepYUV:
					rgbToYUV(d, d)
				}
			}
		}
	}
	var cl []lineSet
	var palette, paletteRGB []float64
	palSize := 0
	if o.PrepMode == PrepHSL {
		lines := clinesMixed
		if m.solid {
			lines = clinesSolid
		}
		for _, ln := range lines {
			s := lineSet{rgb: make([]float64, 90), hsl: make([]float64, 90), size: ln.palSize}
			for j := 0; j < ln.palSize; j++ {
				a, b := ln.colors[j*2], ln.colors[j*2+1]
				for c := 0; c < 3; c++ {
					if m.solid {
						s.rgb[j*3+c] = m.src[a][c]
					} else {
						s.rgb[j*3+c] = (m.src[a][c] + m.src[b][c]) / 2
					}
				}
				rgbToHSL(s.rgb[j*3:j*3+3], s.hsl[j*3:j*3+3])
			}
			cl = append(cl, s)
		}
	} else {
		palSize = m.mixCount
		if m.solid {
			palSize = 16
		}
		palette = make([]float64, 3*palSize)
		paletteRGB = make([]float64, 3*palSize)
		for k := 0; k < palSize; k++ {
			for c := 0; c < 3; c++ {
				var v float64
				if m.solid {
					v = m.src[k][c]
				} else {
					a, b := colorMixes(k)
					v = (m.src[a][c] + m.src[b][c]) / 2
				}
				palette[k*3+c], paletteRGB[k*3+c] = v, v
			}
			if o.PrepMode == PrepYUV {
				rgbToYUV(palette[k*3:k*3+3], palette[k*3:k*3+3])
			}
		}
	}
	if !o.Prepare {
		for i := range data {
			m.data[i] = toByte(data[i])
		}
		return
	}
	zero := []float64{0, 0, 0}
	res := []float64{0, 0, 0}
	qerr := make([]float64, 3)
	col := 0
	color := 0
	for y := 0; y < yres; y++ {
		xdir := 1
		if m.cancelled {
			return
		}
		for x := 0; x < xres; x++ {
			xx := x
			prev := zero
			if xx > 0 {
				prev = data[(y*xres+xx-1)*3 : (y*xres+xx-1)*3+3]
			}
			p := (y*xres + xx) * 3
			d := data[p : p+3]
			if o.PrepMode == PrepHSL {
				const off = 13
				if d[1] > off {
					h := d[0]
					if h >= 330 || h < 30 {
						col = cRed
					}
					if h >= 30 && h < 60 {
						col = cYellow
					}
					if h >= 60 && h < 160 {
						col = cGreen
					}
					if h >= 160 && h < 190 {
						col = cCyan
					}
					if h >= 190 && h < 270 {
						col = cBlue
					}
					if h >= 270 && h < 330 {
						col = cPurple
					}
				} else {
					col = cGrey
				}
				c := &cl[col]
				palette, paletteRGB, palSize = c.hsl, c.rgb, c.size
				color = m.closestHSL(palette, palSize, d, prev, res)
				if o.Dither {
					qerr[2] = d[2] - res[2]
					changePixelHSL(data, xx+xdir, y, qerr, 7.0/16.0)
					changePixelHSL(data, xx-xdir, y+1, qerr, 3.0/16.0)
					changePixelHSL(data, xx, y+1, qerr, 5.0/16.0)
					changePixelHSL(data, xx+xdir, y+1, qerr, 1.0/16.0)
				}
			} else {
				var w []float64
				if o.PrepMode == PrepYUV {
					color = m.closestYUV(palette, palSize, d, prev, res)
					w = o.Weights[:]
				} else {
					color = m.closestRGB(palette, palSize, d, prev, res)
					w = weightsRGB[:]
				}
				if o.Dither {
					for c := 0; c < 3; c++ {
						qerr[c] = (d[c] - res[c]) * w[c]
					}
					changePixel24(data, xx+xdir, y, qerr, 7.0/16.0)
					changePixel24(data, xx-xdir, y+1, qerr, 3.0/16.0)
					changePixel24(data, xx, y+1, qerr, 5.0/16.0)
					changePixel24(data, xx+xdir, y+1, qerr, 1.0/16.0)
				}
			}
			if o.Dither || o.LumaRamp {
				d[0], d[1], d[2] = res[0], res[1], res[2]
			}
			m.data[p] = toByte(paletteRGB[color*3])
			m.data[p+1] = toByte(paletteRGB[color*3+1])
			m.data[p+2] = toByte(paletteRGB[color*3+2])
		}
	}
}
