// Package muf is a Go port of Mufflon 3.0, the high quality Commodore 64 image converter for the NUFLI and
// MUIFLI formats.
//
// Mufflon v2.0 (c) 2008-2014 by Crest & Metalvotze: Bitbreaker/Metalvotze (Tobias Bindhammer),
// Crossbow/Crest (Roland Tögel), DeeKay/Crest (Daniel Kottmair). Mufflon converter GUI (c) 2010 Martin Wendt
// (enthusi/Onslaught). v3.0 modified in 2023 by daddlerTL (Tobias Laßmann): palettes Colodore, PALette and
// custom, fix for saturation > 1 with changed gamma.
//
// ALTERED SOURCE VERSION: this is not the original software. It was translated from C to Go for C64 DPainter
// by IT-Dummköpfen (2026); the conversion gives the same files as the original. See third_party/mufflon for
// the license (zlib style) and the original source.
package muf

import (
	"errors"
	"math"
)

// Output types.
const (
	OutBMP    = 0 // only the prepared picture (preview)
	OutNUFLI  = 1
	OutMUIFLI = 2
)

// Input types.
const (
	InRGB  = 0 // 320×200 RGB pixels (BMP input of the original)
	InIFLI = 1 // Funpaint 2 / Gunpaint
	InDRL  = 2 // Drazlace
)

// Prepare modes.
const (
	PrepRGB = 0
	PrepYUV = 1
	PrepHSL = 2
)

const (
	xres       = 320
	yres       = 200
	columns    = 40
	splitStart = 0x3e
	splitEnd   = 0x52
	fliW       = 0x18

	combIS = 0
	combII = 1
	combIP = 2
	combPI = 8
	combPP = 9
	combPS = 10
	combSI = 16
	combSP = 17
	combSS = 18

	ink         = 0
	paper       = 1
	sprite      = 2
	fliSprite   = 6
	fliSpriteM1 = 7
	fliSpriteM2 = 8
	fliSpriteM3 = 9

	cCyan   = 0
	cPurple = 1
	cBlue   = 2
	cYellow = 3
	cRed    = 4
	cGreen  = 5
	cGrey   = 6
)

var switchVals = []int{0x70, 0x50, 0x60, 0xe0}

var combinationsMuifli = []int{
	combII, combII, combII, combPP, combII, combSS, combII, combPI, combII, combIP, combII, combSI, combII, combIS,
	combII, combPS, combII, combSP,
	combPP, combII, combPP, combPP, combPP, combPI, combPP, combIP, combPP, combSP,
	combSS, combII, combSS, combSS, combSS, combSI, combSS, combIS,
	combIP, combII, combIP, combPP, combIP, combPI, combIP, combIP, combIP, combSI, combIP, combSP,
	combPI, combII, combPI, combPP, combPI, combPI, combPI, combIP, combPI, combIS, combPI, combPS,
	combIS, combII, combIS, combSS, combIS, combPI, combIS, combSI, combIS, combIS, combIS, combPS,
	combSI, combII, combSI, combSS, combSI, combIP, combSI, combSI, combSI, combIS, combSI, combSP,
	combSP, combII, combSP, combSS, combSP, combIP, combSP, combSI, combSP, combSP,
	combPS, combII, combPS, combSS, combPS, combPI, combPS, combIS, combPS, combPS,
}

var combinationsNormal = []int{
	ink, ink, ink, sprite, ink, paper, paper, ink, paper, paper, sprite, sprite, sprite, ink,
}

var combinationsFlibug = []int{
	paper, paper, paper, fliSprite, fliSprite, paper, fliSpriteM1, fliSpriteM1, fliSpriteM1, fliSprite,
	fliSpriteM2, fliSpriteM2, fliSpriteM2, fliSprite, fliSpriteM3, fliSpriteM3, fliSpriteM3, fliSprite,
	fliSprite, fliSprite, fliSprite, fliSpriteM1, fliSprite, fliSpriteM2, fliSprite, fliSpriteM3,
	ink, paper, paper, ink, fliSpriteM3, ink, fliSpriteM2, ink, fliSpriteM1, ink, fliSprite, ink,
	ink, fliSpriteM3, ink, fliSpriteM2, ink, fliSpriteM1, ink, fliSprite, ink, ink,
}

