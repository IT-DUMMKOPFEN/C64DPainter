package fli

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// C64Picture: a picture read from a C64 file as 320×200 palette indices (multicolour pixels stored twice).
// Interlace pictures have a second frame.
type C64Picture struct {
	Format     string
	Frame1     []int
	Frame2     []int
	Multicolor bool
}

// Render: 320×200 pixels (0xRRGGBB); interlace frames are averaged.
func (p *C64Picture) Render(pal *Palette) []uint32 {
	out := make([]uint32, W*H)
	for i := range out {
		a := pal.RGB[p.Frame1[i]&15]
		if p.Frame2 == nil {
			out[i] = uint32(a)
			continue
		}
		b := pal.RGB[p.Frame2[i]&15]
		r := (((a >> 16) & 0xFF) + ((b >> 16) & 0xFF)) >> 1
		g := (((a >> 8) & 0xFF) + ((b >> 8) & 0xFF)) >> 1
		bl := ((a & 0xFF) + (b & 0xFF)) >> 1
		out[i] = uint32(r<<16 | g<<8 | bl)
	}
	return out
}

// C64Extensions: file extensions of all readable C64 formats.
var C64Extensions = []string{"kla", "koa", "gig", "art", "aas", "hpi", "ocp", "mpic", "drz", "drp", "drl", "dlp",
	"fli", "fd2", "bml", "flg", "fed", "afl", "gun", "ifl", "fun", "fp2", "nuf", "nup", "muf", "mup", "mui"}

// FLIBugColumns: leftmost character columns an FLI picture cannot use.
const FLIBugColumns = 3

func extension(name string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
}

// IsC64File: the name has an extension of a readable C64 format.
func IsC64File(name string) bool {
	e := extension(name)
	for _, x := range C64Extensions {
		if x == e {
			return true
		}
	}
	return false
}

func sb(d []byte, i int) int { return int(int8(d[i])) } // Java's signed byte

