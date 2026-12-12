package fli

// Sizes of the editor files.
const (
	NUFLISize  = 23042
	MUFLISize  = 21826
	MUIFLISize = 44034
)

// UnderlayFile writes NUFLI Editor (.nuf), MUFLI Editor (.muf) and MUIFLI Editor (.mui) files, laid out so that
// reading the file gives exactly the converter's picture (apart from sprite bytes several lines have to share).
type UnderlayFile struct {
	Bytes     []byte
	Conflicts int // sprite bytes whose value had to be shared by lines that wanted different ones
	nufli     bool
	use       []byte // 0 free, 1 fixed data, 2 kept free if possible, 3 sprite data
	owner     []int
	shift     int
	prg       bool // memory image for FlipperJ's displayer: sprites restarted every 42 lines
	layout    bool // NUFLI memory layout
}

func newUnderlayFile(nufli, prg bool) *UnderlayFile {
	u := &UnderlayFile{nufli: nufli, prg: prg, layout: nufli || prg}
	size := MUFLISize
	if u.layout {
		size = NUFLISize
	} else {
		u.shift = 0x100
	}
	u.Bytes = make([]byte, size)
	u.use = make([]byte, size)
	u.owner = make([]int, size)
	u.Bytes[1] = 0x21
	if u.layout {
		u.Bytes[1] = 0x20
	}
	u.use[0], u.use[1] = 1, 1
	return u
}

// BuildUnderlayFile: NUFLI or MUFLI editor file.
func BuildUnderlayFile(f *UFrame) *UnderlayFile {
	u := newUnderlayFile(f.NUFLI, false)
	u.write(f)
	return u
}

func underlayForDisplayer(f *UFrame) *UnderlayFile {
	u := newUnderlayFile(f.NUFLI, true)
	u.write(f)
	return u
}

// MUIFLIFile: frame 1 at the start, frame 2 split into the free space as the MUIFLI Editor stores it.
func MUIFLIFile(a, b []byte) []byte {
	out := make([]byte, MUIFLISize)
	copy(out, a[:MUFLISize])
	copy(out[0x8002:], b[2:2+0x2c00])
	copy(out[0x5602:], b[0x2c02:0x2c02+0x2900])
	return out
}

func (u *UnderlayFile) screen(y int) int { return nufScreen(y) - u.shift }

func (u *UnderlayFile) bitmapBase(y int) int {
	if u.layout {
		if y < 128 {
			return 0x4002
		}
		return 2
	}
	return 0x3f02 - ((y & 128) << 7)
}

func displayerSpriteLine(y, column int) int { return ((y+5)>>1)%21*3 + column }

func (u *UnderlayFile) line(y, column int) int {
	if u.prg {
		return displayerSpriteLine(y, column)
	}
	return spriteLine(y, column)
}

func (u *UnderlayFile) pointerOffset(slot int) int {
	if u.layout {
		if slot == 7 {
			return 0x3ff
		}
		return 0x3f8 + slot
	}
	return 0x3f9 + slot - 1
}

func (u *UnderlayFile) blockBase(y int) int {
	b := 124
	if u.layout {
		b = 128
	}
	return b - ((y & 128) << 1)
}

func (u *UnderlayFile) maxBlock() int {
	if u.layout {
		return (len(u.Bytes)-2)/64 - 1
	}
	return 339
}

func (u *UnderlayFile) fixed(off, v int) {
	u.Bytes[off] = byte(v)
	u.use[off] = 1
}