var weightsRGB = [3]float64{0.299, 0.587, 0.114}

type colorLine struct {
	solid, palSize int
	colors         []int
}

// Palette: a C64 palette of Mufflon.
type Palette struct {
	Name string
	RGB  [16][3]float64
}

func pal(name string, v []int) *Palette {
	p := &Palette{Name: name}
	for i := 0; i < 16; i++ {
		for c := 0; c < 3; c++ {
			p.RGB[i][c] = float64(v[i*3+c])
		}
	}
	return p
}

// Palettes of Mufflon (CLI names palette, pepto, deekay, colodore, custom).
var (
	PALette  = pal("PALette", palettePALette)
	Pepto    = pal("Pepto", palettePepto)
	DeeKay   = pal("DeeKay", paletteDeekay)
	Colodore = pal("Colodore", paletteColodore)
	Custom   = pal("Custom", paletteCustom)
)

// Palettes in the order of the original GUI.
var Palettes = []*Palette{Pepto, DeeKay, PALette, Colodore, Custom}

// PaletteCLINames: names of the command line in the order of Palettes.
var PaletteCLINames = []string{"pepto", "deekay", "palette", "colodore", "custom"}

// Options of a conversion (defaults as the command line tool).
type Options struct {
	Out            int
	In             int
	Rastered       bool // interlace input: rastered (true) or blended
	Src, Dest      *Palette
	Prepare        bool
	PrepMode       int
	Dither         bool
	LumaRamp       bool
	Contrast       float64 // -1..1
	Brightness     float64 // -1..1
	Gamma          float64 // 0..2 (CLI allows 5)
	Saturation     float64 // 0..2
	Weights        [3]float64
	FliBug         bool
	Multipass      bool
	Solid          int // -1 automatic, 0 mixed colors allowed, 1 solid only
	BlockSpriteCol int // -3 = none
	BugCol         int
	SecondInk      bool
	SecondPaper    bool
	SecondSprite   bool
	Bruteforce     bool
	Deflicker      bool
	Deblock        bool
}

// DefaultOptions: the defaults of the command line tool.
func DefaultOptions() Options {
	return Options{Out: OutNUFLI, In: InRGB, Rastered: true, Src: PALette, Dest: PALette, Gamma: 1, Saturation: 1,
		Weights: [3]float64{1, 0.25, 0.5}, Solid: -1, BlockSpriteCol: -3}
}

// Result of a conversion.
type Result struct {
	File      []byte // .nuf (load address $2000) or .mui (load address $2100); nil for OutBMP
	Prepared  []byte // 320×200 RGB after preparing (the pre-convert picture)
	Rendered  []byte // 320×200 RGB as the C64 shows it
	ErrorMap  []byte // 320×200 RGB
	FlickMap  []byte // 320×200 RGB, MUIFLI only
	ErrorPct  float64
	ErrPixels int
}

// Progress is called with 0..100; returning true cancels.
type Progress func(percent int) (cancel bool)

// ErrCancelled is returned when the progress callback cancels.
var ErrCancelled = errors.New("cancelled")

type ctx struct {
	o              Options
	combinations   [2][]int
	inks, papers   [2][]int
	sprites        [2][]int
	hiresBitmap    [2][]byte
	spriteBitmap   [2][]byte
	colormap       [2][]byte
	spriteColTab   [2][]byte
	fbSpriteCol    [2][4][yres + 1]int
	fbHSpriteBmp   [2][yres*3 + 1]int
	fbMSpriteBmp   [2][yres*3 + 1]int
	freeSwitches   [2][yres/2 + 1][7]int
	freeSum        [2][yres/2 + 1]int
	freeFlibug     [2][yres/2 + 1]int
	freeTemp       [2][yres/2 + 1]int
	freeMax        int
	finalSpriteTab [2][(yres/2 + 1) * 6]int
	diffLUT        []int32 // [pixel][16][3]
	absLUT         []int32 // [pixel][16]: |r|+|g|+|b| of diffLUT
	iDiffLUT       []int32 // [pixel][16][16]
	lastErrors     [8][yres][3]int
	source, data   []byte
	errorMap       []byte
	flickMap       []byte
	resultMap      []byte
	luma           [16]float64
	allowedMix     [16][16]int
	usedColors     [200][40][16]int
	slSizeX        int
	switchY        [2][8]byte
	switchX        [2][8]byte
	mixCount       int
	solid          bool
	secondInk      int
	secondPaper    int
	secondSprite   int
	result         [64000]byte
	progress       Progress
	cancelled      bool
	src, dest      [16][3]float64
}

