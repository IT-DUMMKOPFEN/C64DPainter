package charmap

import (
	"encoding/base64"
	"encoding/json"
	"errors"
)

// Extras: what a CharPad file cannot hold – the event layer and the animations – and, for
// CharPad 5, the block names and flags. They are kept in a small file beside the .ctm
// ("name.ctm.extras").

type extrasFile struct {
	Format    string        `json:"format"`
	Version   int           `json:"version"`
	W         int           `json:"w"`
	H         int           `json:"h"`
	Events    string        `json:"events,omitempty"` // base64, W × H bytes
	Anims     []Anim        `json:"anims,omitempty"`
	TileNames []string      `json:"tileNames,omitempty"`
	TileFlags []byte        `json:"tileFlags,omitempty"`
	CharFlags string        `json:"charFlags,omitempty"` // base64, one byte per character
	Game      *GameSettings `json:"game,omitempty"`
}

const extrasFormat = "c64dpainter-map-extras"

// HasExtras: there is something CharPad cannot store (events or animations).
func (p *Project) HasExtras() bool {
	return p.HasEvents() || len(p.Anims) > 0 || p.HasCharFlags() || p.Game != DefaultGame()
}

// HasCharFlags: a character has flags.
func (p *Project) HasCharFlags() bool {
	for _, f := range p.CharFlags {
		if f != 0 {
			return true
		}
	}
	return false
}

// ExtrasJSON: the extras of the project.
func (p *Project) ExtrasJSON() []byte {
	x := extrasFile{Format: extrasFormat, Version: 1, W: p.W, H: p.H, Anims: p.Anims, TileNames: p.TileNames, TileFlags: p.TileFlags}
	if p.HasEvents() {
		x.Events = base64.StdEncoding.EncodeToString(p.Events)
	}
	if p.Game != DefaultGame() {
		gs := p.Game
		x.Game = &gs
	}
	if p.HasCharFlags() {
		x.CharFlags = base64.StdEncoding.EncodeToString(p.CharFlags)
	}
	b, _ := json.MarshalIndent(x, "", " ")
	return b
}

// ApplyExtras reads an extras file into the project (the map size must match for the events).
func (p *Project) ApplyExtras(data []byte) error {
	var x extrasFile
	if err := json.Unmarshal(data, &x); err != nil || x.Format != extrasFormat {
		return errors.New("not an extras file of the map editor")
	}
	if x.Events != "" {
		ev, err := base64.StdEncoding.DecodeString(x.Events)
		if err != nil || len(ev) != x.W*x.H {
			return errors.New("the event layer of the extras file is damaged")
		}
		p.Events = make([]byte, p.W*p.H)
		for y := 0; y < min(x.H, p.H); y++ {
			for xx := 0; xx < min(x.W, p.W); xx++ {
				p.Events[y*p.W+xx] = ev[y*x.W+xx]
			}
		}
	}
	p.Anims = nil
	for _, a := range x.Anims {
		if a.Count > 1 && int(a.Base)+a.Count <= p.N() {
			a.Speed = clamp(a.Speed, 1, 255)
			p.Anims = append(p.Anims, a)
		}
	}
	if len(p.TileNames) == 0 && len(x.TileNames) > 0 {
		p.TileNames = x.TileNames
	}
	if len(p.TileFlags) == 0 && len(x.TileFlags) > 0 {
		p.TileFlags = x.TileFlags
	}
	if x.Game != nil {
		p.Game = *x.Game
	}
	if x.CharFlags != "" {
		cf, err := base64.StdEncoding.DecodeString(x.CharFlags)
		if err != nil {
			return errors.New("the character flags of the extras file are damaged")
		}
		for c := 0; c < min(len(cf), p.N()); c++ {
			p.SetCharFlag(uint16(c), cf[c])
		}
	}
	return nil
}

// EventsBin: the event layer, W × H bytes.
func (p *Project) EventsBin() []byte {
	if p.Events == nil {
		return make([]byte, p.W*p.H)
	}
	return append([]byte(nil), p.Events...)
}
