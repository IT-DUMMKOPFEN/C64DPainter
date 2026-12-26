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

func TestImportSpriteFileErrors(t *testing.T) {
	if _, err := ImportSpriteFile("x.spm", []byte(`{"foo":1}`)); err == nil {
		t.Error("want an error for JSON without sprites")
	}
	if _, err := ImportSpriteFile("x.spd", []byte("SPD")); err == nil {
		t.Error("want an error for a short file")
	}
}
