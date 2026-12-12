package app

// --- Ready-made text styles (1.1) -------------------------------------------------
//
// C64 colors: 0 black, 1 white, 2 red, 3 cyan, 4 purple, 5 green, 6 blue,
// 7 yellow, 8 orange, 9 brown, 10 light red, 11 dark grey, 12 grey,
// 13 light green, 14 light blue, 15 light grey.

func solid(c uint8) TextLook {
	l := defaultLook(c, 0)
	l.On = true
	return l
}

func ramp(method int, cols ...uint8) TextLook {
	l := defaultLook(cols[0], cols[len(cols)-1])
	l.On, l.Blend, l.Ramp, l.Method = true, blendRamp, cols, method
	return l
}

func fade(c1, c2 uint8, method int) TextLook {
	l := defaultLook(c1, c2)
	l.On, l.Blend, l.Method = true, blendFade, method
	return l
}

func fadeOut(c uint8, method int) TextLook {
	l := defaultLook(c, 0)
	l.On, l.Blend, l.Method = true, blendFadeOut, method
	return l
}

func baseStyle() TextStyle {
	s := defaultTextStyle(1, 0)
	s.Fill = solid(1)
	return s
}

var builtinTextStyles = func() []NamedStyle {
	var out []NamedStyle
	add := func(name string, f func(s *TextStyle)) {
		s := baseStyle()
		f(&s)
		out = append(out, NamedStyle{name, s})
	}
	add("Plain", func(s *TextStyle) {})
	add("Outline", func(s *TextStyle) {
		s.Out1 = solid(0)
	})
	add("Double outline", func(s *TextStyle) {
		s.Fill = solid(7)
		s.Out1 = solid(2)
		s.Out2, s.Out2Gap = solid(0), 0
	})
	add("Outline with gap", func(s *TextStyle) {
		s.Fill = solid(14)
		s.Out1, s.Out1Gap, s.Out1Width = solid(6), 1, 1
	})
	add("Drop shadow", func(s *TextStyle) {
		s.Fill = solid(7)
		s.Shadow, s.ShDist, s.ShAngle = solid(11), 3, 45
	})
	add("Soft shadow", func(s *TextStyle) {
		s.Out1 = solid(0)
		s.Shadow, s.ShDist, s.ShAngle = solid(11), 4, 45
		s.Shadow.Amount, s.Shadow.Method = 50, 3
	})
	add("Chrome", func(s *TextStyle) {
		s.Fill = ramp(3, 1, 15, 12, 11, 12, 15)
		s.Out1 = solid(0)
		s.Bevel, s.BevelLight, s.BevelDark = true, 1, 11
	})
	add("Gold", func(s *TextStyle) {
		s.Fill = ramp(3, 7, 8, 9, 8, 7)
		s.Out1 = solid(9)
		s.Out2, s.Out2Gap = solid(0), 0
		s.Shadow, s.ShDist = solid(11), 3
	})
	add("Fire", func(s *TextStyle) {
		s.Fill = ramp(5, 7, 8, 2, 9)
		s.Out1 = fade(2, 9, 5)
		s.Out1Width = 2
	})
	add("Ice", func(s *TextStyle) {
		s.Fill = ramp(3, 1, 3, 14, 6)
		s.Inline, s.InGap, s.InWidth = solid(1), 1, 1
		s.Out1 = solid(6)
	})
	add("Neon", func(s *TextStyle) {
		s.Fill = solid(1)
		s.Out1, s.Out1Gap = solid(13), 0
		s.Out2, s.Out2Gap, s.Out2Width = fadeOut(5, 3), 0, 3
	})
	add("Comic", func(s *TextStyle) {
		s.Fill = fade(7, 8, 3)
		s.Out1, s.Out1Width = solid(0), 2
		s.Shadow, s.ShType, s.ShDist, s.ShAngle = solid(2), 1, 4, 45
	})
	add("3D block", func(s *TextStyle) {
		s.Fill = solid(14)
		s.Out1 = solid(0)
		s.Shadow, s.ShType, s.ShDist, s.ShAngle = fade(6, 0, 3), 1, 8, 45
	})
	add("Long shadow", func(s *TextStyle) {
		s.Fill = solid(1)
		s.Shadow, s.ShType, s.ShDist, s.ShAngle = fadeOut(11, 5), 1, 24, 45
	})
	add("Perspective floor", func(s *TextStyle) {
		s.Fill = ramp(3, 1, 15, 12)
		s.Out1 = solid(0)
		s.Shadow, s.ShType, s.ShDist, s.ShSlant = fade(12, 11, 3), 2, 70, 80
	})
	add("Perspective wall", func(s *TextStyle) {
		s.Fill = solid(7)
		s.Out1 = solid(9)
		s.Shadow, s.ShType, s.ShDist, s.ShSlant, s.ShBehind = fade(12, 11, 3), 2, 115, -50, true
	})
	add("Embossed", func(s *TextStyle) {
		s.Fill = solid(12)
		s.Bevel, s.BevelWidth, s.BevelLight, s.BevelDark = true, 1, 1, 11
	})
	add("Inline", func(s *TextStyle) {
		s.Fill = solid(2)
		s.Inline, s.InGap, s.InWidth = solid(7), 1, 1
		s.Out1 = solid(0)
	})
	add("Demo logo", func(s *TextStyle) {
		s.Fill = ramp(3, 1, 15, 14, 4, 6)
		s.FillDir = 1
		s.Inline, s.InWidth = solid(1), 1
		s.BevelDir = 0
		s.Out1 = solid(0)
		s.Out2, s.Out2Gap = solid(11), 0
		s.Shadow, s.ShType, s.ShDist = fade(6, 0, 3), 1, 5
	})
	add("Dithered fade", func(s *TextStyle) {
		s.Fill = fade(1, 6, 4)
		s.Out1 = solid(0)
	})
	return out
}()

// allTextStyles: the built-in styles and the user's own.
func allTextStyles(s *TextSettings) []NamedStyle {
	out := append([]NamedStyle(nil), builtinTextStyles...)
	for _, ns := range s.Styles {
		out = append(out, NamedStyle{Name: ns.Name + " (own)", Style: ns.Style})
	}
	return out
}