// ReadC64 reads a C64 picture; the format is chosen by extension and size (layouts as documented by RECOIL).
func ReadC64(fileName string, d []byte) (*C64Picture, error) {
	n := len(d)
	ext := extension(fileName)
	switch ext {
	case "kla", "koa", "gig":
		if n == 10001 {
			return mcPic("Koala Painter", d, 0, 0x1f40, 0x2328, sb(d, 0x2710)), nil
		}
		if n >= 10003 && n <= 10010 {
			return mcPic("Koala Painter", d, 2, 0x1f42, 0x232a, sb(d, 0x2712)), nil
		}
	case "art", "aas", "hpi":
		if n == 9002 || n == 9003 || n == 9009 {
			return hiresPic("Art Studio", d, 2, 0x1f42, false), nil
		}
	case "ocp", "mpic":
		if n == 10018 {
			return mcPic("Advanced Art Studio", d, 2, 0x1f42, 0x233a, sb(d, 0x232b)), nil
		}
	case "drz", "drp":
		u, err := unpackDrazPaint(d, "DRAZPAINT 1.4", 10051)
		if err != nil {
			return nil, err
		}
		return mcPic("Drazpaint", u, 0x802, 0x402, 2, sb(u, 0x2742)), nil
	case "drl", "dlp":
		u, err := unpackDrazPaint(d, "DRAZLACE! 1.0", 18242)
		if err != nil {
			return nil, err
		}
		shift := int(u[0x2744])
		if shift > 1 {
			break
		}
		bg := sb(u, 0x2742)
		f1, f2 := make([]int, W*H), make([]int, W*H)
		mcFrame(u, 0x802, 0x402, 2, constant(bg), false, false, 0, f1)
		mcFrame(u, 0x2802, 0x402, 2, constant(bg), false, false, shift, f2)
		return &C64Picture{"Drazlace", f1, f2, true}, nil
	case "fli", "fd2", "bml", "flg", "fed":
		if n == 17218 && loadAddress(d) == 0x3C00 && ext == "fli" {
			return flipperJPic("FLI (FlipperJ)", d, true, false), nil
		}
		if n == 17409 || n == 17218 {
			return fliPic("FLI", d, 0x2402, 0x402, 2, constant(0)), nil
		}
		if n == 17474 || n == 17665 || n == 17666 {
			bg := make([]int, 200)
			off := 2
			if ext == "fed" {
				off = 8
			}
			for y := range bg {
				bg[y] = int(d[off+y]) & 15
			}
			name := "FLI Graph"
			if ext == "fed" {
				name = "FLI Editor"
			}
			return fliPic(name, d, 0x2502, 0x502, 0x102, bg), nil
		}
		if n == 17410 {
			return fliPic("FLI", d, 0x2402, 0x402, 2, constant(sb(d, 0x4381))), nil
		}
	case "afl":
		if n == 17218 && loadAddress(d) == 0x3C00 {
			return flipperJPic("AFLI (FlipperJ)", d, false, false), nil
		}
		if n == 16385 {
			return hiresPic("AFLI", d, 0x2002, 2, true), nil
		}
	case "gun", "ifl":
		if n == 33602 && loadAddress(d) == 0x3C00 {
			return flipperJPic("IFLI (FlipperJ)", d, true, true), nil
		}
		if n == 33602 || n == 33603 {
			bg := make([]int, 200)
			for y := range bg {
				o := 0x47fd
				if y < 177 {
					o = 0x3f51 + y
				} else if y < 197 {
					o = 0x47ea - 177 + y
				}
				bg[y] = int(d[o]) & 15
			}
			f1, f2 := make([]int, W*H), make([]int, W*H)
			mcFrame(d, 0x2002, 2, 0x4002, bg, true, false, 0, f1)
			mcFrame(d, 0x6402, 0x4402, 0x4002, bg, true, false, 1, f2)
			return &C64Picture{"Gunpaint", f1, f2, true}, nil
		}
	case "fun", "fp2":
		u, err := unpackFunpaint(d)
		if err != nil {
			return nil, err
		}
		f1, f2 := make([]int, W*H), make([]int, W*H)
		mcFrame(u, 0x2012, 0x12, 0x4012, constant(0), true, false, 0, f1)
		mcFrame(u, 0x63fa, 0x43fa, 0x4012, constant(0), true, false, 1, f2)
		return &C64Picture{"Funpaint", f1, f2, true}, nil
	case "nuf":
		if n == 23042 {
			return nufliPic(d)
		}
	case "nup":
		if n >= 7 && d[2] == 0xFD {
			u, err := unpackBackwards(d, int(d[3]), 23042)
			if err != nil {
				return nil, err
			}
			return nufliPic(u)
		}
	case "muf":
		if n == 21826 {
			return mufliPic("MUFLI Editor", d, nil)
		}
	case "mup":
		if n >= 6 {
			u, err := unpackBackwards(d, int(d[2]), 21826)
			if err != nil {
				return nil, err
			}
			return mufliPic("MUFLI Editor", u, nil)
		}
	case "mui":
		if n == 44034 {
			second := make([]byte, 21826)
			copy(second[2:], d[0x8002:0x8002+0x2c00])
			copy(second[0x2c02:], d[0x5602:0x5602+0x2900])
			return mufliPic("MUIFLI Editor", d, second)
		}
	default:
		return nil, fmt.Errorf("%s: unknown C64 file type", filepath.Base(fileName))
	}
	return nil, fmt.Errorf("%s: %d bytes do not fit the expected C64 file format", filepath.Base(fileName), n)
}

func constant(c int) []int {
	bg := make([]int, 200)
	for i := range bg {
		bg[i] = c & 15
	}
	return bg
}

func mcPic(name string, d []byte, bitmap, screen, colour, bg int) *C64Picture {
	f := make([]int, W*H)
	mcFrame(d, bitmap, screen, colour, constant(bg), false, false, 0, f)
	return &C64Picture{name, f, nil, true}
}

