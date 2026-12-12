package intro

import (
	"testing"

	"c64dpainter/internal/c64emu"
)

func TestScreenCodesTokens(t *testing.T) {
	got := ScreenCodes("a{+2}b{0}{1}{x}")
	want := []byte{1, CodeSpeed + 2, 2, CodePause, CodeSpeed, screenCode('{'), 24, screenCode('}'), 0xFF}
	if hexs(got) != hexs(want) {
		t.Fatalf("got % x want % x", got, want)
	}
	if got := ScreenCodes("{0}{+1}"); got[len(got)-2] != 32 {
		t.Fatalf("text of control codes only needs a space: % x", got)
	}
}

func runIntro(t *testing.T, p *Project) (*Result, *c64emu.Machine) {
	r, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	return r, c64emu.New(r.PRG, uint16(r.Start))
}

// TestSpeedAndPause: {+1} doubles the speed, {0} stops the text for Pause frames, {1} is normal again.
func TestSpeedAndPause(t *testing.T) {
	p := testProject()
	p.Speed = 2
	p.Pause = 40
	p.Text = "{+1}ABCDEF{0}GHIJKL{1}MNOPQRSTUVWXYZ"
	r, m := runIntro(t, p)
	speed := r.Labels["speed"]
	row := 0x0400 + p.ScrollRow*40 // layout 0 screen
	if r.Layout.Screen != 0x0400 {
		t.Fatalf("layout %x", r.Layout.Screen)
	}
	m.Run(6)
	if m.RAM[speed] != 4 {
		t.Fatalf("speed after {+1}: %d", m.RAM[speed])
	}
	// run until G enters the screen, then the row must stand still for about 40 frames
	still, maxStill := 0, 0
	prev := string(m.RAM[row : row+40])
	for f := 0; f < 200; f++ {
		m.Run(1)
		cur := string(m.RAM[row : row+40])
		if cur == prev {
			still++
			maxStill = max(maxStill, still)
		} else {
			still = 0
		}
		prev = cur
	}
	if maxStill < 39 || maxStill > 45 {
		t.Fatalf("longest stop %d frames, want about 40", maxStill)
	}
	if m.RAM[speed] != 2 {
		t.Fatalf("speed after {1}: %d", m.RAM[speed])
	}
}

// TestScrollColorAnim: the colours move one column per step with the text (left) or against it.
func TestScrollColorAnim(t *testing.T) {
	for _, dir := range []int{1, -1} {
		p := testProject()
		p.ScrollSeq = []byte{2, 7, 5, 6, 4}
		p.ScrollAnim = dir
		p.ScrollStep = 1
		p.ScrollFade = 3
		r, m := runIntro(t, p)
		_ = r
		base := p.ScrollRow * 40
		m.Run(3)
		for f := 0; f < 12; f++ {
			a := append([]byte{}, m.Color[base:base+40]...)
			m.Run(1)
			b := m.Color[base : base+40]
			for x := 4; x < 35; x++ {
				if b[x]&15 != a[x+dir]&15 {
					t.Fatalf("dir %d frame %d column %d: %d, before %v", dir, f, x, b[x]&15, a)
				}
			}
			if b[0]&15 != 0 {
				t.Fatalf("edge column not dark: %d", b[0]&15)
			}
		}
	}
}

func TestFadeTable(t *testing.T) {
	ft := FadeTable(4, false)
	got := []byte{ft[0][1], ft[1][1], ft[2][1], ft[3][1], ft[4][1]}
	if hexs(got) != "1fcb0" {
		t.Fatalf("white, hue kept: %s", hexs(got))
	}
	lt := FadeTable(12, true)
	prev := 16
	seen := map[byte]bool{}
	for r := 0; r <= 12; r++ {
		c := lt[r][1]
		seen[c] = true
		i := 0
		for k, v := range lumOrder {
			if v == c {
				i = k
			}
		}
		if i > prev {
			t.Fatalf("not darker at row %d", r)
		}
		prev = i
	}
	if len(seen) < 12 {
		t.Fatalf("only %d brightness steps", len(seen))
	}
}
