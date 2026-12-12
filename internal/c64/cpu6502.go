package c64

import "fmt"

// --- A small 6502 emulator (legal opcodes, no decimal mode) --------------------------------
//
// Used to measure the raster time of the color cycling interrupt exactly
// and in the tests to run the made programs.

type cpuOp struct {
	mn    string
	mode  string
	cyc   int
	cross bool
}

var cpuOps [256]*cpuOp

func init() {
	t := []struct {
		op       byte
		mn, mode string
		cyc      int
		cross    bool
	}{
		{0x69, "adc", "imm", 2, false}, {0x65, "adc", "zp", 3, false}, {0x75, "adc", "zpx", 4, false}, {0x6d, "adc", "abs", 4, false}, {0x7d, "adc", "abx", 4, true}, {0x79, "adc", "aby", 4, true}, {0x61, "adc", "izx", 6, false}, {0x71, "adc", "izy", 5, true},
		{0x29, "and", "imm", 2, false}, {0x25, "and", "zp", 3, false}, {0x35, "and", "zpx", 4, false}, {0x2d, "and", "abs", 4, false}, {0x3d, "and", "abx", 4, true}, {0x39, "and", "aby", 4, true}, {0x21, "and", "izx", 6, false}, {0x31, "and", "izy", 5, true},
		{0x0a, "asl", "acc", 2, false}, {0x06, "asl", "zp", 5, false}, {0x16, "asl", "zpx", 6, false}, {0x0e, "asl", "abs", 6, false}, {0x1e, "asl", "abx", 7, false},
		{0x90, "bcc", "rel", 2, false}, {0xb0, "bcs", "rel", 2, false}, {0xf0, "beq", "rel", 2, false}, {0x30, "bmi", "rel", 2, false}, {0xd0, "bne", "rel", 2, false}, {0x10, "bpl", "rel", 2, false}, {0x50, "bvc", "rel", 2, false}, {0x70, "bvs", "rel", 2, false},
		{0x24, "bit", "zp", 3, false}, {0x2c, "bit", "abs", 4, false}, {0x00, "brk", "imp", 7, false},
		{0x18, "clc", "imp", 2, false}, {0xd8, "cld", "imp", 2, false}, {0x58, "cli", "imp", 2, false}, {0xb8, "clv", "imp", 2, false},
		{0xc9, "cmp", "imm", 2, false}, {0xc5, "cmp", "zp", 3, false}, {0xd5, "cmp", "zpx", 4, false}, {0xcd, "cmp", "abs", 4, false}, {0xdd, "cmp", "abx", 4, true}, {0xd9, "cmp", "aby", 4, true}, {0xc1, "cmp", "izx", 6, false}, {0xd1, "cmp", "izy", 5, true},
		{0xe0, "cpx", "imm", 2, false}, {0xe4, "cpx", "zp", 3, false}, {0xec, "cpx", "abs", 4, false},
		{0xc0, "cpy", "imm", 2, false}, {0xc4, "cpy", "zp", 3, false}, {0xcc, "cpy", "abs", 4, false},
		{0xc6, "dec", "zp", 5, false}, {0xd6, "dec", "zpx", 6, false}, {0xce, "dec", "abs", 6, false}, {0xde, "dec", "abx", 7, false},
		{0xca, "dex", "imp", 2, false}, {0x88, "dey", "imp", 2, false},
		{0x49, "eor", "imm", 2, false}, {0x45, "eor", "zp", 3, false}, {0x55, "eor", "zpx", 4, false}, {0x4d, "eor", "abs", 4, false}, {0x5d, "eor", "abx", 4, true}, {0x59, "eor", "aby", 4, true}, {0x41, "eor", "izx", 6, false}, {0x51, "eor", "izy", 5, true},
		{0xe6, "inc", "zp", 5, false}, {0xf6, "inc", "zpx", 6, false}, {0xee, "inc", "abs", 6, false}, {0xfe, "inc", "abx", 7, false},
		{0xe8, "inx", "imp", 2, false}, {0xc8, "iny", "imp", 2, false},
		{0x4c, "jmp", "abs", 3, false}, {0x6c, "jmp", "ind", 5, false}, {0x20, "jsr", "abs", 6, false},
		{0xa9, "lda", "imm", 2, false}, {0xa5, "lda", "zp", 3, false}, {0xb5, "lda", "zpx", 4, false}, {0xad, "lda", "abs", 4, false}, {0xbd, "lda", "abx", 4, true}, {0xb9, "lda", "aby", 4, true}, {0xa1, "lda", "izx", 6, false}, {0xb1, "lda", "izy", 5, true},
		{0xa2, "ldx", "imm", 2, false}, {0xa6, "ldx", "zp", 3, false}, {0xb6, "ldx", "zpy", 4, false}, {0xae, "ldx", "abs", 4, false}, {0xbe, "ldx", "aby", 4, true},
		{0xa0, "ldy", "imm", 2, false}, {0xa4, "ldy", "zp", 3, false}, {0xb4, "ldy", "zpx", 4, false}, {0xac, "ldy", "abs", 4, false}, {0xbc, "ldy", "abx", 4, true},
		{0x4a, "lsr", "acc", 2, false}, {0x46, "lsr", "zp", 5, false}, {0x56, "lsr", "zpx", 6, false}, {0x4e, "lsr", "abs", 6, false}, {0x5e, "lsr", "abx", 7, false},
		{0xea, "nop", "imp", 2, false},
		{0x09, "ora", "imm", 2, false}, {0x05, "ora", "zp", 3, false}, {0x15, "ora", "zpx", 4, false}, {0x0d, "ora", "abs", 4, false}, {0x1d, "ora", "abx", 4, true}, {0x19, "ora", "aby", 4, true}, {0x01, "ora", "izx", 6, false}, {0x11, "ora", "izy", 5, true},
		{0x48, "pha", "imp", 3, false}, {0x08, "php", "imp", 3, false}, {0x68, "pla", "imp", 4, false}, {0x28, "plp", "imp", 4, false},
		{0x2a, "rol", "acc", 2, false}, {0x26, "rol", "zp", 5, false}, {0x36, "rol", "zpx", 6, false}, {0x2e, "rol", "abs", 6, false}, {0x3e, "rol", "abx", 7, false},
		{0x6a, "ror", "acc", 2, false}, {0x66, "ror", "zp", 5, false}, {0x76, "ror", "zpx", 6, false}, {0x6e, "ror", "abs", 6, false}, {0x7e, "ror", "abx", 7, false},
		{0x40, "rti", "imp", 6, false}, {0x60, "rts", "imp", 6, false},
		{0xe9, "sbc", "imm", 2, false}, {0xe5, "sbc", "zp", 3, false}, {0xf5, "sbc", "zpx", 4, false}, {0xed, "sbc", "abs", 4, false}, {0xfd, "sbc", "abx", 4, true}, {0xf9, "sbc", "aby", 4, true}, {0xe1, "sbc", "izx", 6, false}, {0xf1, "sbc", "izy", 5, true},
		{0x38, "sec", "imp", 2, false}, {0xf8, "sed", "imp", 2, false}, {0x78, "sei", "imp", 2, false},
		{0x85, "sta", "zp", 3, false}, {0x95, "sta", "zpx", 4, false}, {0x8d, "sta", "abs", 4, false}, {0x9d, "sta", "abx", 5, false}, {0x99, "sta", "aby", 5, false}, {0x81, "sta", "izx", 6, false}, {0x91, "sta", "izy", 6, false},
		{0x86, "stx", "zp", 3, false}, {0x96, "stx", "zpy", 4, false}, {0x8e, "stx", "abs", 4, false},
		{0x84, "sty", "zp", 3, false}, {0x94, "sty", "zpx", 4, false}, {0x8c, "sty", "abs", 4, false},
		{0xaa, "tax", "imp", 2, false}, {0xa8, "tay", "imp", 2, false}, {0xba, "tsx", "imp", 2, false}, {0x8a, "txa", "imp", 2, false}, {0x9a, "txs", "imp", 2, false}, {0x98, "tya", "imp", 2, false},
	}
	for _, o := range t {
		cpuOps[o.op] = &cpuOp{o.mn, o.mode, o.cyc, o.cross}
	}
}

