package charmap

import (
	"fmt"
	"strings"
)

// Multicolour and animations for both viewers.

// viewerMC: the VIC set-up for the colours of the project ($D016, and $D022/$D023 for multicolour).
func (p *Project) viewerMC() string {
	if !p.Multi {
		return "        lda #$08\n        sta $d016\n"
	}
	return fmt.Sprintf(`        lda #$18                ; multicolour characters
        sta $d016
        lda #%d
        sta $d022
        lda #%d
        sta $d023
`, p.MC1&15, p.MC2&15)
}

// viewerAnims: the animations that the viewer can show.
func (p *Project) viewerAnims(maxChar int) []Anim {
	var out []Anim
	for _, a := range p.Anims {
		if a.Count > 1 && int(a.Base)+a.Count <= min(p.N(), maxChar) {
			out = append(out, a)
		}
	}
	return out
}

// animV1: the animation routine of the simple viewer: every step copies the pixels of the next
// frame (kept in a table, since the character itself is overwritten) into the character.
func (p *Project) animV1() string {
	as := p.viewerAnims(SetChars)
	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	w("anim")
	for i, a := range as {
		w(`        dec ac%[1]d                 ; animation %[1]d: character %[2]d, %[3]d frames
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
an%[1]dl  lda ad%[1]d,x
        sta $%04[5]x,y
        inx
        iny
        cpy #8
        bne an%[1]dl
an%[1]dx`, i, a.Base, a.Count, max(1, min(255, a.Speed)), viewerCharset+int(a.Base)*8)
	}
	w("        rts")
	for i, a := range as {
		w("ac%d     !byte 1", i)
		w("af%d     !byte 0", i)
		w("ad%d", i)
		var b []byte
		for f := 0; f < a.Count; f++ {
			b = append(b, p.Chars[int(a.Base)+f][:]...)
		}
		hexLines(&sb, b, 8)
	}
	return sb.String()
}

// animV2: the animation routine of the block viewer: if the character is on the screen, the
// pixels of the next frame are copied from the pool into its place in the visible character set.
func (p *Project) animV2(aPool, aLut int) string {
	as := p.viewerAnims(p.HighChar() + 1)
	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	w(`anim    lda #$20                ; the visible character set
        ldx hid
        beq +
        lda #$28
+       sta csh`)
	for i, a := range as {
		w(`        dec ac%[1]d                 ; animation %[1]d: character %[2]d, %[3]d frames
        bne an%[1]dx
        lda #%[4]d
        sta ac%[1]d
        ldx af%[1]d
        inx
        cpx #%[3]d
        bne an%[1]dk
        ldx #0
an%[1]dk  stx af%[1]d
        lda $%04[5]x            ; place of the character on this screen
        cmp #$ff
        beq an%[1]dx
        tay
        asl
        asl
        asl
        sta dst
        tya
        lsr
        lsr
        lsr
        lsr
        lsr
        clc
        adc csh
        sta dst+1
        lda as%[1]dl,x
        sta src
        lda as%[1]dh,x
        sta src+1
        ldy #7
an%[1]dl  lda (src),y
        sta (dst),y
        dey
        bpl an%[1]dl
an%[1]dx`, i, a.Base, a.Count, max(1, min(255, a.Speed)), aLut+int(a.Base))
	}
	w("        rts")
	for i, a := range as {
		w("ac%d     !byte 1", i)
		w("af%d     !byte 0", i)
		var lo, hi []string
		for f := 0; f < a.Count; f++ {
			addr := aPool + (int(a.Base)+f)*8
			lo, hi = append(lo, fmt.Sprintf("$%02x", addr&255)), append(hi, fmt.Sprintf("$%02x", addr>>8))
		}
		w("as%dl    !byte %s", i, strings.Join(lo, ","))
		w("as%dh    !byte %s", i, strings.Join(hi, ","))
	}
	return sb.String()
}
