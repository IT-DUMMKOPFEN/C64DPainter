// Package fli is a Go port of FlipperJ by nanzee73 (https://github.com/nanzee73/FlipperJ) and the parts of
// C64GfxLib (https://github.com/nanzee73/C64GfxLib) it uses: it converts pictures into the C64 modes FLI, AFLI,
// IFLI, NUFLI, MUFLI and MUIFLI and writes runnable programs, ACME source, raw data and editor files.
//
// Required Notice: Copyright (c) 2026 nanzee73 (https://github.com/nanzee73/FlipperJ)
// Required Notice: Copyright (c) 2026 nanzee73 (https://github.com/nanzee73/C64GfxLib)
//
// FlipperJ and C64GfxLib are licensed under the PolyForm Noncommercial License 1.0.0
// (https://polyformproject.org/licenses/noncommercial/1.0.0); this port may be used for noncommercial purposes
// only. See licenses/FlipperJ-LICENSE.txt.
package fli

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Palette: 16 RGB values (0xRRGGBB) in VIC-II order.
type Palette struct {
	Name string
	RGB  [16]int
}

func (p *Palette) R(i int) int { return (p.RGB[i&15] >> 16) & 0xFF }
func (p *Palette) G(i int) int { return (p.RGB[i&15] >> 8) & 0xFF }
func (p *Palette) B(i int) int { return p.RGB[i&15] & 0xFF }

// Built-in palettes (the VICE ones match the .vpl files shipped with VICE).
var (
	Pepto          = &Palette{"Pepto (PAL)", [16]int{0x000000, 0xFFFFFF, 0x68372B, 0x70A4B2, 0x6F3D86, 0x588D43, 0x352879, 0xB8C76F, 0x6F4F25, 0x433900, 0x9A6759, 0x444444, 0x6C6C6C, 0x9AD284, 0x6C5EB5, 0x959595}}
	Colodore       = &Palette{"Colodore", [16]int{0x000000, 0xFFFFFF, 0x813338, 0x75CEC8, 0x8E3C97, 0x56AC4D, 0x2E2C9B, 0xEDF171, 0x8E5029, 0x553800, 0xC46C71, 0x4A4A4A, 0x7B7B7B, 0xA9FF9F, 0x706DEB, 0xB2B2B2}}
	DeeKay         = &Palette{"DeeKay", [16]int{0x000000, 0xFFFFFF, 0x882000, 0x68D0A8, 0xA838A0, 0x50B818, 0x181090, 0xF0E858, 0xA04800, 0x472B1B, 0xC87870, 0x484848, 0x808080, 0x98FF98, 0x5090D0, 0xB8B8B8}}
	PaletteOffence = &Palette{"PALette (PAL/Offence)", [16]int{0x000000, 0xD5D5D5, 0x72352C, 0x659FA6, 0x733A91, 0x568D35, 0x2E237D, 0xAEB75E, 0x774F1E, 0x4B3C00, 0x9C635A, 0x474747, 0x6B6B6B, 0x8FC271, 0x675DB6, 0x8F8F8F}}
	Community      = &Palette{"Community Colors", [16]int{0x000000, 0xFFFFFF, 0xAF2A29, 0x62D8CC, 0xB03FB6, 0x4AC64A, 0x3739C4, 0xE4ED4E, 0xB6591C, 0x683808, 0xEA746C, 0x4D4D4D, 0x848484, 0xA6FA9E, 0x707CE6, 0xB6B6B5}}
	Ptoing         = &Palette{"Ptoing", [16]int{0x000000, 0xFFFFFF, 0x8C3E34, 0x7ABFC7, 0x8D47B3, 0x68A941, 0x3E31A2, 0xD0DC71, 0x905F25, 0x574200, 0xBB776D, 0x545454, 0x808080, 0xACEA88, 0x7C70DA, 0xABABAB}}
	C64HQ          = &Palette{"C64HQ", [16]int{0x0A0A0A, 0xFFF8FF, 0x851F02, 0x65CDA8, 0xA73B9F, 0x4DAB19, 0x1A0C92, 0xEBE353, 0xA94B02, 0x441E00, 0xD28074, 0x464646, 0x8B8B8B, 0x8EF68E, 0x4D91D1, 0xBABABA}}
	CCS64          = &Palette{"CCS64", [16]int{0x101010, 0xFFFFFF, 0xE04040, 0x60FFFF, 0xE060E0, 0x40E040, 0x4040E0, 0xFFFF40, 0xE0A040, 0x9C7448, 0xFFA0A0, 0x545454, 0x888888, 0xA0FFA0, 0xA0A0FF, 0xC0C0C0}}
	C64S           = &Palette{"C64S", [16]int{0x000000, 0xFCFCFC, 0xA80000, 0x54FCFC, 0xA800A8, 0x00A800, 0x0000A8, 0xFCFC00, 0xA85400, 0x802C00, 0xFC5454, 0x545454, 0x808080, 0x54FC54, 0x5454FC, 0xA8A8A8}}
	ViceOld        = &Palette{"VICE (old default)", [16]int{0x000000, 0xFDFEFC, 0xBE1A24, 0x30E6C6, 0xB41AE2, 0x1FD21E, 0x211BAE, 0xDFF60A, 0xB84104, 0x6A3304, 0xFE4A57, 0x424540, 0x70746F, 0x59FE59, 0x5F53FE, 0xA4A7A2}}
)

