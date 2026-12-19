package charmap

import (
	"fmt"
	"strings"
)

// The block viewer: for maps with more than 256 characters (as made by CharPad Pro) or maps
// too big for the simple viewer. The map is kept as blocks; for every screen the program
// builds its own character set of the characters that screen needs (at most 255), on a
// hidden screen, and then shows it. Screens and character sets: $0400/$2000 and $0C00/$2800.

const (
	v2Code   = 0x1000
	v2Data   = 0x3000
	v2End    = 0xD000
	v2MaxLoc = 255 // characters per screen ($FF marks "not yet on this screen")
)

// ViewerReport: what the viewer can show.
type ViewerReport struct {
	Blocks    bool  // the block viewer is used
	Screens   int   // screens of the map
	Bytes     int   // size of the program
	TooMany   []int // screens that need more than 255 different characters (shown wrong)
	MaxPerScr int   // the most different characters of one screen
}

// v2Cut: the map as blocks (at most 255, one more is needed for the padding).
func (p *Project) v2Cut() (q *Project, tiles [][]uint16, mapv []int, mw, mh int, err error) {
	sizes := [][2]int{{p.TileW, p.TileH}, {2, 2}, {4, 4}, {8, 8}, {4, 2}, {8, 4}}
	for _, s := range sizes {
		q = p
		if s[0] != p.TileW || s[1] != p.TileH {
			q = p.Clone()
			q.Tiles = nil
			q.SetTileSize(s[0], s[1])
		}
		if q.TileW*q.TileH == 1 {
			continue
		}
		tiles, mapv, mw, mh, _ = q.CutTiles()
		tiles, mapv = usedTiles(tiles, mapv)
		if len(tiles) <= 255 {
			return q, tiles, mapv, mw, mh, nil
		}
	}
	return nil, nil, nil, 0, 0, fmt.Errorf("the map needs more than 255 different blocks; the viewer cannot show it")
}

// viewer2Source makes the ACME source of the block viewer.
func (p *Project) viewer2Source() (string, *ViewerReport, error) { return p.viewer2SourceG(nil) }

