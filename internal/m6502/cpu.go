// Package m6502 is a cycle-exact NMOS 6502/6510 CPU: every bus access is one cycle, including the dummy
// reads and writes of the real chip, so a machine around it can stall the CPU (VIC badlines) and see each
// write at the cycle it happens. Undocumented opcodes that music players use are included.
package m6502

// Bus is the machine around the CPU. Every call is one clock cycle.
type Bus interface {
	Read(addr uint16) byte
	Write(addr uint16, v byte)
	// IRQAt reports whether the IRQ line was low at the given cycle.
	IRQAt(cycle uint64) bool
	// Cycle is the number of the cycle the next access will happen in (after stalls).
	Cycle() uint64
}

// Flags
const (
	FlagC = 1 << iota
	FlagZ
	FlagI
	FlagD
	FlagB
	FlagU
	FlagV
	FlagN
)

// CPU is the processor state.
type CPU struct {
	A, X, Y, S, P byte
	PC            uint16
	Jammed        bool
	bus           Bus
	cur, pen      uint64 // cycle of the last and of the second to last access
}

// New CPU on a bus.
func New(b Bus) *CPU { return &CPU{bus: b, S: 0xFF, P: FlagU | FlagI} }

func (c *CPU) rd(a uint16) byte {
	v := c.bus.Read(a)
	c.pen, c.cur = c.cur, c.bus.Cycle()-1
	return v
}

func (c *CPU) wr(a uint16, v byte) {
	c.bus.Write(a, v)
	c.pen, c.cur = c.cur, c.bus.Cycle()-1
}

func (c *CPU) push(v byte) { c.wr(0x100|uint16(c.S), v); c.S-- }
func (c *CPU) pull() byte  { c.S++; return c.rd(0x100 | uint16(c.S)) }

func (c *CPU) setZN(v byte) {
	c.P &^= FlagZ | FlagN
	if v == 0 {
		c.P |= FlagZ
	}
	c.P |= v & FlagN
}

func (c *CPU) flag(f byte, on bool) {
	if on {
		c.P |= f
	} else {
		c.P &^= f
	}
}

// IRQ runs the interrupt sequence (7 cycles).
func (c *CPU) irq() {
	c.rd(c.PC)
	c.rd(c.PC)
	c.push(byte(c.PC >> 8))
	c.push(byte(c.PC))
	c.push((c.P | FlagU) &^ FlagB)
	c.P |= FlagI
	lo := c.rd(0xFFFE)
	hi := c.rd(0xFFFF)
	c.PC = uint16(hi)<<8 | uint16(lo)
}

// Step executes one instruction, or the interrupt sequence when an IRQ is due.
func (c *CPU) Step() {
	if c.Jammed {
		c.rd(0xFFFF)
		return
	}
	op := c.rd(c.PC)
	c.PC++
	iBefore := c.P & FlagI
	c.exec(op)
	// the IRQ line is sampled in the second to last cycle of an instruction; CLI, SEI and PLP act after it
	iFlag := c.P & FlagI
	if op == 0x58 || op == 0x78 || op == 0x28 {
		iFlag = iBefore
	}
	if iFlag == 0 && c.bus.IRQAt(c.pen) {
		c.irq()
	}
}

// --- addressing ---------------------------------------------------------------------------------

func (c *CPU) fetch() byte { v := c.rd(c.PC); c.PC++; return v }

func (c *CPU) fetch16() uint16 {
	lo := c.fetch()
	hi := c.fetch()
	return uint16(hi)<<8 | uint16(lo)
}

func (c *CPU) aZp() uint16 { return uint16(c.fetch()) }

func (c *CPU) aZpI(i byte) uint16 {
	z := c.fetch()
	c.rd(uint16(z))
	return uint16(z + i)
}

// aAbsI: absolute indexed; write = always the extra cycle.
func (c *CPU) aAbsI(i byte, write bool) uint16 {
	base := c.fetch16()
	a := base + uint16(i)
	if write || a&0xFF00 != base&0xFF00 {
		c.rd(base&0xFF00 | a&0x00FF)
	}
	return a
}