// CPU6502 is the processor with 64 KB of RAM (no I/O, no ROM).
type CPU6502 struct {
	Mem              [65536]byte
	A, X, Y, SP      byte
	PC               uint16
	c, z, i, d, v, n byte
	Cycles           int
}

func (c *CPU6502) rd(a int) byte    { return c.Mem[a&0xffff] }
func (c *CPU6502) wr(a int, v byte) { c.Mem[a&0xffff] = v }
func (c *CPU6502) rd16(a int) int   { return int(c.rd(a)) | int(c.rd(a+1))<<8 }
func (c *CPU6502) rd16zp(a int) int { return int(c.rd(a&0xff)) | int(c.rd((a+1)&0xff))<<8 }
func (c *CPU6502) push(v byte)      { c.wr(0x100+int(c.SP), v); c.SP-- }
func (c *CPU6502) pop() byte        { c.SP++; return c.rd(0x100 + int(c.SP)) }
func (c *CPU6502) nz(v int) byte {
	b := byte(v)
	c.z, c.n = 0, b>>7
	if b == 0 {
		c.z = 1
	}
	return b
}
func (c *CPU6502) getP() byte {
	return c.n<<7 | c.v<<6 | 0x30 | c.d<<3 | c.i<<2 | c.z<<1 | c.c
}
func (c *CPU6502) setP(p byte) {
	c.n, c.v, c.d, c.i, c.z, c.c = p>>7&1, p>>6&1, p>>3&1, p>>2&1, p>>1&1, p&1
}

