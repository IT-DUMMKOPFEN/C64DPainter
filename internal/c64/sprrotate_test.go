package c64

import "testing"

func TestSpriteRotate(t *testing.T) {
	var s Sprite
	// an arrow pointing up in the middle column
	for y := 2; y < 19; y++ {
		s.Set(12, y, 1)
	}
	r := s.Rotated(90)
	// now a horizontal line through the middle row
	n := 0
	for x := 0; x < 24; x++ {
		if r.Get(x, 10) != 0 {
			n++
		}
	}
	if n < 14 {
		t.Fatalf("90°: horizontal line has %d pixels", n)
	}
	if r.Get(12, 3) != 0 {
		t.Fatal("90°: old line still there")
	}
	// 360° = unchanged
	if s.Rotated(360).Data != s.Data || s.Rotated(0).Data != s.Data {
		t.Fatal("full turn changed the sprite")
	}
	// clockwise vs counter-clockwise are mirror images for a symmetric start
	var d Sprite
	d.Set(12, 3, 1)
	cw, ccw := d.Rotated(90), d.Rotated(-90)
	side := func(r Sprite) int { // -1 left half, 1 right half
		for y := 0; y < SpriteH; y++ {
			for x := 0; x < 24; x++ {
				if r.Get(x, y) != 0 {
					if y < 8 || y > 13 {
						t.Fatalf("pixel at row %d", y)
					}
					if x < 12 {
						return -1
					}
					return 1
				}
			}
		}
		t.Fatal("pixel lost")
		return 0
	}
	if side(cw) != 1 || side(ccw) != -1 {
		t.Fatal("direction: clockwise moves the top to the right")
	}
	// multicolor keeps its colors and stays inside
	var m Sprite
	m.Multi = true
	for x := 2; x < 10; x++ {
		m.Set(x, 10, 3)
	}
	mr := m.Rotated(90)
	c3 := 0
	for y := 0; y < SpriteH; y++ {
		for x := 0; x < 12; x++ {
			if v := mr.Get(x, y); v == 3 {
				c3++
			} else if v != 0 {
				t.Fatal("new color appeared")
			}
		}
	}
	if c3 < 8 {
		t.Fatalf("multicolor rotation lost the line: %d", c3)
	}
}
