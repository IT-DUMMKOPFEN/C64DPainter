package charmap

// Tools for the pixels of one character (hires: 8 × 8 pixels; multicolour: 4 × 8 pairs).

// FramePixel: the colour of pixel (x, y) of character f shown in the colour of character c
// (an animated character shows the pixels of its frames in its own colour).
func (p *Project) FramePixel(c, f uint16, x, y int) byte {
	if int(c) >= len(p.Chars) || int(f) >= len(p.Chars) {
		return p.BG & 15
	}
	b, col := p.Chars[f][y], p.Colors[c]&15
	if p.Multi && col >= 8 {
		switch (b >> (6 - uint(x&6))) & 3 {
		case 0:
			return p.BG & 15
		case 1:
			return p.MC1 & 15
		case 2:
			return p.MC2 & 15
		}
		return col & 7
	}
	if b&(0x80>>uint(x)) != 0 {
		return col
	}
	return p.BG & 15
}

// IsMC: character c is shown in multicolour.
func (p *Project) IsMC(c uint16) bool {
	return p.Multi && int(c) < len(p.Colors) && p.Colors[c]&8 != 0
}

// SetPen sets pixel (x, y) of character c: hires pen 0/1, multicolour pen 0..3 for the pair.
func (p *Project) SetPen(c uint16, x, y, pen int) bool {
	if int(c) >= len(p.Chars) || x < 0 || y < 0 || x > 7 || y > 7 {
		return false
	}
	old := p.Chars[c][y]
	b := old
	if p.IsMC(c) {
		s := uint(6 - x&6)
		b = b&^(3<<s) | byte(pen&3)<<s
	} else if pen != 0 {
		b |= 0x80 >> uint(x)
	} else {
		b &^= 0x80 >> uint(x)
	}
	p.Chars[c][y] = b
	return b != old
}

// Pen: the pen of pixel (x, y) of character c (hires 0/1, multicolour 0..3).
func (p *Project) Pen(c uint16, x, y int) int {
	if int(c) >= len(p.Chars) {
		return 0
	}
	b := p.Chars[c][y&7]
	if p.IsMC(c) {
		return int(b>>(6-uint(x&6))) & 3
	}
	return int(b>>(7-uint(x&7))) & 1
}

// FlipH mirrors the character left to right (multicolour: the pixel pairs).
func FlipH(ch *[8]byte, mc bool) {
	for y := range ch {
		b, r := ch[y], byte(0)
		if mc {
			for i := 0; i < 4; i++ {
				r = r<<2 | (b>>(2*uint(i)))&3
			}
		} else {
			for i := 0; i < 8; i++ {
				r = r<<1 | (b>>uint(i))&1
			}
		}
		ch[y] = r
	}
}

// FlipV mirrors the character top to bottom.
func FlipV(ch *[8]byte) {
	for y := 0; y < 4; y++ {
		ch[y], ch[7-y] = ch[7-y], ch[y]
	}
}

// Rotate turns a hires character by 90° clockwise.
func Rotate(ch *[8]byte) {
	var r [8]byte
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if ch[7-x]&(0x80>>uint(y)) != 0 {
				r[y] |= 0x80 >> uint(x)
			}
		}
	}
	*ch = r
}

// Shift moves the pixels by one pixel (multicolour: one pair) with wrap-around.
func Shift(ch *[8]byte, dx, dy int, mc bool) {
	n := uint(1)
	if mc {
		n = 2
	}
	for y := range ch {
		b := ch[y]
		switch {
		case dx > 0:
			b = b>>n | b<<(8-n)
		case dx < 0:
			b = b<<n | b>>(8-n)
		}
		ch[y] = b
	}
	switch {
	case dy > 0:
		l := ch[7]
		copy(ch[1:], ch[:7])
		ch[0] = l
	case dy < 0:
		f := ch[0]
		copy(ch[:7], ch[1:])
		ch[7] = f
	}
}

// Invert swaps set and empty pixels (multicolour: pens 0 ↔ 3 and 1 ↔ 2).
func Invert(ch *[8]byte) {
	for y := range ch {
		ch[y] = ^ch[y]
	}
}

// SetAnim makes characters base .. base+count-1 an animation (count 1 removes it); other
// animations that overlap these characters are removed.
func (p *Project) SetAnim(base uint16, count, speed int) {
	count = clamp(count, 1, p.N()-int(base))
	var keep []Anim
	for _, a := range p.Anims {
		if int(a.Base)+a.Count <= int(base) || int(a.Base) >= int(base)+count {
			keep = append(keep, a)
		}
	}
	if count > 1 {
		keep = append(keep, Anim{Base: base, Count: count, Speed: clamp(speed, 1, 255)})
	}
	p.Anims = keep
}
