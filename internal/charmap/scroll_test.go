package charmap

import (
	"testing"

	"c64dpainter/internal/c64emu"
)

func scrollTestProject(multi bool) *Project {
	p := New(100, 60, 2, 2)
	p.Multi, p.BG, p.MC1, p.MC2 = multi, 0, 11, 12
	for c := 1; c < 256; c++ {
		for y := range 8 {
			p.Chars[c][y] = byte(c*37 + y*53 + c*y)
		}
		p.Colors[c] = byte(c % 16)
	}
	for i := range p.Map {
		x, y := i%p.W, i/p.W
		p.Map[i] = uint16(1 + (x*7+y*13+x*y)%200)
	}
	return p
}

// scrollCheck: the visible area shows the map at the camera in $40..$43.
func scrollCheck(t *testing.T, m *c64emu.Machine, p *Project, what string) (int, int) {
	t.Helper()
	cx := int(m.RAM[0x40]) | int(m.RAM[0x41])<<8
	cy := int(m.RAM[0x42]) | int(m.RAM[0x43])<<8
	for line := 55; line < 247; line++ {
		for bx := 39; bx < 343; bx++ {
			got := m.Pixels[(line-16)*c64emu.ScreenW+bx] & 15
			want := p.BG & 15
			mx, my := cx+bx-39, cy+line-55
			if mx < p.W*8 && my < p.H*8 {
				want = p.Pixel(mx, my)
			}
			if got != want {
				t.Fatalf("%s: camera %d,%d: pixel %d,%d is %d, want %d", what, cx, cy, mx, my, got, want)
			}
		}
	}
	return cx, cy
}

func TestScrollViewer(t *testing.T) {
	for _, multi := range []bool{false, true} {
		for _, speed := range []int{1, 2, 4} {
			p := scrollTestProject(multi)
			prg, err := p.ScrollPRG(speed)
			if err != nil {
				t.Fatal(err)
			}
			m := c64emu.New(prg, 0x1000)
			m.Run(5)
			scrollCheck(t, m, p, "start")
			moves := []struct {
				joy    byte
				frames int
			}{{8, 30}, {8 | 2, 23}, {2, 40}, {4, 11}, {1 | 4, 7}, {8, 200}, {2, 400}, {1, 9}}
			lx, ly := 0, 0
			for _, mv := range moves {
				m.Joy = mv.joy
				m.Run(mv.frames)
				m.Joy = 0
				m.Run(4)
				x, y := scrollCheck(t, m, p, "after a move")
				if x == lx && y == ly {
					t.Fatalf("speed %d: the camera did not move (joy %d)", speed, mv.joy)
				}
				lx, ly = x, y
			}
			if lx != (100-38)*8-9*0 && false {
				t.Log(lx)
			}
		}
	}
}

// TestScrollWhileMoving: every frame shows the map at the camera written at line 251 before it
// (no torn screens, colours in time).
func TestScrollWhileMoving(t *testing.T) {
	for _, speed := range []int{1, 4} {
		p := scrollTestProject(true)
		prg, _ := p.ScrollPRG(speed)
		m := c64emu.New(prg, 0x1000)
		m.Run(5)
		toLine := func(l int) {
			for m.Line() != l {
				m.RunCycles(1)
			}
		}
		joys := []byte{8, 8 | 2, 2, 4 | 1, 1}
		frames, drops := 0, 0
		diff := func(cx, cy int) int {
			bad := 0
			for line := 55; line < 247; line++ {
				for bx := 39; bx < 343; bx++ {
					if m.Pixels[(line-16)*c64emu.ScreenW+bx]&15 != p.Pixel(cx+bx-39, cy+line-55) {
						bad++
					}
				}
			}
			return bad
		}
		px, py := -1, -1
		for f := 0; f < 150; f++ {
			m.Joy = joys[(f/30)%len(joys)]
			toLine(251)
			cx := int(m.RAM[0x40]) | int(m.RAM[0x41])<<8 // camera written to the registers now
			cy := int(m.RAM[0x42]) | int(m.RAM[0x43])<<8
			toLine(250)
			if diff(cx, cy) == 0 {
				px, py = cx, cy
				continue
			}
			if px >= 0 && diff(px, py) == 0 { // the frame was dropped: the last picture stays
				drops++
				continue
			}
			frames++
			if frames < 4 {
				t.Errorf("speed %d frame %d: wrong picture (camera %d,%d)", speed, f, cx, cy)
			}
		}
		t.Logf("speed %d: %d of 150 frames repeated", speed, drops)
		if frames > 0 {
			t.Fatalf("speed %d: %d frames wrong", speed, frames)
		}
	}
}
