package c64

import (
	"fmt"
	"strings"
)

// --- Sprites over the bitmap (1.2) -----------------------------------------------------
//
// Up to 8 sprites from the sprite bank lie over the picture, for more colors
// or finer detail (hires sprites over a multicolor picture). The viewer shows
// the bitmap and switches the sprites on.

// OverlaySprite is one placed sprite: X, Y in hires pixels of the picture.
type OverlaySprite struct {
	Sprite int  `json:"sprite"`
	X      int  `json:"x"`
	Y      int  `json:"y"`
	On     bool `json:"on"`
}

const overlaySprData = 0x0c00 // 8 × 64 bytes, pointers $30 …

// OverlaySource returns the ACME source of the viewer: bitmap plus sprites.
func OverlaySource(f AnimFrame, hires bool, border, bg uint8, spr []OverlaySprite, bank *SpriteBank) (string, error) {
	var used []OverlaySprite
	for _, s := range spr {
		if s.On && s.Sprite >= 0 && s.Sprite < len(bank.Sprites) {
			used = append(used, s)
		}
	}
	if len(used) > 8 {
		return "", fmt.Errorf("the C64 shows at most 8 sprites at once")
	}
	d016 := 0x18
	if hires {
		d016 = 0x08
	}
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	w("; Picture with %d sprites over it, saved by C64 DPainter", len(used))
	w("; Assemble with ACME: acme -f cbm -o picture.prg picture.asm")
	w("; Space returns to BASIC (reset)")
	w("")
	w("!cpu 6510")
	w("* = $0801")
	w("        !byte $0b,$08,$ea,$07,$9e,$32,$30,$36,$31,$00,$00,$00")
	w("* = $080d")
	w("        sei")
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
	// sprite registers
	var en, msb, mc, ex, ey byte
	for n, s := range used {
		sp := &bank.Sprites[s.Sprite]
		x, y := s.X+24, s.Y+50
		bit := byte(1 << n)
		en |= bit
		if x > 255 {
			msb |= bit
		}
		if sp.Multi {
			mc |= bit
		}
		if sp.ExpandX {
			ex |= bit
		}
		if sp.ExpandY {
			ey |= bit
		}
		w("        lda #$%02x            ; sprite %d: bank sprite %d at %d, %d", 0x30+n, n, s.Sprite, s.X, s.Y)
		w("        sta $%04x", 0x07f8+n)
		w("        lda #$%02x", x&255)
		w("        sta $%04x", 0xd000+2*n)
		w("        lda #$%02x", y&255)
		w("        sta $%04x", 0xd001+2*n)
		w("        lda #$%02x", sp.Color&15)
		w("        sta $%04x", 0xd027+n)
	}
	reg := func(v byte, addr int, what string) {
		w("        lda #$%02x            ; %s", v, what)
		w("        sta $%04x", addr)
	}
	reg(msb, 0xd010, "x bit 8")
	reg(mc, 0xd01c, "multicolor sprites")
	reg(bank.MC1&15, 0xd025, "sprite multicolor 1")
	reg(bank.MC2&15, 0xd026, "sprite multicolor 2")
	reg(ex, 0xd01d, "expand x")
	reg(ey, 0xd017, "expand y")
	reg(0, 0xd01b, "sprites in front of the picture")
	reg(en, 0xd015, "sprites on")
	w("wait:")
	w("        lda #$7f            ; space: reset")
	w("        sta $dc00")
	w("        lda $dc01")
	w("        and #$10")
	w("        bne wait")
	w("        jmp ($fffc)")
	w("")
	w("* = $%04x                   ; sprite data", overlaySprData)
	for n, s := range used {
		sp := &bank.Sprites[s.Sprite]
		w("; sprite %d (bank sprite %d)", n, s.Sprite)
		data := append(append([]byte(nil), sp.Data[:]...), 0)
		writeBytes(&b, data)
	}
	w("* = $2000                   ; bitmap")
	writeBytes(&b, f.Bitmap)
	w("* = $%04x                   ; screen", animScr0)
	writeBytes(&b, f.Screen)
	col := f.Color
	if col == nil {
		col = make([]byte, Cells)
	}
	w("* = $%04x                   ; color RAM", animCol0)
	writeBytes(&b, col)
	return b.String(), nil
}

// OverlayPRG assembles the viewer.
func OverlayPRG(f AnimFrame, hires bool, border, bg uint8, spr []OverlaySprite, bank *SpriteBank) ([]byte, string, error) {
	src, err := OverlaySource(f, hires, border, bg, spr, bank)
	if err != nil {
		return nil, "", err
	}
	prg, err := Assemble(src)
	return prg, src, err
}