func (u *UnderlayFile) write(f *UFrame) {
	x0 := 3
	if u.nufli {
		x0 = 0
	}
	for y := 0; y < 200; y++ {
		s, bm := u.screen(y), u.bitmapBase(y)
		for cx := x0; cx < 40; cx++ {
			k := ucell(y, cx)
			off := (y>>3)*40 + cx
			grey := u.nufli && cx < 3 && greyBugLine(y)
			if grey {
				u.fixed(s+off, 0xFF)
			} else {
				u.fixed(s+off, f.FG[k]<<4|(f.BG[k]&15))
			}
			v := 0
			for px := 0; px < 8; px++ {
				if f.Bits[y*320+cx*8+px] {
					v |= 0x80 >> px
				}
			}
			u.fixed(bm+(off<<3)+(y&7), v)
		}
	}
	if !u.prg {
		u.writeEditorExtras(f)
	}
	var screens []int
	for y := 0; y < 200; y++ {
		s := u.screen(y)
		found := false
		for _, v := range screens {
			if v == s {
				found = true
			}
		}
		if !found {
			screens = append(screens, s)
		}
	}
	slots := []int{1, 2, 3, 4, 5, 6}
	if u.layout {
		slots = []int{0, 1, 2, 3, 4, 5, 6, 7}
	}
	for _, s := range screens {
		for _, slot := range slots {
			u.fixed(s+u.pointerOffset(slot), 0)
		}
	}
	for _, s := range screens {
		for _, slot := range slots {
			var lines []int
			for y := 0; y < 200; y++ {
				if u.screen(y) == s {
					lines = append(lines, y)
				}
			}
			base := u.blockBase(lines[0])
			block := u.chooseBlock(lines, base, slot)
			u.fixed(s+u.pointerOffset(slot), block-base)
			for _, y := range lines {
				for c := 0; c < 3; c++ {
					off := 2 + (block << 6) + u.line(y, c)
					v := uSpriteByte(f, y, slot, c)
					if u.use[off] == 3 && int(u.Bytes[off]) != v {
						u.Conflicts++
					}
					u.Bytes[off] = byte(v)
					u.use[off] = 3
					u.owner[off] = spriteID(slot, y, c)
				}
			}
		}
	}
}

func (u *UnderlayFile) writeEditorExtras(f *UFrame) {
	table := 0x302
	if u.nufli {
		table = 0x402
	}
	for st := 1; st <= 6; st++ {
		for p := 0; p < upairs; p++ {
			u.fixed(table+spriteTable(st-1)+p, f.StripColour[st][p]&15)
		}
	}
	if u.nufli {
		u.fixed(0x1ff9, f.BugHires)
		u.fixed(0x1ff3, f.BugMC1)
		u.fixed(0x1ff8, f.BugMC2)
		u.fixed(0x1ff2, f.BugMC3)
		for i := 0x1002; i < 0x1402; i++ {
			if u.use[i] == 0 {
				u.use[i] = 2
			}
		}
		return
	}
	for p := 0; p < upairs; p++ {
		v := 0
		for st := 1; st <= 6; st++ {
			if f.Multicolour[st][p] {
				v |= 1 << st
			}
		}
		u.fixed(0x1202+p, v)
	}
	u.fixed(0x1ef3, f.MC1)
	u.fixed(0x1ef2, f.MC3)
}

func spriteID(slot, y, c int) int { return 1 + (slot*128+upair(y))*4 + c }

func (u *UnderlayFile) chooseBlock(lines []int, base, slot int) int {
	best := -1
	bestCost := int64(1) << 62
	from, to := max(0, base), min(u.maxBlock(), base+255)
	for b := from; b <= to; b++ {
		if 2+(b<<6)+63 >= len(u.Bytes) {
			break
		}
		var cost int64
		for _, y := range lines {
			for c := 0; c < 3 && cost < bestCost; c++ {
				off := 2 + (b << 6) + u.line(y, c)
				switch u.use[off] {
				case 1:
					cost += 1_000_000
				case 2:
					cost += 5
				case 3:
					if u.owner[off] != spriteID(slot, y, c) {
						cost += 1000
					}
				default:
					cost++
				}
			}
		}
		if cost < bestCost {
			bestCost, best = cost, b
		}
	}
	return best
}

func uSpriteByte(f *UFrame, y, slot, c int) int {
	v := 0
	row := y * 320
	if !f.NUFLI && slot == 0 {
		return 0xFF
	}
	if !f.NUFLI && slot == 7 {
		return 0
	}
	if f.NUFLI && slot == 0 {
		for b := 0; b < 8; b++ {
			if f.Sprite[row+c*8+b]&1 != 0 {
				v |= 0x80 >> b
			}
		}
		return v
	}
	if f.NUFLI && slot == 7 {
		for b := 0; b < 4; b++ {
			v |= ((f.Sprite[row+c*8+b*2] >> 1) & 3) << (6 - 2*b)
		}
		return v
	}
	x0 := 24 + (slot-1)*48 + c*16
	mc := !f.NUFLI && f.Multicolour[slot][upair(y)]
	if mc {
		for b := 0; b < 4; b++ {
			v |= (f.Sprite[row+x0+b*4] & 3) << (6 - 2*b)
		}
	} else {
		for b := 0; b < 8; b++ {
			if f.Sprite[row+x0+b*2]&1 != 0 {
				v |= 0x80 >> b
			}
		}
	}
	return v
}
