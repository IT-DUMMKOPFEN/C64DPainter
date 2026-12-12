package fli

import (
	"fmt"
	"sort"
)

// Program: a runnable C64 program and the ACME source that assembles to the same bytes.
type Program struct {
	PRG  []byte
	ACME string
}

const (
	firstRasterLine = 0x33
	d018Tab         = 0x0900
	d011Tab         = 0x0A00
	codeStart       = 0x0B00
	cramData        = 0x3C00
	bgA             = 0x3FF0
	bgB             = 0x3FF1
)

func basicLine(a *Asm) {
	a.Comment("BASIC line: 10 SYS2061")
	a.Bytes(0x0B, 0x08, 0x0A, 0x00, 0x9E)
	a.Text("2061")
	a.Bytes(0x00, 0x00, 0x00)
}

// BuildProgram: the displayer program for a conversion result (not for MUIFLI).
func BuildProgram(r *Result, name string) (*Program, error) {
	if !r.Mode.HasPRG() {
		return nil, fmt.Errorf("%s: no displayer yet", r.Mode)
	}
	if r.Mode.Underlay() {
		return buildUnderlayPRG(r.Underlay[0], name)
	}
	return buildFLIPRG(r, name)
}

func buildFLIPRG(r *Result, name string) (p *Program, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("%v", e)
		}
	}()
	mode := r.Mode
	a := NewAsm(0x0801)
	basicLine(a)
	a.AbsL("jmp", "main", "")

	a.Org(d018Tab)
	a.Comment("$D018 per picture line: screen y AND 7, bitmap at +$2000")
	a.Label("d018tab")
	t := make([]byte, 200)
	for i := range t {
		t[i] = byte((i&7)<<4 | 0x08)
	}
	a.Bytes(t...)
	a.Org(d011Tab)
	a.Comment("$D011 per picture line: YSCROLL follows the raster line, so every line becomes a bad line")
	a.Label("d011tab")
	for i := range t {
		t[i] = byte(0x38 | ((firstRasterLine + i) & 7))
	}
	a.Bytes(t...)

	a.Org(codeStart)
	a.Label("main")
	a.Imp("sei")
	a.Note("CIA interrupts off").Imm("lda", 0x7F).Abs("sta", 0xDC0D, "").Abs("sta", 0xDD0D, "").Abs("lda", 0xDC0D, "").Abs("lda", 0xDD0D, "")
	a.Note("no raster IRQ, no sprites, black border").Imm("lda", 0).Abs("sta", 0xD01A, "").Abs("sta", 0xD015, "").Abs("sta", 0xD020, "")
	a.Imm("lda", 0xFF).Abs("sta", 0xD019, "")
	if mode.Interlaced() {
		a.Comment("copy frame B from $8000 to $C000 (RAM under I/O and KERNAL)")
		a.Imm("lda", 0x34).Zp("sta", 0x01)
		a.Imm("lda", 0).Zp("sta", 0xFB).Zp("sta", 0xFD)
		a.Imm("lda", 0x80).Zp("sta", 0xFC)
		a.Imm("lda", 0xC0).Zp("sta", 0xFE)
		a.Imm("ldx", 0x40).Imm("ldy", 0)
		a.Label("copy").IndY("lda", 0xFB).IndY("sta", 0xFD).Imp("iny").Branch("bne", "copy")
		a.Zp("inc", 0xFC).Zp("inc", 0xFE).Imp("dex").Branch("bne", "copy")
		a.Note("KERNAL off, I/O on").Imm("lda", 0x35).Zp("sta", 0x01)
		a.Note("frame toggle").Imm("lda", 0).Zp("sta", 0x02)
		a.Note("RESTORE must not crash").ImmLow("nmi").Abs("sta", 0xFFFA, "")
		a.ImmHigh("nmi").Abs("sta", 0xFFFB, "")
	}
	if mode.Multicolor() {
		a.Comment("colour RAM")
		a.Imm("ldx", 0)
		a.Label("cram")
		a.Abs("lda", cramData, "x").Abs("sta", 0xD800, "x")
		a.Abs("lda", cramData+0x100, "x").Abs("sta", 0xD900, "x")
		a.Abs("lda", cramData+0x200, "x").Abs("sta", 0xDA00, "x")
		a.Abs("lda", cramData+0x2E8, "x").Abs("sta", 0xDAE8, "x")
		a.Imp("inx").Branch("bne", "cram")
	}
	a.Abs("lda", 0xDD02, "").Imm("ora", 0x03).Abs("sta", 0xDD02, "")
	a.Note("background").Abs("lda", bgA, "").Abs("sta", 0xD021, "")
	d016 := 0x08
	if mode.Multicolor() {
		d016 = 0x18
	}
	a.Imm("lda", d016).Abs("sta", 0xD016, "")
	a.Note("VIC bank 1 ($4000)").Abs("lda", 0xDD00, "").Imm("and", 0xFC).Imm("ora", 0x02).Abs("sta", 0xDD00, "")
	a.Imm("lda", 0x08).Abs("sta", 0xD018, "")
	a.Imm("lda", 0x38).Abs("sta", 0xD011, "")

	a.Label("frame")
	a.Note("wait for raster >= 256").Label("w1").Abs("bit", 0xD011, "").Branch("bpl", "w1")
	a.Note("wait for line 0").Label("w2").Abs("bit", 0xD011, "").Branch("bmi", "w2")
	if mode.Interlaced() {
		a.Zp("lda", 0x02).Imm("eor", 1).Zp("sta", 0x02).Branch("beq", "showA")
		a.Comment("frame B: bank 3 ($C000), XSCROLL=1")
		a.Abs("lda", 0xDD00, "").Imm("and", 0xFC).Abs("sta", 0xDD00, "")
		a.Imm("lda", 0x19).Abs("sta", 0xD016, "")
		a.Abs("lda", bgB, "").Abs("sta", 0xD021, "")
		a.AbsL("jmp", "sync", "")
		a.Label("showA")
		a.Abs("lda", 0xDD00, "").Imm("and", 0xFC).Imm("ora", 0x02).Abs("sta", 0xDD00, "")
		a.Imm("lda", 0x18).Abs("sta", 0xD016, "")
		a.Abs("lda", bgA, "").Abs("sta", 0xD021, "")
	}
	a.AbsL("jmp", "sync", "")
	a.Comment("the timing-critical part starts on a fresh page so no branch crosses a page boundary")
	a.Align()
	a.Label("sync")
	a.Imm("lda", 0x32)
	a.Label("w3").Abs("cmp", 0xD012, "").Branch("bne", "w3")
	a.Note("make sure the write lands after cycle 15 of line $32")
	for i := 0; i < 5; i++ {
		a.Imp("nop")
	}
	a.Note("late bad line in $32 -> CPU synced (resumes at cycle 55)").Imm("lda", 0x3A).Abs("sta", 0xD011, "")
	a.Note("cycles 55-62: screen 0 for picture line 0").AbsL("lda", "d018tab", "").Abs("sta", 0xD018, "")
	a.Note("cycles 63-5: line $33 becomes a regular bad line").Imm("lda", 0x3B).Abs("sta", 0xD011, "")
	a.Note("6-7").Imm("ldx", 1)
	a.Note("8-11, halted from 12, resumes 55-58")
	for i := 0; i < 4; i++ {
		a.Imp("nop")
	}
	a.Note("59-61").AbsL("jmp", "loop", "")
	a.Comment("classic FLI loop: exactly 23 cycles per line")
	a.Label("loop")
	a.AbsL("lda", "d018tab", "x").Abs("sta", 0xD018, "")
	a.AbsL("lda", "d011tab", "x").Abs("sta", 0xD011, "")
	a.Imp("inx").Imm("cpx", LastFLILine+1).Branch("bne", "loop")
	a.Label("loopEnd")
	a.Imm("lda", 0x38).Abs("sta", 0xD011, "")
	a.AbsL("jmp", "frame", "")
	a.Label("nmi").Imp("rti")
	a.AssertSamePage("loop", "loopEnd")
	if a.PC() > cramData {
		return nil, fmt.Errorf("displayer code too large")
	}

	fa := r.Frames[0]
	a.Org(cramData)
	a.Comment("colour RAM data (copied to $D800)")
	a.Bytes(fa.ColorRAM[:]...)
	a.Org(bgA)
	a.Comment("background frame A, frame B")
	b2 := byte(0)
	if mode.Interlaced() {
		b2 = byte(r.Frames[1].Background)
	}
	a.Bytes(byte(fa.Background), b2)
	a.Org(0x4000)
	appendFrame(a, fa, "frame A")
	if mode.Interlaced() {
		a.Org(0x8000)
		appendFrame(a, r.Frames[1], "frame B (copied to $C000 at start)")
	}
	prg := a.PRG()
	title := fmt.Sprintf("%s – %s picture with FlipperJ's displayer (converted by C64 DPainter)\nLOAD\"%s\",8 and RUN, or SYS 2061", name, mode, name)
	return &Program{prg, a.ACME(title, name+".prg")}, nil
}

