package charmap

import (
	"fmt"
	"strings"

	"c64dpainter/internal/asm6502"
)

// The viewer: a C64 program that shows the map one screen at a time. The joystick in port 2
// moves one screen (40 × 25 characters) up, down, left or right; the space key ends it with a
// reset. The map is padded with empty characters to whole screens.

const (
	viewerCharset = 0x2000 // VIC bank 0, $D018 = $18
	viewerMap     = 0x2800
	viewerMapEnd  = 0xD000 // below the I/O area
)

// ViewerScreens: the number of screens across and down.
func (p *Project) ViewerScreens() (sw, sh int) { return (p.W + 39) / 40, (p.H + 24) / 25 }

// ViewerMaxBytes: the room for the map in the viewer.
const ViewerMaxBytes = viewerMapEnd - viewerMap

// ViewerSource makes the ACME source of the viewer.
func (p *Project) ViewerSource() (string, error) {
	sw, sh := p.ViewerScreens()
	wp := sw * 40
	if p.Wide() {
		return "", fmt.Errorf("the map uses %d characters; the simple viewer can show maps with up to 256 characters", p.HighChar()+1)
	}
	if wp*sh*25 > ViewerMaxBytes {
		return "", fmt.Errorf("the map needs %d bytes as whole screens; the viewer has room for %d (%d screens)", wp*sh*25, ViewerMaxBytes, ViewerMaxBytes/1000)
	}
	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	w("; map viewer – made with the map editor of C64 DPainter")
	w("; joystick in port 2: one screen up / down / left / right, space: end (reset)")
	w("SW      = %d         ; screens across", sw)
	w("SH      = %d         ; screens down", sh)
	w("WP      = %d        ; bytes per map row (whole screens)", wp)
	w("src     = $fb")
	w("dst     = $fd")
	w("col     = $f7")
	w("rows    = $02")
	w("")
	w(`        *= $0801
        !word basend, 2026
        !byte $9e, $32, $30, $36, $34, 0
basend  !word 0

        *= $0810
start   sei
        lda #$36                ; BASIC ROM off: the data may reach $A000-$BFFF
        sta $01
        lda #%d
        sta $d020
        lda #%d
        sta $d021
        lda #$18                ; screen $0400, characters $2000
        sta $d018
        lda #$1b
        sta $d011
        lda #$08
        sta $d016
        lda #$ff                ; CIA 1: port A out (keyboard), port B in
        sta $dc02
        lda #0
        sta $dc03
        sta sx
        sta sy
        sta held
        jsr draw
loop    jsr vsync
        lda #$7f                ; space key?
        sta $dc00
        lda $dc01
        and #$10
        bne +
        jmp quit
+       lda $dc00               ; joystick 2: bits 0..3 low = up, down, left, right
        and #$0f
        cmp #$0f
        bne +
        lda #0                  ; released: the next push moves again
        sta held
        jmp loop
+       ldx held                ; one screen per push
        bne loop
        inc held
        sta joy
        lsr joy                 ; up
        bcs +
        lda sy
        beq +
        dec sy
        jmp moved
+       lsr joy                 ; down
        bcs +
        lda sy
        cmp #SH-1
        bcs +
        inc sy
        jmp moved
+       lsr joy                 ; left
        bcs +
        lda sx
        beq +
        dec sx
        jmp moved
+       lsr joy                 ; right
        bcs +
        lda sx
        cmp #SW-1
        bcs +
        inc sx
moved   jsr draw
+       jmp loop

vsync   bit $d011               ; wait for the lower border
        bmi vsync
-       lda $d012
        cmp #$fa
        bne -
        rts

; draw the screen sx, sy: 25 rows of 40 characters, colours from the table
draw    ldx sy
        lda sylo,x
        sta src
        lda syhi,x
        sta src+1
        ldx sx
        lda src
        clc
        adc sxlo,x
        sta src
        lda src+1
        adc sxhi,x
        sta src+1
        lda #$00
        sta dst
        sta col
        lda #$04
        sta dst+1
        lda #$d8
        sta col+1
        lda #25
        sta rows
--      ldy #39
-       lda (src),y
        sta (dst),y
        tax
        lda colors,x
        sta (col),y
        dey
        bpl -
        lda src
        clc
        adc #<WP
        sta src
        lda src+1
        adc #>WP
        sta src+1
        lda dst
        clc
        adc #40
        sta dst
        sta col
        bcc +
        inc dst+1
        inc col+1
+       dec rows
        bne --
        rts

quit    lda #$7f                ; wait until space is released, then reset
        sta $dc00
-       lda $dc01
        and #$10
        beq -
        jmp $fce2

sx      !byte 0
sy      !byte 0
held    !byte 0
joy     !byte 0`, p.Border&15, p.BG&15)
	src := sb.String()
	sb.Reset()
	src = strings.Replace(src, "        lda #$08\n        sta $d016\n", p.viewerMC(), 1)
	src = strings.Replace(src, "loop    jsr vsync\n", "loop    jsr vsync\n        jsr anim\n", 1)
	sb.WriteString(src)
	sb.WriteString(p.animV1())
	w("v1end")
	var lo, hi []string
	for y := 0; y < sh; y++ {
		a := viewerMap + y*25*wp
		lo, hi = append(lo, fmt.Sprintf("$%02x", a&255)), append(hi, fmt.Sprintf("$%02x", a>>8))
	}
	w("sylo    !byte %s", strings.Join(lo, ","))
	w("syhi    !byte %s", strings.Join(hi, ","))
	lo, hi = nil, nil
	for x := 0; x < sw; x++ {
		lo, hi = append(lo, fmt.Sprintf("$%02x", (x*40)&255)), append(hi, fmt.Sprintf("$%02x", (x*40)>>8))
	}
	w("sxlo    !byte %s", strings.Join(lo, ","))
	w("sxhi    !byte %s", strings.Join(hi, ","))
	w("colors")
	cols := make([]byte, SetChars)
	for i := range cols {
		cols[i] = p.Colors[i] & 15
	}
	hexLines(&sb, cols, 16)
	w("")
	w("        *= $%04x          ; the character set", viewerCharset)
	var cs []byte
	for i := 0; i < SetChars; i++ {
		cs = append(cs, p.Chars[i][:]...)
	}
	hexLines(&sb, cs, 8)
	w("")
	w("        *= $%04x          ; the map, padded to whole screens", viewerMap)
	row := make([]byte, wp)
	for y := 0; y < sh*25; y++ {
		for x := range row {
			row[x] = byte(p.At(x, y))
		}
		hexLines(&sb, row, 40)
	}
	return sb.String(), nil
}

