package charmap

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"c64dpainter/internal/asm6502"
)

// The scrolling viewer: the joystick in port 2 scrolls the map pixel by pixel in 8 directions
// (38 × 24 characters visible, fine scroll with $D016/$D011). The whole map uses one character
// set, so it may use at most 256 different characters. Two screens ($0400 and $0C00): the new
// one is built while the other is shown; the colour RAM follows right after the switch, in the
// border, ahead of the raster beam. The level tester (game.go) is built on the same engine.

const (
	scCode  = 0x1000
	scChars = 0x2000
	scData  = 0x2800
	scEnd   = 0xD000
)

// ErrScrollChars: the map uses more than 256 characters.
var ErrScrollChars = errors.New("smooth scrolling needs one character set: the map uses more than 256 different characters")

// scrollMap: the map prepared for the scrolling engine.
type scrollMap struct {
	local  map[uint16]byte // character → character of the viewer's set
	chars  []uint16        // the characters of the set
	w, h   int             // size of the map data (visible size + 2 columns, + 1 row)
	vw, vh int             // the map size the camera can show (at least 38 × 24)
	data   []byte
}

func (p *Project) prepScroll(extra ...uint16) (*scrollMap, error) {
	vw, vh := max(p.W, 38), max(p.H, 24)
	s := &scrollMap{local: map[uint16]byte{}, vw: vw, vh: vh, w: vw + 2, h: vh + 1}
	used := map[uint16]bool{}
	for _, c := range p.Map {
		used[c] = true
	}
	if s.w > p.W || s.h > p.H {
		used[p.Empty] = true
	}
	for _, c := range extra {
		used[c] = true
	}
	if len(used) > 256 {
		return nil, ErrScrollChars
	}
	for c := range used {
		s.chars = append(s.chars, c)
	}
	sort.Slice(s.chars, func(i, j int) bool { return s.chars[i] < s.chars[j] })
	for i, c := range s.chars {
		s.local[c] = byte(i)
	}
	s.data = make([]byte, s.w*s.h)
	for y := 0; y < s.h; y++ {
		for x := 0; x < s.w; x++ {
			c := p.Empty
			if x < p.W && y < p.H {
				c = p.At(x, y)
			}
			s.data[y*s.w+x] = s.local[c]
		}
	}
	return s, nil
}

// labels gives unique label names.
type labels struct{ n int }

func (l *labels) next() string { l.n++; return fmt.Sprintf("l%d", l.n) }

// asmWriter collects source lines.
type asmWriter struct {
	sb strings.Builder
	l  labels
}

func (w *asmWriter) f(format string, a ...any) { fmt.Fprintf(&w.sb, format+"\n", a...) }
func (w *asmWriter) raw(s string)              { w.sb.WriteString(s); w.sb.WriteString("\n") }

// add16 / sub16 / clamp helpers for 16 bit values in the zero page.
func (w *asmWriter) addImm16(v string, n int) {
	w.f("        lda %s\n        clc\n        adc #<%d\n        sta %s\n        lda %s+1\n        adc #>%d\n        sta %s+1", v, n, v, v, n, v)
}

// subImm16Clamp0: v -= n, at least 0.
func (w *asmWriter) subImm16Clamp0(v string, n int) {
	ok := w.l.next()
	w.f("        lda %s\n        sec\n        sbc #<%d\n        sta %s\n        lda %s+1\n        sbc #>%d\n        sta %s+1\n        bcs %s\n        lda #0\n        sta %s\n        sta %s+1\n%s", v, n, v, v, n, v, ok, v, v, ok)
}

// clampMax16: v = min(v, max).
func (w *asmWriter) clampMax16(v string, mx int) {
	ok, set := w.l.next(), w.l.next()
	w.f("        lda %s+1\n        cmp #>%d\n        bcc %s\n        bne %s\n        lda %s\n        cmp #<%d\n        bcc %s\n        beq %s\n%s      lda #<%d\n        sta %s\n        lda #>%d\n        sta %s+1\n%s", v, mx, ok, set, v, mx, ok, ok, set, mx, v, mx, v, ok)
}

