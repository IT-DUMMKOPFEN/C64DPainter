package c64

import "math"

// Rotated returns the sprite turned by deg degrees around its middle
// (positive = clockwise, as seen on the screen). The rotation works in screen
// space: multicolor pixels are twice as wide, and the expand flags count too,
// so the shape is not distorted. Every new pixel takes the strongest color that
// covers at least a third of it (3 × 3 samples); what leaves the 24 × 21 area is cut off.
func (s *Sprite) Rotated(deg float64) Sprite {
	out := *s
	out.Data = [SpriteBytes]byte{}
	w := s.PixelW()
	pw, ph := 1.0, 1.0
	if s.Multi {
		pw = 2
	}
	if s.ExpandX {
		pw *= 2
	}
	if s.ExpandY {
		ph = 2
	}
	cx, cy := float64(w)*pw/2, float64(SpriteH)*ph/2
	rad := deg * math.Pi / 180
	cs, sn := math.Cos(rad), math.Sin(rad)
	// exact quarter turns without rounding noise
	for _, q := range []struct{ c, s float64 }{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
		if math.Abs(cs-q.c) < 1e-9 && math.Abs(sn-q.s) < 1e-9 {
			cs, sn = q.c, q.s
		}
	}
	for y := 0; y < SpriteH; y++ {
		for x := 0; x < w; x++ {
			var votes [4]int
			for sy := 0; sy < 3; sy++ {
				for sx := 0; sx < 3; sx++ {
					dx := (float64(x)+(float64(sx)+0.5)/3)*pw - cx
					dy := (float64(y)+(float64(sy)+0.5)/3)*ph - cy
					// back to the source: turn by -deg
					ox := cs*dx + sn*dy + cx
					oy := -sn*dx + cs*dy + cy
					px, py := int(math.Floor(ox/pw)), int(math.Floor(oy/ph))
					votes[s.Get(px, py)]++
				}
			}
			// the strongest color wins when it covers a third of the pixel,
			// so thin lines and single dots survive the turn
			best := 0
			for v := 1; v < 4; v++ {
				if votes[v] >= 3 && (best == 0 || votes[v] > votes[best]) {
					best = v
				}
			}
			out.Set(x, y, best)
		}
	}
	return out
}