func fliPic(name string, d []byte, bitmap, screens, colour int, bg []int) *C64Picture {
	f := make([]int, W*H)
	mcFrame(d, bitmap, screens, colour, bg, true, false, 0, f)
	return &C64Picture{name, f, nil, true}
}

// mcFrame draws a multicolour bitmap. fli: one screen per pixel line inside a character row; flipperJ: FlipperJ's
// displayer (line 0 without FLI bug, lines 197..199 repeat line 196, bug cells show $FF and light grey).
func mcFrame(d []byte, bitmap, screen, colour int, background []int, fli, flipperJ bool, shift int, out []int) {
	for y := 0; y < 200; y++ {
		bg := background[y]
		screenLine := screen
		if fli {
			yy := y
			if flipperJ {
				yy = min(y, 196)
			}
			screenLine += (yy & 7) << 10
		}
		bugLine := fli && (!flipperJ || y >= 1)
		for x := 0; x < 320; x++ {
			sx := x - shift
			var c int
			if sx < 0 || (bugLine && !flipperJ && sx < FLIBugColumns*8) {
				c = bg
			} else {
				cell := (y>>3)*40 + (sx >> 3)
				bug := bugLine && flipperJ && sx < FLIBugColumns*8
				scr := 0xFF
				if !bug {
					scr = int(d[screenLine+cell])
				}
				pair := int(d[bitmap+cell*8+(y&7)]) >> (6 - (sx & 6)) & 3
				switch pair {
				case 0:
					c = bg
				case 1:
					c = scr >> 4
				case 2:
					c = scr & 15
				default:
					if bug {
						c = 15
					} else {
						c = int(d[colour+cell]) & 15
					}
				}
			}
			out[y*320+x] = c
		}
	}
}

func loadAddress(d []byte) int {
	if len(d) < 2 {
		return -1
	}
	return int(d[0]) | int(d[1])<<8
}

// flipperJPic: FlipperJ's raw file, load address $3C00.
func flipperJPic(name string, d []byte, multicolor, interlaced bool) *C64Picture {
	f1 := make([]int, W*H)
	if !multicolor {
		for y := 0; y < 200; y++ {
			screenLine := 0x402 + ((min(y, 196) & 7) << 10)
			for x := 0; x < 320; x++ {
				cell := (y>>3)*40 + (x >> 3)
				v := int(d[screenLine+cell])
				if y >= 1 && x < FLIBugColumns*8 {
					v = 0xFF
				}
				bit := int(d[0x2402+cell*8+(y&7)]) >> (7 - (x & 7)) & 1
				if bit == 0 {
					f1[y*320+x] = v & 15
				} else {
					f1[y*320+x] = v >> 4
				}
			}
		}
		return &C64Picture{name, f1, nil, false}
	}
	mcFrame(d, 0x2402, 0x402, 2, constant(sb(d, 0x3F2)), true, true, 0, f1)
	if !interlaced {
		return &C64Picture{name, f1, nil, true}
	}
	f2 := make([]int, W*H)
	mcFrame(d, 0x6402, 0x4402, 2, constant(sb(d, 0x3F3)), true, true, 1, f2)
	return &C64Picture{name, f1, f2, true}
}

func hiresPic(name string, d []byte, bitmap, screen int, afli bool) *C64Picture {
	f := make([]int, W*H)
	for y := 0; y < 200; y++ {
		screenLine := screen
		if afli {
			screenLine += (y & 7) << 10
		}
		for x := 0; x < 320; x++ {
			cell := (y>>3)*40 + (x >> 3)
			v := int(d[screenLine+cell])
			c := 0
			if !(afli && x < FLIBugColumns*8) {
				bit := int(d[bitmap+cell*8+(y&7)]) >> (7 - (x & 7)) & 1
				if bit == 0 {
					c = v & 15
				} else {
					c = v >> 4
				}
			}
			f[y*320+x] = c
		}
	}
	return &C64Picture{name, f, nil, false}
}

