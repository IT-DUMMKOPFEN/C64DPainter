package typo

import (
	"bytes"
	"embed"
	"image"
	_ "image/png"

	"strings"
)

// The bundled pixel fonts. All are under the SIL Open Font License 1.1
// (see the .OFL.txt next to every font); they come from Google Fonts.
//
//go:embed fonts/*.ttf fonts/*.txt fonts/ext/*
var fontFiles embed.FS

// Bundled describes a bundled TrueType pixel font and the size at which its
// pixels are crisp.
type Bundled struct {
	Name  string
	File  string
	Px    float64 // native pixel size (the size multiples are crisp too)
	Note  string
	Kind  string // "" TrueType in fonts/, "ttf", "bdf", "hex", "sheet" in fonts/ext/
	Sheet SheetSpec
}

// BundledFonts lists the bundled fonts.
var BundledFonts = []Bundled{
	{"Press Start 2P", "PressStart2P-Regular", 8, "arcade, 8 × 8", "", SheetSpec{}},
	{"Silkscreen", "Silkscreen-Regular", 8, "small caps, 5 rows", "", SheetSpec{}},
	{"Silkscreen Bold", "Silkscreen-Bold", 8, "bold small caps", "", SheetSpec{}},
	{"Tiny5", "Tiny5", 8, "tiny, 5 rows", "", SheetSpec{}},
	{"Micro 5", "Micro5-Regular", 11, "very small", "", SheetSpec{}},
	{"Bytesized", "Bytesized-Regular", 8, "tiny 3 × 4", "", SheetSpec{}},
	{"Bitcount Grid", "BitcountGridSingle", 10, "grid of dots", "", SheetSpec{}},
	{"Coral Pixels", "CoralPixels-Regular", 13, "rounded", "", SheetSpec{}},
	{"VT323", "VT323-Regular", 16, "terminal", "", SheetSpec{}},
	{"Jersey 10", "Jersey10-Regular", 18.5, "sports, small", "", SheetSpec{}},
	{"Jersey 15", "Jersey15-Regular", 27, "sports", "", SheetSpec{}},
	{"Jersey 20", "Jersey20-Regular", 34, "sports, large", "", SheetSpec{}},
	{"Jersey 25", "Jersey25-Regular", 41, "sports, huge", "", SheetSpec{}},
	{"Handjet", "Handjet", 17, "condensed", "", SheetSpec{}},
	{"Jacquarda Bastarda 9", "JacquardaBastarda9-Regular", 13, "blackletter", "", SheetSpec{}},
	{"Jacquard 12", "Jacquard12-Regular", 21, "blackletter, large", "", SheetSpec{}},
	{"Jacquard 24", "Jacquard24-Regular", 43, "blackletter, huge", "", SheetSpec{}},
	// more free fonts (BDF, unscii, TrueType, CC0 sheets), see fonts/ext/*.LICENSE.txt
	{"unscii 8", "unscii-8.hex.gz", 0, "8 × 8, public domain", "hex", SheetSpec{}},
	{"unscii 8 alt", "unscii-8-alt.hex.gz", 0, "8 × 8", "hex", SheetSpec{}},
	{"unscii 8 thin", "unscii-8-thin.hex.gz", 0, "8 × 8, thin", "hex", SheetSpec{}},
	{"unscii 8 fantasy", "unscii-8-fantasy.hex.gz", 0, "8 × 8, fantasy", "hex", SheetSpec{}},
	{"unscii 8 MCR", "unscii-8-mcr.hex.gz", 0, "8 × 8, arcade", "hex", SheetSpec{}},
	{"unscii 8 tall", "unscii-8-tall.hex.gz", 0, "8 × 16", "hex", SheetSpec{}},
	{"unscii 16", "unscii-16.hex.gz", 0, "8 × 16", "hex", SheetSpec{}},
	{"Spleen 5×8", "spleen-5x8.bdf.gz", 0, "BSD", "bdf", SheetSpec{}},
	{"Spleen 6×12", "spleen-6x12.bdf.gz", 0, "BSD", "bdf", SheetSpec{}},
	{"Spleen 8×16", "spleen-8x16.bdf.gz", 0, "BSD", "bdf", SheetSpec{}},
	{"Spleen 12×24", "spleen-12x24.bdf.gz", 0, "BSD", "bdf", SheetSpec{}},
	{"Spleen 16×32", "spleen-16x32.bdf.gz", 0, "BSD, large", "bdf", SheetSpec{}},
	{"Tamzen 5×9", "Tamzen5x9r.bdf.gz", 0, "small", "bdf", SheetSpec{}},
	{"Tamzen 6×12", "Tamzen6x12r.bdf.gz", 0, "", "bdf", SheetSpec{}},
	{"Tamzen 8×16", "Tamzen8x16r.bdf.gz", 0, "", "bdf", SheetSpec{}},
	{"Tamzen 8×16 bold", "Tamzen8x16b.bdf.gz", 0, "bold", "bdf", SheetSpec{}},
	{"Tamzen 10×20 bold", "Tamzen10x20b.bdf.gz", 0, "bold, large", "bdf", SheetSpec{}},
	{"Cozette", "cozette.bdf.gz", 0, "6 × 13", "bdf", SheetSpec{}},
	{"Gohufont 11", "gohufont-11.bdf.gz", 0, "6 × 11", "bdf", SheetSpec{}},
	{"Gohufont 14", "gohufont-14.bdf.gz", 0, "8 × 14", "bdf", SheetSpec{}},
	{"Creep2", "creep2-11.bdf.gz", 0, "5 × 11", "bdf", SheetSpec{}},
	{"Scientifica", "scientifica-11.bdf.gz", 0, "5 × 11", "bdf", SheetSpec{}},
	{"Micro", "micro.bdf.gz", 0, "4 × 5, tiny", "bdf", SheetSpec{}},
	{"Matrix Sans Screen", "MatrixSansScreen-Regular.ttf.gz", 15, "dot matrix", "ttf", SheetSpec{}},
	{"Proggy Clean", "ProggyClean.ttf.gz", 13, "programmer", "ttf", SheetSpec{}},
	{"Monocraft", "Monocraft.ttf.gz", 12, "block game style", "ttf", SheetSpec{}},
	{"Intrepid", "intrepid.png", 0, "8 × 8, CC0", "sheet", SheetSpec{CellW: 8, CellH: 8, Order: SheetOrders[0].Chars, Proportional: true}},
	{"Pixel Font 7×9", "pixelfont79.png", 0, "CC0", "sheet", SheetSpec{CellW: 7, CellH: 9, Order: SheetOrders[0].Chars, Proportional: true}},
	{"Terminal 12×16", "terminal16x12.png", 0, "CC0", "sheet", SheetSpec{CellW: 12, CellH: 16, Order: SheetOrders[0].Chars, Proportional: true}},
}

