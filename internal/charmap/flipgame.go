package charmap

import (
	"fmt"
	"strings"

	"c64dpainter/internal/asm6502"
)

// The level tester for maps with more than 256 characters: built on the block viewer, which
// makes its own character set for every screen. The screen changes when the circle leaves it.

func (p *Project) flipGameSource(g *gameGen) (string, error) {
	g.flip = true
	src, _, err := p.viewer2SourceG(g)
	return src, err
}

// assembleFlip checks the code places of the screen-by-screen tester.
func assembleFlip(src string) ([]byte, error) {
	r, err := asm6502.Assemble(src)
	if err != nil {
		return nil, err
	}
	if end := r.Labels["codeend"]; end > 0x1800 {
		return nil, fmt.Errorf("viewer code too long ($%04x)", end)
	}
	if end := r.Labels["gameend"]; end > v2End {
		return nil, fmt.Errorf("the map needs %d bytes in the level tester, there is room for %d", end-v2Data, v2End-v2Data)
	}
	return r.PRG(), nil
}

// flipPatch changes the main loop of the block viewer: the game instead of the joystick.
func (g *gameGen) flipPatch(src string) string {
	i := strings.Index(src, "loop    jsr vsync\n")
	j := strings.Index(src, "moved   jsr build\n+       jmp loop\n")
	if i < 0 || j < 0 {
		return src
	}
	j += len("moved   jsr build\n+       jmp loop\n")
	src = src[:i] + `loop    jsr vsync
        jsr fregs
        jsr anim
        lda #$7f                ; space key?
        sta $dc00
        lda $dc01
        and #$10
        bne +
        jmp quit
+       lda $dc00
        sta joy
        jsr gframe
        jmp loop
` + src[j:]
	src = strings.Replace(src, "        sta sx\n        sta sy\n", "", 1)
	src = strings.Replace(src, "        sta hid\n        jsr build\n", "        sta hid\n        jsr ginit\n        jsr build\n", 1)
	return src
}