// IRQ starts an interrupt.
func (c *CPU6502) IRQ() {
	c.push(byte(c.PC >> 8))
	c.push(byte(c.PC))
	c.push(c.getP() &^ 0x10)
	c.i = 1
	c.PC = uint16(c.rd16(0xfffe))
	c.Cycles += 7
}

// Step runs one instruction.
func (c *CPU6502) Step() error {
	op := c.rd(int(c.PC))
	info := cpuOps[op]
	if info == nil {
		return fmt.Errorf("unknown opcode $%02x at $%04x", op, c.PC)
	}
	pc0 := c.PC
	pc := int(c.PC) + 1
	addr, extra := 0, 0
	switch info.mode {
	case "imm":
		addr = pc
		pc++
	case "zp":
		addr = int(c.rd(pc))
		pc++
	case "zpx":
		addr = (int(c.rd(pc)) + int(c.X)) & 0xff
		pc++
	case "zpy":
		addr = (int(c.rd(pc)) + int(c.Y)) & 0xff
		pc++
	case "abs":
		addr = c.rd16(pc)
		pc += 2
	case "abx", "aby":
		b := c.rd16(pc)
		pc += 2
		r := c.X
		if info.mode == "aby" {
			r = c.Y
		}
		addr = (b + int(r)) & 0xffff
		if b&0xff00 != addr&0xff00 {
			extra = 1
		}
	case "ind":
		p := c.rd16(pc)
		pc += 2
		addr = int(c.rd(p)) | int(c.rd(p&0xff00|(p+1)&0xff))<<8
	case "izx":
		addr = c.rd16zp(int(c.rd(pc)) + int(c.X))
		pc++
	case "izy":
		b := c.rd16zp(int(c.rd(pc)))
		pc++
		addr = (b + int(c.Y)) & 0xffff
		if b&0xff00 != addr&0xff00 {
			extra = 1
		}
	case "rel":
		o := int(c.rd(pc))
		pc++
		if o >= 128 {
			o -= 256
		}
		addr = (pc + o) & 0xffff
	}
	pc &= 0xffff
	cyc := info.cyc
	if info.cross {
		cyc += extra
	}
	branch := func(cond bool) {
		if cond {
			if pc&0xff00 != addr&0xff00 {
				cyc += 2
			} else {
				cyc++
			}
			pc = addr
		}
	}
	val := func() int {
		if info.mode == "acc" {
			return int(c.A)
		}
		return int(c.rd(addr))
	}
	put := func(v byte) {
		if info.mode == "acc" {
			c.A = v
		} else {
			c.wr(addr, v)
		}
	}
	b2i := func(b bool) byte {
		if b {
			return 1
		}
		return 0
	}
	switch info.mn {
	case "lda":
		c.A = c.nz(int(c.rd(addr)))
	case "ldx":
		c.X = c.nz(int(c.rd(addr)))
	case "ldy":
		c.Y = c.nz(int(c.rd(addr)))
	case "sta":
		c.wr(addr, c.A)
	case "stx":
		c.wr(addr, c.X)
	case "sty":
		c.wr(addr, c.Y)
	case "ora":
		c.A = c.nz(int(c.A | c.rd(addr)))
	case "and":
		c.A = c.nz(int(c.A & c.rd(addr)))
	case "eor":
		c.A = c.nz(int(c.A ^ c.rd(addr)))
	case "adc", "sbc":
		v := int(c.rd(addr))
		if info.mn == "sbc" {
			v ^= 0xff
		}
		s := int(c.A) + v + int(c.c)
		c.v = b2i((^(int(c.A) ^ v))&(int(c.A)^s)&0x80 != 0)
		c.c = b2i(s > 255)
		c.A = c.nz(s)
	case "cmp", "cpx", "cpy":
		r := c.A
		if info.mn == "cpx" {
			r = c.X
		} else if info.mn == "cpy" {
			r = c.Y
		}
		v := c.rd(addr)
		c.c = b2i(r >= v)
		c.nz(int(r) - int(v))
	case "bit":
		v := c.rd(addr)
		c.z = b2i(c.A&v == 0)
		c.n, c.v = v>>7&1, v>>6&1
	case "inc":
		c.wr(addr, c.nz(int(c.rd(addr))+1))
	case "dec":
		c.wr(addr, c.nz(int(c.rd(addr))-1))
	case "inx":
		c.X = c.nz(int(c.X) + 1)
	case "iny":
		c.Y = c.nz(int(c.Y) + 1)
	case "dex":
		c.X = c.nz(int(c.X) - 1)
	case "dey":
		c.Y = c.nz(int(c.Y) - 1)
	case "asl":
		v := val()
		c.c = byte(v>>7) & 1
		put(c.nz(v << 1))
	case "lsr":
		v := val()
		c.c = byte(v) & 1
		put(c.nz(v >> 1))
	case "rol":
		v := val()
		r := v<<1 | int(c.c)
		c.c = byte(v>>7) & 1
		put(c.nz(r))
	case "ror":
		v := val()
		r := v>>1 | int(c.c)<<7
		c.c = byte(v) & 1
		put(c.nz(r))
	case "bne":
		branch(c.z == 0)
	case "beq":
		branch(c.z != 0)
	case "bpl":
		branch(c.n == 0)
	case "bmi":
		branch(c.n != 0)
	case "bcc":
		branch(c.c == 0)
	case "bcs":
		branch(c.c != 0)
	case "bvc":
		branch(c.v == 0)
	case "bvs":
		branch(c.v != 0)
	case "jmp":
		pc = addr
	case "jsr":
		r := (pc - 1) & 0xffff
		c.push(byte(r >> 8))
		c.push(byte(r))
		pc = addr
	case "rts":
		lo := int(c.pop())
		hi := int(c.pop())
		pc = (lo | hi<<8 + 1) & 0xffff
	case "rti":
		c.setP(c.pop())
		lo := int(c.pop())
		hi := int(c.pop())
		pc = lo | hi<<8
	case "pha":
		c.push(c.A)
	case "pla":
		c.A = c.nz(int(c.pop()))
	case "php":
		c.push(c.getP())
	case "plp":
		c.setP(c.pop())
	case "tax":
		c.X = c.nz(int(c.A))
	case "tay":
		c.Y = c.nz(int(c.A))
	case "txa":
		c.A = c.nz(int(c.X))
	case "tya":
		c.A = c.nz(int(c.Y))
	case "tsx":
		c.X = c.nz(int(c.SP))
	case "txs":
		c.SP = c.X
	case "clc":
		c.c = 0
	case "sec":
		c.c = 1
	case "cli":
		c.i = 0
	case "sei":
		c.i = 1
	case "cld":
		c.d = 0
	case "sed":
		c.d = 1
	case "clv":
		c.v = 0
	case "nop":
	case "brk":
		return fmt.Errorf("BRK at $%04x", pc0)
	}
	c.PC = uint16(pc)
	c.Cycles += cyc
	return nil
}