func appendFrame(a *Asm, f *Frame, what string) {
	base := a.PC()
	for s := 0; s < 8; s++ {
		a.Comment(fmt.Sprintf("%s: screen %d (picture lines with y AND 7 = %d)", what, s, s))
		a.Bytes(f.Screens[s][:]...)
	}
	a.Comment(what + ": bitmap")
	a.Bytes(f.Bitmap[:]...)
	a.Org(base + 0x3FFF)
	a.Note("idle byte").Bytes(0)
}

// ---------------------------------------------------------------------------------------- NUFLI / MUFLI

var (
	restart = []int{87, 129, 171, 213}
	yPairs  = []int{20, 41, 66}
)

const bankPair = 64

func regularBadLine(y int) bool { return y%8 == 0 && y <= 196 }

func stripDeadline(st int) int { return 20 + 6*(st-1) }

func uRaster(y int) int { return 51 + y }

func uD018(y int) int {
	var k int
	if y < 128 {
		k = ((^y) >> 1) & 7
	} else {
		b := 0
		if y >= 168 {
			b = 1
		}
		k = 8 + (((y >> 1) + b) & 3)
	}
	return k<<4 | 0x08
}

func uD011(y int) int { return 0x38 | (uRaster(y) & 7) }

func mcMask(f *UFrame, p int) int {
	if f.NUFLI {
		return 0x80
	}
	m := 0
	for st := 1; st <= 6; st++ {
		if f.Multicolour[st][p] {
			m |= 1 << st
		}
	}
	return m
}

