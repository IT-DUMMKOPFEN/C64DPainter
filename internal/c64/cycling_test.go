package c64

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func loadCC(t *testing.T, name string) *CycleProject {
	data, err := os.ReadFile("testdata/cycling/" + name)
	if err != nil {
		t.Fatal(err)
	}
	p, err := LoadCycleProject(data)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// The Go port must make the same program as C64 Color Cycling 0.14.
func TestCyclingSameAsOriginal(t *testing.T) {
	for _, c := range []struct{ proj, prg, asm, base string }{
		{"demo-wasserfall.d64cc", "demo-wasserfall.prg", "demo-wasserfall.asm", "demo-wasserfall"},
		{"test.d64cc", "test.prg", "test.asm", "test"},
	} {
		p := loadCC(t, c.proj)
		g, err := p.Generate(CycleGenOptions{BaseName: c.base, Lang: "de", Generator: "C64 Color Cycling v0.14.0"})
		if err != nil {
			t.Fatal(err)
		}
		want, _ := os.ReadFile("testdata/cycling/" + c.prg)
		if !bytes.Equal(g.PRG, want) {
			n := 0
			for n < len(want) && n < len(g.PRG) && want[n] == g.PRG[n] {
				n++
			}
			t.Fatalf("%s: PRG differs at %d (%d vs %d bytes)", c.proj, n, len(g.PRG), len(want))
		}
		wasm, _ := os.ReadFile("testdata/cycling/" + c.asm)
		gl, wl := strings.Split(g.ASM, "\n"), strings.Split(string(wasm), "\n")
		for i := range wl {
			if i >= len(gl) || gl[i] != wl[i] {
				got := ""
				if i < len(gl) {
					got = gl[i]
				}
				t.Fatalf("%s: ASM line %d\n got  %q\n want %q", c.proj, i+1, got, wl[i])
			}
		}
		if len(gl) != len(wl) {
			t.Fatalf("ASM lines %d vs %d", len(gl), len(wl))
		}
		// the English source gives the same bytes
		ge, err := p.Generate(CycleGenOptions{BaseName: c.base, Lang: "en"})
		if err != nil || !bytes.Equal(ge.PRG, g.PRG) {
			t.Fatal("English source: other bytes")
		}
		prg2, err := Assemble(ge.ASM)
		if err != nil {
			t.Fatalf("our assembler: %v", err)
		}
		if !bytes.Equal(prg2, g.PRG) {
			t.Fatal("ACME source and PRG differ")
		}
	}
}

func TestCyclingAnalysisRepairMeasure(t *testing.T) {
	var meta struct {
		Measure struct {
			InitCycles, Idle, Worst int
		} `json:"measure"`
		R1 struct{ Fixed, Failed, ChangedPixels int } `json:"r1"`
		R2 struct{ Fixed, Failed, ChangedPixels int } `json:"r2"`
		R3 struct{ Pixels int }                       `json:"r3"`
	}
	b, _ := os.ReadFile("testdata/cycling/meta.json")
	json.Unmarshal(b, &meta)
	p := loadCC(t, "test.d64cc")
	// issues
	var iss struct {
		N     int      `json:"n"`
		Types []string `json:"types"`
	}
	b, _ = os.ReadFile("testdata/cycling/issues.json")
	json.Unmarshal(b, &iss)
	an := p.Analyze()
	if len(an.Issues) != iss.N {
		t.Fatalf("issues %d, want %d", len(an.Issues), iss.N)
	}
	for i, is := range an.Issues {
		f := 0
		if is.Fixable {
			f = 1
		}
		got := is.Type + ":" + itoa64(is.Cell) + ":" + itoa64(is.Slot) + ":" + itoa64(is.Region) + ":" + itoa64(f)
		if got != iss.Types[i] {
			t.Fatalf("issue %d: %s, want %s", i, got, iss.Types[i])
		}
	}
	// frames
	var frames map[string]struct {
		S  []int `json:"s"`
		C  []int `json:"c"`
		Ph []int `json:"ph"`
	}
	b, _ = os.ReadFile("testdata/cycling/frames.json")
	json.Unmarshal(b, &frames)
	for k, f := range frames {
		n := 0
		for _, ch := range k {
			n = n*10 + int(ch-'0')
		}
		s, c, ph := p.FrameState(an, n)
		for i := range f.S {
			if int(s[i]) != f.S[i] || int(c[i]) != f.C[i] {
				t.Fatalf("frame %d cell %d", n, i)
			}
		}
		for i := range f.Ph {
			if ph[i] != f.Ph[i] {
				t.Fatalf("frame %d phase %d", n, i)
			}
		}
	}
	// raster time
	g, err := p.Generate(CycleGenOptions{BaseName: "test", Lang: "de"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := g.Measure(len(p.Regions), "PAL")
	if err != nil {
		t.Fatal(err)
	}
	if m.InitCycles != meta.Measure.InitCycles || m.Idle != meta.Measure.Idle || m.Worst != meta.Measure.Worst {
		t.Fatalf("measure %+v, want %+v", m, meta.Measure)
	}
	// repair, force, expand
	q := loadCC(t, "test.d64cc")
	r1 := q.Repair(false)
	want := loadCC(t, "repaired.d64cc")
	if r1.Fixed != meta.R1.Fixed || r1.Failed != meta.R1.Failed || q.Image != want.Image {
		t.Fatalf("repair %+v, want %+v", r1, meta.R1)
	}
	q = loadCC(t, "test.d64cc")
	r2 := q.Repair(true)
	want = loadCC(t, "forced.d64cc")
	if r2.Fixed != meta.R2.Fixed || r2.ChangedPixels != meta.R2.ChangedPixels || q.Image != want.Image {
		t.Fatalf("force %+v, want %+v", r2, meta.R2)
	}
	q = loadCC(t, "test.d64cc")
	if n := q.ExpandMasks(-1); n != meta.R3.Pixels {
		t.Fatalf("expand %d", n)
	}
	want = loadCC(t, "expanded.d64cc")
	for i := range q.Regions {
		if !bytes.Equal(q.Regions[i].Mask, want.Regions[i].Mask) {
			t.Fatalf("mask %d", i)
		}
	}
	// packer
	src := make([]byte, 5000)
	for i := range src {
		src[i] = byte((i*i*7 + (i >> 3)) & 7)
	}
	pk, _ := os.ReadFile("testdata/cycling/pack.bin")
	if !bytes.Equal(CCPack(src, true), pk) || !bytes.Equal(CCUnpack(pk), src) || !bytes.Equal(CCUnpack(CCPack(src, false)), src) {
		t.Fatal("packer")
	}
	// project round trip
	data, err := p.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	p2, err := LoadCycleProject(data)
	if err != nil || p2.Image != p.Image || len(p2.Regions) != len(p.Regions) || !bytes.Equal(p2.Regions[3].Mask, p.Regions[3].Mask) {
		t.Fatal("round trip")
	}
}

// The animation and sprite viewers run in the emulator.
func TestViewersRun(t *testing.T) {
	mk := func(seed byte) AnimFrame {
		f := AnimFrame{Bitmap: make([]byte, 8000), Screen: make([]byte, 1000), Color: make([]byte, 1000)}
		for i := 0; i < 80; i++ {
			f.Bitmap[(int(seed)*40+i)*8+3] = 0xAA + seed
			f.Screen[int(seed)*40+i] = 0x10 + seed
			f.Color[int(seed)*40+i] = seed
		}
		return f
	}
	frames := []AnimFrame{mk(0), mk(1), mk(2)}
	prg, _, err := AnimationPRG(frames, false, 0, 6, 1)
	if err != nil {
		t.Fatal(err)
	}
	c := BootPRG(prg)
	c.Mem[0xdc01] = 0xff // no key
	// the wait loop: lda $d012 / cmp #$f8 / bne
	wait := bytes.Index(prg, []byte{0xad, 0x12, 0xd0, 0xc9, 0xf8, 0xd0}) - 2 + 0x0801
	seen := map[int]bool{}
	for steps := 0; steps < 3_000_000 && len(seen) < 3; steps++ {
		// the raster line never moves in the emulator: let it toggle
		c.Mem[0xd012] ^= 0xf8
		if int(c.PC) == wait && c.X == 1 {
			for i, f := range frames {
				if bytes.Equal(c.Mem[0x2000:0x2000+8000], f.Bitmap) && bytes.Equal(c.Mem[0x0400:0x0400+1000], f.Screen) && bytes.Equal(c.Mem[0xd800:0xd800+1000], f.Color) {
					seen[i] = true
				}
			}
		}
		if err := c.Step(); err != nil {
			t.Fatal(err)
		}
	}
	if len(seen) != 3 {
		t.Fatalf("the animation showed frames %v", seen)
	}
	// sprites over the picture
	bank := NewSpriteBank()
	bank.Sprites[0].Data[0] = 0xFF
	prg, _, err = OverlayPRG(mk(0), true, 0, 0, []OverlaySprite{{Sprite: 0, X: 300, Y: 10, On: true}}, bank)
	if err != nil {
		t.Fatal(err)
	}
	c = BootPRG(prg)
	c.Mem[0xdc01] = 0xff
	for s := 0; s < 200000; s++ {
		if err := c.Step(); err != nil {
			t.Fatal(err)
		}
	}
	if c.Mem[0xd015] != 1 || c.Mem[0xd010] != 1 || c.Mem[0xd000] != byte(300+24-256) || c.Mem[0x07f8] != 0x30 || c.Mem[0x0c00] != 0xFF {
		t.Fatalf("sprite registers %x %x %x %x", c.Mem[0xd015], c.Mem[0xd010], c.Mem[0xd000], c.Mem[0x07f8])
	}
}
