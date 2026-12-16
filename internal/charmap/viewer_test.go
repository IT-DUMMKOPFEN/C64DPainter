package charmap

import (
	"fmt"
	"math/rand"
	"testing"

	"c64dpainter/internal/c64emu"
)

// TestViewer: the viewer shows screen (0,0), moves one screen per push of the joystick, stops at
// the edges and ends with space.
func TestViewer(t *testing.T) {
	p := New(100, 60, 2, 2) // 3 × 3 screens, the last ones padded
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			p.Set(x, y, uint16((x/40)+3*(y/25)+1)) // character = screen number + 1
		}
	}
	for c := 0; c < 16; c++ {
		p.Colors[c] = byte(c)
	}
	prg, rep, err := p.ViewerPRG()
	if err != nil {
		t.Fatal(err)
	}
	if rep.Blocks || ViewerStart(prg) != 0x0810 {
		t.Fatal("a small map uses the simple viewer")
	}
	m := c64emu.New(prg, 0x0810)
	screen := func() (byte, byte) { return m.RAM[0x0400], m.Color[0] & 15 }
	m.Run(5)
	if c, col := screen(); c != 1 || col != 1 {
		t.Fatalf("start: character %d colour %d", c, col)
	}
	push := func(dir byte) {
		m.Joy = dir
		m.Run(3)
		m.Joy = 0
		m.Run(3)
	}
	const up, down, left, right = 1, 2, 4, 8
	steps := []struct {
		dir  byte
		want byte
	}{
		{right, 2}, {right, 3}, {right, 3}, {down, 6}, {down, 9}, {down, 9}, {left, 8}, {up, 5}, {left, 4}, {left, 4}, {up, 1}, {up, 1},
	}
	for i, s := range steps {
		push(s.dir)
		if c, col := screen(); c != s.want || col != s.want {
			t.Fatalf("step %d: character %d colour %d, want %d", i, c, col, s.want)
		}
	}
	// holding the joystick moves only once
	m.Joy = right
	m.Run(20)
	m.Joy = 0
	m.Run(2)
	if c, _ := screen(); c != 2 {
		t.Fatalf("held: screen %d", c)
	}
	// the padded part of screen 3 shows the empty character
	push(right)
	if m.RAM[0x0400+19] != 3 || m.RAM[0x0400+20] != byte(p.Empty) {
		t.Fatalf("padding: %d %d", m.RAM[0x0400+19], m.RAM[0x0400+20])
	}
	m.Space = true
	m.Run(3)
	m.Space = false
	m.Run(3)
	if !m.Stopped {
		t.Fatal("space did not end the viewer")
	}
}

func TestViewerTooBig(t *testing.T) {
	p := New(400, 300, 1, 1)
	rnd := rand.New(rand.NewSource(3))
	for i := range p.Map {
		p.Map[i] = uint16(rnd.Intn(256))
	}
	if _, _, err := p.ViewerPRG(); err == nil {
		t.Fatal("a map of 120 random screens must not fit")
	}
}

// screenMatches: the picture of the emulator equals screen (sx, sy) of the map.
func screenMatches(m *c64emu.Machine, p *Project, sx, sy int) (bool, string) {
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			got := m.Pixels[(35+y)*c64emu.ScreenW+32+x] & 15
			want := p.Pixel(sx*320+x, sy*200+y)
			if got != want {
				return false, fmt.Sprintf("pixel %d,%d: %d, want %d", x, y, got, want)
			}
		}
	}
	return true, ""
}

// TestBlockViewer: a map with 1024 characters in blocks of 2×2 (as CharPad Pro makes them): every
// screen shows exactly the map, also after moving with the joystick.
func TestBlockViewer(t *testing.T) {
	p := New(100, 60, 2, 2) // 3 × 3 screens, the last ones padded
	p.SetCount(1024)
	rnd := rand.New(rand.NewSource(5))
	for c := 1; c < 1024; c++ {
		for y := range 8 {
			p.Chars[c][y] = byte(rnd.Intn(256))
		}
		p.Colors[c] = byte(1 + c%15)
	}
	p.Empty = 0
	for k := 0; k < 200; k++ { // 200 blocks of 4 own characters each
		p.Tiles = append(p.Tiles, []uint16{uint16(1 + k*4), uint16(2 + k*4), uint16(3 + k*4), uint16(4 + k*4)})
	}
	for y := 0; y < p.H; y += 2 {
		for x := 0; x < p.W; x += 2 {
			scr := x/40 + 3*(y/25) // each screen uses its own 25 blocks (≤ 100 characters)
			p.Stamp((scr*25+rnd.Intn(25))%200, x, y)
		}
	}
	prg, rep, err := p.ViewerPRG()
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Blocks || ViewerStart(prg) != 0x1000 || len(rep.TooMany) > 0 {
		t.Fatalf("report %+v", rep)
	}
	m := c64emu.New(prg, ViewerStart(prg))
	m.Run(20)
	if ok, why := screenMatches(m, p, 0, 0); !ok {
		t.Fatalf("start screen: %s", why)
	}
	const down, right = 2, 8
	for i, s := range []struct {
		dir    byte
		sx, sy int
	}{{right, 1, 0}, {right, 2, 0}, {down, 2, 1}, {down, 2, 2}, {right, 2, 2}} {
		m.Joy = s.dir
		m.Run(3)
		m.Joy = 0
		m.Run(25)
		if ok, why := screenMatches(m, p, s.sx, s.sy); !ok {
			t.Fatalf("step %d (screen %d,%d): %s", i, s.sx, s.sy, why)
		}
	}
	m.Space = true
	m.Run(3)
	m.Space = false
	m.Run(3)
	if !m.Stopped {
		t.Fatal("space did not end the viewer")
	}
}

func TestFromPicture(t *testing.T) {
	w, h := 64, 16
	px := make([]int, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			px[y*w+x] = 6
			if (x/8)%2 == 0 && (x+y)%3 == 0 {
				px[y*w+x] = 1 + (x/16)%2 // two colours of the same pattern
			}
		}
	}
	px[3] = 2 // a third colour in the first cell
	p, rep := FromPicture(px, w, h, 6, 2, 2)
	if p.W != 8 || p.H != 2 || rep.Changed != 1 {
		t.Fatalf("size %d×%d changed %d", p.W, p.H, rep.Changed)
	}
	if p.Map[1] != 0 || p.Chars[0] != [8]byte{} {
		t.Fatal("empty cells must use the empty character 0")
	}
	if p.Colors[p.Map[0]] != 1 || p.Colors[p.Map[2]] != 2 {
		t.Fatalf("colours %d %d", p.Colors[p.Map[0]], p.Colors[p.Map[2]])
	}
	// many different characters: at most 256, the rest merged
	w, h = 320, 200
	px = make([]int, w*h)
	rnd := rand.New(rand.NewSource(7))
	for i := range px {
		px[i] = rnd.Intn(2)
	}
	p, rep = FromPicture(px, w, h, 0, 1, 1)
	if p.HighChar() != 255 || rep.Merged == 0 || rep.Unique <= 256 {
		t.Fatalf("chars %d merged %d unique %d", p.HighChar()+1, rep.Merged, rep.Unique)
	}
}
