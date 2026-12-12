// Package intro builds C64 intros: a logo made of characters, raster bars with a stable raster, a
// scroller with its own character set and SID music (1x speed). The program is written as ACME source
// and assembled by asm6502, so the .prg and the .asm are always the same program.
package intro

import (
	"fmt"
	"sort"
	"strings"

	"c64dpainter/internal/asm6502"
)

// Logo is a logo converted to characters.
type Logo struct {
	W, H   int        // in characters
	Chars  [2048]byte // character set; character 32 is always empty
	Map    []byte     // W × H screen codes
	Color  []byte     // W × H colour RAM values (multicolour: colour | 8)
	MC     bool       // multicolour characters
	BG     byte       // background ($D021)
	C1, C2 byte       // $D022, $D023 (multicolour)
	Used   int        // characters in use (without the empty one)
}

// Project: everything an intro is made of.
type Project struct {
	Logo       *Logo
	LogoRow    int // screen row of the logo's top
	ScrollRow  int // screen row of the scroller (at least one row below the logo)
	Text       string
	Speed      int    // 1..4 pixels per frame
	Font       []byte // 2048 bytes, screen code order; character 32 must be empty
	ScrollSeq  []byte // scroller colours over the columns (repeated); empty = white
	ScrollFade int    // columns of the dark fade at the left and right edge (0..12)
	ScrollLum  bool   // fade through all brightness levels instead of keeping the hue
	ScrollAnim int    // colour movement: 0 still, 1 with the text, -1 against it
	ScrollStep int    // frames per step of the colour movement
	Pause      int    // frames of a {0} stop in the text
	Bars       []byte // colour pattern for the bar lines (repeated)
	BarsBorder bool   // bars also in the border
	BarLines   int    // raster lines with bars below the logo, 0 = all lines up to the scroller
	BarSpacing int    // lines in the background colour after every bar colour line (0 or 1)
	RollSpeed  int    // frames per step of the rolling bars, 0 = still
	Border     byte   // border colour outside the bars
	SID        *SID
	Song       int // 0-based
}

// Layout: where the parts are in memory.
type Layout struct {
	Bank                    int // VIC bank 0..3
	Screen, LogoChr, ScrChr int
	Code                    int
}

var layouts = []Layout{
	{0, 0x0400, 0x2000, 0x2800, 0x3000},
	{0, 0x0400, 0x3000, 0x3800, 0x4000},
	{1, 0x4400, 0x4800, 0x5000, 0x5800},
	{1, 0x6000, 0x6800, 0x7000, 0x7800},
	{2, 0x8000, 0x8800, 0xA000, 0xA800},
	{0, 0x0400, 0x2000, 0x2800, 0x0810},
}

// Timing of the stable raster, found with the emulator (see gen_test.go).
const (
	stableDelay = 8 // loop count in the second interrupt
	alignNops   = 0 // extra cycles after the stabilisation, set by alignment below
)

// Result of a build.
type Result struct {
	Source string
	PRG    []byte
	Start  int
	Layout Layout
	Labels map[string]int
	// raster lines
	ZoneStart, ScrollLine int
	CodeEnd               int
}

// ScreenCodes converts the scroll text: upper case, C64 screen codes, $FF at the end.
// Control codes in the scroll text: {0} stops for Project.Pause frames, {1} is the normal speed,
// {+1}..{+5} are 2 to 6 times as fast (at most 8 pixels per frame).
const (
	CodePause = 0xF0
	CodeSpeed = 0xF1 // + 0..5
)

// SpeedTokens: the control codes as they are written in the text.
var SpeedTokens = []string{"{0}", "{1}", "{+1}", "{+2}", "{+3}", "{+4}", "{+5}"}