func (m *ctx) status(v int) {
	if m.progress != nil && !m.cancelled && m.progress(v) {
		m.cancelled = true
	}
}

func colorMixes(i int) (int, int) { return colorMixesFlat[i*3], colorMixesFlat[i*3+1] }

// cabs is C's abs() called with a double: the value is converted to int first.
func cabs(v float64) int {
	i := int(v)
	if i < 0 {
		return -i
	}
	return i
}

func iabs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

// toByte: C conversion of a double to uint8_t (values are in range).
func toByte(v float64) byte { return byte(int(v)) }

// Convert converts a 320×200 RGB picture (InRGB, 3 bytes per pixel) or the bytes of a Gunpaint, Funpaint 2
// or Drazlace file.
func Convert(input []byte, o Options, progress Progress) (*Result, error) {
	m := &ctx{o: o, progress: progress}
	if o.Src == nil {
		o.Src = PALette
	}
	if o.Dest == nil {
		o.Dest = PALette
	}
	m.src, m.dest = o.Src.RGB, o.Dest.RGB
	m.secondInk, m.secondPaper, m.secondSprite = -1, -1, -1
	if o.SecondInk {
		m.secondInk = 15
	}
	if o.SecondPaper {
		m.secondPaper = 15
	}
	if o.SecondSprite {
		m.secondSprite = 15
	}
	solid := o.Solid
	if solid == -1 {
		solid = 0
		if o.Out == OutNUFLI {
			solid = 1
		}
	}
	m.solid = solid == 1
	m.createStructures()
	switch o.In {
	case InIFLI, InDRL:
		if err := m.loadIfliDrl(input); err != nil {
			return nil, err
		}
	default:
		if len(input) < xres*yres*3 {
			return nil, errors.New("picture must be 320×200 RGB")
		}
		copy(m.source, input[:xres*yres*3])
	}
	copy(m.data, m.source)
	m.prepare()
	res := &Result{}
	switch o.Out {
	case OutMUIFLI, OutNUFLI:
		if o.Out == OutMUIFLI {
			m.convertMuifli()
			if m.cancelled {
				return nil, ErrCancelled
			}
			res.File = append([]byte{0x00, 0x21}, m.result[:0xac00]...)
			res.FlickMap = m.flickMap
		} else {
			m.convertNufli()
			if m.cancelled {
				return nil, ErrCancelled
			}
			res.File = append([]byte{0x00, 0x20}, m.result[:0x5a00]...)
		}
		res.ErrorPct, res.ErrPixels = m.makeErrorMap()
		res.ErrorMap = m.errorMap
		res.Rendered = m.resultMap
	}
	res.Prepared = m.data
	return res, nil
}

func (m *ctx) createStructures() {
	m.mixCount = len(colorMixesFlat) / 3
	for f := 0; f < 2; f++ {
		m.combinations[f] = make([]int, xres*yres)
		m.inks[f] = make([]int, xres/8*yres)
		m.papers[f] = make([]int, xres/8*yres)
		m.sprites[f] = make([]int, (yres+2)*6)
		m.spriteColTab[f] = make([]byte, yres*6)
		m.colormap[f] = make([]byte, yres/2*columns)
		m.hiresBitmap[f] = make([]byte, 0x2000)
		m.spriteBitmap[f] = make([]byte, yres*3*6)
		for a := 0; a < yres*6; a++ {
			m.sprites[f][a] = -1
		}
	}
	m.errorMap = make([]byte, xres*yres*3)
	m.flickMap = make([]byte, xres*yres*3)
	m.resultMap = make([]byte, xres*yres*3)
	m.data = make([]byte, xres*yres*3)
	m.source = make([]byte, xres*yres*3)
	for a := 0; a < 16; a++ {
		m.luma[a] = rgbToLuma(m.dest[a][:])
	}
	for a := 0; a < 16; a++ {
		for b := 0; b < 16; b++ {
			m.allowedMix[a][b] = -1
		}
	}
	for a := 0; a < m.mixCount; a++ {
		c0, c1 := colorMixes(a)
		m.allowedMix[c0][c1] = a
		m.allowedMix[c1][c0] = a
	}
	for f := 0; f < 2; f++ {
		for a := range m.inks[f] {
			m.inks[f][a] = -1
			m.papers[f][a] = -1
		}
		for a := 0; a < yres; a++ {
			for k := 0; k < 4; k++ {
				m.fbSpriteCol[f][k][a] = -1
			}
		}
	}
}

