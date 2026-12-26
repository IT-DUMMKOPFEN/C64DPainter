package c64

import (
	"os"
	"testing"
)

func TestImportSpritemateAndSpritePad(t *testing.T) {
	for _, tc := range []struct {
		name string
		n    int
	}{{"sprites_cockpit", 22}, {"sprites_strecke", 39}} {
		load := func(ext string) *SpriteBank {
			p := "testdata/" + tc.name + ext
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			b, err := ImportSpriteFile(p, data)
			if err != nil {
				t.Fatalf("%s: %v", p, err)
			}
			return b
		}
		spm, spd := load(".spm"), load(".spd")
		if len(spm.Sprites) != tc.n || len(spd.Sprites) != tc.n {
			t.Fatalf("%s: %d / %d sprites, want %d", tc.name, len(spm.Sprites), len(spd.Sprites), tc.n)
		}
		if spm.BG != spd.BG || spm.MC1 != spd.MC1 || spm.MC2 != spd.MC2 {
			t.Errorf("%s colors: spm %d,%d,%d spd %d,%d,%d", tc.name, spm.BG, spm.MC1, spm.MC2, spd.BG, spd.MC1, spd.MC2)
		}
		for i := range spm.Sprites {
			a, b := spm.Sprites[i], spd.Sprites[i]
			if a.Data != b.Data || a.Multi != b.Multi || a.Color != b.Color {
				t.Errorf("%s sprite %d differs: spm multi=%v col=%d, spd multi=%v col=%d", tc.name, i, a.Multi, a.Color, b.Multi, b.Color)
			}
		}
	}
}

// SpritePad 2.x (format version 5) must give the same sprites as SpritePad 1.x.
func TestImportSpritePad2(t *testing.T) {
	load := func(p string) *SpriteBank {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		b, err := ImportSpriteFile(p, data)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		return b
	}
	v2, v1 := load("testdata/sprites_strecke_sp2.spd"), load("testdata/sprites_strecke.spd")
	if len(v2.Sprites) != 39 || v2.BG != 4 || v2.MC1 != 0 || v2.MC2 != 15 {
		t.Fatalf("%d sprites, colors %d %d %d", len(v2.Sprites), v2.BG, v2.MC1, v2.MC2)
	}
	edited := map[int]bool{0: true, 1: true, 2: true, 3: true, 5: true, 6: true, 18: true, 19: true, 22: true, 32: true, 33: true, 38: true} // pixels changed in the newer file
	for i := range v1.Sprites {
		a, b := v1.Sprites[i], v2.Sprites[i]
		if a.Multi != b.Multi || a.Color != b.Color || (a.Data != b.Data && !edited[i]) {
			t.Errorf("sprite %d differs", i)
		}
	}
}

func TestImportSpriteFileErrors(t *testing.T) {
	if _, err := ImportSpriteFile("x.spm", []byte(`{"foo":1}`)); err == nil {
		t.Error("want an error for JSON without sprites")
	}
	if _, err := ImportSpriteFile("x.spd", []byte("SPD")); err == nil {
		t.Error("want an error for a short file")
	}
}