func (c *CPU) aIndX() uint16 {
	z := c.fetch()
	c.rd(uint16(z))
	z += c.X
	lo := c.rd(uint16(z))
	hi := c.rd(uint16(z + 1))
	return uint16(hi)<<8 | uint16(lo)
}

func (c *CPU) aIndY(write bool) uint16 {
	z := c.fetch()
	lo := c.rd(uint16(z))
	hi := c.rd(uint16(z + 1))
	base := uint16(hi)<<8 | uint16(lo)
	a := base + uint16(c.Y)
	if write || a&0xFF00 != base&0xFF00 {
		c.rd(base&0xFF00 | a&0x00FF)
	}
	return a
}

// Addressing modes (ModeImp …) as used in Opcodes.
const (
	ModeImp, ModeAcc, ModeImm, ModeZp, ModeZpX, ModeZpY, ModeAbs, ModeAbsX, ModeAbsY, ModeIndX, ModeIndY, ModeRel, ModeInd = mImp, mAcc, mImm, mZp, mZpX, mZpY, mAbs, mAbsX, mAbsY, mIndX, mIndY, mRel, mInd
)

// mode numbers
const (
	mImp = iota
	mAcc
	mImm
	mZp
	mZpX
	mZpY
	mAbs
	mAbsX
	mAbsY
	mIndX
	mIndY
	mRel
	mInd
)

// addr returns the effective address for read (write=false) or write/RMW access.
func (c *CPU) addr(m int, write bool) uint16 {
	switch m {
	case mZp:
		return c.aZp()
	case mZpX:
		return c.aZpI(c.X)
	case mZpY:
		return c.aZpI(c.Y)
	case mAbs:
		return c.fetch16()
	case mAbsX:
		return c.aAbsI(c.X, write)
	case mAbsY:
		return c.aAbsI(c.Y, write)
	case mIndX:
		return c.aIndX()
	case mIndY:
		return c.aIndY(write)
	}
	panic("bad mode")
}

func (c *CPU) load(m int) byte {
	if m == mImm {
		return c.fetch()
	}
	return c.rd(c.addr(m, false))
}

// rmw runs a read-modify-write: read, write the old value, write the new one.
func (c *CPU) rmw(m int, f func(byte) byte) byte {
	if m == mAcc {
		c.rd(c.PC)
		c.A = f(c.A)
		return c.A
	}
	a := c.addr(m, true)
	v := c.rd(a)
	c.wr(a, v)
	n := f(v)
	c.wr(a, n)
	return n
}

// --- ALU ----------------------------------------------------------------------------------------

func (c *CPU) adc(v byte) {
	carry := uint16(c.P & FlagC)
	if c.P&FlagD != 0 {
		lo := uint16(c.A&0x0F) + uint16(v&0x0F) + carry
		hi := uint16(c.A&0xF0) + uint16(v&0xF0)
		bin := byte(uint16(c.A) + uint16(v) + carry)
		c.flag(FlagZ, bin == 0)
		if lo > 9 {
			lo += 6
		}
		if lo > 0x0F {
			hi += 0x10
		}
		c.flag(FlagN, hi&0x80 != 0)
		c.flag(FlagV, (^(c.A^v))&(c.A^byte(hi))&0x80 != 0)
		if hi > 0x90 {
			hi += 0x60
		}
		c.flag(FlagC, hi > 0xFF)
		c.A = byte(hi&0xF0) | byte(lo&0x0F)
		return
	}
	s := uint16(c.A) + uint16(v) + carry
	r := byte(s)
	c.flag(FlagV, (^(c.A^v))&(c.A^r)&0x80 != 0)
	c.flag(FlagC, s > 0xFF)
	c.A = r
	c.setZN(r)
}

