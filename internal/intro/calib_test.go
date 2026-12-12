package intro

import (
	"testing"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/c64emu"
)

func testLogo() *Logo {
	lg := &Logo{W: 16, H: 4, MC: true, BG: 0, C1: 11, C2: 12}
	lg.Map = make([]byte, lg.W*lg.H)
	lg.Color = make([]byte, lg.W*lg.H)
	for i := range lg.Map {
		lg.Map[i] = byte(i % 3)
		lg.Color[i] = 8 | 1
	}
	for i := 0; i < 24; i++ {
		lg.Chars[i] = byte(0x55 << (i % 2))
	}
	return lg
}

func testProject() *Project {
	p := &Project{Logo: testLogo(), LogoRow: 2, ScrollRow: 20, Text: "Hello C64 intro generator!   ", Speed: 2,
		Font: c64.CharsetUpper, Bars: []byte{6, 14, 3, 1, 3, 14, 6, 0}, BarsBorder: true, Border: 0}
	p.ScrollSeq = []byte{7}
	return p
}

// firstWrites: line and cycle of the $D021 writes in the bar zone, per frame
func barWrites(t *testing.T, r *Result, frames, phase int) [][][2]int {
	m := c64emu.New(r.PRG, uint16(r.Start))
	m.Skip(phase)
	m.Run(3)
	m.LogIO = true
	var out [][][2]int
	for f := 0; f < frames; f++ {
		m.IOLog = m.IOLog[:0]
		m.Run(1)
		var fr [][2]int
		for _, wv := range m.IOLog {
			if wv.Addr == 0xD021 {
				line := int(wv.Cycle/63) % 312
				fr = append(fr, [2]int{line, int(wv.Cycle % 63)})
			}
		}
		out = append(out, fr)
	}
	return out
}

// TestStableRaster: in every frame and from every start phase, each bar line gets its colour at cycle 1
// of its own raster line, and the scroller line at cycle 62 of the line before.
func TestStableRaster(t *testing.T) {
	for k, border := range []bool{true, false, true, false} {
		p := testProject()
		p.BarsBorder = border
		p.RollSpeed = 3
		if k >= 2 {
			p.BarLines = 21 // free lines between the bars and the scroller
			p.ScrollRow = 24
			p.RollSpeed = 1 // and everything that moves, every frame
			p.ScrollSeq = GradientScroll(Gradients[12].Colors)
			p.ScrollAnim, p.ScrollStep, p.ScrollFade = 1, 1, 12
			p.Text = "{+5}FAST {0}STOP {1}"
		}
		r, err := Build(p)
		if err != nil {
			t.Fatal(err)
		}
		for phase := 0; phase < 63; phase += 5 {
			for f, fr := range barWrites(t, r, 5, phase*311) {
				var zone [][2]int
				for _, x := range fr {
					if x[0] >= r.ZoneStart-1 && x[0] <= r.ScrollLine {
						zone = append(zone, x)
					}
				}
				n := r.ScrollLine - r.ZoneStart
				if len(zone) != n+1 {
					t.Fatalf("phase %d frame %d: %d writes, want %d", phase, f, len(zone), n+1)
				}
				for i := 0; i < n; i++ {
					if zone[i] != [2]int{r.ZoneStart + i, 1} {
						t.Fatalf("phase %d frame %d: bar line %d written at %d:%d", phase, f, r.ZoneStart+i, zone[i][0], zone[i][1])
					}
				}
				if zone[n] != [2]int{r.ScrollLine - 1, 62} {
					t.Fatalf("phase %d frame %d: scroller colour at %d:%d", phase, f, zone[n][0], zone[n][1])
				}
			}
		}
	}
}

func testPal() *c64.Palette { return &c64.Palettes[0] }

