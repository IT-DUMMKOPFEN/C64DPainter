package charmap

import (
	"slices"
	"testing"

	"c64dpainter/internal/c64emu"
)

func TestMultiPixels(t *testing.T) {
	p := New(2, 1, 1, 1)
	p.Multi, p.BG, p.MC1, p.MC2 = true, 0, 11, 12
	p.Chars[1] = [8]byte{0b00011011} // BG, MC1, MC2, colour
	p.Colors[1] = 8 | 5
	p.Chars[2] = [8]byte{0b10000000}
	p.Colors[2] = 7 // below 8: hires even in a multicolour project
	p.Map = []uint16{1, 2}
	want := []byte{0, 0, 11, 11, 12, 12, 5, 5}
	for x, w := range want {
		if got := p.Pixel(x, 0); got != w {
			t.Fatalf("multicolour pixel %d: %d, want %d", x, got, w)
		}
	}
	if p.Pixel(8, 0) != 7 || p.Pixel(9, 0) != 0 {
		t.Fatal("hires character in a multicolour project")
	}
}

// TestMultiCTM: multicolour, block names and flags survive CharPad 9; CharPad 5 keeps the colours.
func TestMultiCTM(t *testing.T) {
	p := New(8, 4, 2, 2)
	p.Multi, p.BG, p.MC1, p.MC2 = true, 6, 9, 13
	for c := 1; c < 20; c++ {
		p.Chars[c] = [8]byte{byte(c * 37), byte(c), 0x1b, 0xe4, byte(c * 5), 0x55, 0xaa, 0xff}
		p.Colors[c] = byte(8 + c%8)
	}
	p.Colors[3] = 2 // a hires character
	p.AddTile([]uint16{1, 2, 3, 4})
	p.AddTile([]uint16{5, 6, 7, 8})
	p.SetTileInfo(0, "WALL", 0x81)
	p.SetTileInfo(1, "LADDER", 0x02)
	p.Stamp(0, 0, 0)
	p.Stamp(1, 2, 0)
	p.Stamp(0, 4, 2)
	for _, v := range []int{5, 9} {
		data, _, err := p.WriteCTM(v)
		if err != nil {
			t.Fatal(err)
		}
		q, rep, err := ReadCTM(data)
		if err != nil {
			t.Fatal(err)
		}
		if !q.Multi || !rep.Multi || q.MC1 != 9 || q.MC2 != 13 || q.BG != 6 {
			t.Fatalf("v%d: multicolour lost: %v %d %d", v, q.Multi, q.MC1, q.MC2)
		}
		if !samePicture(p, q) {
			t.Fatalf("v%d: picture changed", v)
		}
		if v == 9 && (q.TileName(0) != "WALL" || q.TileFlag(0) != 0x81 || q.TileName(1) != "LADDER" || q.TileFlag(1) != 2) {
			t.Fatalf("v9: names/flags %v %v", q.TileNames, q.TileFlags)
		}
	}
}

func TestExtras(t *testing.T) {
	p := New(10, 5, 1, 1)
	p.SetEvent(3, 2, 7)
	p.SetEvent(9, 4, 255)
	p.Anims = []Anim{{Base: 10, Count: 4, Speed: 6}}
	p.SetTileInfo(0, "X", 1)
	if !p.HasExtras() {
		t.Fatal("extras expected")
	}
	q := New(10, 5, 1, 1)
	if err := q.ApplyExtras(p.ExtrasJSON()); err != nil {
		t.Fatal(err)
	}
	if q.Event(3, 2) != 7 || q.Event(9, 4) != 255 || !slices.Equal(q.Anims, p.Anims) || q.TileName(0) != "X" {
		t.Fatalf("extras: %v %v", q.Anims, q.TileNames)
	}
	if q.AnimFrame(10, 0) != 10 || q.AnimFrame(10, 6) != 11 || q.AnimFrame(10, 24) != 10 || q.AnimFrame(11, 6) != 11 {
		t.Fatal("animation frames")
	}
	q.Resize(4, 3)
	if q.Event(3, 2) != 7 || len(q.Events) != 12 {
		t.Fatal("events after resize")
	}
}