// BuiltIns: all built-in palettes in display order.
func BuiltIns() []*Palette {
	return []*Palette{Pepto, Colodore, DeeKay, PaletteOffence, Community, Ptoing, C64HQ, CCS64, C64S, ViceOld}
}

// PaletteByName finds a built-in palette by its short command line name (pepto, colodore, …) or full name.
func PaletteByName(n string) *Palette {
	short := map[string]*Palette{"pepto": Pepto, "colodore": Colodore, "deekay": DeeKay, "palette": PaletteOffence,
		"community": Community, "ptoing": Ptoing, "c64hq": C64HQ, "ccs64": CCS64, "c64s": C64S, "vice": ViceOld}
	if p, ok := short[strings.ToLower(n)]; ok {
		return p
	}
	for _, p := range BuiltIns() {
		if p.Name == n {
			return p
		}
	}
	return nil
}

var (
	reHexStart = regexp.MustCompile(`^#[0-9a-fA-F]{6}\b`)
	reHexLine  = regexp.MustCompile(`^#?[0-9a-fA-F]{6}\b`)
	reDec      = regexp.MustCompile(`^\d+$`)
	reHex12    = regexp.MustCompile(`^[0-9a-fA-F]{1,2}$`)
)

// ParsePalette reads VICE (.vpl, "RR GG BB" per line), GIMP (.gpl, decimal "R G B name") and plain hex lists
// (#RRGGBB or RRGGBB per line).
func ParsePalette(fileName string, data []byte) (*Palette, error) {
	var lines []string
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	gpl := strings.HasSuffix(strings.ToLower(fileName), ".gpl") ||
		(len(lines) > 0 && strings.HasPrefix(strings.TrimSpace(lines[0]), "GIMP Palette"))
	var colors []int
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") && !reHexStart.MatchString(line) {
			continue
		}
		p := strings.Fields(line)
		switch {
		case gpl:
			if len(p) >= 3 && reDec.MatchString(p[0]) && reDec.MatchString(p[1]) && reDec.MatchString(p[2]) {
				r, _ := strconv.Atoi(p[0])
				g, _ := strconv.Atoi(p[1])
				b, _ := strconv.Atoi(p[2])
				colors = append(colors, r<<16|g<<8|b)
			}
		case reHexLine.MatchString(line):
			v, _ := strconv.ParseInt(strings.ReplaceAll(line, "#", "")[:6], 16, 32)
			colors = append(colors, int(v))
		default:
			if len(p) >= 3 && reHex12.MatchString(p[0]) && reHex12.MatchString(p[1]) && reHex12.MatchString(p[2]) {
				r, _ := strconv.ParseInt(p[0], 16, 32)
				g, _ := strconv.ParseInt(p[1], 16, 32)
				b, _ := strconv.ParseInt(p[2], 16, 32)
				colors = append(colors, int(r<<16|g<<8|b))
			}
		}
		if len(colors) == 16 {
			break
		}
	}
	if len(colors) < 16 {
		return nil, fmt.Errorf("file contains only %d colours, 16 are required", len(colors))
	}
	p := &Palette{Name: strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))}
	copy(p.RGB[:], colors)
	return p, nil
}

// LoadPalette reads a palette file.
func LoadPalette(path string) (*Palette, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParsePalette(path, b)
}

// VPL: the palette in VICE .vpl format.
func (p *Palette) VPL() []byte {
	var sb strings.Builder
	sb.WriteString("# VICE Palette file\n# Name: " + p.Name + "\n")
	for i := 0; i < 16; i++ {
		fmt.Fprintf(&sb, "%02X %02X %02X 0\n", p.R(i), p.G(i), p.B(i))
	}
	return []byte(sb.String())
}

var errFormat = errors.New("no readable C64 picture")