func lineStart(p int) int {
	if p >= 1 && regularBadLine(2*p-2) {
		return 10
	}
	return 11
}

type lineEnd int

const (
	endRegular lineEnd = iota
	endBank
	endForced
	endNone
)

func pairEnd(p int) lineEnd {
	if p == bankPair {
		return endBank
	}
	if 2*p > 196 {
		return endNone
	}
	if regularBadLine(2 * p) {
		return endRegular
	}
	return endForced
}

func pairWrites(f *UFrame, p int) [][3]int {
	var w [][3]int
	flagDeadline := int(^uint(0) >> 1)
	for st := 1; st <= 6; st++ {
		if f.StripColour[st][p] != f.StripColour[st][p-1] {
			w = append(w, [3]int{0xD027 + st, f.StripColour[st][p], stripDeadline(st)})
		}
		if f.Multicolour[st][p] != f.Multicolour[st][p-1] {
			flagDeadline = min(flagDeadline, stripDeadline(st))
		}
	}
	if flagDeadline != int(^uint(0)>>1) {
		w = append(w, [3]int{0xD01C, mcMask(f, p), flagDeadline})
	}
	sort.SliceStable(w, func(i, j int) bool { return w[i][2] < w[j][2] })
	if p == 100 {
		return w
	}
	e := pairEnd(p)
	last := 49
	switch e {
	case endForced:
		last = 52
	case endNone:
		last = 54
	}
	if e == endBank {
		w = append(w, [3]int{0xD011, uD011(2 * p), last})
	}
	for k, yp := range yPairs {
		if p >= yp && p < yp+8 {
			w = append(w, [3]int{0xD001 + 2*(p-yp), restart[k+1], last})
		}
	}
	w = append(w, [3]int{0xD018, uD018(2 * p), last})
	return w
}

func padTarget(p int) int {
	switch pairEnd(p) {
	case endRegular, endBank:
		return 50
	case endForced:
		return 53
	}
	return 55
}

// Fits: the displayer can make all writes of line pair p (1..100) in time.
func Fits(f *UFrame, p int) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	l := newLine(nil, p, lineStart(p))
	for _, w := range pairWrites(f, p) {
		l.write(w[0], w[1], w[2])
	}
	if p < 100 {
		l.padTo(padTarget(p))
	}
	return true
}

type cycleErr string

// line: code for one raster line, each write checked against its deadline. Y is 0, so STA abs,Y is an STA
// that takes one cycle more.
type line struct {
	a     *Asm
	pair  int
	t     int
	start int
	acc   int
	ops   [][4]int // kind (0 lda #, 1 sta abs), value/register, deadline, slow
}

func newLine(a *Asm, pair, start int) *line {
	return &line{a: a, pair: pair, t: start, start: start, acc: -1}
}