func TestFromPictureMC(t *testing.T) {
	w, h := 32, 8
	px := make([]int, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x += 2 {
			c := 0 // background
			switch {
			case x < 8: // cell 0: MC1 and MC2 only
				c = []int{2, 5}[(x/2+y)%2]
			case x < 16: // cell 1: MC1 and a cell colour 7
				c = []int{2, 7}[(x/2+y)%2]
			case x < 24: // cell 2: a colour above 7 (14) needs a colour 0..7
				c = []int{0, 14}[(x/2+y)%2]
			}
			px[y*w+x], px[y*w+x+1] = c, c
		}
	}
	for i := 0; i < 6; i++ { // MC2 (5) in more cells
		px[i*w+24], px[i*w+25] = 5, 5
	}
	p, rep := FromPictureMC(px, w, h, 0, testPal, 1, 1)
	if !p.Multi || p.MC1 != 2 && p.MC2 != 2 {
		t.Fatalf("MC1/MC2: %d %d", p.MC1, p.MC2)
	}
	for x := 0; x < 16; x++ {
		for y := 0; y < 8; y++ {
			if p.Pixel(x, y) != byte(px[y*w+x]) {
				t.Fatalf("pixel %d,%d: %d, want %d", x, y, p.Pixel(x, y), px[y*w+x])
			}
		}
	}
	if c := p.Colors[p.Map[2]]; c < 8 || c&7 == 0 || rep.Changed < 1 {
		t.Fatalf("cell 2: colour %d, changed %d", c, rep.Changed)
	}
}

// mcTestProject: a multicolour map with an animated character (3 screens across).
func mcTestProject(chars int) *Project {
	p := New(120, 25, 2, 2)
	p.Multi, p.BG, p.MC1, p.MC2 = true, 0, 11, 12
	p.SetCount(chars)
	for c := 1; c < chars; c++ {
		for y := range 8 {
			p.Chars[c][y] = byte(c*29 + y*71)
		}
		p.Colors[c] = byte(8 + c%8)
		if c%5 == 0 {
			p.Colors[c] = byte(c % 8) // some hires characters
		}
	}
	p.Empty = 0
	for i := range p.Map {
		x := i % p.W
		p.Map[i] = uint16(1 + (i*7+x/40*50)%(min(chars, 300)-1))
		if p.Map[i] >= 10 && p.Map[i] <= 12 { // the animated characters only in column 5
			p.Map[i] = 13
		}
	}
	p.Anims = []Anim{{Base: 10, Count: 3, Speed: 2}}
	p.Colors[11], p.Colors[12] = p.Colors[10], p.Colors[10] // a frame shows in the colour of the base character
	for y := 0; y < 25; y++ {
		p.Set(5, y, 10)
	}
	return p
}

// TestViewerMCAnim: both viewers show a multicolour map exactly and animate the character.
func TestViewerMCAnim(t *testing.T) {
	for _, chars := range []int{256, 512} { // simple viewer, block viewer
		p := mcTestProject(chars)
		prg, rep, err := p.ViewerPRG()
		if err != nil {
			t.Fatal(err)
		}
		if rep.Blocks != (chars > 256) {
			t.Fatalf("%d characters: block viewer %v", chars, rep.Blocks)
		}
		m := c64emu.New(prg, ViewerStart(prg))
		m.Run(25)
		// the animated column shows the frames; the rest is the map
		frames := map[uint16]bool{}
		for f := 0; f < 12; f++ {
			m.Run(1)
			for _, fr := range []uint16{10, 11, 12} {
				ok := true
				for y := 0; y < 8 && ok; y++ {
					for x := 0; x < 8; x++ {
						if m.Pixels[(35+y)*c64emu.ScreenW+32+5*8+x]&15 != p.CharPixel(fr, x, y) {
							ok = false
							break
						}
					}
				}
				if ok {
					frames[fr] = true
				}
			}
		}
		if len(frames) != 3 {
			t.Fatalf("%d characters: animation frames seen %v", chars, frames)
		}
		// everything else equals the map (column 5 masked)
		q := p.Clone()
		q.Anims = nil
		for y := 0; y < 25; y++ {
			q.Set(5, y, 0)
		}
		for y := 0; y < 200; y++ {
			for x := 0; x < 320; x++ {
				if x/8 == 5 {
					continue
				}
				if got, want := m.Pixels[(35+y)*c64emu.ScreenW+32+x]&15, q.Pixel(x, y); got != want {
					t.Fatalf("%d characters: pixel %d,%d: %d, want %d", chars, x, y, got, want)
				}
			}
		}
	}
}

