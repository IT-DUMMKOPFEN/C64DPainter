package c64

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// --- sprite files from other programs ------------------------------------------------
//
// ImportSpriteFile reads sprites in these formats:
//
//   - C64 DPainter (.c64sprites, JSON)
//   - Spritemate (.spm, JSON: one value 0–3 per pixel, 24 per row)
//   - SpritePad 1.x (.spd: "SPD", version, sprites-1, animations-1, background,
//     multicolor 1, multicolor 2, then 64 bytes per sprite)
//   - SpritePad 2.x (.spd format version 5: 20 byte header with the sprite count
//     as a word at 5 and the colours at 13–15, then 64 bytes per sprite)
//   - old SpritePad / headerless (.spr, .spd: multicolor 1 and 2 … ) – 3 colour bytes, then 64 bytes per sprite
//   - raw data (.bin, .raw, .prg): 64 bytes per sprite, the 64th byte holds the
//     multicolor flag (bit 7) and the sprite color (bits 0–3)

// SpriteFilePatterns lists the file patterns ImportSpriteFile reads.
const SpriteFilePatterns = "*.c64sprites;*.spm;*.spd;*.spr;*.bin;*.raw;*.prg"

// ImportSpriteFile reads a sprite file. The result is a new bank with the
// sprites and the common colors of the file.
func ImportSpriteFile(name string, data []byte) (*SpriteBank, error) {
	ext := strings.ToLower(filepath.Ext(name))
	trim := strings.TrimLeft(string(data[:min(len(data), 64)]), " \t\r\n\ufeff")
	if ext == ".c64sprites" || ext == ".spm" || strings.HasPrefix(trim, "{") {
		if b, err := LoadSpriteBank(data); err == nil {
			return b, nil
		}
		return importSpritemate(data)
	}
	b := NewSpriteBank()
	b.Sprites = nil
	body := data
	switch {
	case len(data) >= 9 && string(data[:3]) == "SPD":
		ver := data[3]
		n, hdr := int(data[4])+1, 9
		if ver >= 2 {
			// SpritePad 2.x (format version 5): flags, sprites (word), tiles (word),
			// sprite and tile animations, tile width and height, the three colours,
			// two words of overlay settings – 20 bytes, then 64 bytes per sprite.
			if len(data) < 20 {
				return nil, errors.New("not a SpritePad file")
			}
			n, hdr = int(data[5])|int(data[6])<<8, 20
			if ver < 5 || n == 0 || len(data) < hdr+n*64 {
				return nil, fmt.Errorf("SpritePad version %d is not supported – please save the file in the SpritePad 1.x format", ver)
			}
			b.BG, b.MC1, b.MC2 = data[13]&15, data[14]&15, data[15]&15
		} else {
			b.BG, b.MC1, b.MC2 = data[6]&15, data[7]&15, data[8]&15
		}
		body = data[hdr:]
		if len(body) > n*64 {
			body = body[:n*64]
		}
	case ext == ".spd" || ext == ".spr":
		if len(data) < 3+63 {
			return nil, errors.New("not a SpritePad file")
		}
		b.MC1, b.MC2 = data[1]&15, data[2]&15
		b.BG = data[0] & 15
		body = data[3:]
	case ext == ".prg":
		if len(data) < 2+63 {
			return nil, errors.New("too short for a sprite")
		}
		body = data[2:]
	}
	for i := 0; i+63 <= len(body) && len(b.Sprites) < MaxSprites; i += 64 {
		var s Sprite
		copy(s.Data[:], body[i:i+63])
		info := byte(0x81)
		if i+63 < len(body) {
			info = body[i+63]
		}
		s.Multi = info&0x80 != 0
		s.Color = info & 15
		b.Sprites = append(b.Sprites, s)
	}
	if len(b.Sprites) == 0 {
		return nil, errors.New("no sprites found")
	}
	b.ClampAnim()
	return b, nil
}

// Spritemate project (https://www.spritemate.com), version 1.x
type spmFile struct {
	Version  string         `json:"version"`
	Colors   map[string]int `json:"colors"`
	Sprites  []spmSprite    `json:"sprites"`
	Filename string         `json:"filename"`
}

type spmSprite struct {
	Name    string  `json:"name"`
	Color   int     `json:"color"`
	Multi   bool    `json:"multicolor"`
	DoubleX bool    `json:"double_x"`
	DoubleY bool    `json:"double_y"`
	Pixels  [][]int `json:"pixels"`
}

// importSpritemate reads a Spritemate file. Spritemate keeps 24 values per
// row also in multicolor (two equal values for one wide pixel); the values
// are the same slots as here: 0 transparent, 1 sprite color, 2 multicolor 1,
// 3 multicolor 2.
func importSpritemate(data []byte) (*SpriteBank, error) {
	var f spmFile
	if err := json.Unmarshal(data, &f); err != nil || f.Sprites == nil {
		return nil, errors.New("not a sprite file (C64 DPainter or Spritemate)")
	}
	b := NewSpriteBank()
	b.Sprites = nil
	col := func(k string, def uint8) uint8 {
		if v, ok := f.Colors[k]; ok {
			return uint8(v) & 15
		}
		return def
	}
	b.BG, b.MC1, b.MC2 = col("0", b.BG), col("2", b.MC1), col("3", b.MC2)
	for _, fs := range f.Sprites {
		if len(b.Sprites) >= MaxSprites {
			break
		}
		s := Sprite{Multi: fs.Multi, Color: uint8(fs.Color) & 15, ExpandX: fs.DoubleX, ExpandY: fs.DoubleY}
		for y := 0; y < SpriteH && y < len(fs.Pixels); y++ {
			row := fs.Pixels[y]
			for x := 0; x < s.PixelW(); x++ {
				sx := x
				if s.Multi {
					sx = x * 2
				}
				if sx < len(row) {
					v := row[sx]
					if !s.Multi && v != 0 {
						v = 1
					}
					s.Set(x, y, v&3)
				}
			}
		}
		b.Sprites = append(b.Sprites, s)
	}
	if len(b.Sprites) == 0 {
		return nil, errors.New("no sprites found")
	}
	b.ClampAnim()
	return b, nil
}
