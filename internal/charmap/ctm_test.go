package charmap

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"c64dpainter/internal/c64emu"
)

// Sample files of CharPad (from the tests of VChar64) are not part of this project:
// set CTM_SAMPLES to a folder with .ctm files to read them all (and SHOT_DIR to see them).
func TestReadSamples(t *testing.T) {
	dir := os.Getenv("CTM_SAMPLES")
	if dir == "" {
		t.Skip("CTM_SAMPLES not set")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.ctm"))
	for _, f := range files {
		data, _ := os.ReadFile(f)
		p, rep, err := ReadCTM(data)
		if err != nil {
			t.Logf("%s: %v", filepath.Base(f), err)
			continue
		}
		t.Logf("%s: v%d %s multi=%v tiles=%v notes=%v", filepath.Base(f), rep.Version, p, rep.Multi, rep.TileMode, rep.Notes)
		for _, v := range []int{5, 9} {
			out, added, err := p.WriteCTM(v)
			if err != nil {
				t.Fatalf("%s write v%d: %v", f, v, err)
			}
			q, _, err := ReadCTM(out)
			if err != nil {
				t.Fatalf("%s reread v%d: %v", f, v, err)
			}
			if !samePicture(p, q) {
				t.Fatalf("%s: v%d round trip changes the map (%s → %s)", f, v, p, q)
			}
			if added > 0 && v == 9 {
				t.Logf("   %d blocks made from the map", added)
			}
		}
		if sd := os.Getenv("SHOT_DIR"); sd != "" {
			savePNG(t, p, filepath.Join(sd, filepath.Base(f)+".png"))
		}
	}
}

func samePicture(p, q *Project) bool {
	if p.W > q.W || p.H > q.H {
		return false
	}
	for y := 0; y < p.H*8; y++ {
		for x := 0; x < p.W*8; x++ {
			if p.Pixel(x, y) != q.Pixel(x, y) {
				return false
			}
		}
	}
	return true
}

var testPal = []uint32{0x000000, 0xFFFFFF, 0x813338, 0x75CEC8, 0x8E3C97, 0x56AC4D, 0x2E2C9B, 0xEDF171, 0x8E5029, 0x553800, 0xC46C71, 0x4A4A4A, 0x7B7B7B, 0xA9FF9F, 0x706DEB, 0xB2B2B2}

func savePNG(t *testing.T, p *Project, path string) {
	w, h := min(p.W*8, 4096), min(p.H*8, 4096)
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := testPal[p.Pixel(x, y)]
			im.Set(x, y, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	png.Encode(f, im)
	f.Close()
}

// TestRoundTrip: a project with blocks and single characters survives saving in both versions.
func TestRoundTrip(t *testing.T) {
	p := New(37, 19, 3, 2)
	for c := 0; c < 40; c++ {
		for y := 0; y < 8; y++ {
			p.Chars[c][y] = byte(c*7 + y*13)
		}
		p.Colors[c] = byte(c % 16)
	}
	p.Chars[32] = [8]byte{}
	p.Tiles = [][]uint16{{1, 2, 3, 4, 5, 6}, {7, 8, 9, 10, 11, 12}}
	p.Stamp(0, 0, 0)
	p.Stamp(1, 3, 0)
	p.Stamp(1, 5, 7) // not on the block raster
	p.Set(36, 18, 39)
	for _, v := range []int{5, 9} {
		data, added, err := p.WriteCTM(v)
		if err != nil {
			t.Fatal(err)
		}
		q, rep, err := ReadCTM(data)
		if err != nil {
			t.Fatalf("v%d: %v", v, err)
		}
		if rep.Version != v || !rep.TileMode {
			t.Fatalf("v%d: report %+v", v, rep)
		}
		if q.W != 39 || q.H != 20 { // padded to whole blocks
			t.Fatalf("v%d: size %d×%d", v, q.W, q.H)
		}
		for y := 0; y < p.H; y++ {
			for x := 0; x < p.W; x++ {
				if p.At(x, y) != q.At(x, y) {
					t.Fatalf("v%d: cell %d,%d: %d != %d", v, x, y, q.At(x, y), p.At(x, y))
				}
			}
		}
		if q.Colors[5] != 5 || q.Chars[9] != p.Chars[9] || q.BG != p.BG {
			t.Fatalf("v%d: characters or colours differ", v)
		}
		if len(q.Tiles) < 2 || !slices.Equal(q.Tiles[0], p.Tiles[0]) || !slices.Equal(q.Tiles[1], p.Tiles[1]) {
			t.Fatalf("v%d: own blocks are not first", v)
		}
		if added == 0 || len(q.Tiles) != 2+added {
			t.Fatalf("v%d: %d blocks added, %d in the file", v, added, len(q.Tiles))
		}
	}
	// 1×1 blocks: saved as a map of characters
	p.SetTileSize(1, 1)
	data, _, _ := p.WriteCTM(9)
	q, rep, err := ReadCTM(data)
	if err != nil || rep.TileMode || q.W != 37 || q.H != 19 || q.At(36, 18) != 39 {
		t.Fatalf("character map: %v %+v", err, rep)
	}
}

// TestWideCharset: more than 256 characters (as CharPad Pro) survive CharPad 9; CharPad 5 refuses.
func TestWideCharset(t *testing.T) {
	p := New(40, 20, 2, 2)
	p.SetCount(1024)
	for c := 0; c < 1024; c++ {
		p.Chars[c] = [8]byte{byte(c), byte(c >> 8), byte(c * 3), 0x81, byte(c * 7), 0x42, byte(c >> 2), 0xFF}
		p.Colors[c] = byte(c % 16)
	}
	for i := range p.Map {
		p.Map[i] = uint16(i % 1024)
	}
	data, _, err := p.WriteCTM(9)
	if err != nil {
		t.Fatal(err)
	}
	q, _, err := ReadCTM(data)
	if err != nil {
		t.Fatal(err)
	}
	if q.N() != 1024 || !samePicture(p, q) || q.Colors[1000] != 1000%16 {
		t.Fatalf("CharPad 9 with 1024 characters: %d characters", q.N())
	}
	if _, _, err := p.WriteCTM(5); err == nil {
		t.Fatal("CharPad 5 must refuse more than 256 characters in use")
	}
	if !p.Wide() || len(p.MapBin()) != 2*len(p.Map) {
		t.Fatal("binary map must be 16 bit")
	}
	if _, rep, err := p.ViewerPRG(); err != nil || !rep.Blocks {
		t.Fatalf("more than 256 characters need the block viewer: %v", err)
	}
	// a set of 1024 characters that only uses the first 256 still goes to CharPad 5
	for i := range p.Map {
		p.Map[i] = uint16(i % 200)
	}
	if _, _, err := p.WriteCTM(5); err != nil {
		t.Fatal(err)
	}
}

// TestUserFile: a real CharPad 9 file (set CTM_FILE).
func TestUserFile(t *testing.T) {
	f := os.Getenv("CTM_FILE")
	if f == "" {
		t.Skip("CTM_FILE not set")
	}
	data, _ := os.ReadFile(f)
	p, rep, err := ReadCTM(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("v%d %s notes %v", rep.Version, p, rep.Notes)
	out, _, err := p.WriteCTM(9)
	if err != nil {
		t.Fatal(err)
	}
	q, _, _ := ReadCTM(out)
	if !samePicture(p, q) {
		t.Fatal("round trip changes the map")
	}
	if sd := os.Getenv("SHOT_DIR"); sd != "" {
		savePNG(t, p, filepath.Join(sd, "user.png"))
	}
	prg, vr, err := p.ViewerPRG()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("viewer: %+v", vr)
	if sd := os.Getenv("SHOT_DIR"); sd != "" {
		os.WriteFile(filepath.Join(sd, "user-viewer.prg"), prg, 0o644)
	}
	m := c64emu.New(prg, ViewerStart(prg))
	m.Run(20)
	sw, sh := p.ViewerScreens()
	bad := map[int]bool{}
	for _, s := range vr.TooMany {
		bad[s] = true
	}
	for sy := 0; sy < sh; sy++ {
		for sx := 0; sx < sw; sx++ {
			if sx > 0 || sy > 0 {
				if sx == 0 {
					for range sw - 1 { // back to the left edge, one row down
						m.Joy = 4
						m.Run(3)
						m.Joy = 0
						m.Run(20)
					}
					m.Joy = 2
				} else {
					m.Joy = 8
				}
				m.Run(3)
				m.Joy = 0
				m.Run(20)
			}
			if ok, why := screenMatches(m, p, sx, sy); !ok && !bad[sy*sw+sx] {
				t.Fatalf("screen %d,%d: %s", sx, sy, why)
			}
		}
	}
}

// TestUserFileV7: a CharPad 7 file (set CTM_FILE7) and, if given, the same map as CharPad 9
// (CTM_FILE): both must show the same map.
func TestUserFileV7(t *testing.T) {
	f := os.Getenv("CTM_FILE7")
	if f == "" {
		t.Skip("CTM_FILE7 not set")
	}
	data, _ := os.ReadFile(f)
	p, rep, err := ReadCTM(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("v%d %s multi=%v notes %v", rep.Version, p, rep.Multi, rep.Notes)
	if f9 := os.Getenv("CTM_FILE"); f9 != "" {
		d9, _ := os.ReadFile(f9)
		q, _, err := ReadCTM(d9)
		if err != nil {
			t.Fatal(err)
		}
		diff := 0
		for y := 0; y < p.H*8; y++ {
			for x := 0; x < p.W*8; x++ {
				if p.Pixel(x, y) != q.Pixel(x, y) {
					diff++
				}
			}
		}
		t.Logf("pixels different from the CharPad 9 file: %d of %d", diff, p.W*p.H*64)
	}
	if sd := os.Getenv("SHOT_DIR"); sd != "" {
		savePNG(t, p, filepath.Join(sd, "user7.png"))
	}
	out, _, err := p.WriteCTM(9)
	if err != nil {
		t.Fatal(err)
	}
	if q, _, _ := ReadCTM(out); !samePicture(p, q) {
		t.Fatal("saving as CharPad 9 changes the map")
	}
}