func TestCharTools(t *testing.T) {
	ch := [8]byte{0x80, 0x40, 0, 0, 0, 0, 0, 0x01}
	c := ch
	FlipH(&c, false)
	if c[0] != 0x01 || c[1] != 0x02 || c[7] != 0x80 {
		t.Fatalf("FlipH %x", c)
	}
	c = [8]byte{0xC4} // pairs 11 00 01 00
	FlipH(&c, true)
	if c[0] != 0x13 { // 00 01 00 11
		t.Fatalf("FlipH mc %x", c[0])
	}
	c = ch
	for i := 0; i < 4; i++ {
		Rotate(&c)
	}
	if c != ch {
		t.Fatalf("4× rotate %x", c)
	}
	c = [8]byte{0x80}
	Rotate(&c) // top left → top right
	if c[0] != 0x01 {
		t.Fatalf("rotate %x", c)
	}
	c = [8]byte{0xC0}
	Shift(&c, 1, 0, true)
	if c[0] != 0x30 {
		t.Fatalf("shift mc %x", c[0])
	}
	Shift(&c, -1, 1, false)
	if c[1] != 0x60 || c[0] != 0 {
		t.Fatalf("shift %x", c)
	}
	p := New(1, 1, 1, 1)
	p.Multi, p.Colors[5] = true, 9
	p.SetPen(5, 3, 0, 2) // pixels 2,3 = pen 2
	if p.Chars[5][0] != 0x20 || p.Pen(5, 2, 0) != 2 || p.CharPixel(5, 2, 0) != p.MC2 {
		t.Fatalf("SetPen mc %x", p.Chars[5][0])
	}
	p.SetAnim(10, 4, 3)
	p.SetAnim(12, 2, 1)
	if len(p.Anims) != 1 || p.Anims[0].Base != 12 {
		t.Fatalf("anims %v", p.Anims)
	}
}

func TestCharFlags(t *testing.T) {
	p := New(8, 8, 2, 2)
	p.SetCharFlag(3, 0x25) // material 5 + bit 5
	p.Tiles = [][]uint16{{7, 7, 8, p.Empty}}
	p.SetTileInfo(0, "", 0x02)
	if n := p.BlockFlagsToChars(); n != 2 || p.CharFlag(7) != 2 || p.CharFlag(p.Empty) != 0 {
		t.Fatalf("block flags → chars: %d", n)
	}
	for _, v := range []int{5, 9} {
		d, _, err := p.WriteCTM(v)
		if err != nil {
			t.Fatal(err)
		}
		q, _, err := ReadCTM(d)
		if err != nil || q.CharFlag(3) != 5 || q.CharFlag(7) != 2 {
			t.Fatalf("v%d materials: %v %d %d", v, err, q.CharFlag(3), q.CharFlag(7))
		}
		q.ApplyExtras(p.ExtrasJSON())
		if q.CharFlag(3) != 0x25 {
			t.Fatalf("extras char flags %x", q.CharFlag(3))
		}
	}
}
