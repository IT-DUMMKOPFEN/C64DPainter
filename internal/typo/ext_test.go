package typo

import "testing"

func TestBundledFontsAll(t *testing.T) {
	for _, b := range BundledFonts {
		f, err := BundledFont(b, func(r, g, bl uint8) int8 { return 1 })
		if err != nil {
			t.Fatalf("%s: %v", b.Name, err)
		}
		g := f.Glyph('A')
		if g == nil || f.H < 4 {
			t.Fatalf("%s: no A (h %d)", b.Name, f.H)
		}
		set := 0
		for _, v := range g.Pix {
			if v >= 0 {
				set++
			}
		}
		if set < 4 {
			t.Fatalf("%s: A is empty", b.Name)
		}
		if f.Glyph('a') == nil || f.Glyph('0') == nil {
			t.Fatalf("%s: lower case or digits missing", b.Name)
		}
		h := Halve(f).Glyph('A')
		if h == nil || h.W > (g.W+1)/2+1 {
			t.Fatalf("%s: halve %v", b.Name, h)
		}
	}
	if len(BundledFonts) < 40 {
		t.Fatalf("only %d fonts", len(BundledFonts))
	}
	lic := FontLicenses()
	for _, k := range []string{"spleen", "unscii", "tamzen", "cozette", "monocraft"} {
		if lic[k] == "" {
			t.Fatalf("license %s missing (%d)", k, len(lic))
		}
	}
}