// nufScreen: file offset of the screen RAM used by picture line y (NUFLI layout).
func nufScreen(y int) int {
	if y < 128 {
		return 0x2002 + ((((^y) >> 1) & 7) << 10)
	}
	b := 0
	if y >= 168 {
		b = 1
	}
	return 2 + ((((y >> 1) + b) & 3) << 10)
}

func spriteTable(sprite int) int { return ((sprite & 6) << 9) + ((sprite & 1) << 7) }

var errSprite = errors.New("broken sprite pointer")

func spriteByteAt(d []byte, block, y, column int) (int, error) {
	if block < 0 || (block<<6)+2+63 >= len(d) {
		return 0, errSprite
	}
	return int(d[2+(block<<6)+spriteLine(y, column)]), nil
}

// spriteLine: which of the 21 sprite lines a picture line shows (sprite crunching makes it wrap in the block).
func spriteLine(y, column int) int {
	k := 2
	if y < 123 {
		k = 0
	} else if y < 165 {
		k = 1
	}
	return (((y+47)>>1)*3 + column + k) & 63
}

func nufliPic(d []byte) (*C64Picture, error) {
	f := make([]int, W*H)
	var sc [10]int
	sc[0] = sb(d, 0x1ff9)
	for i := 0; i < 6; i++ {
		sc[1+i] = sb(d, 0x402+spriteTable(i))
	}
	sc[7] = sb(d, 0x1ff3)
	sc[8] = sb(d, 0x1ff8)
	sc[9] = sb(d, 0x1ff2)
	for y := 0; y < 200; y++ {
		if y > 0 {
			for i := 0; i < 6; i++ {
				b := int(d[0x402+spriteTable(i)+((y+1)>>1)])
				this := y&1 == 0
				if i == 0 {
					this = y&1 == 1
				}
				switch b >> 4 {
				case 0:
					if y&1 != 0 {
						sc[1+i] = b
					}
				case 5:
					if this {
						sc[7] = b
					}
				case 6:
					if this {
						sc[9] = b
					}
				case 7:
					if this {
						sc[0] = b
					}
				case 14:
					if this {
						sc[8] = b
					}
				}
			}
		}
		screen := nufScreen(y)
		for x := 0; x < 320; x++ {
			column := x >> 3
			offset := (y&^7)*5 + column
			c := 0xFF
			if column >= 3 || y&6 == 0 {
				c = int(d[screen+offset])
			}
			base := 2
			if y < 128 {
				base = 0x4002
			}
			bit := int(d[base+(offset<<3)+(y&7)]) >> (7 - (x & 7)) & 1
			if bit != 0 {
				c >>= 4
			} else if column < 39 {
				sprite := (3 + column) / 6
				block := 128 - ((y & 128) << 1) + int(d[screen+0x3f8+sprite])
				sx := x
				if column >= 3 {
					sx = ((x - 24) >> 1) % 24
				}
				b, err := spriteByteAt(d, block, y, sx>>3)
				if err != nil {
					return nil, err
				}
				if (b>>(7-(sx&7)))&1 != 0 {
					c = sc[sprite]
				} else if column < 3 {
					block = 128 - ((y & 128) << 1) + int(d[screen+0x3ff])
					pb, err := spriteByteAt(d, block, y, column)
					if err != nil {
						return nil, err
					}
					pair := pb >> (6 - (x & 6)) & 3
					if pair != 0 {
						c = sc[6+pair]
					}
				}
			}
			f[y*320+x] = c & 15
		}
	}
	return &C64Picture{"NUFLI Editor", f, nil, false}, nil
}

func mufliPic(name string, d, second []byte) (*C64Picture, error) {
	f1 := make([]int, W*H)
	if err := mufliFrame(d, f1); err != nil {
		return nil, err
	}
	if second == nil {
		return &C64Picture{name, f1, nil, false}, nil
	}
	f2 := make([]int, W*H)
	if err := mufliFrame(second, f2); err != nil {
		return nil, err
	}
	return &C64Picture{name, f1, f2, false}, nil
}