// viewer2SourceG: the block viewer, or with game the level tester screen by screen.
func (p *Project) viewer2SourceG(game *gameGen) (string, *ViewerReport, error) {
	q, tiles, mapv, mw, mh, err := p.v2Cut()
	if err != nil {
		return "", nil, err
	}
	tw, th := q.TileW, q.TileH
	ts := tw * th * 2 // bytes per block
	sw, sh := p.ViewerScreens()
	rep := &ViewerReport{Blocks: true, Screens: sw * sh}
	// padding: a block of empty characters for everything right of and below the map
	empty := -1
	for k, t := range tiles {
		all := true
		for _, c := range t {
			if c != p.Empty {
				all = false
				break
			}
		}
		if all {
			empty = k
			break
		}
	}
	if empty < 0 {
		t := make([]uint16, tw*th)
		for i := range t {
			t[i] = p.Empty
		}
		tiles = append(tiles, t)
		empty = len(tiles) - 1
	}
	mwp, mhp := (sw*40+tw-1)/tw, (sh*25+th-1)/th
	tmap := make([]byte, mwp*mhp)
	for y := 0; y < mhp; y++ {
		for x := 0; x < mwp; x++ {
			k := empty
			if x < mw && y < mh {
				k = mapv[y*mw+x]
			}
			tmap[y*mwp+x] = byte(k)
		}
	}
	// characters per screen
	for sy := 0; sy < sh; sy++ {
		for sx := 0; sx < sw; sx++ {
			seen := map[uint16]bool{}
			for y := 0; y < 25; y++ {
				for x := 0; x < 40; x++ {
					X, Y := sx*40+x, sy*25+y
					t := tiles[tmap[(Y/th)*mwp+X/tw]]
					seen[t[(Y%th)*tw+X%tw]] = true
				}
			}
			rep.MaxPerScr = max(rep.MaxPerScr, len(seen))
			if len(seen) > v2MaxLoc {
				rep.TooMany = append(rep.TooMany, sy*sw+sx)
			}
		}
	}
	nch := p.HighChar() + 1
	// memory layout of the data
	addr := v2Data
	place := func(n int) int { a := addr; addr += n; return a }
	aTmap := place(len(tmap))
	aTiles := place(len(tiles) * ts)
	aPool := place(nch * 8)
	aCols := place(nch)
	aLut := place(nch)
	rows, cols := sh*25, sw*40
	aRTL, aRTH := place(rows), place(rows)
	aRIL, aRIH := place(rows), place(rows)
	aCTL, aCTH := place(cols), place(cols)
	aCI := place(cols)
	var aFlg, aShape, aGame int
	if game != nil {
		aFlg = place(nch)
		aShape = place(64)
		aGame = addr
	}
	if addr > v2End {
		return "", nil, fmt.Errorf("the map needs %d bytes in the viewer, there is room for %d", addr-v2Data, v2End-v2Data)
	}

	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	w("; map viewer (blocks) – made with the map editor of C64 DPainter")
	w("; joystick in port 2: one screen up / down / left / right, space: end (reset)")
	w("; every screen gets its own character set of the characters it needs")
	w("SW      = %d", sw)
	w("SH      = %d", sh)
	w("LUT     = $%04x      ; character → character of this screen ($ff: not yet)", aLut)
	w("POOL    = $%04x      ; all characters, 8 bytes each", aPool)
	w("COLS    = $%04x      ; colour of each character", aCols)
	w(`ta      = $10        ; address in the map of blocks
tp      = $12        ; address in the block
g       = $14        ; character of the map (16 bit)
lp      = $16        ; address in LUT
src     = $18
dst     = $1a
sp      = $1c        ; row on the hidden screen
cb      = $1e        ; row in the colour buffer
rtl     = $20        ; row tables of this screen
rth     = $22
ril     = $24
rih     = $26
ctl     = $28        ; column tables of this screen
cth     = $2a
cin     = $2c
r       = $2e
c       = $2f
next    = $30        ; next free character of the screen
hid     = $31        ; 0: build on $0c00/$2800, 1: on $0400/$2000
loc     = $32
csh     = $33        ; high byte of the hidden character set

        *= $0801
        !word basend, 2026
        !byte $9e, $34, $30, $39, $36, 0     ; SYS 4096
basend  !word 0

        *= $1000
start   sei
        lda #$36                ; BASIC ROM off: the data may reach $A000-$BFFF
        sta $01
        lda #%d
        sta $d020
        lda #%d
        sta $d021
        lda #$1b
        sta $d011
        lda #$08
        sta $d016
        lda #$ff
        sta $dc02
        lda #0
        sta $dc03
        sta sx
        sta sy
        sta held
        sta hid
        jsr build
loop    jsr vsync
        lda #$7f                ; space key?
        sta $dc00
        lda $dc01
        and #$10
        bne +
        jmp quit
+       lda $dc00               ; joystick 2
        and #$0f
        cmp #$0f
        bne +
        lda #0
        sta held
        jmp loop
+       ldx held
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
moved   jsr build
+       jmp loop

vsync   bit $d011
        bmi vsync
-       lda $d012
        cmp #$fa
        bne -
        rts

; build screen sx, sy on the hidden screen, then show it
build   ldx lastn               ; forget the characters of the last screen
        beq +
-       dex
        lda usedl,x
        sta lp
        lda usedh,x
        sta lp+1
        lda #$ff
        ldy #0
        sta (lp),y
        cpx #0
        bne -
+       ldx sy                  ; row tables of this screen
        lda syrtl,x
        sta rtl
        lda syrth,x
        sta rtl+1
        lda syrhl,x
        sta rth
        lda syrhh,x
        sta rth+1
        lda syill,x
        sta ril
        lda syilh,x
        sta ril+1
        lda syihl,x
        sta rih
        lda syihh,x
        sta rih+1
        ldx sx                  ; column tables of this screen
        lda sxctl,x
        sta ctl
        lda sxcth,x
        sta ctl+1
        lda sxchl,x
        sta cth
        lda sxchh,x
        sta cth+1
        lda sxcil,x
        sta cin
        lda sxcih,x
        sta cin+1
        lda #0
        sta next
        sta sp
        sta cb
        lda #>cbuf
        sta cb+1
        lda hid                 ; hidden screen and character set
        bne +
        lda #$0c
        sta sp+1
        lda #$28
        sta csh
        jmp ++
+       lda #$04
        sta sp+1
        lda #$20
        sta csh
++      lda #0
        sta r
row     lda #0
        sta c
cell    ldy r                   ; address of the block number
        lda (rtl),y
        sta ta
        lda (rth),y
        sta ta+1
        ldy c
        lda ta
        clc
        adc (ctl),y
        sta ta
        lda ta+1
        adc (cth),y
        sta ta+1
        ldy #0
        lda (ta),y              ; block number
        tax
        lda tadrl,x             ; address of the block
        ldy r
        clc
        adc (ril),y
        sta tp
        lda tadrh,x
        adc (rih),y
        sta tp+1
        ldy c
        lda (cin),y             ; column in the block × 2
        tay
        lda (tp),y              ; character (16 bit)
        sta g
        iny
        lda (tp),y
        sta g+1
        lda g                   ; already on this screen?
        clc
        adc #<LUT
        sta lp
        lda g+1
        adc #>LUT
        sta lp+1
        ldy #0
        lda (lp),y
        cmp #$ff
        beq new
        jmp have
new     lda next
        cmp #$ff
        bne +
        lda #0                  ; more than 255 characters: shown wrong
        jmp have
+       sta (lp),y              ; y = 0
        tax
        lda lp
        sta usedl,x
        lda lp+1
        sta usedh,x
        lda g                   ; src = POOL + g * 8
        sta src
        lda g+1
        asl src
        rol
        asl src
        rol
        asl src
        rol
        sta src+1
        lda src
        clc
        adc #<POOL
        sta src
        lda src+1
        adc #>POOL
        sta src+1
        txa                     ; dst = character set + local * 8
        asl
        asl
        asl
        sta dst
        txa
        lsr
        lsr
        lsr
        lsr
        lsr
        clc
        adc csh
        sta dst+1
        ldy #7
-       lda (src),y
        sta (dst),y
        dey
        bpl -
        lda g                   ; colour of the character
        clc
        adc #<COLS
        sta src
        lda g+1
        adc #>COLS
        sta src+1
        ldy #0
        lda (src),y
        sta lcol,x
        inc next
        txa
have    ldy c
        sta (sp),y
        tax
        lda lcol,x
        sta (cb),y
        inc c
        lda c
        cmp #40
        beq +
        jmp cell
+       lda sp                  ; next row
        clc
        adc #40
        sta sp
        bcc +
        inc sp+1
+       lda cb
        clc
        adc #40
        sta cb
        bcc +
        inc cb+1
+       inc r
        lda r
        cmp #25
        beq +
        jmp row
+       lda next                ; the LUT stays for the animations of this screen
        sta lastn
        jsr vsync               ; show the new screen
        lda hid
        bne +
        lda #$3a                ; screen $0c00, characters $2800
        sta $d018
        jmp ++
+       lda #$18                ; screen $0400, characters $2000
        sta $d018
++      lda hid
        eor #1
        sta hid
        ldx #0                  ; colours
-       lda cbuf,x
        sta $d800,x
        lda cbuf+250,x
        sta $d800+250,x
        lda cbuf+500,x
        sta $d800+500,x
        lda cbuf+750,x
        sta $d800+750,x
        inx
        cpx #250
        bne -
        rts

quit    lda #$7f
        sta $dc00
-       lda $dc01
        and #$10
        beq -
        jmp $fce2

sx      !byte 0
sy      !byte 0
held    !byte 0
joy     !byte 0
lastn   !byte 0
ANIMCODE
codeend
lcol    = $1800             ; colour of each character of the screen
usedl   = $1900             ; LUT entries used on this screen
usedh   = $1a00
cbuf    = $1c00             ; colours of the hidden screen`, p.Border&15, p.BG&15)
	{
		src := sb.String()
		sb.Reset()
		src = strings.Replace(src, "        lda #$08\n        sta $d016\n", p.viewerMC(), 1)
		src = strings.Replace(src, "loop    jsr vsync\n", "loop    jsr vsync\n        jsr anim\n", 1)
		src = strings.Replace(src, "ANIMCODE\n", p.animV2(aPool, aLut), 1)
		if game != nil {
			src = game.flipPatch(src)
		}
		sb.WriteString(src)
	}
	lohi := func(name string, vals []int) {
		var lo, hi []string
		for _, v := range vals {
			lo = append(lo, fmt.Sprintf("$%02x", v&255))
			hi = append(hi, fmt.Sprintf("$%02x", (v>>8)&255))
		}
		w("%sl %s", name, byteList(lo))
		w("%sh %s", name, byteList(hi))
	}
	var tadr []int
	for k := 0; k < 256; k++ {
		tadr = append(tadr, aTiles+min(k, len(tiles)-1)*ts)
	}
	lohi("tadr", tadr)
	var a1, a2, a3, a4 []int
	for sy := 0; sy < sh; sy++ {
		a1 = append(a1, aRTL+sy*25)
		a2 = append(a2, aRTH+sy*25)
		a3 = append(a3, aRIL+sy*25)
		a4 = append(a4, aRIH+sy*25)
	}
	lohi("syrt", a1)
	lohi("syrh", a2)
	lohi("syil", a3)
	lohi("syih", a4)
	var b1, b2, b3 []int
	for sx := 0; sx < sw; sx++ {
		b1 = append(b1, aCTL+sx*40)
		b2 = append(b2, aCTH+sx*40)
		b3 = append(b3, aCI+sx*40)
	}
	lohi("sxct", b1)
	lohi("sxch", b2)
	lohi("sxci", b3)
	// the data
	w("")
	w("        *= $%04x           ; the map of blocks (%d × %d)", aTmap, mwp, mhp)
	hexLines(&sb, tmap, 32)
	w("        ; the blocks (%d × %d characters, 16 bit each)", tw, th)
	var tb []byte
	for _, t := range tiles {
		for _, c := range t {
			tb = append(tb, byte(c), byte(c>>8))
		}
	}
	hexLines(&sb, tb, 16)
	w("        ; the characters")
	var pool []byte
	for c := 0; c < nch; c++ {
		ch := [8]byte{}
		if c < p.N() {
			ch = p.Chars[c]
		}
		pool = append(pool, ch[:]...)
	}
	hexLines(&sb, pool, 8)
	w("        ; the colours")
	cl := make([]byte, nch)
	for c := range cl {
		if c < p.N() {
			cl[c] = p.Colors[c] & 15
		}
	}
	hexLines(&sb, cl, 16)
	w("        ; LUT")
	lut := make([]byte, nch)
	for i := range lut {
		lut[i] = 0xff
	}
	hexLines(&sb, lut, 32)
	// row and column tables
	tab := func(vals []int, shift uint) {
		b := make([]byte, len(vals))
		for i, v := range vals {
			b[i] = byte(v >> shift)
		}
		hexLines(&sb, b, 25)
	}
	var rt, ri []int
	for y := 0; y < rows; y++ {
		rt = append(rt, aTmap+(y/th)*mwp)
		ri = append(ri, (y%th)*tw*2)
	}
	w("        ; rows: address of the block row, offset in the block")
	tab(rt, 0)
	tab(rt, 8)
	tab(ri, 0)
	tab(ri, 8)
	var ct, ci []int
	for x := 0; x < cols; x++ {
		ct = append(ct, x/tw)
		ci = append(ci, (x%tw)*2)
	}
	w("        ; columns: block column, offset in the block")
	tab(ct, 0)
	tab(ct, 8)
	tab(ci, 0)
	if game != nil {
		w("RTLA    = $%04x", aRTL)
		w("RTHA    = $%04x", aRTH)
		w("RILA    = $%04x", aRIL)
		w("RIHA    = $%04x", aRIH)
		w("CTLA    = $%04x", aCTL)
		w("CTHA    = $%04x", aCTH)
		w("CIA     = $%04x", aCI)
		w("FLG     = $%04x", aFlg)
		w("        *= $%04x", aFlg)
		fl := make([]byte, nch)
		for c := range fl {
			fl[c] = p.CharFlag(uint16(c))
		}
		hexLines(&sb, fl, 32)
		w("        *= $%04x", aShape)
		hexLines(&sb, circleSprite(), 16)
		w("        *= $%04x", aGame)
		sb.WriteString(game.code(nil, aShape))
		w("gameend")
	}
	return sb.String(), rep, nil
}

func byteList(v []string) string {
	var sb strings.Builder
	for i := 0; i < len(v); i += 32 {
		if i > 0 {
			sb.WriteString("\n        !byte ")
		} else {
			sb.WriteString("!byte ")
		}
		sb.WriteString(strings.Join(v[i:min(i+32, len(v))], ","))
	}
	return sb.String()
}

// usedTiles keeps only the blocks the map uses (in the order of the project).
func usedTiles(tiles [][]uint16, mapv []int) ([][]uint16, []int) {
	used := make([]bool, len(tiles))
	for _, k := range mapv {
		used[k] = true
	}
	newNum := make([]int, len(tiles))
	var out [][]uint16
	for k, t := range tiles {
		if used[k] {
			newNum[k] = len(out)
			out = append(out, t)
		}
	}
	m := make([]int, len(mapv))
	for i, k := range mapv {
		m[i] = newNum[k]
	}
	return out, m
}