func (l *line) write(reg, value, deadline int) {
	if l.acc != value {
		l.ops = append(l.ops, [4]int{0, value, 0, 0})
		l.acc = value
	}
	l.ops = append(l.ops, [4]int{1, reg, deadline, 0})
	l.t = l.check()
}

func (l *line) check() int {
	c := l.start
	for _, op := range l.ops {
		if op[0] == 0 {
			c += 2
		} else {
			c += 4 + op[3]
		}
		if op[0] == 1 && c-1 > op[2] {
			panic(cycleErr(fmt.Sprintf("line pair %d: write to $%x in cycle %d, needed by %d", l.pair, op[1], c-1, op[2])))
		}
	}
	return c
}

func (l *line) tryCheck() (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	l.check()
	return true
}

func regName(r int) string {
	switch {
	case r >= 0xD027 && r <= 0xD02E:
		return fmt.Sprintf("colour of sprite %d", r-0xD027)
	case r == 0xD01C:
		return "sprite multicolour flags"
	case r == 0xD018:
		return "screen of the next line pair"
	case r == 0xD011:
		return "regular bad line in line 128"
	case r >= 0xD001 && r <= 0xD00F:
		return fmt.Sprintf("Y of sprite %d: next restart", (r-0xD001)/2)
	}
	return ""
}

func (l *line) padTo(cycle int) {
	n := cycle - l.t
	if n < 0 {
		panic(cycleErr(fmt.Sprintf("line pair %d: cycle %d > %d", l.pair, l.t, cycle)))
	}
	if n == 1 {
		done := false
		for i := len(l.ops) - 1; i >= 0 && !done; i-- {
			if l.ops[i][0] != 1 {
				continue
			}
			l.ops[i][3] = 1
			if l.tryCheck() {
				done = true
			} else {
				l.ops[i][3] = 0
			}
		}
		if !done {
			panic(cycleErr(fmt.Sprintf("line pair %d: cannot pad one cycle", l.pair)))
		}
		n = 0
	}
	if l.a != nil {
		for _, op := range l.ops {
			switch {
			case op[0] == 0:
				l.a.Imm("lda", op[1])
			case op[3] == 1:
				l.a.Note(regName(op[1])+" (STA abs,Y: one cycle more)").Abs("sta", op[1], "y")
			default:
				l.a.Note(regName(op[1])).Abs("sta", op[1], "")
			}
		}
		if n&1 == 1 {
			l.a.Note("3 cycles").Zp("bit", 0x00)
			n -= 3
		}
		for ; n > 0; n -= 2 {
			l.a.Imp("nop")
		}
	}
	l.ops = nil
	l.t, l.start = cycle, cycle
}

func (l *line) ldx(v int) {
	if l.a != nil {
		l.a.Imm("ldx", v)
	}
	l.t += 2
	l.start = l.t
}

