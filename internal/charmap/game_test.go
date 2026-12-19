package charmap

import (
	"strings"
	"testing"

	"c64dpainter/internal/c64emu"
)

// a small jump & run level: floor in row 20, a step at column 20 (2 high), a ladder at column 10
// up to a platform in row 12, a deadly character at column 45, the goal at column 55
func gameTestProject() *Project {
	p := New(60, 30, 1, 1)
	for c, b := range map[int]byte{1: 0xff, 2: 0x81, 3: 0x55, 4: 0x3c} {
		for y := range 8 {
			p.Chars[c][y] = b
		}
		p.Colors[c] = byte(c + 1)
	}
	p.Chars[2][0], p.Chars[2][4] = 0xff, 0xff
	p.SetCharFlag(1, 1)  // solid
	p.SetCharFlag(2, 4)  // ladder
	p.SetCharFlag(3, 2)  // deadly
	p.SetCharFlag(4, 8)  // goal
	for x := 0; x < 60; x++ {
		p.Set(x, 20, 1)
	}
	p.Set(20, 19, 1)
	p.Set(20, 18, 1)
	for y := 12; y < 20; y++ {
		p.Set(10, y, 2)
	}
	for x := 4; x < 10; x++ {
		p.Set(x, 12, 1)
	}
	p.Set(45, 19, 3)
	p.Set(55, 19, 4)
	p.SetEvent(3, 17, 1)
	return p
}

func gpos(m *c64emu.Machine) (int, int) {
	return int(m.RAM[0x62]) | int(m.RAM[0x63])<<8, int(m.RAM[0x64]) | int(m.RAM[0x65])<<8
}

// spriteAt: the circle is drawn where the player is (white, centre of the circle).
func spriteAt(t *testing.T, m *c64emu.Machine, col byte) {
	t.Helper()
	x, y := gpos(m)
	cx := int(m.RAM[0x40]) | int(m.RAM[0x41])<<8
	cy := int(m.RAM[0x42]) | int(m.RAM[0x43])<<8
	bx, line := 39+x-cx+6, 55+y-cy+6
	if got := m.Pixels[(line-16)*c64emu.ScreenW+bx]; got != col {
		t.Fatalf("circle at %d,%d (camera %d,%d): pixel %d, want %d", x, y, cx, cy, got, col)
	}
}

func TestGameJumpRun(t *testing.T) {
	p := gameTestProject()
	prg, err := p.LevelPRG()
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(prg, 0x1000)
	m.Run(60)
	x, y := gpos(m)
	if x != 24 || y != 148 {
		t.Fatalf("after falling: %d,%d, want 24,148", x, y)
	}
	spriteAt(t, m, 1)
	// walk right 20 frames: 40 pixels
	m.Joy = 8
	m.Run(20)
	m.Joy = 0
	m.Run(2)
	x2, _ := gpos(m)
	if x2-x < 36 || x2-x > 44 {
		t.Fatalf("walked %d pixels", x2-x)
	}
	// into the step at column 20: blocked at x = 160 - 12
	m.Joy = 8
	m.Run(80)
	x3, y3 := gpos(m)
	if x3 != 148 || y3 != 148 {
		t.Fatalf("at the step: %d,%d", x3, y3)
	}
	// jump over it (right held)
	m.Fire = true
	m.Run(3)
	m.Fire = false
	m.Run(40)
	x4, y4 := gpos(m)
	if x4 <= 168 || y4 != 148 {
		t.Fatalf("jump over the step: %d,%d", x4, y4)
	}
	spriteAt(t, m, 1)
	// on to the deadly character: blinks red, then starts again
	red := false
	for i := 0; i < 250 && !red; i++ {
		m.Run(1)
		if m.RAM[0x68] > 0 && m.RAM[0x61] == 2 {
			red = true
		}
	}
	m.Joy = 0
	if !red {
		x, y := gpos(m)
		t.Fatalf("no red blinking (at %d,%d)", x, y)
	}
	if x, _ := gpos(m); x < 340 || x > 360 {
		t.Fatalf("died at %d", x)
	}
	m.Run(80)
	if x, _ := gpos(m); x != 24 {
		t.Fatalf("not back at the start: %d", x)
	}
	// ladder: walk to column 10 and climb
	m.Joy = 8
	for i := 0; i < 100; i++ {
		m.Run(1)
		if x, _ := gpos(m); x >= 78 {
			break
		}
	}
	m.Joy = 1 // up
	m.Run(60)
	m.Joy = 0
	_, yl := gpos(m)
	if yl > 96 {
		t.Fatalf("did not climb: y %d", yl)
	}
	m.Joy = 4 // walk left onto the platform
	m.Run(10)
	m.Joy = 0
	m.Run(30)
	xp, yp := gpos(m)
	if yp != 96-12 || xp >= 80 {
		t.Fatalf("not on the platform: %d,%d", xp, yp)
	}
	spriteAt(t, m, 1)
}