// ScreenCodes converts the scroll text to screen codes with control codes and $FF at the end.
func ScreenCodes(text string) []byte {
	var out []byte
	printable := false
	rs := []rune(strings.ToUpper(text))
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if r == '{' {
			found := false
			for k, tok := range SpeedTokens {
				if strings.HasPrefix(string(rs[i:]), tok) {
					out = append(out, CodePause+byte(k))
					i += len([]rune(tok)) - 1
					found = true
					break
				}
			}
			if found {
				continue
			}
		}
		printable = true
		switch r {
		case '\n', '\r', '\t':
			r = ' '
		case 'Ä':
			out = append(out, screenCode('A'), screenCode('E'))
			continue
		case 'Ö':
			out = append(out, screenCode('O'), screenCode('E'))
			continue
		case 'Ü':
			out = append(out, screenCode('U'), screenCode('E'))
			continue
		case 'ß', 'ẞ':
			out = append(out, screenCode('S'), screenCode('S'))
			continue
		}
		out = append(out, screenCode(r))
	}
	if !printable {
		out = append(out, 32) // only control codes would never end
	}
	return append(out, 0xFF)
}

func screenCode(r rune) byte {
	switch {
	case r == '@':
		return 0
	case r >= 'A' && r <= 'Z':
		return byte(r-'A') + 1
	case r == '[':
		return 27
	case r == '£':
		return 28
	case r == ']':
		return 29
	case r == '↑':
		return 30
	case r == '←':
		return 31
	case r >= ' ' && r <= '?':
		return byte(r)
	case r == '`', r == '´', r == '‘', r == '’':
		return 39 // apostrophe
	}
	return 32
}

func overlaps(a0, a1, b0, b1 int) bool { return a0 < b1 && b0 < a1 }

// Build generates and assembles the intro.
func Build(p *Project) (*Result, error) {
	if p.Logo == nil {
		return nil, fmt.Errorf("no logo")
	}
	if p.LogoRow < 0 || p.LogoRow+p.Logo.H > 24 {
		return nil, fmt.Errorf("the logo does not fit on the screen")
	}
	if p.ScrollRow < p.LogoRow+p.Logo.H+1 || p.ScrollRow > 24 {
		return nil, fmt.Errorf("the scroller must be at least one row below the logo")
	}
	var lastErr error
	for _, l := range layouts {
		r, err := build(p, l)
		if err != nil {
			lastErr = err
			continue
		}
		return r, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no memory layout fits")
	}
	return nil, lastErr
}

type segment struct {
	addr int
	text string
}

