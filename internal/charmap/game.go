package charmap

import (
	"fmt"
	"math"
	"strings"
)

// The level tester: a circle (sprite 0) walks through the map, steered with the joystick in
// port 2. Jump & run: gravity, fire jumps, ladders; top view: 8 directions. The flags of the
// characters decide: solid, deadly (the circle blinks red, then starts again), ladder, goal
// (blinks green, then starts again). Start: the cell with event 1.

// Game modes.
const (
	GameJumpRun = 0
	GameTopView = 1
)

// GameSettings: how the level tester plays (kept in the extras file).
type GameSettings struct {
	Mode   int `json:"mode"`
	Solid  int `json:"solid"` // flag bit 0..7, -1: none
	Deadly int `json:"deadly"`
	Ladder int `json:"ladder"`
	Goal   int `json:"goal"`
	Walk   int `json:"walk"` // pixels per frame, 1..3
	Jump   int `json:"jump"` // jump height 1..5
}

// DefaultGame: jump & run with bits 0 solid, 1 deadly, 2 ladder, 3 goal.
func DefaultGame() GameSettings {
	return GameSettings{Mode: GameJumpRun, Solid: 0, Deadly: 1, Ladder: 2, Goal: 3, Walk: 2, Jump: 3}
}

func (g GameSettings) mask(bit int) int {
	if bit < 0 || bit > 7 {
		return 0
	}
	return 1 << bit
}

// FlagName: what flag bit b means in the level tester ("" if nothing).
func (g GameSettings) FlagName(b int) string {
	switch b {
	case g.Solid:
		return "solid"
	case g.Deadly:
		return "deadly"
	case g.Ladder:
		return "ladder"
	case g.Goal:
		return "goal"
	}
	return ""
}

// GameStart: the start of the circle in map pixels (event 1, else the first free place).
func (p *Project) GameStart() (int, int) {
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			if p.Event(x, y) == 1 {
				return x * 8, y * 8
			}
		}
	}
	solid := byte(p.Game.mask(p.Game.Solid) | p.Game.mask(p.Game.Deadly))
	free := func(x, y int) bool {
		return x < p.W && y < p.H && p.CharFlag(p.At(x, y))&solid == 0
	}
	for y := 0; y+1 < p.H; y++ {
		for x := 0; x+1 < p.W; x++ {
			if free(x, y) && free(x+1, y) && free(x, y+1) && free(x+1, y+1) {
				return x * 8, y * 8
			}
		}
	}
	return 0, 0
}

// LevelPRG builds the level tester: with up to 256 characters the map scrolls with the circle,
// with more the screen changes when the circle leaves it.
func (p *Project) LevelPRG() ([]byte, error) {
	src, err := p.LevelSource()
	if err != nil {
		return nil, err
	}
	if strings.Contains(src, "gameend") {
		return assembleFlip(src)
	}
	return assembleScroll(src)
}

// LevelSource: the ACME source of the level tester.
func (p *Project) LevelSource() (string, error) {
	g := &gameGen{p: p, gs: p.Game}
	g.sx, g.sy = p.GameStart()
	if _, err := p.prepScroll(); err == ErrScrollChars {
		return p.flipGameSource(g)
	}
	vw, vh := max(p.W, 38), max(p.H, 24)
	camX := clamp(g.sx-146, 0, (vw-38)*8)
	camY := clamp(g.sy-90, 0, (vh-24)*8)
	g.camX, g.camY = camX, camY
	g.maxPX, g.maxPY = (vw-38)*8, (vh-24)*8
	return p.scrollSource(scrollParams{speed: 1, camX: camX, camY: camY, sprite: true}, g)
}

// gameGen writes the level tester.
type gameGen struct {
	p            *Project
	gs           GameSettings
	sx, sy       int // start (map pixels)
	camX, camY   int // camera at the start
	maxPX, maxPY int
	flip         bool // the flip screen engine (see flipgame.go)
}

func (g *gameGen) dataSize() int { return 64 }

// data: the circle (12 pixels wide) as sprite.
func (g *gameGen) data(s *scrollMap) []byte {
	return circleSprite()
}

func circleSprite() []byte {
	d := make([]byte, 64)
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			dx, dy := float64(x)-5.5, float64(y)-5.5
			if dx*dx+dy*dy <= 6.2*6.2 {
				d[y*3+x/8] |= 0x80 >> uint(x%8)
			}
		}
	}
	return d
}

// jumpSpeed: start speed of a jump in 1/16 pixel per frame (gravity 4/16 pixel per frame²).
func jumpSpeed(level int) int {
	h := []float64{16, 24, 32, 40, 56}[clamp(level, 1, 5)-1] + 2
	return int(math.Round(16 * math.Sqrt(2*0.25*h)))
}

