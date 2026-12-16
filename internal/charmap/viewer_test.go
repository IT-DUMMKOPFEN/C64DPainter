package charmap

import (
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
	prg, err := p.ViewerPRG()
	if err != nil {
		t.Fatal(err)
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
	if _, err := p.ViewerPRG(); err == nil {
		t.Fatal("a map of 120 screens must not fit")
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
