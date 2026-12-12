package c64

import "testing"

func TestAnimationPRG(t *testing.T) {
	mk := func(seed byte) AnimFrame {
		f := AnimFrame{Bitmap: make([]byte, 8000), Screen: make([]byte, 1000), Color: make([]byte, 1000)}
		for i := 0; i < 40; i++ {
			f.Bitmap[(int(seed)*40+i)*8] = 0xFF
			f.Screen[int(seed)*40+i] = seed
		}
		return f
	}
	frames := []AnimFrame{mk(0), mk(1), mk(2)}
	prg, src, err := AnimationPRG(frames, false, 0, 6, 5)
	if err != nil {
		t.Fatal(err)
	}
	if prg[0] != 0x01 || prg[1] != 0x08 || len(prg) < 0x4800-0x0801 {
		t.Fatalf("prg %d bytes", len(prg))
	}
	// replay the stream on frame 1 and compare with frame 2, 3 and back to 1
	at := func(addr int) byte { return prg[2+addr-0x0801] }
	mem := mk(0)
	p := animStream
	for f := 1; f <= len(frames); f++ {
		for {
			lo, hi := at(p), at(p+1)
			if hi == 0 {
				p += 2
				if lo == 1 && f != len(frames) {
					t.Fatal("loop too early")
				}
				break
			}
			bm := int(lo) | int(hi)<<8
			cell := int(at(p+2)) | int(at(p+3))<<8
			for k := 0; k < 8; k++ {
				mem.Bitmap[bm-0x2000+k] = at(p + 4 + k)
			}
			mem.Screen[cell] = at(p + 12)
			mem.Color[cell] = at(p + 13)
			p += 14
		}
		want := frames[f%len(frames)]
		for i := range want.Bitmap {
			if mem.Bitmap[i] != want.Bitmap[i] {
				t.Fatalf("frame %d: bitmap %d", f, i)
			}
		}
		for i := range want.Screen {
			if mem.Screen[i] != want.Screen[i] {
				t.Fatalf("frame %d: screen %d", f, i)
			}
		}
	}
	if len(src) < 1000 {
		t.Fatal("source")
	}
	// too large
	big := []AnimFrame{}
	for i := 0; i < 8; i++ {
		f := mk(0)
		for k := range f.Bitmap {
			f.Bitmap[k] = byte(i*7 + k)
		}
		big = append(big, f)
	}
	if _, _, err := AnimationPRG(big, false, 0, 0, 1); err == nil {
		t.Fatal("no size error")
	}
}