// scrollParams: what the engine needs besides the map.
type scrollParams struct {
	speed      int
	camX, camY int  // start of the camera (map pixels)
	sprite     bool // the engine writes sprite 0 from spx/spy each frame
}

// ScrollSource makes the ACME source of the scrolling viewer (speed 1, 2 or 4 pixels).
func (p *Project) ScrollSource(speed int) (string, error) {
	return p.scrollSource(scrollParams{speed: speed}, nil)
}

// ScrollPRG builds the scrolling viewer.
func (p *Project) ScrollPRG(speed int) ([]byte, error) {
	src, err := p.ScrollSource(speed)
	if err != nil {
		return nil, err
	}
	return assembleScroll(src)
}

func assembleScroll(src string) ([]byte, error) {
	r, err := asm6502.Assemble(src)
	if err != nil {
		return nil, err
	}
	if end := r.Labels["codeend"]; end > scChars {
		return nil, fmt.Errorf("viewer code too long ($%04x)", end)
	}
	return r.PRG(), nil
}

// scrollSource: the engine; game adds the level tester (nil: the joystick moves the camera).
func (p *Project) scrollSource(sp scrollParams, game *gameGen) (string, error) {
	s, err := p.prepScroll()
	if err != nil {
		return "", err
	}
	speed := sp.speed
	switch {
	case speed >= 4:
		speed = 4
	case speed >= 2:
		speed = 2
	default:
		speed = 1
	}
	maxPX, maxPY := (s.vw-38)*8, (s.vh-24)*8
	camX, camY := clamp(sp.camX, 0, maxPX), clamp(sp.camY, 0, maxPY)
	// data layout
	addr := scData
	place := func(n int) int { a := addr; addr += n; return a }
	aColT := place(256)
	aFlT := place(256)
	aRowL := place(s.h)
	aRowH := place(s.h)
	anims := p.scrollAnims(s)
	aAnim := addr
	for _, a := range anims {
		addr += a.Count * 8
	}
	aMap := place(len(s.data))
	var gameData int
	if game != nil {
		gameData = place(game.dataSize())
	}
	if addr > scEnd {
		return "", fmt.Errorf("the map needs %d bytes in the viewer, there is room for %d", addr-scData, scEnd-scData)
	}
	w := &asmWriter{}
	w.f("; scrolling map viewer – made with the map editor of C64 DPainter")
	w.f("; joystick in port 2 scrolls, space ends (reset)")
	mcBit := 0
	if p.Multi {
		mcBit = 0x10
	}
	w.f("COLT    = $%04x", aColT)
	w.f("FLT     = $%04x", aFlT)
	w.f("ROWL    = $%04x", aRowL)
	w.f("ROWH    = $%04x", aRowH)
	w.f("MAXPX   = %d", maxPX)
	w.f("MAXPY   = %d", maxPY)
	w.f("MCBIT   = $%02x", mcBit)
	w.f("ANIMDATA = $%04x", aAnim)
	w.raw(`camx    = $40           ; camera: map pixel at the left / top edge (16 bit)
camy    = $42
nx      = $44           ; new camera
ny      = $46
ocx     = $48           ; camera in characters
ocy     = $4a
tl      = $4c           ; ROWL + ocy
th      = $4e           ; ROWH + ocy
mp      = $50           ; address in the map
dst     = $52
src     = $54
tmp     = $56
cnt     = $58
swap    = $59           ; 1: show the other screen at the next frame
front   = $5a           ; 0: $0400 shown, 1: $0c00 shown
dcx     = $5b
dcy     = $5c
joy     = $5d
spx     = $5e           ; position of sprite 0 (x 16 bit)
spy     = $60
spc     = $61           ; colour of sprite 0

        *= $0801
        !word basend, 2026
        !byte $9e, $34, $30, $39, $36, 0     ; SYS 4096
basend  !word 0

        *= $1000
start   sei
        lda #$36                ; BASIC ROM off (data up to $CFFF)
        sta $01
        lda #0
        sta $d011               ; screen off while the first screen is drawn
        sta $d015`)
	w.f("        lda #%d\n        sta $d020\n        lda #%d\n        sta $d021\n        lda #%d\n        sta $d022\n        lda #%d\n        sta $d023",
		p.Border&15, p.BG&15, p.MC1&15, p.MC2&15)
	w.f(`        lda #$ff
        sta $dc02
        lda #0
        sta $dc03
        sta front
        sta swap
        lda #<%d
        sta camx
        sta nx
        lda #>%d
        sta camx+1
        sta nx+1
        lda #<%d
        sta camy
        sta ny
        lda #>%d
        sta camy+1
        sta ny+1`, camX, camX, camY, camY)
	if game != nil {
		w.raw("        jsr ginit")
	}
	w.raw(`        jsr full
        lda #$18                ; screen $0400, characters $2000
        sta $d018
        jsr regs
loop    jsr w251
        lda swap
        beq noswap
        lda front               ; show the screen built last frame
        eor #1
        sta front
        tax
        lda d18,x
        sta $d018
        jsr regs
        lda #0
        sta swap
        lda front
        bne +
        jsr col0
        jmp after
+       jsr col1
        jmp after
noswap  jsr regs
after   jsr anim
        lda #$7f                ; space key?
        sta $dc00
        lda $dc01
        and #$10
        bne +
        jmp quit
+       lda $dc00
        sta joy`)
	if game != nil {
		w.raw("        jsr gframe")
	} else {
		w.raw("        jsr move")
	}
	w.raw(`        jsr camera
        jmp loop

d18     !byte $18, $38

; wait for raster line 251 (below the 24 rows)
w251    lda $d012
        cmp #251
        beq w251
-       lda $d012
        cmp #251
        bne -
        rts

; fine scroll (and sprite 0) of the camera shown now
regs    lda camx
        and #7
        eor #7
        ora #MCBIT
        sta $d016               ; 38 columns
        lda camy
        and #7
        eor #7
        ora #$10
        sta $d011               ; 24 rows`)
	if sp.sprite {
		w.raw(`        lda spx
        sta $d000
        lda spx+1
        and #1
        sta $d010
        lda spy
        sta $d001
        lda spc
        sta $d027`)
	}
	w.raw(`        rts

; tl / th = row tables + ocy
settab  lda #<ROWL
        clc
        adc ocy
        sta tl
        lda #>ROWL
        adc ocy+1
        sta tl+1
        lda #<ROWH
        clc
        adc ocy
        sta th
        lda #>ROWH
        adc ocy+1
        sta th+1
        rts

; mp = address of map row ocy+y, column ocx
rowmp   lda (tl),y
        clc
        adc ocx
        sta mp
        lda (th),y
        adc ocx+1
        sta mp+1
        rts

; coarse position of the new camera
coarse  lda nx+1
        sta tmp+1
        lda nx
        lsr tmp+1
        ror
        lsr tmp+1
        ror
        lsr tmp+1
        ror
        sta tmp
        sec
        sbc ocx
        sta dcx
        lda tmp
        sta ocx
        lda tmp+1
        sta ocx+1
        lda ny+1
        sta tmp+1
        lda ny
        lsr tmp+1
        ror
        lsr tmp+1
        ror
        lsr tmp+1
        ror
        sta tmp
        sec
        sbc ocy
        sta dcy
        lda tmp
        sta ocy
        lda tmp+1
        sta ocy+1
        lda nx
        sta camx
        lda nx+1
        sta camx+1
        lda ny
        sta camy
        lda ny+1
        sta camy+1
        rts

; the first screen ($0400) and its colours
full    jsr coarse
        jsr settab
        lda #<$0400
        sta dst
        lda #>$0400
        sta dst+1
        lda #0
        sta cnt
-       ldy cnt
        jsr rowmp
        ldy #39
--      lda (mp),y
        sta (dst),y
        dey
        bpl --
        lda dst
        clc
        adc #40
        sta dst
        bcc +
        inc dst+1
+       inc cnt
        lda cnt
        cmp #25
        bne -
        lda #0
        sta front
        jmp col0

; the camera moved: if it moved by a character, build the hidden screen
camera  jsr coarse
        lda dcx
        ora dcy
        bne +
        rts
+       lda #0                  ; src = shown screen + dcx + 40 * dcy
        sta src+1
        lda dcx
        sta src
        bpl +
        dec src+1
+       lda dcy
        beq ++
        bmi +
        lda src
        clc
        adc #40
        sta src
        lda src+1
        adc #0
        sta src+1
        jmp ++
+       lda src
        sec
        sbc #40
        sta src
        lda src+1
        sbc #0
        sta src+1
++      ldx front
        lda src+1
        clc
        adc scrhi,x
        sta src+1
        txa
        eor #1
        tax
        lda scrhi,x             ; hidden screen
        sta dst+1
        lda #0
        sta dst
        lda src                 ; the copy loop gets its addresses
        sta cp0+1
        lda src+1
        sta cp0+2
        lda dst
        sta cp1+1
        lda dst+1
        sta cp1+2
        lda src
        clc
        adc #250
        sta cp2+1
        lda src+1
        adc #0
        sta cp2+2
        lda dst+1
        sta cp3+2
        lda src
        clc
        adc #<500
        sta cp4+1
        lda src+1
        adc #>500
        sta cp4+2
        lda dst+1
        clc
        adc #1
        sta cp5+2
        lda src
        clc
        adc #<750
        sta cp6+1
        lda src+1
        adc #>750
        sta cp6+2
        lda dst+1
        clc
        adc #2
        sta cp7+2
        ldx #0
cp0     lda $ffff,x
cp1     sta $ffff,x
cp2     lda $ffff,x
cp3     sta $ff00+250,x
cp4     lda $ffff,x
cp5     sta $ff00+500-256,x
cp6     lda $ffff,x
cp7     sta $ff00+750-512,x
        inx
        cpx #250
        bne cp0
        jsr settab
        lda dcx                 ; new column
        beq nocol
        bmi +
        lda #39
        jmp ++
+       lda #0
++      sta cnt                 ; column on the screen
        clc
        adc dst
        sta src                 ; src: address on the hidden screen
        lda dst+1
        adc #0
        sta src+1
        ldy #0
-       sty tmp
        lda (tl),y
        clc
        adc ocx
        sta mp
        lda (th),y
        adc ocx+1
        sta mp+1
        ldy cnt
        lda (mp),y
        ldy #0
        sta (src),y
        lda src
        clc
        adc #40
        sta src
        bcc +
        inc src+1
+       ldy tmp
        iny
        cpy #25
        bne -
nocol   lda dcy                 ; new row
        beq norow
        lda #0
        sta src
        lda dst+1
        sta src+1
        ldy #0
        lda dcy
        bmi +
        lda #$c0                ; row 24: + 960
        sta src
        lda dst+1
        clc
        adc #3
        sta src+1
        ldy #24
+
        jsr rowmp
        ldy #39
-       lda (mp),y
        sta (src),y
        dey
        bpl -
norow   lda #1
        sta swap
        rts

scrhi   !byte $04, $0c

; colour RAM from the shown screen (after the switch, ahead of the raster beam)
quit    lda #$7f
        sta $dc00
-       lda $dc01
        and #$10
        beq -
        lda #$37
        sta $01
        jmp $fce2`)
	if game == nil {
		w.raw("\n; the joystick moves the camera")
		w.raw("move    lda camx\n        sta nx\n        lda camx+1\n        sta nx+1\n        lda camy\n        sta ny\n        lda camy+1\n        sta ny+1")
		dirs := []struct {
			v    string
			plus bool
			mx   int
		}{{"ny", false, 0}, {"ny", true, maxPY}, {"nx", false, 0}, {"nx", true, maxPX}}
		for _, d := range dirs {
			skip := w.l.next()
			w.f("        lsr joy\n        bcs %s", skip)
			if d.plus {
				w.addImm16(d.v, speed)
				w.clampMax16(d.v, d.mx)
			} else {
				w.subImm16Clamp0(d.v, speed)
			}
			w.f("%s", skip)
		}
		w.raw("        rts")
	}
	w.raw(p.scrollAnimCode(s, anims))
	w.raw(scrollColCode())
	if game != nil {
		w.raw(game.code(s, gameData))
	}
	w.raw("codeend")
	// data
	w.f("        *= $%04x", scChars)
	var cs []byte
	for _, c := range s.chars {
		cs = append(cs, p.Chars[c][:]...)
	}
	hexLines(&w.sb, cs, 16)
	w.f("        *= $%04x", aColT)
	col := make([]byte, 256)
	fl := make([]byte, 256)
	for i, c := range s.chars {
		col[i] = p.Colors[c] & 15
		fl[i] = p.CharFlag(c)
	}
	hexLines(&w.sb, col, 16)
	hexLines(&w.sb, fl, 16)
	lo, hi := make([]byte, s.h), make([]byte, s.h)
	for y := 0; y < s.h; y++ {
		a := aMap + y*s.w
		lo[y], hi[y] = byte(a), byte(a>>8)
	}
	hexLines(&w.sb, lo, 16)
	hexLines(&w.sb, hi, 16)
	var ad []byte
	for _, a := range anims {
		for f := 0; f < a.Count; f++ {
			ad = append(ad, p.Chars[int(a.Base)+f][:]...)
		}
	}
	if len(ad) > 0 {
		w.f("        *= $%04x", aAnim)
		hexLines(&w.sb, ad, 16)
	}
	w.f("        *= $%04x", aMap)
	hexLines(&w.sb, s.data, 16)
	if game != nil {
		w.f("        *= $%04x", gameData)
		hexLines(&w.sb, game.data(s), 16)
	}
	return w.sb.String(), nil
}