func mufliFrame(d []byte, out []int) error {
	for y := 0; y < 200; y++ {
		screen := nufScreen(y) - 0x100
		pair := (y + 1) >> 1
		for x := 0; x < 320-FLIBugColumns*8; x++ {
			column := x >> 3
			offset := (y&^7)*5 + FLIBugColumns + column
			c := int(d[screen+offset])
			bit := int(d[0x3f02-((y&128)<<7)+(offset<<3)+(y&7)]) >> (7 - (x & 7)) & 1
			if bit != 0 {
				c >>= 4
			} else if column < 36 {
				sprite := column / 6
				block := 124 - ((y & 128) << 1) + int(d[screen+0x3f9+sprite])
				if block >= 340 {
					return errSprite
				}
				b, err := spriteByteAt(d, block, y, (column>>1)%3)
				if err != nil {
					return err
				}
				own := int(d[0x302+spriteTable(sprite)+pair])
				if (int(d[0x1202+pair])>>sprite)&2 != 0 {
					switch b >> (((^x) >> 1) & 6) & 3 {
					case 1:
						c = sb(d, 0x1ef3)
					case 2:
						c = own
					case 3:
						c = sb(d, 0x1ef2)
					}
				} else if (b>>(((^x)>>1)&7))&1 != 0 {
					c = own
				}
			}
			out[y*320+FLIBugColumns*8+x] = c & 15
		}
	}
	return nil
}

var errShort = errors.New("compressed C64 file ends too early")

// unpackBackwards: NUFLI/MUFLI editor compression, read from the end; escape byte, count (0 = 256), value.
func unpackBackwards(d []byte, escape, size int) ([]byte, error) {
	out := make([]byte, size)
	pos, o := len(d), size-1
	for o >= 2 {
		if pos <= 2 {
			return nil, errShort
		}
		pos--
		b := d[pos]
		count := 1
		if int(b) == escape {
			if pos <= 3 {
				return nil, errShort
			}
			pos--
			count = int(d[pos])
			if count == 0 {
				count = 256
			}
			pos--
			b = d[pos]
		}
		for i := 0; i < count && o >= 2; i++ {
			out[o] = b
			o--
		}
	}
	return out, nil
}

func unpackDrazPaint(d []byte, signature string, size int) ([]byte, error) {
	if len(d) > 16 && startsWith(d, 2, signature) {
		return unpackRLE(d, 16, int(d[15]), 2, size)
	}
	if len(d) != size {
		return nil, fmt.Errorf("not a %s file: %d bytes", strings.Fields(signature)[0], len(d))
	}
	return d, nil
}

func unpackFunpaint(d []byte) ([]byte, error) {
	if len(d) < 18 || !startsWith(d, 2, "FUNPAINT (MT) ") {
		return nil, errors.New("not a Funpaint file")
	}
	if d[16] != 0 {
		return unpackRLE(d, 18, int(d[17]), 18, 33694)
	}
	if len(d) != 33694 {
		return nil, fmt.Errorf("Funpaint file has %d bytes, expected 33694", len(d))
	}
	return d, nil
}

func unpackRLE(d []byte, pos, escape, start, size int) ([]byte, error) {
	out := make([]byte, size)
	o := start
	for o < size {
		if pos >= len(d) {
			return nil, errShort
		}
		b := d[pos]
		pos++
		count := 1
		if int(b) == escape {
			if pos+1 >= len(d) {
				return nil, errShort
			}
			count = int(d[pos])
			b = d[pos+1]
			pos += 2
		}
		for i := 0; i < count && o < size; i++ {
			out[o] = b
			o++
		}
	}
	return out, nil
}

func startsWith(d []byte, pos int, s string) bool {
	if len(d) < pos+len(s) {
		return false
	}
	return string(d[pos:pos+len(s)]) == s
}
