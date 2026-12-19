package charmap

import (
	"fmt"
	"strings"
)

// Exports for own programs: raw binary data and an ACME source with everything.

// CharsetBin: the used characters, 8 bytes each.
func (p *Project) CharsetBin() []byte {
	var out []byte
	for i := 0; i < p.UsedChars(); i++ {
		out = append(out, p.Chars[i][:]...)
	}
	return out
}

// ColorsBin: the colour of each used character (for the colour RAM).
func (p *Project) ColorsBin() []byte {
	out := make([]byte, p.UsedChars())
	for i := range out {
		out[i] = p.Colors[i] & 15
	}
	return out
}

// chars16: character numbers as bytes, or as 16 bit little endian with more than 256 characters.
func (p *Project) chars16(cs []uint16) []byte {
	var out []byte
	wide := p.Wide()
	for _, c := range cs {
		if wide {
			out = append(out, byte(c), byte(c>>8))
		} else {
			out = append(out, byte(c))
		}
	}
	return out
}

// MapBin: the map as characters, row by row (16 bit each with more than 256 characters).
func (p *Project) MapBin() []byte { return p.chars16(p.Map) }

// TilesBin: the blocks (as for CharPad: own blocks first, then the ones made from the map),
// TileW × TileH characters each, and the map of block numbers (one byte each, two bytes
// little endian when there are more than 256 blocks).
func (p *Project) TilesBin() (tiles, tileMap []byte, mw, mh int) {
	ts, mv, mw, mh, _ := p.CutTiles()
	for _, t := range ts {
		tiles = append(tiles, p.chars16(t)...)
	}
	for _, v := range mv {
		if len(ts) > 256 {
			tileMap = append(tileMap, byte(v), byte(v>>8))
		} else {
			tileMap = append(tileMap, byte(v))
		}
	}
	return
}

func hexLines(sb *strings.Builder, b []byte, per int) {
	for i := 0; i < len(b); i += per {
		var parts []string
		for _, v := range b[i:min(i+per, len(b))] {
			parts = append(parts, fmt.Sprintf("$%02x", v))
		}
		sb.WriteString("        !byte " + strings.Join(parts, ",") + "\n")
	}
}

// ASM: an ACME source with the character set, the colours, the blocks and both maps.
func (p *Project) ASM(name string) string {
	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	tiles, tileMap, mw, mh := p.TilesBin()
	cw := 1
	if p.Wide() {
		cw = 2
	}
	nt := len(tiles) / max(1, p.TileW*p.TileH*cw)
	w("; %s – made with the map editor of C64 DPainter", name)
	w("; hires characters, one colour per character")
	w("")
	w("MAP_WIDTH    = %d        ; characters", p.W)
	w("MAP_HEIGHT   = %d", p.H)
	w("CHAR_COUNT   = %d", p.UsedChars())
	w("TILE_WIDTH   = %d", p.TileW)
	w("TILE_HEIGHT  = %d", p.TileH)
	w("TILE_COUNT   = %d", nt)
	w("TMAP_WIDTH   = %d        ; blocks", mw)
	w("TMAP_HEIGHT  = %d", mh)
	if nt > 256 {
		w("; more than 256 blocks: tilemap holds 16 bit numbers (low, high)")
	}
	if p.Wide() {
		w("; more than 256 characters: tiles and charmap hold 16 bit numbers (low, high);")
		w("; one C64 screen can show 256 of them at a time")
	}
	w("BACKGROUND   = %d        ; $d021", p.BG)
	w("BORDER       = %d        ; $d020", p.Border)
	if p.Multi {
		w("MULTICOLOR   = 1         ; $d016 bit 4; characters with colour 8..15 are multicolour")
		w("MC1          = %d        ; $d022", p.MC1)
		w("MC2          = %d        ; $d023", p.MC2)
	} else {
		w("MULTICOLOR   = 0")
	}
	w("")
	w("; the character set (put it at a 2 KB boundary for the VIC)")
	w("charset")
	hexLines(&sb, p.CharsetBin(), 8)
	w("")
	w("; the colour of each character (colour RAM)")
	w("charcolors")
	hexLines(&sb, p.ColorsBin(), 16)
	w("")
	w("; the blocks: TILE_WIDTH × TILE_HEIGHT characters each, row by row")
	w("tiles")
	hexLines(&sb, tiles, min(16, p.TileW*p.TileH*cw))
	w("")
	w("; the map as blocks: TMAP_WIDTH × TMAP_HEIGHT block numbers")
	w("tilemap")
	hexLines(&sb, tileMap, min(32, max(1, mw)))
	w("")
	w("; the map as characters: MAP_WIDTH × MAP_HEIGHT")
	w("charmap")
	hexLines(&sb, p.MapBin(), min(40, p.W)*cw)
	w("")
	w("; the 8 flags of each block (CharPad: tags)")
	w("tileflags")
	flags := make([]byte, nt)
	for k := range flags {
		flags[k] = p.TileFlag(k)
	}
	hexLines(&sb, flags, 16)
	for k := 0; k < nt; k++ {
		if n := p.TileName(k); n != "" {
			w("; block %d: %s", k, n)
		}
	}
	if p.HasEvents() {
		w("")
		w("; the event layer: MAP_WIDTH × MAP_HEIGHT bytes, 0 = none")
		w("events")
		hexLines(&sb, p.EventsBin(), min(40, p.W))
	}
	if len(p.Anims) > 0 {
		w("")
		w("; animated characters: base character (16 bit), number of frames, frames (1/50 s) per step;")
		w("; the character base shows the pixels of base, base+1, … one after the other")
		w("ANIM_COUNT   = %d", len(p.Anims))
		w("anims")
		for _, a := range p.Anims {
			w("        !byte $%02x,$%02x,%d,%d", a.Base&255, a.Base>>8, a.Count, a.Speed)
		}
	}
	return sb.String()
}