func buildUnderlayPRG(f *UFrame, name string) (p *Program, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("%v", e)
		}
	}()
	a := NewAsm(0x0801)
	basicLine(a)
	a.AbsL("jmp", "main", "")
	a.Label("main")
	a.Imp("sei")
	a.Note("CIA interrupts off").Imm("lda", 0x7F).Abs("sta", 0xDC0D, "").Abs("sta", 0xDD0D, "").Abs("lda", 0xDC0D, "").Abs("lda", 0xDD0D, "")
	a.Note("NMI vector: RESTORE does nothing").ImmLow("nmi").Abs("sta", 0x0318, "").ImmHigh("nmi").Abs("sta", 0x0319, "")
	a.Imm("lda", 0).Abs("sta", 0xD01A, "")
	a.Imm("lda", 0xFF).Abs("sta", 0xD019, "")
	a.Note("Y stays 0: STA abs,Y is an STA that takes 5 cycles").Imm("ldy", 0)
	a.Abs("lda", 0xDD02, "").Imm("ora", 0x03).Abs("sta", 0xDD02, "")
	a.Note("black border and background").Imm("lda", 0).Abs("sta", 0xD020, "").Abs("sta", 0xD021, "")
	a.Imm("lda", 0x08).Abs("sta", 0xD016, "")
	a.Note("all sprites on, y-expanded, behind the bitmap").Imm("lda", 0xFF).Abs("sta", 0xD015, "").Abs("sta", 0xD017, "").Abs("sta", 0xD01B, "")
	a.Note("sprites 1-6 x-expanded").Imm("lda", 0x7E).Abs("sta", 0xD01D, "")
	xs := []int{24, 48, 96, 144, 192, 240, 288, 24}
	msb := 0
	for i, x := range xs {
		a.Imm("lda", x&0xFF).Abs("sta", 0xD000+2*i, "")
		if x > 255 {
			msb |= 1 << i
		}
	}
	a.Imm("lda", msb).Abs("sta", 0xD010, "")
	if f.NUFLI {
		a.Comment("sprites under the FLI bug area")
		a.Imm("lda", f.BugMC1).Abs("sta", 0xD025, "")
		a.Imm("lda", f.BugMC3).Abs("sta", 0xD026, "")
		a.Imm("lda", f.BugHires).Abs("sta", 0xD027, "")
		a.Imm("lda", f.BugMC2).Abs("sta", 0xD02E, "")
	} else {
		a.Comment("MUFLI: sprite 0 black over the FLI bug area")
		a.Imm("lda", f.MC1).Abs("sta", 0xD025, "")
		a.Imm("lda", f.MC3).Abs("sta", 0xD026, "")
		a.Imm("lda", 0).Abs("sta", 0xD027, "").Abs("sta", 0xD02E, "")
	}
	a.Label("frame")
	a.Note("raster >= 256").Label("w1").Abs("bit", 0xD011, "").Branch("bpl", "w1")
	a.Note("line 0").Label("w2").Abs("bit", 0xD011, "").Branch("bmi", "w2")
	a.Note("VIC bank 1").Imm("lda", 0x96).Abs("sta", 0xDD00, "")
	a.Note("YSCROLL 0: raster 48 is a regular bad line").Imm("lda", 0x38).Abs("sta", 0xD011, "")
	a.Imm("lda", 45)
	for i := 0; i < 8; i++ {
		a.Abs("sta", 0xD001+2*i, "")
	}
	for st := 1; st <= 6; st++ {
		a.Imm("lda", f.StripColour[st][0]).Abs("sta", 0xD027+st, "")
	}
	a.Imm("lda", mcMask(f, 0)).Abs("sta", 0xD01C, "")
	a.Imm("lda", 46)
	a.Label("w3").Abs("cmp", 0xD012, "").Branch("bne", "w3")
	a.Note("sprites started in 45: next start when they end").Imm("lda", restart[0])
	for i := 0; i < 8; i++ {
		a.Abs("sta", 0xD001+2*i, "")
	}
	a.Imm("lda", 49)
	a.Label("w4").Abs("cmp", 0xD012, "").Branch("bne", "w4")
	a.Note("late bad line in 49: CPU stops, goes on in line 50 at cycle 11").Imm("lda", 0x39).Abs("sta", 0xD011, "")

	a.Comment("line 50 (picture line -1): screen of lines 0/1, regular bad line in line 0")
	l := newLine(a, 0, 11)
	l.write(0xD018, uD018(0), 49)
	l.padTo(50)
	l.ldx(uD011(0))
	a.Note("STX $D011 in cycles 52-55: regular bad line in line 0").Abs("stx", 0xD011, "")
	for p := 1; p <= 100; p++ {
		a.Comment(fmt.Sprintf("line pair %d: picture line %d", p, 2*p-1))
		l = newLine(a, p, lineStart(p))
		for _, w := range pairWrites(f, p) {
			l.write(w[0], w[1], w[2])
		}
		if p == 100 {
			l.padTo(l.t)
			break
		}
		l.padTo(padTarget(p))
		switch pairEnd(p) {
		case endBank:
			l.ldx(0x97)
			a.Note("VIC bank 0 between the last bitmap fetch of line 127 and line 128").Abs("stx", 0xDD00, "")
		case endRegular:
			l.ldx(uD011(2 * p))
			a.Note("STX $D011 in cycles 52-55: regular bad line").Abs("stx", 0xD011, "")
		case endForced:
			l.ldx(uD011(2 * p))
			a.Note("even line: STX $D011 in cycles 11-14, then the bad line").Abs("stx", 0xD011, "")
		case endNone:
			a.Comment("line 198 has no bad line: wait for line 199")
			newLine(a, p, 11).padTo(55)
		}
	}
	a.AbsL("jmp", "frame", "")
	a.Label("nmi").Imp("rti")
	if a.PC() > 0x2000 {
		return nil, fmt.Errorf("displayer too large: $%x", a.PC())
	}
	a.Org(0x2000)
	a.Comment("picture: screens, bitmaps and sprite blocks (NUFLI layout, sprites restarted every 42 lines)")
	pic := underlayForDisplayer(f).Bytes
	a.Bytes(pic[2:]...)
	mode := "MUFLI"
	if f.NUFLI {
		mode = "NUFLI"
	}
	title := fmt.Sprintf("%s – %s picture with FlipperJ's displayer (converted by C64 DPainter)\nLOAD\"%s\",8 and RUN, or SYS 2061", name, mode, name)
	return &Program{a.PRG(), a.ACME(title, name+".prg")}, nil
}

