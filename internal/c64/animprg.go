package c64

import (
	"fmt"
	"strings"
)

// --- Animation viewer (1.2) --------------------------------------------------------------
//
// The first frame is shown in full; every further frame (and the step from
// the last back to the first) is stored as the list of cells that change:
//
//   bitmap address (2), cell number (2), 8 bitmap bytes, screen, color = 14 bytes
//
// A record with the bitmap address high byte 0 ends a frame (low byte 0) or
// the whole loop (low byte 1). The player waits for the raster beam between
// the frames. BASIC is switched off, so the data may reach up to $CFFF.

// AnimFrame is one frame as C64 data.
type AnimFrame struct {
	Bitmap []byte // 8000
	Screen []byte // 1000
	Color  []byte // 1000 (nil for hires)
}

const (
	animScr0   = 0x4000 // screen of the first frame (copied to $0400)
	animCol0   = 0x4400 // color RAM of the first frame
	animStream = 0x4800
	animEnd    = 0xD000
)

// animDelta writes the cells that differ from a to b.
func animDelta(a, b AnimFrame, out *[]byte) int {
	n := 0
	for c := 0; c < Cells; c++ {
		same := a.Screen[c] == b.Screen[c]
		if b.Color != nil && a.Color != nil && a.Color[c]&15 != b.Color[c]&15 {
			same = false
		}
		for k := 0; k < 8 && same; k++ {
			if a.Bitmap[c*8+k] != b.Bitmap[c*8+k] {
				same = false
			}
		}
		if same {
			continue
		}
		bm := 0x2000 + c*8
		col := byte(0)
		if b.Color != nil {
			col = b.Color[c] & 15
		}
		*out = append(*out, byte(bm), byte(bm>>8), byte(c), byte(c>>8))
		*out = append(*out, b.Bitmap[c*8:c*8+8]...)
		*out = append(*out, b.Screen[c], col)
		n++
	}
	return n
}