func (m *ctx) makeErrorMap() (float64, int) {
	var e float64
	maxErr := float64(xres * yres * 256)
	pixels := 0
	for y := 0; y < yres; y++ {
		for x := 0; x < xres; x++ {
			i := (x + y*xres) * 3
			diff := m.compareCols(x, y, m.resultMap[i], m.resultMap[i+1], m.resultMap[i+2])
			m.errorMap[i], m.errorMap[i+1], m.errorMap[i+2] = byte(diff), byte(diff), byte(diff)
			e += float64(diff)
			if diff > 10 {
				pixels++
			}
		}
	}
	return e / maxErr * 100, pixels
}

func rgbToLuma(rgb []float64) float64 {
	return rgb[0]*weightsRGB[0] + rgb[1]*weightsRGB[1] + rgb[2]*weightsRGB[2]
}

func rgbToHSL(rgb, hsl []float64) {
	mx, mn := 0.0, 255.0
	if rgb[0] >= mx {
		mx = rgb[0]
	}
	if rgb[1] >= mx {
		mx = rgb[1]
	}
	if rgb[2] >= mx {
		mx = rgb[2]
	}
	if rgb[0] <= mn {
		mn = rgb[0]
	}
	if rgb[1] <= mn {
		mn = rgb[1]
	}
	if rgb[2] <= mn {
		mn = rgb[2]
	}
	c := mx - mn
	h := 0.0
	if c != 0 {
		if mx == rgb[0] {
			h = (rgb[1] - rgb[2]) * 60 / c
		}
		if mx == rgb[1] {
			h = (rgb[2]-rgb[0])*60/c + 120
		}
		if mx == rgb[2] {
			h = (rgb[0]-rgb[1])*60/c + 240
		}
	}
	h = math.Mod(h, 360)
	l := rgbToLuma(rgb)
	var s float64
	if l == 0 || c == 0 {
		s = 0
	} else {
		s = 255 - (255 * mn / l)
	}
	hsl[0], hsl[1], hsl[2] = h, s, l
}

func rgbToYUV(rgb, yuv []float64) {
	y := 0.299*rgb[0] + 0.587*rgb[1] + 0.114*rgb[2]
	u := (rgb[2] - y) * 0.493
	v := (rgb[0] - y) * 0.877
	yuv[0], yuv[1], yuv[2] = y, u, v
}

func (m *ctx) findUsedColors() {
	m.diffLUT = make([]int32, xres*yres*16*3)
	m.absLUT = make([]int32, xres*yres*16)
	for y := 0; y < yres; y++ {
		for x := 0; x < xres; x++ {
			best := int64(-1)
			bestCol := 0
			p := (y*xres + x) * 3
			for a := 0; a < 16; a++ {
				rd := int((float64(m.data[p]) - m.dest[a][0]) * weightsRGB[0])
				gd := int((float64(m.data[p+1]) - m.dest[a][1]) * weightsRGB[1])
				bd := int((float64(m.data[p+2]) - m.dest[a][2]) * weightsRGB[2])
				diff := int64(iabs(rd) + iabs(gd) + iabs(bd))
				l := ((y*xres+x)*16 + a) * 3
				m.diffLUT[l], m.diffLUT[l+1], m.diffLUT[l+2] = int32(rd), int32(gd), int32(bd)
				m.absLUT[(y*xres+x)*16+a] = int32(diff)
				if diff < best || best < 0 {
					best = diff
					bestCol = a
				}
			}
			m.usedColors[y][x/8][bestCol]++
		}
	}
}