// BundledFont loads a bundled font. toC64 maps colors of sheets.
func BundledFont(b Bundled, toC64 func(r, g, bl uint8) int8) (*Font, error) {
	var f *Font
	switch b.Kind {
	case "":
		t, err := BundledTTF(b.File)
		if err != nil {
			return nil, err
		}
		f = t.Font(b.Px)
	default:
		data, err := fontFiles.ReadFile("fonts/ext/" + b.File)
		if err != nil {
			return nil, err
		}
		switch b.Kind {
		case "ttf":
			t, err := ParseTTF(gunzip(data))
			if err != nil {
				return nil, err
			}
			f = t.Font(b.Px)
		case "bdf":
			f, err = ParseBDF(b.Name, data)
		case "hex":
			f, err = ParseHex(b.Name, data)
		case "sheet":
			img, _, err2 := image.Decode(bytes.NewReader(data))
			if err2 != nil {
				return nil, err2
			}
			f = SheetFont(b.Name, img, b.Sheet, toC64)
		}
		if err != nil {
			return nil, err
		}
	}
	f.Name = b.Name
	return f, nil
}

var parsed = map[string]*TTF{}

// BundledTTF returns the parsed font file.
func BundledTTF(file string) (*TTF, error) {
	if t, ok := parsed[file]; ok {
		return t, nil
	}
	b, err := fontFiles.ReadFile("fonts/" + file + ".ttf")
	if err != nil {
		return nil, err
	}
	t, err := ParseTTF(b)
	if err != nil {
		return nil, err
	}
	parsed[file] = t
	return t, nil
}

// FontLicenses returns the license texts of the bundled fonts.
func FontLicenses() map[string]string {
	out := map[string]string{}
	for _, dir := range []string{"fonts", "fonts/ext"} {
		ents, _ := fontFiles.ReadDir(dir)
		for _, e := range ents {
			n := e.Name()
			if strings.HasSuffix(n, ".txt") {
				b, _ := fontFiles.ReadFile(dir + "/" + n)
				k := strings.TrimSuffix(n, ".txt")
				k = strings.TrimSuffix(strings.TrimSuffix(k, ".OFL"), ".LICENSE")
				out[k] = string(b)
			}
		}
	}
	return out
}
