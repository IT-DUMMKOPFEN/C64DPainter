package fli

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Compares against outputs of the Java original (FlipperJ + C64GfxLib): byte by byte with the files of
// $FLI_JAVA_REF (written by a small harness), otherwise with their SHA-256 sums in testdata/java_ref.sha256.

type jcase struct {
	name     string
	mode     Mode
	src      *Palette
	space    Space
	wu, wv   int
	luma     bool
	dither   Dither
	strength int
	bleed    bool
	serp     bool
	bug      bool
	passes   int
	bg       int
	adj      Adjust
	dest     *Palette
}

var jcases = []jcase{
	{"c1", FLI, Pepto, YUV, 25, 50, false, FloydSteinberg, 80, true, false, true, 2, -1, Adjust{5, 10, 100, 120}, Colodore},
	{"c2", AFLI, Colodore, RGB, 25, 50, false, Atkinson, 60, false, true, true, 3, -1, NeutralAdjust, Pepto},
	{"c3", IFLI, Pepto, HSL, 25, 50, true, Bayer4, 70, true, false, true, 2, -1, Adjust{0, 0, 120, 100}, Pepto},
	{"c4", NUFLI, Pepto, YUV, 25, 50, false, FloydSteinberg, 80, true, false, true, 2, -1, NeutralAdjust, Pepto},
	{"c5", MUFLI, DeeKay, YUV, 40, 60, false, SierraLite, 90, true, true, true, 1, -1, NeutralAdjust, Pepto},
	{"c6", MUIFLI, Pepto, YUV, 25, 50, false, DitherNone, 80, true, false, true, 2, -1, NeutralAdjust, Pepto},
	{"c7", FLI, Ptoing, Euclid, 25, 50, false, DitherNone, 80, true, false, false, 1, 0, NeutralAdjust, Pepto},
	{"c8", AFLI, Pepto, YUV, 25, 50, true, Jarvis, 80, true, false, false, 2, -1, NeutralAdjust, Pepto},
	{"c9", IFLI, Community, YUV, 25, 50, false, Stucki, 50, false, true, true, 3, 6, NeutralAdjust, Pepto},
	{"c10", NUFLI, Colodore, RGB, 25, 50, false, Bayer2, 60, true, false, true, 1, -1, NeutralAdjust, Pepto},
	{"c11", MUFLI, Pepto, HSL, 25, 50, true, Bayer8, 80, true, false, true, 2, -1, NeutralAdjust, Pepto},
}

func testPicture(t *testing.T) []uint32 {
	f, err := os.Open("testdata/test320.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return FitPicture(SourceFrom(img), DefaultFit())
}

func idxBytes(a []int) []byte {
	b := make([]byte, len(a))
	for i, v := range a {
		b[i] = byte(v)
	}
	return b
}

func rgbBytes(a []uint32) []byte {
	b := make([]byte, len(a)*3)
	for i, v := range a {
		b[i*3], b[i*3+1], b[i*3+2] = byte(v>>16), byte(v>>8), byte(v)
	}
	return b
}

func firstDiff(a, b []byte) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return i
		}
	}
	if len(a) != len(b) {
		return min(len(a), len(b))
	}
	return -1
}

func TestAgainstJava(t *testing.T) {
	dir := os.Getenv("FLI_JAVA_REF")
	sums := map[string]string{}
	if dir == "" {
		f, err := os.Open("testdata/java_ref.sha256")
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if p := strings.Fields(sc.Text()); len(p) == 2 {
				sums[p[0]] = p[1]
			}
		}
		f.Close()
	}
	compare := func(name, file string, got []byte) {
		if dir == "" {
			want, ok := sums[file]
			h := sha256.Sum256(got)
			if !ok || hex.EncodeToString(h[:]) != want {
				t.Errorf("%s: differs from the Java original (%s)", name, file)
			}
			return
		}
		want, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			return
		}
		if d := firstDiff(got, want); d >= 0 {
			t.Errorf("%s: differs at byte %d of %d/%d", name, d, len(got), len(want))
		}
	}
	f32 := func(v []float32) []byte {
		b := make([]byte, len(v)*4)
		for i, x := range v {
			binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(x))
		}
		return b
	}
	px := testPicture(t)
	compare("adjust", "adjust.f32", f32(AdjustedRGB(px, Adjust{-20, 35, 70, 150}, true)))
	compare("HSL error table", "et_hsl.f32", f32(NewMatcher(Pepto, HSL, 25, 50, true).ErrorTable(AdjustedRGB(px, NeutralAdjust, false))))
	for _, c := range jcases {
		target := AdjustedRGB(px, c.adj, true)
		s := Settings{c.mode, c.src, c.space, c.wu, c.wv, c.luma, c.dither, c.strength, c.bleed, c.serp, c.bug, c.passes, c.bg}
		r, err := Convert(target, s, nil)
		if err != nil {
			t.Fatal(c.name, err)
		}
		check := func(what string, got []byte, file string) { compare(c.name+" "+c.mode.String()+" "+what, file, got) }
		for f := 0; f < r.FrameCount(); f++ {
			check("indices", idxBytes(r.FrameIndices(f)), c.name+"_idx"+string(rune('0'+f))+".bin")
		}
		if c.mode.HasPRG() {
			p, err := BuildProgram(r, "pic")
			if err != nil {
				t.Fatal(c.name, err)
			}
			check("prg", p.PRG, c.name+".prg")
		}
		if c.mode.Underlay() {
			check("editor file", r.EditorFile, c.name+"."+c.mode.RawExtension())
		} else {
			check("raw", Combined(r), c.name+"."+c.mode.RawExtension())
		}
		check("perceived", rgbBytes(r.Perceived(c.dest)), c.name+"_rgb.bin")
		check("error map", rgbBytes(r.ErrorMap(c.src)), c.name+"_err.bin")
		raw := r.EditorFile
		if !c.mode.Underlay() {
			raw = Combined(r)
		}
		pic, err := ReadC64("x."+c.mode.RawExtension(), raw)
		if err != nil {
			t.Fatal(err)
		}
		check("read back", idxBytes(pic.Frame1), c.name+"_read1.bin")
		if pic.Frame2 != nil {
			check("read back 2", idxBytes(pic.Frame2), c.name+"_read2.bin")
		}
	}
	tp := TestPicture()
	p, err := BuildProgram(tp, "fli-test")
	if err != nil {
		t.Fatal(err)
	}
	compare("test picture", "test.prg", p.PRG)
}