// RunUntil runs until PC reaches stop.
func (c *CPU6502) RunUntil(stop int, maxSteps int) error {
	for s := 0; s < maxSteps; s++ {
		if int(c.PC) == stop {
			return nil
		}
		if err := c.Step(); err != nil {
			return err
		}
	}
	return fmt.Errorf("step limit reached – the program hangs?")
}

// RunIRQ runs one interrupt from loop and returns its cycles.
func (c *CPU6502) RunIRQ(loop int) (int, error) {
	c.PC = uint16(loop)
	start := c.Cycles
	c.IRQ()
	for s := 0; s < 5_000_000; s++ {
		if int(c.PC) == loop {
			return c.Cycles - start, nil
		}
		if err := c.Step(); err != nil {
			return 0, err
		}
	}
	return 0, fmt.Errorf("the IRQ does not return")
}

// BootPRG loads a program (SYS 2061 entry).
func BootPRG(prg []byte) *CPU6502 {
	c := &CPU6502{SP: 0xf6, PC: 0x080d, i: 1}
	load := int(prg[0]) | int(prg[1])<<8
	copy(c.Mem[load:], prg[2:])
	return c
}

// CycleMeasure is the raster time of the interrupt.
type CycleMeasure struct {
	InitCycles, Idle, Worst int
	WorstLines, IdleLines   float64
	WorstPercent            float64
	FrameCycles             int
	FitsInBorder            bool
}

// Measure runs the program in the emulator and measures the interrupt.
func (g *CycleProgram) Measure(regions int, video string) (CycleMeasure, error) {
	var m CycleMeasure
	c := BootPRG(g.PRG)
	loop := g.Labels["main_loop"]
	if err := c.RunUntil(loop, 50_000_000); err != nil {
		return m, err
	}
	m.InitCycles = c.Cycles
	for r := 0; r < regions; r++ {
		c.Mem[ccCnt+r] = 2
	}
	var err error
	if m.Idle, err = c.RunIRQ(loop); err != nil {
		return m, err
	}
	for r := 0; r < regions; r++ {
		c.Mem[ccCnt+r] = 1
	}
	if m.Worst, err = c.RunIRQ(loop); err != nil {
		return m, err
	}
	perLine, lines := 63, 312
	if video == "NTSC" {
		perLine, lines = 65, 263
	}
	m.FrameCycles = perLine * lines
	m.WorstLines = float64(m.Worst) / float64(perLine)
	m.IdleLines = float64(m.Idle) / float64(perLine)
	m.WorstPercent = float64(m.Worst) / float64(m.FrameCycles) * 100
	m.FitsInBorder = m.WorstLines < float64(lines-251+51)
	return m, nil
}