func (c *CPU) sbc(v byte) {
	borrow := uint16(1 - (c.P & FlagC))
	s := uint16(c.A) - uint16(v) - borrow
	r := byte(s)
	if c.P&FlagD != 0 {
		lo := int(c.A&0x0F) - int(v&0x0F) - int(borrow)
		hi := int(c.A&0xF0) - int(v&0xF0)
		if lo < 0 {
			lo -= 6
			hi -= 0x10
		}
		if hi < 0 {
			hi -= 0x60
		}
		c.flag(FlagV, (c.A^v)&(c.A^r)&0x80 != 0)
		c.flag(FlagC, s < 0x100)
		c.setZN(r)
		c.A = byte(hi&0xF0) | byte(lo&0x0F)
		return
	}
	c.flag(FlagV, (c.A^v)&(c.A^r)&0x80 != 0)
	c.flag(FlagC, s < 0x100)
	c.A = r
	c.setZN(r)
}

func (c *CPU) cmp(r, v byte) {
	d := r - v
	c.flag(FlagC, r >= v)
	c.setZN(d)
}

func (c *CPU) asl(v byte) byte { c.flag(FlagC, v&0x80 != 0); v <<= 1; c.setZN(v); return v }
func (c *CPU) lsr(v byte) byte { c.flag(FlagC, v&1 != 0); v >>= 1; c.setZN(v); return v }
func (c *CPU) rol(v byte) byte {
	n := v<<1 | c.P&FlagC
	c.flag(FlagC, v&0x80 != 0)
	c.setZN(n)
	return n
}
func (c *CPU) ror(v byte) byte {
	n := v>>1 | (c.P&FlagC)<<7
	c.flag(FlagC, v&1 != 0)
	c.setZN(n)
	return n
}

func (c *CPU) branch(cond bool) {
	off := int8(c.fetch())
	if !cond {
		return
	}
	c.rd(c.PC)
	n := uint16(int(c.PC) + int(off))
	if n&0xFF00 != c.PC&0xFF00 {
		c.rd(c.PC&0xFF00 | n&0x00FF)
	}
	c.PC = n
}

// --- instructions -------------------------------------------------------------------------------

// OpInfo: mnemonic and addressing mode of an opcode.
type OpInfo struct {
	Name string
	Mode int
}

// Opcodes: mnemonic and addressing mode of every opcode the CPU knows ("" = jam).
var Opcodes [256]OpInfo