func TestGameTopView(t *testing.T) {
	p := gameTestProject()
	p.Game.Mode = GameTopView
	prg, err := p.LevelPRG()
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(prg, 0x1000)
	m.Run(20)
	if x, y := gpos(m); x != 24 || y != 136 {
		t.Fatalf("top view: no gravity expected, at %d,%d", x, y)
	}
	m.Joy = 2 // down onto the floor: stops at 148
	m.Run(30)
	if _, y := gpos(m); y != 148 {
		t.Fatalf("down: %d", y)
	}
	m.Joy = 1 | 8 // up right
	m.Run(10)
	m.Joy = 0
	m.Run(2)
	if x, y := gpos(m); x != 44 || y != 128 {
		t.Fatalf("diagonal: %d,%d", x, y)
	}
	spriteAt(t, m, 1)
}

func TestGameGoal(t *testing.T) {
	p := gameTestProject()
	p.SetEvent(3, 17, 0)
	p.SetEvent(50, 17, 1)
	prg, err := p.LevelPRG()
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(prg, 0x1000)
	m.Run(30)
	m.Joy = 8
	green := false
	for i := 0; i < 100 && !green; i++ {
		m.Run(1)
		green = m.RAM[0x68] > 0 && m.RAM[0x69] == 5
	}
	if !green {
		t.Fatal("goal not reached")
	}
}

// TestGameFlip: more than 256 characters: screen by screen.
func TestGameFlip(t *testing.T) {
	p := gameTestProject()
	p.SetCount(512)
	for c := 100; c < 420; c++ { // 320 different characters in rows 0..5
		p.Chars[c] = [8]byte{byte(c), byte(c >> 1), 0x18, byte(c * 3)}
		p.Colors[c] = byte(c%7 + 1)
		p.Set((c-100)%60, (c-100)/60, uint16(c))
	}
	src, err := p.LevelSource()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(src, "gameend") {
		t.Fatal("not the screen-by-screen tester")
	}
	prg, err := p.LevelPRG()
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(prg, 0x1000)
	m.Run(80)
	x, y := gpos(m)
	if x != 24 || y != 148 {
		t.Fatalf("after falling: %d,%d", x, y)
	}
	check := func() {
		t.Helper()
		x, y := gpos(m)
		cx := int(m.RAM[0x40]) | int(m.RAM[0x41])<<8
		cy := int(m.RAM[0x42]) | int(m.RAM[0x43])<<8
		bx, line := 32+x-cx+6, 51+y-cy+6
		if got := m.Pixels[(line-16)*c64emu.ScreenW+bx]; got != 1 {
			t.Fatalf("circle at %d,%d (screen at %d,%d): pixel %d", x, y, cx, cy, got)
		}
		// the screen shows the map at the camera
		for yy := 0; yy < 200; yy++ {
			for xx := 0; xx < 320; xx++ {
				if xx >= bx-32-6 && xx < bx-32+8 && yy >= line-51-6 && yy < line-51+8 {
					continue
				}
				want := p.BG & 15
				if cx+xx < p.W*8 && cy+yy < p.H*8 {
					want = p.Pixel(cx+xx, cy+yy)
				}
				if got := m.Pixels[(51+yy-16)*c64emu.ScreenW+32+xx]; got != want {
					t.Fatalf("screen %d,%d pixel %d,%d: %d want %d", cx, cy, xx, yy, got, want)
				}
			}
		}
	}
	check()
	m.Joy = 8
	m.Run(60) // to the step
	m.Fire = true
	m.Run(3)
	m.Fire = false
	for i := 0; i < 150; i++ { // over it, on to the next screen
		m.Run(1)
		if x, _ := gpos(m); x >= 330 {
			break
		}
	}
	m.Joy = 0
	m.Run(30)
	x, _ = gpos(m)
	if x < 320 || m.RAM[0x40] != 320&255 {
		t.Fatalf("no new screen: x %d, camx %d", x, m.RAM[0x40])
	}
	check()
}
