package intro

import (
	"encoding/binary"
	"testing"

	"c64dpainter/internal/asm6502"
	"c64dpainter/internal/c64emu"
)

// fakeSID builds a PSID whose play routine counts its calls in $02 (zero page… no: at load+$f0) and
// burns a different number of cycles every frame (up to about 40 raster lines), as real players do.
func fakeSID(load int) []byte {
	src := `*= $` + hex4(load) + `
init    lda #0
        sta calls
        sta calls+1
        sta $d418
        rts
play    inc calls
        bne +
        inc calls+1
+       lda calls
        and #$3f
        tax
        beq done
-       ldy #8
--      dey
        bne --
        sta $d400
        dex
        bne -
done    rts
calls   !word 0
`
	r, err := asm6502.Assemble(src)
	if err != nil {
		panic(err)
	}
	h := make([]byte, 0x7C)
	copy(h, "PSID")
	be := binary.BigEndian
	be.PutUint16(h[4:], 2)
	be.PutUint16(h[6:], 0x7C)
	be.PutUint16(h[8:], 0)
	be.PutUint16(h[10:], uint16(r.Labels["init"]))
	be.PutUint16(h[12:], uint16(r.Labels["play"]))
	be.PutUint16(h[14:], 1)
	be.PutUint16(h[16:], 1)
	copy(h[0x16:], "Test tune")
	copy(h[0x36:], "Nobody")
	copy(h[0x56:], "2026")
	return append(h, r.PRG()...)
}

func hex4(v int) string {
	const d = "0123456789abcdef"
	return string([]byte{d[v>>12&15], d[v>>8&15], d[v>>4&15], d[v&15]})
}

func TestMusicAndExit(t *testing.T) {
	raw := fakeSID(0x1000)
	s, err := ParseSID(raw)
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "Test tune" || s.Load != 0x1000 {
		t.Fatalf("sid %+v", s)
	}
	for heavy := range 2 {
		p := testProject()
		p.SID = s
		if heavy == 1 { // the most work per frame: logo at the top, bars to the bottom, everything moving
			p.LogoRow, p.ScrollRow = 0, 24
			p.RollSpeed = 1
			p.Bars = GradientBars(Gradients[12].Colors, 5, 0)
			p.ScrollSeq = GradientScroll(Gradients[12].Colors)
			p.ScrollAnim, p.ScrollStep, p.ScrollFade = -1, 1, 12
		}
		r, err := Build(p)
		if err != nil {
			t.Fatal(err)
		}
		m := c64emu.New(r.PRG, uint16(r.Start))
		m.Run(10)
		calls := s.Load + len(s.Data) - 2
		c0 := int(m.RAM[calls]) | int(m.RAM[calls+1])<<8
		m.Run(100)
		c1 := int(m.RAM[calls]) | int(m.RAM[calls+1])<<8
		if c1-c0 != 100 {
			t.Fatalf("play called %d times in 100 frames", c1-c0)
		}
		// the raster stays stable while the music takes a different time every frame
		for f, fr := range barWrites(t, r, 70, 17) {
			for _, x := range fr {
				if x[0] >= r.ZoneStart && x[0] < r.ScrollLine && x[1] != 1 && x != [2]int{r.ScrollLine - 1, 62} {
					t.Fatalf("frame %d: line %d written at cycle %d", f, x[0], x[1])
				}
			}
		}
		// space or the fire button of joystick 2 ends the intro with a reset
		if heavy == 0 {
			m.Space = true
		} else {
			m.Fire = true
		}
		m.Run(5)
		if !m.Stopped {
			t.Fatal("space / fire did not end the intro")
		}
	}
}

func TestMemoryLayouts(t *testing.T) {
	for _, load := range []int{0x1000, 0x2000, 0x3000, 0x0900, 0x4000, 0x8000} {
		s, _ := ParseSID(fakeSID(load))
		// make the tune 8 KB long so it covers more
		s.Data = append(s.Data, make([]byte, 0x2000-len(s.Data))...)
		p := testProject()
		p.SID = s
		r, err := Build(p)
		if err != nil {
			t.Fatalf("music at $%04x: %v", load, err)
		}
		m := c64emu.New(r.PRG, uint16(r.Start))
		m.Run(20)
		if m.Stopped {
			t.Fatalf("music at $%04x: intro stopped", load)
		}
		t.Logf("music $%04x-$%04x: layout %+v", load, load+len(s.Data)-1, r.Layout)
	}
}

func TestHiresLogoAndText(t *testing.T) {
	src := &Source{Px: make([]int, 320*200), MC: false, BG: 6}
	for i := range src.Px {
		src.Px[i] = 6
	}
	for y := 16; y < 40; y++ {
		for x := 40; x < 280; x++ {
			if (x/3+y/2)%3 == 0 {
				src.Px[y*320+x] = 1
			}
		}
	}
	lg, rep, err := ConvertLogo(src, src.Bounds(6), 6, testPal())
	if err != nil {
		t.Fatal(err)
	}
	if lg.MC || rep.Changed != 0 {
		t.Fatalf("hires logo: mc %v changed %d", lg.MC, rep.Changed)
	}
	p := testProject()
	p.Logo = lg
	p.Text = "äb"
	if got := ScreenCodes(p.Text); string(got) != string([]byte{1, 5, 2, 0xFF}) {
		t.Fatalf("screen codes % x", got)
	}
	r, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(r.PRG, uint16(r.Start))
	m.Run(400) // the short text wraps many times
	if m.Stopped || m.VIC[0x16]&0x10 != 0 && m.Line() < 200 {
		t.Fatal("hires logo intro")
	}
}

// TestLogoCharLimit: a noisy picture needs more than 255 characters; similar ones are merged.
func TestLogoCharLimit(t *testing.T) {
	src := &Source{Px: make([]int, 320*200), MC: true, BG: 0}
	seed := uint32(1)
	for y := 0; y < 96; y++ {
		for x := 0; x < 320; x += 2 {
			seed = seed*1664525 + 1013904223
			c := []int{0, 2, 7, 1}[seed>>30]
			src.Px[y*320+x], src.Px[y*320+x+1] = c, c
		}
	}
	lg, rep, err := ConvertLogo(src, src.Bounds(0), 0, testPal())
	if err != nil {
		t.Fatal(err)
	}
	if lg.Used > 255 || rep.Merged == 0 {
		t.Fatalf("used %d merged %d", lg.Used, rep.Merged)
	}
	for _, c := range lg.Map {
		if c == 32 {
			continue
		}
	}
	for i := 0; i < 8; i++ {
		if lg.Chars[32*8+i] != 0 {
			t.Fatal("character 32 must be empty")
		}
	}
}