func init() {
	set := func(name string, m int, codes ...int) {
		for _, o := range codes {
			Opcodes[o] = OpInfo{name, m}
		}
	}
	// group per mnemonic: imm, zp, zpx/zpy, abs, absx, absy, indx, indy
	type row struct {
		n                                     string
		imm, zp, zpi, abs, absx, absy, ix, iy int
		zpiY                                  bool
	}
	rows := []row{
		{"ORA", 0x09, 0x05, 0x15, 0x0D, 0x1D, 0x19, 0x01, 0x11, false},
		{"AND", 0x29, 0x25, 0x35, 0x2D, 0x3D, 0x39, 0x21, 0x31, false},
		{"EOR", 0x49, 0x45, 0x55, 0x4D, 0x5D, 0x59, 0x41, 0x51, false},
		{"ADC", 0x69, 0x65, 0x75, 0x6D, 0x7D, 0x79, 0x61, 0x71, false},
		{"STA", -1, 0x85, 0x95, 0x8D, 0x9D, 0x99, 0x81, 0x91, false},
		{"LDA", 0xA9, 0xA5, 0xB5, 0xAD, 0xBD, 0xB9, 0xA1, 0xB1, false},
		{"CMP", 0xC9, 0xC5, 0xD5, 0xCD, 0xDD, 0xD9, 0xC1, 0xD1, false},
		{"SBC", 0xE9, 0xE5, 0xF5, 0xED, 0xFD, 0xF9, 0xE1, 0xF1, false},
		{"LDX", 0xA2, 0xA6, 0xB6, 0xAE, -1, 0xBE, -1, -1, true},
		{"LDY", 0xA0, 0xA4, 0xB4, 0xAC, 0xBC, -1, -1, -1, false},
		{"STX", -1, 0x86, 0x96, 0x8E, -1, -1, -1, -1, true},
		{"STY", -1, 0x84, 0x94, 0x8C, -1, -1, -1, -1, false},
		{"CPX", 0xE0, 0xE4, -1, 0xEC, -1, -1, -1, -1, false},
		{"CPY", 0xC0, 0xC4, -1, 0xCC, -1, -1, -1, -1, false},
		{"BIT", -1, 0x24, -1, 0x2C, -1, -1, -1, -1, false},
		{"ASL", -1, 0x06, 0x16, 0x0E, 0x1E, -1, -1, -1, false},
		{"LSR", -1, 0x46, 0x56, 0x4E, 0x5E, -1, -1, -1, false},
		{"ROL", -1, 0x26, 0x36, 0x2E, 0x3E, -1, -1, -1, false},
		{"ROR", -1, 0x66, 0x76, 0x6E, 0x7E, -1, -1, -1, false},
		{"INC", -1, 0xE6, 0xF6, 0xEE, 0xFE, -1, -1, -1, false},
		{"DEC", -1, 0xC6, 0xD6, 0xCE, 0xDE, -1, -1, -1, false},
		// undocumented
		{"SLO", -1, 0x07, 0x17, 0x0F, 0x1F, 0x1B, 0x03, 0x13, false},
		{"RLA", -1, 0x27, 0x37, 0x2F, 0x3F, 0x3B, 0x23, 0x33, false},
		{"SRE", -1, 0x47, 0x57, 0x4F, 0x5F, 0x5B, 0x43, 0x53, false},
		{"RRA", -1, 0x67, 0x77, 0x6F, 0x7F, 0x7B, 0x63, 0x73, false},
		{"SAX", -1, 0x87, 0x97, 0x8F, -1, -1, 0x83, -1, true},
		{"LAX", 0xAB, 0xA7, 0xB7, 0xAF, -1, 0xBF, 0xA3, 0xB3, true},
		{"DCP", -1, 0xC7, 0xD7, 0xCF, 0xDF, 0xDB, 0xC3, 0xD3, false},
		{"ISC", -1, 0xE7, 0xF7, 0xEF, 0xFF, 0xFB, 0xE3, 0xF3, false},
	}
	for _, r := range rows {
		zpi := mZpX
		if r.zpiY {
			zpi = mZpY
		}
		for _, p := range []struct{ code, m int }{{r.imm, mImm}, {r.zp, mZp}, {r.zpi, zpi}, {r.abs, mAbs},
			{r.absx, mAbsX}, {r.absy, mAbsY}, {r.ix, mIndX}, {r.iy, mIndY}} {
			if p.code >= 0 {
				set(r.n, p.m, p.code)
			}
		}
	}
	set("ASL", mAcc, 0x0A)
	set("LSR", mAcc, 0x4A)
	set("ROL", mAcc, 0x2A)
	set("ROR", mAcc, 0x6A)
	for n, o := range map[string]int{"BPL": 0x10, "BMI": 0x30, "BVC": 0x50, "BVS": 0x70, "BCC": 0x90, "BCS": 0xB0, "BNE": 0xD0, "BEQ": 0xF0} {
		set(n, mRel, o)
	}
	for n, o := range map[string]int{"BRK": 0x00, "PHP": 0x08, "CLC": 0x18, "PLP": 0x28, "SEC": 0x38, "RTI": 0x40,
		"PHA": 0x48, "CLI": 0x58, "RTS": 0x60, "PLA": 0x68, "SEI": 0x78, "DEY": 0x88, "TXA": 0x8A, "TYA": 0x98,
		"TXS": 0x9A, "TAY": 0xA8, "TAX": 0xAA, "CLV": 0xB8, "TSX": 0xBA, "INY": 0xC8, "DEX": 0xCA, "CLD": 0xD8,
		"INX": 0xE8, "NOP": 0xEA, "SED": 0xF8} {
		set(n, mImp, o)
	}
	set("JSR", mAbs, 0x20)
	set("JMP", mAbs, 0x4C)
	set("JMP", mInd, 0x6C)
	// undocumented NOPs and immediates
	set("NOP", mImp, 0x1A, 0x3A, 0x5A, 0x7A, 0xDA, 0xFA)
	set("NOP", mImm, 0x80, 0x82, 0x89, 0xC2, 0xE2)
	set("NOP", mZp, 0x04, 0x44, 0x64)
	set("NOP", mZpX, 0x14, 0x34, 0x54, 0x74, 0xD4, 0xF4)
	set("NOP", mAbs, 0x0C)
	set("NOP", mAbsX, 0x1C, 0x3C, 0x5C, 0x7C, 0xDC, 0xFC)
	set("ANC", mImm, 0x0B, 0x2B)
	set("ALR", mImm, 0x4B)
	set("ARR", mImm, 0x6B)
	set("SBX", mImm, 0xCB)
	set("SBC", mImm, 0xEB)
}