func hexBytes(b []byte, perLine int) string {
	var sb strings.Builder
	for i := 0; i < len(b); i += perLine {
		end := min(i+perLine, len(b))
		sb.WriteString("        !byte ")
		for j := i; j < end; j++ {
			if j > i {
				sb.WriteString(",")
			}
			fmt.Fprintf(&sb, "$%02x", b[j])
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// ScrollFontBytes: the scroll text only uses screen codes 0..63, so only these 64 characters
// of the scroller font are stored; the code may follow right after them.
const ScrollFontBytes = 64 * 8

func build(p *Project, l Layout) (*Result, error) {
	if l.Code == l.ScrChr+0x800 {
		l.Code = l.ScrChr + ScrollFontBytes
	}
	lg := p.Logo
	bank := l.Bank * 0x4000
	zoneStart := 51 + 8*(p.LogoRow+lg.H)
	scrollLine := 51 + 8*p.ScrollRow
	nBars := scrollLine - zoneStart
	text := ScreenCodes(p.Text)
	speed := max(1, min(4, p.Speed))
	font := p.Font
	if len(font) < 2048 {
		return nil, fmt.Errorf("no scroller font")
	}
	barLines := nBars
	if p.BarLines > 0 {
		barLines = min(nBars, p.BarLines)
	}
	pattern := p.Bars
	if sp := max(0, min(3, p.BarSpacing)); sp > 0 && len(pattern) > 0 {
		pattern = nil
		for _, c := range p.Bars {
			pattern = append(pattern, c)
			for range sp {
				pattern = append(pattern, lg.BG)
			}
		}
	}
	bars, rollSrc := barTables(pattern, barLines, lg.BG, p.RollSpeed > 0)
	d018 := func(chr int) int { return ((l.Screen-bank)/0x400)<<4 | ((chr-bank)/0x800)<<1 }
	d016Logo := 0x08
	if lg.MC {
		d016Logo = 0x18
	}
	left := (40 - lg.W) / 2

	var s strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&s, f+"\n", a...) }
	w("; C64 intro – made with the C64 Intro Generator (C64 DPainter)")
	w("; assemble: acme -f cbm -o intro.prg intro.asm")
	w("")
	w("SCREEN    = $%04x", l.Screen)
	w("LOGOCHR   = $%04x", l.LogoChr)
	w("SCRCHR    = $%04x", l.ScrChr)
	w("COLRAM    = $d800")
	w("LOGOTOP   = %d          ; screen row of the logo", p.LogoRow)
	w("LOGOLEFT  = %d", left)
	w("SROW      = %d          ; screen row of the scroller", p.ScrollRow)
	w("ZONE      = %d         ; first raster line of the bars", zoneStart)
	w("SLINE     = %d         ; first raster line of the scroller", scrollLine)
	w("BOTTOM    = 252         ; raster line of the bottom interrupt")
	w("D018LOGO  = $%02x", d018(l.LogoChr))
	w("D018SCR   = $%02x", d018(l.ScrChr))
	w("D016LOGO  = $%02x", d016Logo)
	w("BG        = %d", lg.BG&15)
	w("BORDER    = %d", p.Border&15)
	w("SPEED     = %d", speed)
	w("PAUSE     = %d         ; frames of a {0} stop", max(1, min(65535, p.Pause)))
	sidInit, sidPlay := "musicoff", "musicoff"
	if p.SID != nil {
		sidInit = fmt.Sprintf("$%04x", p.SID.Init)
		sidPlay = fmt.Sprintf("$%04x", p.SID.Play)
		w("SIDINIT   = %s", sidInit)
		w("SIDPLAY   = %s", sidPlay)
		sidInit, sidPlay = "SIDINIT", "SIDPLAY"
	}
	w("")

	var segs []segment
	// BASIC start line: 2026 SYS <code>
	segs = append(segs, segment{0x0801, fmt.Sprintf(`        *= $0801
        !word basend, 2026
        !byte $9e, %s, 0
basend  !word 0
`, sysDigits(l.Code))})
	if p.SID != nil {
		segs = append(segs, segment{p.SID.Load, fmt.Sprintf("; music: %s – %s (%s)\n        *= $%04x\n%s",
			asciiClean(p.SID.Title), asciiClean(p.SID.Author), asciiClean(p.SID.Released), p.SID.Load, hexBytes(p.SID.Data, 16))})
	}
	segs = append(segs, segment{l.LogoChr, "; logo characters\n        *= LOGOCHR\n" + hexBytes(lg.Chars[:], 16)})
	segs = append(segs, segment{l.ScrChr, "; scroller characters\n        *= SCRCHR\n" + hexBytes(font[:ScrollFontBytes], 16)})
	segs = append(segs, segment{l.Code, codeSegment(p, lg, l, nBars, bars, rollSrc, len(pattern), text, speed)})
	sort.Slice(segs, func(i, j int) bool { return segs[i].addr < segs[j].addr })
	for _, sg := range segs {
		s.WriteString(sg.text)
		s.WriteString("\n")
	}
	src := s.String()
	res, err := asm6502.Assemble(src)
	if err != nil {
		return nil, err
	}
	end := res.Labels["codeend"]
	// memory checks: nothing may overlap the music, the code must stay below $D000
	parts := [][3]int{{l.Screen, l.Screen + 1000, 0}, {l.LogoChr, l.LogoChr + 2048, 0}, {l.ScrChr, l.ScrChr + ScrollFontBytes, 0},
		{l.Code, end, 0}, {0x0801, 0x080D, 0}}
	if end > 0xD000 {
		return nil, fmt.Errorf("the intro is too large")
	}
	for i := range parts {
		for j := i + 1; j < len(parts); j++ {
			if overlaps(parts[i][0], parts[i][1], parts[j][0], parts[j][1]) {
				return nil, fmt.Errorf("memory parts overlap at $%04x", parts[j][0])
			}
		}
	}
	if p.SID != nil {
		s0, s1 := p.SID.Load, p.SID.Load+len(p.SID.Data)
		if s0 < 0x0200 {
			return nil, fmt.Errorf("the music lies in the zero page or stack")
		}
		for _, pt := range parts {
			if overlaps(s0, s1, pt[0], pt[1]) {
				return nil, fmt.Errorf("the music ($%04x-$%04x) overlaps the intro", s0, s1-1)
			}
		}
	}
	return &Result{Source: src, PRG: res.PRG(), Start: l.Code, Layout: l, Labels: res.Labels,
		ZoneStart: zoneStart, ScrollLine: scrollLine, CodeEnd: end}, nil
}

func sysDigits(addr int) string {
	var parts []string
	for _, c := range fmt.Sprint(addr) {
		parts = append(parts, fmt.Sprintf("$%02x", c))
	}
	return strings.Join(parts, ", ")
}

func asciiClean(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 32 && r < 127 && r != ';' {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// pad writes n cycles of padding (NOP = 2, BIT zp = 3).
func pad(w func(string, ...any), n int) {
	if n < 0 {
		panic("negative padding")
	}
	if n == 1 {
		panic("padding of 1 cycle")
	}
	if n%2 == 1 {
		w("        bit $ea")
		n -= 3
	}
	for ; n > 0; n -= 2 {
		w("        nop")
	}
}

func badline(line int) bool { return line >= 0x30 && line <= 0xF7 && line&7 == 3 }

func codeSegment(p *Project, lg *Logo, l Layout, nBars int, bars, rollSrc []byte, rollLen int, text []byte, speed int) string {
	barLines := len(bars) // lines with bars; the rest of the zone keeps its colours
	var s strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&s, f+"\n", a...) }
	zoneStart := 51 + 8*(p.LogoRow+lg.H)
	_ = 51 + 8*p.ScrollRow
	dd00 := 3 - l.Bank
	w("; ---------------------------------------------------------------- program")
	w("        *= $%04x", l.Code)
	w(`start   sei
        lda #$35                ; RAM, I/O, no ROMs
        sta $01
        lda #$7f                ; no CIA interrupts
        sta $dc0d
        sta $dd0d
        lda $dc0d
        lda $dd0d
        lda #0
        sta $d01a
        lda #$0b                ; screen off while setting up
        sta $d011
        lda $dd02
        ora #$03
        sta $dd02
        lda $dd00
        and #$fc
        ora #%d                 ; VIC bank
        sta $dd00
        lda #D018LOGO
        sta $d018
        lda #D016LOGO
        sta $d016
        lda #BORDER
        sta $d020
        lda #BG
        sta $d021
        lda #%d
        sta $d022
        lda #%d
        sta $d023
        ldx #0                  ; clear the screen (32 is empty in both character sets)
-       lda #32
        sta SCREEN,x
        sta SCREEN+$100,x
        sta SCREEN+$200,x
        sta SCREEN+$2e8,x
        lda #BG
        sta COLRAM,x
        sta COLRAM+$100,x
        sta COLRAM+$200,x
        sta COLRAM+$2e8,x
        inx
        bne -`, dd00, lg.C1&15, lg.C2&15)
	for r := 0; r < lg.H; r++ {
		w("        ldx #%d                ; logo row %d", lg.W-1, r)
		w("-       lda logomap+%d,x", r*lg.W)
		w("        sta SCREEN+%d,x", (p.LogoRow+r)*40+(40-lg.W)/2)
		w("        lda logocol+%d,x", r*lg.W)
		w("        sta COLRAM+%d,x", (p.LogoRow+r)*40+(40-lg.W)/2)
		w("        dex")
		w("        bpl -")
	}
	w(`        ldx #39                 ; colours of the scroller row
-       lda scrcol,x
        sta COLRAM+SROW*40,x
        dex
        bpl -
        lda #<nmi
        sta $fffa
        lda #>nmi
        sta $fffb
        lda #<irq1
        sta $fffe
        lda #>irq1
        sta $ffff
        lda #%d
        jsr %s
        lda #ZONE-3
        sta $d012
        lda #$1b                ; screen on, 25 rows, raster line < 256
        sta $d011
        lda #$01
        sta $d01a
        lda #$ff
        sta $d019
        cli
main    lda exitflag            ; wait for the space key or the fire button
        beq main
        sei                     ; end: music off, then a reset of the C64
        lda #0
        sta $d01a
        lda #$ff
        sta $d019
        lda #0
        ldx #$18
-       sta $d400,x
        dex
        bpl -
        lda #$37
        sta $01
        lda $dd00
        ora #$03
        sta $dd00
        lda #$1b
        sta $d011
        lda #$c8
        sta $d016
        lda #$15
        sta $d018
        jmp $fce2               ; reset (the routine the reset vector points to)

nmi     rti
musicoff rts`, p.Song, sidInitName(p))
	w("")
	w("; ---------------------------------------------------------------- stable raster")
	w(`irq1    pha                     ; first interrupt (line ZONE-3)
        txa
        pha
        tya
        pha
        lda #<irq2
        sta $fffe
        lda #>irq2
        sta $ffff
        inc $d012
        lda #$01
        sta $d019
        tsx
        cli`)
	for i := 0; i < 30; i++ {
		w("        nop")
	}
	w(`irq2    txs                     ; second interrupt: at most one cycle late
        ldx #%d
-       dex
        bne -
        bit $ea
        lda $d012
        cmp $d012               ; still the same line? one cycle more
        beq +
+`, stableDelay)
	// after the stabilisation the CPU is at a fixed cycle; align to cycle 57 of line ZONE-1
	pad(w, alignCycles)
	// one slot per raster line: writes at cycle 1 ($D021) and 5 ($D020) of the line
	for i := 0; i < nBars; i++ {
		line := zoneStart + i
		bl := map[bool]string{true: " (badline)"}[badline(line)]
		switch {
		case i >= barLines && p.BarsBorder: // free lines below the bars: same timing, fixed colours
			w("        lda #BG                 ; line %d%s, free", line, bl)
			w("        ldx #BORDER")
			w("        sta $d021")
			w("        stx $d020")
		case i >= barLines:
			w("        lda #BG                 ; line %d%s, free", line, bl)
			w("        nop")
			w("        sta $d021")
			w("        nop")
			w("        nop")
		default:
			w("        lda bars+%d             ; line %d%s", i, line, bl)
			w("        sta $d021")
			if p.BarsBorder {
				w("        sta $d020")
			} else {
				w("        nop")
				w("        nop")
			}
		}
		switch {
		case badline(line):
			pad(w, 8)
		case i == nBars-1:
			w("        lda #D018SCR            ; scroller characters (the rows here are empty)")
			w("        sta $d018")
			pad(w, 45)
		default:
			pad(w, 51)
		}
	}
	w(`        lda #BG                 ; line SLINE: colours back, fine scroll of the scroller
        sta $d021
        lda #BORDER
        sta $d020
smd016  lda #$07
        sta $d016
        lda #<irqb
        sta $fffe
        lda #>irqb
        sta $ffff
        lda #BOTTOM
        sta $d012
        lda #$01
        sta $d019
        pla
        tay
        pla
        tax
        pla
        rti`)
	w("")
	w("; ---------------------------------------------------------------- bottom interrupt")
	w(`irqb    pha
        txa
        pha
        tya
        pha
        lda #$01
        sta $d019
        lda #D018LOGO
        sta $d018
        lda #D016LOGO
        sta $d016
        jsr %s
        jsr scroll`, sidPlayName(p))
	if scrollAnimated(p) {
		w("        jsr scolor")
	}
	if rollSrc != nil {
		w("        jsr roll")
	}
	w(`        lda #$7f                ; space key or fire button of joystick 2?
        sta $dc00
        lda $dc01
        and #$10
        beq +
        lda $dc00               ; port 2: bit 4 low = fire
        and #$10
        bne ++
+       lda #1
        sta exitflag
++      lda #<irq1
        sta $fffe
        lda #>irq1
        sta $ffff
        lda #ZONE-3
        sta $d012
        pla
        tay
        pla
        tax
        pla
        rti

scroll  lda pause               ; stopped by {0}?
        ora pause+1
        beq scgo
        lda pause
        bne +
        dec pause+1
+       dec pause
        rts
scgo    lda fine
        sec
        sbc speed
        bcs noshift
        and #7
        sta fine
        ldx #0
-       lda SCREEN+SROW*40+1,x
        sta SCREEN+SROW*40,x
        inx
        cpx #39
        bne -
textptr lda text
        cmp #$ff
        bne gotch
        lda #<text              ; text from the start, normal speed
        sta textptr+1
        lda #>text
        sta textptr+2
        lda #SPEED
        sta speed
        jmp textptr
gotch   inc textptr+1
        bne +
        inc textptr+2
+       cmp #$f0                ; control code?
        bcc putch
        bne ctrlspd
        lda #<PAUSE             ; {0}: stop
        sta pause
        lda #>PAUSE
        sta pause+1
        jmp textptr
ctrlspd and #$0f                ; {1}, {+1}..{+5}: speed
        tax
        lda speedtab-1,x
        sta speed
        jmp textptr
putch   sta SCREEN+SROW*40+39
        jmp setfine
noshift sta fine
setfine lda fine
        sta smd016+1
        rts`)
	if rollSrc != nil {
		w(`
roll    dec rollcnt                 ; rolling: the bars are a window into the repeated pattern
        bne rolldone
        lda #%d
        sta rollcnt
        inc rollsrc+1               ; window one line further
        bne +
        inc rollsrc+2
+       lda rollsrc+1
        cmp #<(rollpat+%d)          ; one whole pattern on: back to the start (seamless)
        bne rollcopy
        lda rollsrc+2
        cmp #>(rollpat+%d)
        bne rollcopy
        lda #<rollpat
        sta rollsrc+1
        lda #>rollpat
        sta rollsrc+2
rollcopy ldx #0
rollsrc lda rollpat,x
        sta bars,x
        inx
        cpx #%d
        bne rollsrc
rolldone rts`, max(1, min(255, p.RollSpeed)), rollLen, rollLen, barLines)
	}
	w("")
	w("; ---------------------------------------------------------------- data")
	w("exitflag !byte 0")
	w("fine    !byte 7")
	w("speed   !byte SPEED")
	w("pause   !word 0")
	st := []string{}
	for k := 1; k <= 6; k++ {
		st = append(st, fmt.Sprint(min(8, speed*k)))
	}
	w("speedtab !byte %s       ; normal, 2x .. 6x (at most 8 pixels)", strings.Join(st, ","))
	w("rollcnt !byte 1")
	w("bars")
	s.WriteString(hexBytes(bars, 16))
	if rollSrc != nil {
		w("rollpat                         ; the pattern, repeated")
		s.WriteString(hexBytes(rollSrc, 16))
	}
	cols := ScrollColumns(p.ScrollSeq, 0, scrollFade(p), p.ScrollLum)
	w("scrcol")
	s.WriteString(hexBytes(cols[:], 20))
	if scrollAnimated(p) {
		w(scrollColorCode(p))
	}
	w("logomap")
	s.WriteString(hexBytes(lg.Map, 20))
	w("logocol")
	s.WriteString(hexBytes(lg.Color, 20))
	w("text")
	s.WriteString(hexBytes(text, 20))
	w("codeend")
	return s.String()
}

// alignCycles: cycles of padding between the stabilisation and the first bar slot (calibrated).
var alignCycles = 54

func sidInitName(p *Project) string {
	if p.SID != nil {
		return "SIDINIT"
	}
	return "musicoff"
}

func sidPlayName(p *Project) string {
	if p.SID != nil {
		return "SIDPLAY"
	}
	return "musicoff"
}

// barTables makes the colour table of the bar lines. Still bars show only whole patterns,
// centred in the bar area (a pattern longer than the area shows its middle). Rolling bars
// are a window that moves through the repeated pattern and starts again after one whole
// pattern, so there is no seam; rollSrc is that repeated pattern (nil when nothing rolls).
func barTables(pattern []byte, lines int, bg byte, roll bool) (bars, rollSrc []byte) {
	bars = make([]byte, lines)
	for i := range bars {
		bars[i] = bg
	}
	L := len(pattern)
	if L == 0 || lines == 0 {
		return bars, nil
	}
	if roll && L > 1 && lines > 1 {
		reps := (lines+L-2)/L + 1 // the window starts at 0..L-1 and is lines long
		for range reps {
			rollSrc = append(rollSrc, pattern...)
		}
		for i := range rollSrc {
			rollSrc[i] &= 15
		}
		copy(bars, rollSrc)
		return bars, rollSrc
	}
	// the gap after a bar belongs to no bar: n bars need n*L - gap lines
	T := L
	for T > 0 && (pattern[T-1] == 0 || pattern[T-1] == bg) {
		T--
	}
	if T == 0 {
		return bars, nil
	}
	var content []byte
	if n := (lines + L - T) / L; n > 0 {
		for range n {
			content = append(content, pattern...)
		}
		content = content[:len(content)-(L-T)]
	} else { // one bar is higher than the area: show its middle
		start := (T - lines) / 2
		content = pattern[start : start+lines]
	}
	top := (lines - len(content)) / 2
	for i, c := range content {
		bars[top+i] = c & 15
	}
	return bars, nil
}

func scrollFade(p *Project) int { return max(0, min(12, p.ScrollFade)) }

func scrollAnimated(p *Project) bool { return p.ScrollAnim != 0 && len(p.ScrollSeq) > 1 }

// scrollColorCode: the routine that moves the scroller colours, and its tables. The colour of
// column x is fadetab[scrow[x] + scpat[phase+x]]; scpat is the sequence repeated, phase runs
// through one sequence length.
func scrollColorCode(p *Project) string {
	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	L := len(p.ScrollSeq)
	width := scrollFade(p)
	w("scolor  dec sccnt              ; moving scroller colours")
	w("        bne scdone")
	w("        lda #%d", max(1, min(255, p.ScrollStep)))
	w("        sta sccnt")
	if p.ScrollAnim > 0 { // with the text (to the left): the sequence starts one column later
		w(`        inc scsrc+1
        bne +
        inc scsrc+2
+       lda scsrc+1
        cmp #<(scpat+%d)
        bne sccopy
        lda scsrc+2
        cmp #>(scpat+%d)
        bne sccopy
        lda #<scpat
        sta scsrc+1
        lda #>scpat
        sta scsrc+2`, L, L)
	} else { // against the text
		w(`        lda scsrc+1
        cmp #<scpat
        bne +
        lda scsrc+2
        cmp #>scpat
        bne +
        lda #<(scpat+%d)
        sta scsrc+1
        lda #>(scpat+%d)
        sta scsrc+2
+       lda scsrc+1
        bne +
        dec scsrc+2
+       dec scsrc+1`, L, L)
	}
	w(`sccopy  ldx #0
scsrc   lda scpat,x
        ora scrow,x
        tay
        lda fadetab,y
        sta COLRAM+SROW*40,x
        inx
        cpx #40
        bne scsrc
scdone  rts
sccnt   !byte 1`)
	var pat []byte
	for len(pat) < L+40 {
		for _, c := range p.ScrollSeq {
			pat = append(pat, c&15)
		}
	}
	w("scpat")
	sb.WriteString(hexBytes(pat, 16))
	rows := make([]byte, 40)
	for x := range rows {
		rows[x] = byte(16 * FadeRow(x, width))
	}
	w("scrow")
	sb.WriteString(hexBytes(rows, 20))
	var ft []byte
	for _, r := range FadeTable(width, p.ScrollLum) {
		ft = append(ft, r[:]...)
	}
	w("fadetab")
	sb.WriteString(hexBytes(ft, 16))
	return sb.String()
}
