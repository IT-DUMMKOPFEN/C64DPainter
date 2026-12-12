package m6502

import "testing"

type ram struct {
	m   [65536]byte
	cyc uint64
}

func (r *ram) Read(a uint16) byte     { r.cyc++; return r.m[a] }
func (r *ram) Write(a uint16, v byte) { r.cyc++; r.m[a] = v }
func (r *ram) IRQAt(uint64) bool      { return false }
func (r *ram) Cycle() uint64          { return r.cyc }

// documented cycle counts (no page crossing unless stated)
func TestCycles(t *testing.T) {
	cases := []struct {
		code []byte
		want uint64
		x, y byte
	}{
		{[]byte{0xA9, 1}, 2, 0, 0},          // lda #
		{[]byte{0xA5, 0x10}, 3, 0, 0},       // lda zp
		{[]byte{0xB5, 0x10}, 4, 0, 0},       // lda zp,x
		{[]byte{0xAD, 0, 0x20}, 4, 0, 0},    // lda abs
		{[]byte{0xBD, 0, 0x20}, 4, 1, 0},    // lda abs,x
		{[]byte{0xBD, 0xFF, 0x20}, 5, 1, 0}, // lda abs,x page cross
		{[]byte{0x9D, 0, 0x20}, 5, 1, 0},    // sta abs,x
		{[]byte{0x8D, 0, 0x20}, 4, 0, 0},    // sta abs
		{[]byte{0xB1, 0x10}, 5, 0, 0},       // lda (zp),y
		{[]byte{0x91, 0x10}, 6, 0, 0},       // sta (zp),y
		{[]byte{0xA1, 0x10}, 6, 0, 0},       // lda (zp,x)
		{[]byte{0xEE, 0, 0x20}, 6, 0, 0},    // inc abs
		{[]byte{0xFE, 0, 0x20}, 7, 0, 0},    // inc abs,x
		{[]byte{0xE6, 0x10}, 5, 0, 0},       // inc zp
		{[]byte{0x0A}, 2, 0, 0},             // asl a
		{[]byte{0xEA}, 2, 0, 0},             // nop
		{[]byte{0x48}, 3, 0, 0},             // pha
		{[]byte{0x68}, 4, 0, 0},             // pla
		{[]byte{0x20, 0, 0x30}, 6, 0, 0},    // jsr
		{[]byte{0x4C, 0, 0x30}, 3, 0, 0},    // jmp
		{[]byte{0x6C, 0, 0x30}, 5, 0, 0},    // jmp ()
		{[]byte{0x24, 0x10}, 3, 0, 0},       // bit zp
		{[]byte{0xD0, 0x02}, 3, 0, 0},       // bne taken (Z clear)
		{[]byte{0xF0, 0x02}, 2, 0, 0},       // beq not taken
	}
	for i, c := range cases {
		r := &ram{}
		copy(r.m[0x1000:], c.code)
		cpu := New(r)
		cpu.PC, cpu.X, cpu.Y = 0x1000, c.x, c.y
		cpu.P &^= FlagZ
		cpu.Step()
		if r.cyc != c.want {
			t.Errorf("case %d (%02X): %d cycles, want %d", i, c.code[0], r.cyc, c.want)
		}
	}
	// rts and rti
	r := &ram{}
	r.m[0x1000] = 0x60
	r.m[0x01FE], r.m[0x01FF] = 0x00, 0x20
	cpu := New(r)
	cpu.PC, cpu.S = 0x1000, 0xFD
	cpu.Step()
	if r.cyc != 6 || cpu.PC != 0x2001 {
		t.Errorf("rts: %d cycles, pc %04X", r.cyc, cpu.PC)
	}
}

func TestArithmetic(t *testing.T) {
	r := &ram{}
	// sum 1..10 into $20, 16-bit add $1234+$0F0F into $21/$22
	prog := []byte{
		0xA2, 0x0A, 0xA9, 0x00, 0x18, // ldx #10, lda #0, clc
		0x86, 0x30, 0x65, 0x30, 0xCA, 0xD0, 0xF9, // loop: stx $30, adc $30, dex, bne loop
		0x85, 0x20,
		0x18, 0xA9, 0x34, 0x69, 0x0F, 0x85, 0x21, 0xA9, 0x12, 0x69, 0x0F, 0x85, 0x22,
		0x02, // jam
	}
	copy(r.m[0x1000:], prog)
	cpu := New(r)
	cpu.PC = 0x1000
	for i := 0; i < 200 && !cpu.Jammed; i++ {
		cpu.Step()
	}
	if r.m[0x20] != 55 || r.m[0x21] != 0x43 || r.m[0x22] != 0x21 {
		t.Fatalf("got %d %02X %02X", r.m[0x20], r.m[0x21], r.m[0x22])
	}
}