// AnimationSource returns the ACME source of the animation viewer.
// delay: 50 Hz frames per animation frame.
func AnimationSource(frames []AnimFrame, hires bool, border, bg uint8, delay int) (string, error) {
	if len(frames) == 0 {
		return "", fmt.Errorf("no frames")
	}
	var stream []byte
	cells := 0
	for i := 1; i <= len(frames); i++ {
		if len(frames) > 1 {
			cells += animDelta(frames[i-1], frames[i%len(frames)], &stream)
		}
		if i < len(frames) {
			stream = append(stream, 0, 0)
		}
	}
	stream = append(stream, 1, 0)
	if animStream+len(stream) > animEnd {
		return "", fmt.Errorf("the animation is too large for the C64: %d bytes of changes (%d cells), at most %d bytes fit", len(stream), cells, animEnd-animStream)
	}
	d016 := 0x18
	if hires {
		d016 = 0x08
	}
	delay = min(max(delay, 1), 255)
	f0 := frames[0]
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	w("; Animation viewer – %d frames, saved by C64 DPainter", len(frames))
	w("; Assemble with ACME: acme -f cbm -o anim.prg anim.asm")
	w("; Space returns to BASIC (reset)")
	w("")
	w("!cpu 6510")
	w("* = $0801")
	w("        !byte $0b,$08,$ea,$07,$9e,$32,$30,$36,$31,$00,$00,$00")
	w("* = $080d")
	w("        sei")
	w("        lda #$36            ; BASIC off: RAM up to $cfff")
	w("        sta $01")
	w("        lda #$%02x", border&15)
	w("        sta $d020")
	w("        lda #$%02x", bg&15)
	w("        sta $d021")
	w("        ldx #0")
	w("copy:")
	for pg := 0; pg < 4; pg++ {
		w("        lda $%04x,x", animScr0+pg*256)
		w("        sta $%04x,x", 0x0400+pg*256)
		w("        lda $%04x,x", animCol0+pg*256)
		w("        sta $%04x,x", 0xd800+pg*256)
	}
	w("        inx")
	w("        bne copy")
	w("        lda $dd00")
	w("        and #$fc")
	w("        ora #$03            ; VIC bank 0")
	w("        sta $dd00")
	w("        lda #$3b            ; bitmap mode")
	w("        sta $d011")
	w("        lda #$%02x", d016)
	w("        sta $d016")
	w("        lda #$18            ; screen $0400, bitmap $2000")
	w("        sta $d018")
	w("restart:")
	w("        lda #<stream")
	w("        sta $fb")
	w("        lda #>stream")
	w("        sta $fc")
	w("frame:")
	w("        ldx #%d", delay)
	w("wait:")
	w("        lda $d012")
	w("        cmp #$f8")
	w("        bne wait")
	w("wait2:")
	w("        lda $d012")
	w("        cmp #$f8")
	w("        beq wait2")
	w("        dex")
	w("        bne wait")
	w("        lda #$7f            ; space: reset")
	w("        sta $dc00")
	w("        lda $dc01")
	w("        and #$10")
	w("        bne record")
	w("        jmp ($fffc)")
	w("record:")
	w("        ldy #0")
	w("        lda ($fb),y")
	w("        sta $fd")
	w("        iny")
	w("        lda ($fb),y")
	w("        bne cell")
	w("        lda $fd")
	w("        cmp #1")
	w("        beq restart")
	w("        lda #2")
	w("        jsr advance")
	w("        jmp frame")
	w("cell:")
	w("        sta $fe")
	w("        iny")
	w("        lda ($fb),y")
	w("        sta $f9")
	w("        iny")
	w("        lda ($fb),y")
	w("        sta $f7")
	for k := 0; k < 8; k++ {
		w("        ldy #%d", 4+k)
		w("        lda ($fb),y")
		w("        ldy #%d", k)
		w("        sta ($fd),y")
	}
	w("        lda $f7")
	w("        clc")
	w("        adc #$04")
	w("        sta $fa")
	w("        ldy #12")
	w("        lda ($fb),y")
	w("        ldy #0")
	w("        sta ($f9),y")
	w("        lda $f7")
	w("        clc")
	w("        adc #$d8")
	w("        sta $fa")
	w("        ldy #13")
	w("        lda ($fb),y")
	w("        ldy #0")
	w("        sta ($f9),y")
	w("        lda #14")
	w("        jsr advance")
	w("        jmp record")
	w("advance:")
	w("        clc")
	w("        adc $fb")
	w("        sta $fb")
	w("        bcc adv_done")
	w("        inc $fc")
	w("adv_done:")
	w("        rts")
	w("")
	w("* = $2000                   ; frame 1: bitmap")
	writeBytes(&b, f0.Bitmap)
	w("* = $%04x                   ; frame 1: screen", animScr0)
	writeBytes(&b, f0.Screen)
	col := f0.Color
	if col == nil {
		col = make([]byte, Cells)
	}
	w("* = $%04x                   ; frame 1: color RAM", animCol0)
	writeBytes(&b, col)
	w("* = $%04x                   ; the changes of every frame", animStream)
	w("stream:")
	writeBytes(&b, stream)
	return b.String(), nil
}

func writeBytes(b *strings.Builder, data []byte) {
	for i := 0; i < len(data); i += 16 {
		b.WriteString("        !byte ")
		for k := i; k < min(i+16, len(data)); k++ {
			if k > i {
				b.WriteByte(',')
			}
			fmt.Fprintf(b, "$%02x", data[k])
		}
		b.WriteByte('\n')
	}
}

// AnimationPRG assembles the viewer.
func AnimationPRG(frames []AnimFrame, hires bool, border, bg uint8, delay int) ([]byte, string, error) {
	src, err := AnimationSource(frames, hires, border, bg, delay)
	if err != nil {
		return nil, "", err
	}
	prg, err := Assemble(src)
	return prg, src, err
}