// flipCode: the engine part of the screen-by-screen tester.
func (g *gameGen) flipCode() string {
	sw, sh := g.p.ViewerScreens()
	sx0, sy0 := min(g.sx/320, sw-1), min(g.sy/200, sh-1)
	var cxl, cxh, cyl, cyh []string
	for i := 0; i < sw; i++ {
		cxl, cxh = append(cxl, fmt.Sprintf("$%02x", (i*320)&255)), append(cxh, fmt.Sprintf("$%02x", (i*320)>>8))
	}
	for i := 0; i < sh; i++ {
		cyl, cyh = append(cyl, fmt.Sprintf("$%02x", (i*200)&255)), append(cyh, fmt.Sprintf("$%02x", (i*200)>>8))
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `
camx    = $40           ; top left of the screen in map pixels
camy    = $42
spx     = $5e
spy     = $60
spc     = $61
fp      = $50

; the screen of the start
fspawn  lda #%d
        sta sx
        lda #%d
        sta sy
setcam  ldx sx
        lda cxl,x
        sta camx
        lda cxh,x
        sta camx+1
        ldx sy
        lda cyl,x
        sta camy
        lda cyh,x
        sta camy+1
        rts

fbuild  jsr setcam
        jsr spos
        jmp build

; sprite 0 (after the raster reached the bottom)
fregs   lda spx
        sta $d000
        lda spx+1
        and #1
        sta $d010
        lda spy
        sta $d001
        lda spc
        sta $d027
        rts

; another screen when the centre of the circle leaves this one
follow  lda plx                 ; t16 = centre x - camx
        clc
        adc #6
        sta t16
        lda plx+1
        adc #0
        sta t16+1
        lda t16
        sec
        sbc camx
        sta t16
        lda t16+1
        sbc camx+1
        sta t16+1
        bpl +
        lda sx                  ; left of the screen
        beq fy
        dec sx
        jmp fnew
+       bne +                   ; >= 256: maybe right of it
        jmp fy
+       lda t16
        cmp #<320
        bcc fy
        lda sx
        cmp #SW-1
        bcs fy
        inc sx
        jmp fnew
fy      lda ply
        clc
        adc #6
        sta t16
        lda ply+1
        adc #0
        sta t16+1
        lda t16
        sec
        sbc camy
        sta t16
        lda t16+1
        sbc camy+1
        sta t16+1
        bpl +
        lda sy
        beq spos
        dec sy
        jmp fnew
+       bne ++                  ; >= 256: below
        lda t16
        cmp #200
        bcc spos
++      lda sy
        cmp #SH-1
        bcs spos
        inc sy
fnew    jsr fbuild
spos    lda plx                 ; sprite x = plx - camx + 24
        sec
        sbc camx
        sta spx
        lda plx+1
        sbc camx+1
        sta spx+1
        lda spx
        clc
        adc #24
        sta spx
        lda spx+1
        adc #0
        sta spx+1
        lda ply                 ; sprite y = ply - camy + 50
        sec
        sbc camy
        clc
        adc #50
        sta spy
        rts

; flags of the map pixel (gx, gy): the character comes from the blocks
getfl   lda gx+1
        bmi gfout0
        lda gy+1
        bpl +
gfout0  lda #SOLID
        rts
+       lda gx+1                ; g0 = column
        sta g0+1
        lda gx
        lsr g0+1
        ror
        lsr g0+1
        ror
        lsr g0+1
        ror
        sta g0
        lda g0+1
        cmp #>MAPW
        bcc +
        bne gfout0
        lda g0
        cmp #<MAPW
        bcs gfout0
+       lda gy+1                ; t16 = row
        sta t16+1
        lda gy
        lsr t16+1
        ror
        lsr t16+1
        ror
        lsr t16+1
        ror
        sta t16
        lda t16+1
        cmp #>MAPH
        bcc +
        bne gfbel0
        lda t16
        cmp #<MAPH
        bcc +
gfbel0  lda #BELOW
        rts
+       ldy #0
        lda #<RTLA              ; g2 = address of the block row + block column
        clc
        adc t16
        sta fp
        lda #>RTLA
        adc t16+1
        sta fp+1
        lda (fp),y
        sta g2
        lda #<RTHA
        clc
        adc t16
        sta fp
        lda #>RTHA
        adc t16+1
        sta fp+1
        lda (fp),y
        sta g2+1
        lda #<CTLA
        clc
        adc g0
        sta fp
        lda #>CTLA
        adc g0+1
        sta fp+1
        lda (fp),y
        clc
        adc g2
        sta g2
        lda #<CTHA
        clc
        adc g0
        sta fp
        lda #>CTHA
        adc g0+1
        sta fp+1
        lda (fp),y
        adc g2+1
        sta g2+1
        lda (g2),y              ; the block
        tax
        lda #<RILA              ; g2 = address of the block + offset of the row
        clc
        adc t16
        sta fp
        lda #>RILA
        adc t16+1
        sta fp+1
        lda (fp),y
        clc
        adc tadrl,x
        sta g2
        lda #<RIHA
        clc
        adc t16
        sta fp
        lda #>RIHA
        adc t16+1
        sta fp+1
        lda (fp),y
        adc tadrh,x
        sta g2+1
        lda #<CIA               ; offset of the column
        clc
        adc g0
        sta fp
        lda #>CIA
        adc g0+1
        sta fp+1
        lda (fp),y
        tay
        lda (g2),y              ; character (16 bit) → flags
        clc
        adc #<FLG
        sta fp
        iny
        lda (g2),y
        adc #>FLG
        sta fp+1
        ldy #0
        lda (fp),y
        rts
gfout   lda #SOLID
        rts
gfbel   lda #BELOW
        rts

cxl     !byte %s
cxh     !byte %s
cyl     !byte %s
cyh     !byte %s
`, sx0, sy0, strings.Join(cxl, ","), strings.Join(cxh, ","), strings.Join(cyl, ","), strings.Join(cyh, ","))
	return sb.String()
}