func (c *CPU) exec(op byte) {
	in := Opcodes[op]
	m := in.Mode
	switch in.Name {
	case "":
		c.Jammed = true
	case "LDA":
		c.A = c.load(m)
		c.setZN(c.A)
	case "LDX":
		c.X = c.load(m)
		c.setZN(c.X)
	case "LDY":
		c.Y = c.load(m)
		c.setZN(c.Y)
	case "LAX":
		c.A = c.load(m)
		c.X = c.A
		c.setZN(c.A)
	case "STA":
		c.wr(c.addr(m, true), c.A)
	case "STX":
		c.wr(c.addr(m, true), c.X)
	case "STY":
		c.wr(c.addr(m, true), c.Y)
	case "SAX":
		c.wr(c.addr(m, true), c.A&c.X)
	case "ORA":
		c.A |= c.load(m)
		c.setZN(c.A)
	case "AND":
		c.A &= c.load(m)
		c.setZN(c.A)
	case "EOR":
		c.A ^= c.load(m)
		c.setZN(c.A)
	case "ADC":
		c.adc(c.load(m))
	case "SBC":
		c.sbc(c.load(m))
	case "CMP":
		c.cmp(c.A, c.load(m))
	case "CPX":
		c.cmp(c.X, c.load(m))
	case "CPY":
		c.cmp(c.Y, c.load(m))
	case "BIT":
		v := c.load(m)
		c.flag(FlagZ, c.A&v == 0)
		c.P = c.P&^(FlagN|FlagV) | v&(FlagN|FlagV)
	case "ASL":
		c.rmw(m, c.asl)
	case "LSR":
		c.rmw(m, c.lsr)
	case "ROL":
		c.rmw(m, c.rol)
	case "ROR":
		c.rmw(m, c.ror)
	case "INC":
		c.rmw(m, func(v byte) byte { v++; c.setZN(v); return v })
	case "DEC":
		c.rmw(m, func(v byte) byte { v--; c.setZN(v); return v })
	case "SLO":
		c.rmw(m, func(v byte) byte { v = c.asl(v); c.A |= v; c.setZN(c.A); return v })
	case "RLA":
		c.rmw(m, func(v byte) byte { v = c.rol(v); c.A &= v; c.setZN(c.A); return v })
	case "SRE":
		c.rmw(m, func(v byte) byte { v = c.lsr(v); c.A ^= v; c.setZN(c.A); return v })
	case "RRA":
		c.rmw(m, func(v byte) byte { v = c.ror(v); c.adc(v); return v })
	case "DCP":
		c.rmw(m, func(v byte) byte { v--; c.cmp(c.A, v); return v })
	case "ISC":
		c.rmw(m, func(v byte) byte { v++; c.sbc(v); return v })
	case "ANC":
		c.A &= c.fetch()
		c.setZN(c.A)
		c.flag(FlagC, c.A&0x80 != 0)
	case "ALR":
		c.A &= c.fetch()
		c.A = c.lsr(c.A)
	case "ARR":
		c.A &= c.fetch()
		c.A = c.A>>1 | (c.P&FlagC)<<7
		c.setZN(c.A)
		c.flag(FlagC, c.A&0x40 != 0)
		c.flag(FlagV, (c.A>>6^c.A>>5)&1 != 0)
	case "SBX":
		v := c.fetch()
		t := c.A & c.X
		c.flag(FlagC, t >= v)
		c.X = t - v
		c.setZN(c.X)
	case "NOP":
		switch m {
		case mImp:
			c.rd(c.PC)
		default:
			c.load(m)
		}
	case "BPL":
		c.branch(c.P&FlagN == 0)
	case "BMI":
		c.branch(c.P&FlagN != 0)
	case "BVC":
		c.branch(c.P&FlagV == 0)
	case "BVS":
		c.branch(c.P&FlagV != 0)
	case "BCC":
		c.branch(c.P&FlagC == 0)
	case "BCS":
		c.branch(c.P&FlagC != 0)
	case "BNE":
		c.branch(c.P&FlagZ == 0)
	case "BEQ":
		c.branch(c.P&FlagZ != 0)
	case "JMP":
		if m == mAbs {
			c.PC = c.fetch16()
			return
		}
		p := c.fetch16()
		lo := c.rd(p)
		hi := c.rd(p&0xFF00 | uint16(byte(p)+1))
		c.PC = uint16(hi)<<8 | uint16(lo)
	case "JSR":
		lo := c.fetch()
		c.rd(0x100 | uint16(c.S))
		c.push(byte(c.PC >> 8))
		c.push(byte(c.PC))
		hi := c.rd(c.PC)
		c.PC = uint16(hi)<<8 | uint16(lo)
	case "RTS":
		c.rd(c.PC)
		c.rd(0x100 | uint16(c.S))
		lo := c.pull()
		hi := c.pull()
		c.PC = uint16(hi)<<8 | uint16(lo)
		c.rd(c.PC)
		c.PC++
	case "RTI":
		c.rd(c.PC)
		c.rd(0x100 | uint16(c.S))
		c.P = c.pull()&^FlagB | FlagU
		lo := c.pull()
		hi := c.pull()
		c.PC = uint16(hi)<<8 | uint16(lo)
	case "BRK":
		c.fetch()
		c.push(byte(c.PC >> 8))
		c.push(byte(c.PC))
		c.push(c.P | FlagB | FlagU)
		c.P |= FlagI
		lo := c.rd(0xFFFE)
		hi := c.rd(0xFFFF)
		c.PC = uint16(hi)<<8 | uint16(lo)
	case "PHA":
		c.rd(c.PC)
		c.push(c.A)
	case "PHP":
		c.rd(c.PC)
		c.push(c.P | FlagB | FlagU)
	case "PLA":
		c.rd(c.PC)
		c.rd(0x100 | uint16(c.S))
		c.A = c.pull()
		c.setZN(c.A)
	case "PLP":
		c.rd(c.PC)
		c.rd(0x100 | uint16(c.S))
		c.P = c.pull()&^FlagB | FlagU
	default:
		c.rd(c.PC) // implied: 2 cycles
		switch in.Name {
		case "CLC":
			c.P &^= FlagC
		case "SEC":
			c.P |= FlagC
		case "CLI":
			c.P &^= FlagI
		case "SEI":
			c.P |= FlagI
		case "CLV":
			c.P &^= FlagV
		case "CLD":
			c.P &^= FlagD
		case "SED":
			c.P |= FlagD
		case "TAX":
			c.X = c.A
			c.setZN(c.X)
		case "TAY":
			c.Y = c.A
			c.setZN(c.Y)
		case "TXA":
			c.A = c.X
			c.setZN(c.A)
		case "TYA":
			c.A = c.Y
			c.setZN(c.A)
		case "TSX":
			c.X = c.S
			c.setZN(c.X)
		case "TXS":
			c.S = c.X
		case "INX":
			c.X++
			c.setZN(c.X)
		case "INY":
			c.Y++
			c.setZN(c.Y)
		case "DEX":
			c.X--
			c.setZN(c.X)
		case "DEY":
			c.Y--
			c.setZN(c.Y)
		default:
			panic("unhandled " + in.Name)
		}
	}
}