func (m *ctx) diff(pixel, col, c int) int { return int(m.diffLUT[(pixel*16+col)*3+c]) }

func (m *ctx) loadIfliDrl(buf0 []byte) error {
	m.o.Prepare = false
	buf := make([]byte, 65536)
	pic := make([]byte, 65536)
	copy(buf, buf0[:min(len(buf0), 64000)])
	if len(buf0) == 0 {
		return errors.New("error while reading input file")
	}
	bgcol := 0
	if m.o.In == InIFLI {
		switch {
		case string(buf[0x3ea:0x3ea+14]) == string(headerGunpaint[:14]):
			bgcol = int(buf[0x3f42])
			copy(pic[0x0000:], buf[0x0002:0x0002+0x4000])
			copy(pic[0x43e8:], buf[0x4402:0x4402+0x4000])
			copy(pic[0x4000:], buf[0x4002:0x4002+0x0400])
		case string(buf[0:14]) != string(headerFunpaint[:14]):
			return errors.New("unknown file format")
		default:
			if buf[0x10] != 0 {
				pkb := buf[0x11]
				src, dest := 0x12, 0
				for dest < 0x8400 {
					if src >= len(buf)-2 {
						return errors.New("broken Funpaint file")
					}
					if buf[src] == pkb {
						src++
						cnt := int(buf[src])
						src++
						val := buf[src]
						src++
						for cnt > 0 {
							if dest < len(pic) {
								pic[dest] = val
							}
							dest++
							cnt--
						}
					} else {
						pic[dest] = buf[src]
						dest++
						src++
					}
				}
			} else {
				copy(pic[0:], buf[0x12:0x12+0x8400])
			}
			bgcol = int(pic[0x3f40])
		}
		bgcol = 0
	} else {
		copy(pic[0:], buf[2:2+0x8000])
		bgcol = int(pic[0x2740]) & 15 // the original reads past its palette for values above 15
	}
	_ = bgcol
	for frame := 0; frame < 2; frame++ {
		for y := 0; y < yres; y++ {
			for x := 0; x < xres; x += 8 {
				var multi1, multi2, colram int
				var b byte
				if m.o.In == InIFLI {
					v := pic[(y&7)*0x400+frame*0x43e8+x/8+(y>>3)*40]
					multi1, multi2 = int(v>>4), int(v&0xf)
					colram = int(pic[x/8+(y>>3)*40+0x4000] & 0xf)
					b = pic[(y&7)+(y>>3)*0x140+x+0x2000+frame*0x43e8]
				} else {
					colram = int(pic[x/8+(y>>3)*40] & 0xf)
					multi1 = int(pic[x/8+(y>>3)*40+0x400] >> 4)
					multi2 = int(pic[x/8+(y>>3)*40+0x400] & 0xf)
					b = pic[(y&7)+(y>>3)*0x140+x+frame*0x2000+0x800]
				}
				for shift := 0; shift < 8; shift += 2 {
					pos := (y*xres + x + shift) * 3
					var color int
					switch b & 0xc0 {
					case 0x00:
						color = bgcol
					case 0x40:
						color = multi1
					case 0x80:
						color = multi2
					default:
						color = colram
					}
					d := m.dest[color]
					if !m.o.Rastered {
						if frame == 0 {
							for c := 0; c < 3; c++ {
								m.source[pos+c] = toByte(d[c])
								m.source[pos+3+c] = toByte(d[c])
							}
						} else {
							for c := 0; c < 3; c++ {
								m.source[pos+c] = toByte((d[c] + float64(m.source[pos+3+c])) / 2)
							}
							if x+shift < xres-2 {
								for c := 0; c < 3; c++ {
									m.source[pos+3+c] = toByte((d[c] + float64(m.source[pos+6+c])) / 2)
								}
							}
						}
					} else {
						pos += frame * 3
						for c := 0; c < 3; c++ {
							m.source[pos+c] = toByte(d[c])
						}
					}
					b <<= 2
				}
			}
		}
	}
	return nil
}