// scrollAnims: the animations whose character is on the map.
func (p *Project) scrollAnims(s *scrollMap) []Anim {
	var out []Anim
	for _, a := range p.Anims {
		if _, ok := s.local[a.Base]; ok && a.Count > 1 && int(a.Base)+a.Count <= p.N() {
			out = append(out, a)
		}
	}
	return out
}

// scrollAnimCode: copies the frames into the character of the set.
func (p *Project) scrollAnimCode(s *scrollMap, as []Anim) string {
	var sb strings.Builder
	wr := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	wr("\n; animated characters")
	wr("anim")
	addr := 0
	for i, a := range as {
		src := fmt.Sprintf("ad%d", i)
		wr(`        dec ac%[1]d
        bne an%[1]dx
        lda #%[4]d
        sta ac%[1]d
        ldx af%[1]d
        inx
        cpx #%[3]d
        bne an%[1]dk
        ldx #0
an%[1]dk  stx af%[1]d
        txa
        asl
        asl
        asl
        tax
        ldy #0
an%[1]dl  lda %[6]s,x
        sta $%04[5]x,y
        inx
        iny
        cpy #8
        bne an%[1]dl
an%[1]dx`, i, a.Base, a.Count, max(1, min(255, a.Speed)), scChars+int(s.local[a.Base])*8, src)
		addr += a.Count * 8
	}
	wr("        rts")
	for i := range as {
		wr("ac%d     !byte 1", i)
		wr("af%d     !byte 0", i)
	}
	// the frame tables are placed with the data; their labels:
	a := 0
	for i, an := range as {
		wr("ad%d     = ANIMDATA+%d", i, a)
		a += an.Count * 8
	}
	return sb.String()
}

// scrollColCode: colour RAM from the shown screen, in order from the top and fast enough to stay
// ahead of the raster beam (10 bytes per loop).
func scrollColCode() string {
	var sb strings.Builder
	for k, scr := range []int{0x0400, 0x0c00} {
		fmt.Fprintf(&sb, "col%d\n", k)
		for seg := 0; seg < 4; seg++ {
			fmt.Fprintf(&sb, "        ldx #0\nc%d%d\n", k, seg)
			for i := 0; i < 10; i++ {
				o := seg*250 + i
				fmt.Fprintf(&sb, "        ldy $%04x,x\n        lda COLT,y\n        sta $%04x,x\n", scr+o, 0xd800+o)
			}
			fmt.Fprintf(&sb, "        txa\n        clc\n        adc #10\n        tax\n        cpx #250\n        bne c%d%d\n", k, seg)
		}
		sb.WriteString("        rts\n")
	}
	return sb.String()
}