// code: the game routines (ginit, gframe, respawn); dataAddr: the sprite shape.
func (g *gameGen) code(s *scrollMap, dataAddr int) string {
	gs := g.gs
	w := &asmWriter{}
	solid, deadly, ladder, goal := gs.mask(gs.Solid), gs.mask(gs.Deadly), gs.mask(gs.Ladder), gs.mask(gs.Goal)
	below := deadly
	if below == 0 {
		below = solid
	}
	w.f("\n; ---- level tester ----")
	w.f("SOLID   = $%02x", solid)
	w.f("DEADLY  = $%02x", deadly)
	w.f("LADDER  = $%02x", ladder)
	w.f("GOAL    = $%02x", goal)
	w.f("BELOW   = $%02x       ; flags below the map", below)
	w.f("WALK    = %d", clamp(gs.Walk, 1, 3))
	w.f("JUMPV   = %d", jumpSpeed(gs.Jump))
	w.f("GRAV    = 4")
	w.f("MAXFALL = 96")
	w.f("MAPW    = %d", g.p.W)
	w.f("MAPH    = %d", g.p.H)
	w.f("STARTX  = %d", g.sx)
	w.f("STARTY  = %d", g.sy)
	w.f("SHAPE   = $%04x", dataAddr)
	w.raw(`plx     = $62           ; position of the circle (map pixels, 16 bit)
ply     = $64
vy      = $66           ; vertical speed in 1/16 pixel (signed)
sub     = $67
st      = $68           ; > 0: blinking (dead or at the goal)
blinkc  = $69
fireold = $6a
gx      = $6b           ; point to test (16 bit)
gy      = $6d
g0      = $6f
g2      = $71
fl      = $73
clim    = $74           ; on a ladder
dx      = $75
dy      = $76
cnt2    = $77
t16     = $78
mv      = $7a
acc     = $7b
li      = $7c

ginit   ldx #62                 ; the circle
-       lda SHAPE,x
        sta $0340,x
        dex
        bpl -
        lda #13
        sta $07f8
        sta $0ff8
        lda #0
        sta $d017
        sta $d01d
        sta $d01c
        sta $d01b
        sta fireold
        lda #1
        sta $d015
spawn   lda #<STARTX
        sta plx
        lda #>STARTX
        sta plx+1
        lda #<STARTY
        sta ply
        lda #>STARTY
        sta ply+1
        lda #0
        sta vy
        sta sub
        sta st
        sta clim
        lda #1
        sta spc`)
	if g.flip {
		w.raw("        jsr fspawn\n        jmp spos")
	} else {
		w.f("        lda #<%d\n        sta nx\n        lda #>%d\n        sta nx+1\n        lda #<%d\n        sta ny\n        lda #>%d\n        sta ny+1\n        jmp spos", g.camX, g.camX, g.camY, g.camY)
	}
	if g.flip {
		w.raw(`
respawn jsr spawn
        jmp fbuild`)
	} else {
		w.raw(`
respawn jsr spawn
        jsr full
        lda #$18
        sta $d018
        lda #0
        sta swap
        rts`)
	}
	w.raw(`
; one frame of the game
gframe  lda st
        beq play
        dec st
        bne +
        jmp respawn
+       lda st
        and #4
        beq +
        lda blinkc
        jmp ++
+       lda #1
++      sta spc
        jmp follow

play    lda #0
        sta dx
        sta dy
        lda joy
        and #4                  ; left
        bne +
        lda #256-WALK
        sta dx
+       lda joy
        and #8                  ; right
        bne +
        lda #WALK
        sta dx
+`)
	if gs.Mode == GameTopView {
		w.raw(`        lda joy
        and #1                  ; up
        bne +
        lda #256-WALK
        sta dy
+       lda joy
        and #2                  ; down
        bne +
        lda #WALK
        sta dy
+       lda dx
        jsr movex
        lda dy
        jsr movey
        jmp hazard`)
	} else {
		w.raw(`        lda #6                  ; ladder at the centre or under the feet?
        ldy #6
        jsr flagat
        and #LADDER
        sta cnt2                ; (centre)
        lda #6
        ldy #12
        jsr flagat
        and #LADDER
        ora cnt2
        bne +
        lda #0                  ; no ladder: not climbing
        sta clim
        jmp noclim
+       lda joy                 ; up or down on a ladder: climb
        and #3
        cmp #3
        beq +
        lda clim
        bne +
        lda #1
        sta clim
        lda plx                 ; onto the middle of the ladder: plx = (plx + 6) & ~7 - 2
        clc
        adc #6
        sta t16
        lda plx+1
        adc #0
        sta t16+1
        lda t16
        and #$f8
        sec
        sbc #2
        sta plx
        lda t16+1
        sbc #0
        sta plx+1
+       lda clim
        beq noclim
        lda #0
        sta vy
        sta sub
        lda joy
        and #1
        bne +
        lda #6                  ; up while the bottom of the circle is on the ladder
        ldy #11
        jsr flagat
        and #LADDER
        beq +
        lda #256-WALK
        jsr movey
+       lda joy
        and #2
        bne +
        lda #WALK
        jsr movey
+       lda joy                 ; fire jumps off the ladder
        and #$10
        bne +
        lda fireold
        beq +
        lda #0
        sta clim
        lda #256-JUMPV
        sta vy
+       lda dx
        jsr movex
        jmp endjr

noclim  lda dx
        jsr movex
        jsr ground              ; on the ground?
        beq air
        lda joy                 ; fire (newly pressed) jumps
        and #$10
        bne +
        lda fireold
        beq +
        lda #256-JUMPV
        sta vy
        jmp air
+       lda vy
        bmi air
        lda #0
        sta vy
        sta sub
        jmp endjr
air     lda vy                  ; gravity
        clc
        adc #GRAV
        bmi +
        cmp #MAXFALL
        bcc +
        lda #MAXFALL
+       sta vy
        clc                     ; acc = sub + vy, move by acc / 16 pixels
        adc sub
        sta acc
        and #15
        sta sub
        lda acc
        cmp #$80
        ror
        cmp #$80
        ror
        cmp #$80
        ror
        cmp #$80
        ror
        jsr movey
        bcc endjr
        lda #0                  ; hit something
        sta vy
endjr   lda joy
        and #$10
        sta fireold             ; 0: held`)
	}
	w.raw(`
; deadly or goal?
hazard  lda #0
        sta fl
        lda #2
        ldy #2
        jsr flagor
        lda #9
        ldy #2
        jsr flagor
        lda #2
        ldy #9
        jsr flagor
        lda #9
        ldy #9
        jsr flagor
        lda fl
        and #DEADLY
        beq +
        lda #48
        sta st
        lda #2                  ; red
        sta blinkc
        jmp follow
+       lda fl
        and #GOAL
        bne +
        jmp follow
+       lda #64
        sta st
        lda #5                  ; green
        sta blinkc
        jmp follow

flagor  jsr flagat
        ora fl
        sta fl
        rts

; flags at the point (plx + a, ply + y)
flagat  clc
        adc plx
        sta gx
        lda plx+1
        adc #0
        sta gx+1
        tya
        clc
        adc ply
        sta gy
        lda ply+1
        adc #0
        sta gy+1
        jmp getfl

; on the ground: solid under the feet (or the top of a ladder)
ground  lda #0
        ldy #12
        jsr flagat
        sta fl
        lda #5
        ldy #12
        jsr flagor
        lda #11
        ldy #12
        jsr flagor
        lda fl
        and #SOLID
        bne +
        lda #6                  ; top of a ladder (not inside it)
        ldy #12
        jsr flagat
        and #LADDER
        beq +
        lda #6
        ldy #11
        jsr flagat
        and #LADDER
        eor #LADDER
+       rts

; move across by a (signed) pixels, one at a time
movex   sta mv
        lda mv
        beq mxend
-       lda mv
        bmi +
        lda #12                 ; right edge + 1
        jmp ++
+       lda #255                ; left edge - 1
++      sta cnt2
        jsr edgex
        and #SOLID
        bne mxend
        lda mv
        bmi +
        inc plx
        bne ++
        inc plx+1
        jmp ++
+       lda plx
        bne +
        dec plx+1
+       dec plx
++      lda mv
        bmi +
        dec mv
        bne -
        rts
+       inc mv
        bne -
mxend   rts

; flags of the column plx + cnt2 (signed) at the rows 0, 5 and 11 of the circle
edgex   lda cnt2
        bmi +
        clc
        adc plx
        sta gx
        lda plx+1
        adc #0
        sta gx+1
        jmp ++
+       clc
        adc plx
        sta gx
        lda plx+1
        adc #$ff
        sta gx+1
++      lda #0
        sta fl
        ldy #0
-       sty li
        lda yofs,y
        clc
        adc ply
        sta gy
        lda ply+1
        adc #0
        sta gy+1
        jsr getfl
        ora fl
        sta fl
        ldy li
        iny
        cpy #3
        bne -
        lda fl
        rts
yofs    !byte 0, 5, 11
lofs    !byte 2, 5, 9               ; (on a ladder: as wide as the ladder)

; move up / down by a (signed) pixels; carry set: hit something
movey   sta mv
        lda mv
        beq myok
-       lda mv
        bmi +
        lda #12
        jmp ++
+       lda #255
++      sta cnt2
        jsr edgey
        and #SOLID
        bne myhit
        lda mv
        bmi +
        inc ply
        bne ++
        inc ply+1
        jmp ++
+       lda ply
        bne +
        dec ply+1
+       dec ply
++      lda mv
        bmi +
        dec mv
        bne -
        clc
        rts
+       inc mv
        bne -
myok    clc
        rts
myhit   sec
        rts

edgey   lda cnt2
        bmi +
        clc
        adc ply
        sta gy
        lda ply+1
        adc #0
        sta gy+1
        jmp ++
+       clc
        adc ply
        sta gy
        lda ply+1
        adc #$ff
        sta gy+1
++      lda #0
        sta fl
        ldy #0
-       sty li
        lda clim
        beq +
        lda lofs,y
        jmp ++
+       lda yofs,y
++
        clc
        adc plx
        sta gx
        lda plx+1
        adc #0
        sta gx+1
        jsr getfl
        ora fl
        sta fl
        ldy li
        iny
        cpy #3
        bne -
        lda fl
        rts`)
	if g.flip {
		return w.sb.String() + g.flipCode()
	}
	w.raw(`
; flags of the map pixel (gx, gy)
getfl   lda gx+1
        bmi gfout
        lda gy+1
        bmi gfout
        lda gx+1                ; column = gx / 8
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
        bne gfout
        lda g0
        cmp #<MAPW
        bcs gfout
+       lda gy+1                ; row = gy / 8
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
        bne gfbel
        lda t16
        cmp #<MAPH
        bcs gfbel
+       lda #<ROWL              ; address of the row
        clc
        adc t16
        sta g2
        lda #>ROWL
        adc t16+1
        sta g2+1
        ldy #0
        lda (g2),y
        pha
        lda #<ROWH
        clc
        adc t16
        sta g2
        lda #>ROWH
        adc t16+1
        sta g2+1
        lda (g2),y
        sta g2+1
        pla
        clc
        adc g0
        sta g2
        lda g2+1
        adc g0+1
        sta g2+1
        lda (g2),y              ; character
        tax
        lda FLT,x
        rts
gfout   lda #SOLID
        rts
gfbel   lda #BELOW
        rts

; the camera follows the circle (with a calm zone in the middle), then the sprite position
follow  lda camx
        sta nx
        lda camx+1
        sta nx+1
        lda camy
        sta ny
        lda camy+1
        sta ny+1`)
	g.followAxis(w, "plx", "camx", "nx", 146, 40, 4, g.maxPX)
	g.followAxis(w, "ply", "camy", "ny", 90, 30, 6, g.maxPY)
	w.raw(`spos    lda plx                 ; sprite x = plx - camera + 31
        sec
        sbc nx
        sta spx
        lda plx+1
        sbc nx+1
        sta spx+1
        lda spx
        clc
        adc #31
        sta spx
        lda spx+1
        adc #0
        sta spx+1
        lda ply                 ; sprite y = ply - camera + 54
        sec
        sbc ny
        clc
        adc #54
        sta spy
        rts`)
	return w.sb.String()
}