// ViewerPRG assembles the viewer: the simple one for maps with up to 256 characters that fit
// as whole screens, otherwise the block viewer (one character set per screen).
func (p *Project) ViewerPRG() ([]byte, *ViewerReport, error) {
	sw, sh := p.ViewerScreens()
	if !p.Wide() && sw*40*sh*25 <= ViewerMaxBytes {
		src, err := p.ViewerSource()
		if err != nil {
			return nil, nil, err
		}
		r, err := asm6502.Assemble(src)
		if err != nil {
			return nil, nil, err
		}
		if end := r.Labels["v1end"]; end > viewerCharset {
			return nil, nil, fmt.Errorf("viewer code too long ($%04x)", end)
		}
		prg := r.PRG()
		return prg, &ViewerReport{Screens: sw * sh, Bytes: len(prg), MaxPerScr: p.HighChar() + 1}, nil
	}
	src, rep, err := p.viewer2Source()
	if err != nil {
		return nil, nil, err
	}
	r, err := asm6502.Assemble(src)
	if err != nil {
		return nil, nil, err
	}
	if end := r.Labels["codeend"]; end > 0x1800 {
		return nil, nil, fmt.Errorf("viewer code too long ($%04x)", end)
	}
	prg := r.PRG()
	rep.Bytes = len(prg)
	return prg, rep, nil
}

// ViewerStart: the start address of the viewer program (for running it in an emulator).
func ViewerStart(prg []byte) uint16 {
	if len(prg) > 0x1000-0x801+2 && len(prg) > 2 {
		// the block viewer starts at $1000 (SYS 4096), the simple one at $0810
		if string(prg[2+5:2+9]) == "4096" {
			return v2Code
		}
	}
	return 0x0810
}