// TestFreeLines: below BarLines the bar zone shows background and border colour, the bars roll only above.
func TestFreeLines(t *testing.T) {
	p := testProject()
	p.BarsBorder = true
	p.RollSpeed = 1
	p.Bars = GradientBars(Gradients[9].Colors, 1, 2)
	p.BarLines = 16
	p.ScrollRow = 24
	p.Border = 14
	r, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(r.PRG, uint16(r.Start))
	m.Run(10)
	m.LogIO = true
	m.Run(1)
	for _, wv := range m.IOLog {
		line := int(wv.Cycle/63) % 312
		i := line - r.ZoneStart
		if i < p.BarLines || line >= r.ScrollLine || wv.Cycle%63 > 20 {
			continue
		}
		want := p.Logo.BG
		if wv.Addr == 0xD020 {
			want = p.Border
		}
		if (wv.Addr == 0xD020 || wv.Addr == 0xD021) && wv.Val != want {
			t.Fatalf("free line %d: $%04x = %d, want %d", line, wv.Addr, wv.Val, want)
		}
	}
}

// TestBarSpacing: with spacing 1 every second bar line has the background colour, the timing stays exact.
func TestBarSpacing(t *testing.T) {
	p := testProject()
	p.Bars = GradientBars(Gradients[0].Colors, 0, 0)
	p.BarSpacing = 1
	r, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(r.PRG, uint16(r.Start))
	m.Run(5)
	m.LogIO = true
	m.Run(1)
	var got []byte
	for _, wv := range m.IOLog {
		line := int(wv.Cycle/63) % 312
		if wv.Addr == 0xD021 && line >= r.ZoneStart && line < r.ScrollLine {
			if line == r.ScrollLine-1 && wv.Cycle%63 == 62 {
				continue // colour of the scroller line
			}
			if wv.Cycle%63 != 1 {
				t.Fatalf("line %d written at cycle %d", line, wv.Cycle%63)
			}
			got = append(got, wv.Val)
		}
	}
	colours := 0
	for i := 0; i+1 < len(got); i++ {
		if got[i] != p.Logo.BG {
			colours++
			if got[i+1] != p.Logo.BG {
				t.Fatalf("line %d: colour %d follows colour %d, want background (%v)", i+1, got[i+1], got[i], got)
			}
		}
	}
	if colours < 10 {
		t.Fatalf("only %d colour lines (%v)", colours, got)
	}
}

// TestWholeBars: still bars show only whole patterns, centred; rolling bars never show a seam.
func TestWholeBars(t *testing.T) {
	pat := []byte{2, 10, 7, 1, 7, 10, 2, 0, 0} // 9 lines: 7 colours and a gap of 2
	bars, src := barTables(pat, 24, 0, false)
	want := []byte{0, 0, 0, 0, 2, 10, 7, 1, 7, 10, 2, 0, 0, 2, 10, 7, 1, 7, 10, 2, 0, 0, 0, 0}
	if src != nil || hexs(bars) != hexs(want) {
		t.Fatalf("still: %s want %s", hexs(bars), hexs(want))
	}
	if bars, _ := barTables(pat, 5, 0, false); hexs(bars) != "a717a" {
		t.Fatalf("short area: %s", hexs(bars))
	}
	// rolling, as the C64 shows it: in frame f, line i has the colour pat[(i+f) mod 9]
	p := testProject()
	p.Bars = pat
	p.RollSpeed = 1
	p.BarLines = 20
	p.ScrollRow = 24
	r, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(r.PRG, uint16(r.Start))
	m.Run(3)
	m.LogIO = true
	var first []byte
	for f := 0; f < 30; f++ {
		m.IOLog = m.IOLog[:0]
		m.Run(1)
		var got []byte
		for _, wv := range m.IOLog {
			line := int(wv.Cycle/63) % 312
			if wv.Addr == 0xD021 && wv.Cycle%63 == 1 && line >= r.ZoneStart && line < r.ZoneStart+20 {
				got = append(got, wv.Val)
			}
		}
		if len(got) != 20 {
			t.Fatalf("frame %d: %d bar lines", f, len(got))
		}
		if first == nil {
			first = got
		}
		// find the phase of this frame from line 0 and check every line against it
		ok := false
		for ph := 0; ph < 9 && !ok; ph++ {
			ok = true
			for i, c := range got {
				if c != pat[(i+ph)%9] {
					ok = false
					break
				}
			}
		}
		if !ok {
			t.Fatalf("frame %d: seam in %s", f, hexs(got))
		}
	}
}