// ---------------------------------------------------------------------------------------- test picture

// Test picture colours.
const (
	tpBlack    = 0
	tpWhite    = 1
	tpBlue     = 6
	tpRed      = 2
	tpYellow   = 7
	tpDarkGrey = 11
)

func barColour(y int) int { return 1 + y%15 }

func markerColour(y int) int {
	switch {
	case y == 0:
		return tpWhite
	case y == LastFLILine:
		return tpYellow
	case y&7 == 0:
		return tpRed
	}
	return tpBlue
}

// TestPicture: the FLI test picture that shows timing errors of the displayer in VICE or on a real C64.
func TestPicture() *Result {
	f := &Frame{Background: tpBlack}
	for i := range f.ColorRAM {
		f.ColorRAM[i] = tpWhite
	}
	for y := 0; y < 200; y++ {
		row, ln := y>>3, y&7
		for cx := 0; cx < 40; cx++ {
			var bits, scr int
			switch {
			case cx < 3:
				bits, scr = 0b01010101, tpBlack<<4
			case cx <= 12:
				bits, scr = 0b01010101, barColour(y)<<4
			case cx >= 14 && cx <= 21:
				if (y>>(7-(cx-14)))&1 != 0 {
					bits = 0b11111100
				} else {
					bits = 0b10101000
				}
				scr = tpDarkGrey
			case cx >= 23:
				bits, scr = 0b01010101, markerColour(y)<<4
			}
			f.Bitmap[row*320+cx*8+ln] = byte(bits)
			f.Screens[ln][row*40+cx] = byte(scr)
		}
	}
	return newResult(FLI, []*Frame{f}, true, make([]float32, W*H*3))
}

// ---------------------------------------------------------------------------------------- raw data

// RawFile: name suffix and content of one raw data file.
type RawFile struct {
	Suffix string // e.g. "_bitmap.bin" or ".fli"
	Data   []byte
}

// RawFiles: the raw data of a result (per frame bitmap, screens, colour RAM, background and one combined file
// with load address $3C00); for NUFLI/MUFLI/MUIFLI the editor file.
func RawFiles(r *Result) []RawFile {
	ext := "." + r.Mode.RawExtension()
	if r.Mode.Underlay() {
		return []RawFile{{ext, r.EditorFile}}
	}
	var out []RawFile
	for i, f := range r.Frames {
		n := ""
		if len(r.Frames) > 1 {
			n = []string{"_a", "_b"}[i]
		}
		screens := make([]byte, 8*1024)
		for s := 0; s < 8; s++ {
			copy(screens[s*1024:], f.Screens[s][:])
		}
		out = append(out, RawFile{n + "_bitmap.bin", append([]byte(nil), f.Bitmap[:]...)}, RawFile{n + "_screens.bin", screens})
		if r.Mode.Multicolor() {
			out = append(out, RawFile{n + "_colorram.bin", append([]byte(nil), f.ColorRAM[:]...)})
		}
		out = append(out, RawFile{n + "_bg.bin", []byte{byte(f.Background)}})
	}
	return append(out, RawFile{ext, Combined(r)})
}

// Combined: one image with load address $3C00 (colour RAM $3C00, backgrounds $3FF0/$3FF1, screens $4000,
// bitmap $6000, IFLI frame B from $8000).
func Combined(r *Result) []byte {
	start, end := 0x3C00, 0x7F40
	if r.Mode.Interlaced() {
		end = 0xBF40
	}
	mem := make([]byte, end-start)
	a := r.Frames[0]
	copy(mem, a.ColorRAM[:])
	mem[0x3FF0-start] = byte(a.Background)
	if r.Mode.Interlaced() {
		mem[0x3FF1-start] = byte(r.Frames[1].Background)
	}
	put := func(off int, f *Frame) {
		for s := 0; s < 8; s++ {
			copy(mem[off+s*1024:], f.Screens[s][:])
		}
		copy(mem[off+0x2000:], f.Bitmap[:])
	}
	put(0x4000-start, a)
	if r.Mode.Interlaced() {
		put(0x8000-start, r.Frames[1])
	}
	return append([]byte{byte(start), byte(start >> 8)}, mem...)
}