// followAxis: d = pos - cam - centre; outside ±zone the camera moves by up to step pixels.
func (g *gameGen) followAxis(w *asmWriter, pos, cam, n string, centre, zone, step, mx int) {
	pl, neg, done, small := w.l.next(), w.l.next(), w.l.next(), w.l.next()
	w.f(`        lda %[1]s               ; t16 = %[1]s - %[2]s - %[3]d
        sec
        sbc %[2]s
        sta t16
        lda %[1]s+1
        sbc %[2]s+1
        sta t16+1
        lda t16
        sec
        sbc #<%[3]d
        sta t16
        lda t16+1
        sbc #>%[3]d
        sta t16+1
        bmi %[4]s
        bne %[5]s               ; far right / down: full step
        lda t16
        cmp #%[6]d+1
        bcc %[7]s
        sec
        sbc #%[6]d
        cmp #%[8]d
        bcc +
%[5]s   lda #%[8]d
+       clc
        adc %[9]s
        sta %[9]s
        lda %[9]s+1
        adc #0
        sta %[9]s+1
        jmp %[10]s
%[4]s   lda t16                 ; left / up: -t16 - zone
        eor #$ff
        sta t16
        lda t16+1
        eor #$ff
        sta t16+1
        inc t16
        bne +
        inc t16+1
+       lda t16+1
        bne %[11]s
        lda t16
        cmp #%[6]d+1
        bcc %[7]s
        sec
        sbc #%[6]d
        cmp #%[8]d
        bcc ++
%[11]s  lda #%[8]d
++      sta mv
        lda %[9]s
        sec
        sbc mv
        sta %[9]s
        lda %[9]s+1
        sbc #0
        sta %[9]s+1
        bcs %[10]s
        lda #0
        sta %[9]s
        sta %[9]s+1
%[10]s`, pos, cam, centre, neg, pl, zone, done, step, n, done+"c", small)
	w.clampMax16(n, mx)
	w.f("%s", done)
}

// strings for the help of the generated source
var _ = strings.Join
var _ = fmt.Sprint
