package app

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"

	"c64dpainter/internal/c64"
)

// Project files (*.c64dp) keep everything that a KLA file cannot: the three
// paint layers with their visibility, the active layer and the template
// (layer 1) with its settings. The file is gzip-compressed JSON.

const projectFormat = "C64 DPainter project"

// Version 3: layer 4 (index 2) is on top, as in version 1. In version 2
// layer 2 (index 0) was on top.
const projectVersion = 4

// projectVersionFor writes version 3 (readable by C64 DPainter 1.0) unless the
// picture uses the layer features of 1.1 (more layers, free layers, names).
func projectVersionFor(p *c64.Picture) int {
	if p.LayerCount() != c64.DefaultLayers {
		return projectVersion
	}
	for l := 0; l < p.LayerCount(); l++ {
		if p.Free[l] || p.Names[l] != "" {
			return projectVersion
		}
	}
	return 3
}

type projectFile struct {
	Format     string           `json:"format"`
	Version    int              `json:"version"`
	App        string           `json:"app"`
	Background uint8            `json:"background"`
	Border     uint8            `json:"border"`
	Active     int              `json:"activeLayer"`
	Palette    string           `json:"palette,omitempty"`
	Mode       string           `json:"mode,omitempty"` // "Hires", "Hires free"; empty = multicolor
	Layers     []projectLayer   `json:"layers"`
	Template   *projectTemplate `json:"template,omitempty"`
	Side       *projectSide     `json:"sideBorder,omitempty"`
	Anim       *projectAnim     `json:"animation,omitempty"`
	Overlay    *projectOverlay  `json:"spriteOverlay,omitempty"`
}

// projectSide: the sprites in the opened side border (multicolor only).
// Pixels: 12×200 per side, 0 = transparent, 1..16 = C64 color + 1.
type projectSide struct {
	On     bool       `json:"on"`
	MC1    uint8      `json:"multicolor1"`
	MC2    uint8      `json:"multicolor2"`
	Colors [2][]uint8 `json:"colors"` // per side: the color of the 10 sprites
	Pixels [2][]byte  `json:"pixels"` // left, right
}

// projectLayer: 160×200 bytes (hires: 320×200), 0 = transparent, 1..16 = C64 color + 1,
// 17 = background color.
type projectLayer struct {
	Name    string `json:"name"`
	Visible bool   `json:"visible"`
	Free    bool   `json:"free,omitempty"` // ignores the color rules (version 4)
	Custom  bool   `json:"customName,omitempty"`
	Pixels  []byte `json:"pixels"`
}

type projectTemplate struct {
	Name    string `json:"name"`
	PNG     []byte `json:"png"`
	Visible bool   `json:"visible"`
	Opacity int    `json:"opacity"`
	Below   bool   `json:"below"`
	Fit     int    `json:"fit"`
}

// encodeProject writes the current page and the template as a project file.
func (a *App) encodeProject() ([]byte, error) { return a.encodeProjectOf(a.pic) }

// encodeProjectOf writes a page (with the template) as a project file.
func (a *App) encodeProjectOf(p *c64.Picture) ([]byte, error) {
	f := projectFile{
		Format: projectFormat, Version: projectVersionFor(p), App: AppName + " " + AppVersion,
		Background: p.BG, Border: p.Border, Active: p.Active, Palette: a.pal.Name,
	}
	if p.Hires() {
		f.Mode = c64.ModeNames[p.Mode]
	}
	for l := 0; l < p.LayerCount(); l++ {
		px := make([]byte, p.Width()*c64.H)
		copy(px, p.L[l][:])
		f.Layers = append(f.Layers, projectLayer{Name: layerNameOf(p, l), Visible: !p.Hide[l], Free: p.Free[l], Custom: p.Names[l] != "", Pixels: px})
	}
	if !p.Hires() && (p.SideOn || p.SidePixels() > 0) {
		sd := &projectSide{On: p.SideOn, MC1: p.Side.MC1, MC2: p.Side.MC2}
		for s := 0; s < c64.SideCount; s++ {
			sd.Colors[s] = append([]uint8(nil), p.Side.Col[s][:]...)
			sd.Pixels[s] = append([]byte(nil), p.Side.Pix[s][:]...)
		}
		f.Side = sd
	}
	if a.tpl.src != nil {
		var buf bytes.Buffer
		if err := png.Encode(&buf, a.tpl.src); err != nil {
			return nil, err
		}
		f.Template = &projectTemplate{Name: a.tpl.name, PNG: buf.Bytes(), Visible: a.tpl.visible,
			Opacity: a.tpl.opacity, Below: a.tpl.under, Fit: int(a.tpl.fit)}
	}
	if p == a.pic && !a.noAnim {
		an, err := a.encodeAnim()
		if err != nil {
			return nil, err
		}
		f.Anim = an
		f.Overlay = a.encodeOverlay()
	}
	js, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	zw := gzip.NewWriter(&out)
	zw.Name = "project.json"
	if _, err := zw.Write(js); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// isProject reports whether data looks like a project file (gzip).
func isProject(data []byte) bool {
	return len(data) > 2 && data[0] == 0x1f && data[1] == 0x8b
}

// decodeProject reads a project file into a picture and an optional template.
func decodeProject(data []byte) (*c64.Picture, *projectTemplate, image.Image, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("not a C64 DPainter project: %v", err)
	}
	js, err := io.ReadAll(io.LimitReader(zr, 256<<20))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("damaged project file: %v", err)
	}
	var f projectFile
	if err := json.Unmarshal(js, &f); err != nil || f.Format != projectFormat {
		return nil, nil, nil, fmt.Errorf("not a C64 DPainter project")
	}
	if f.Version > projectVersion {
		return nil, nil, nil, fmt.Errorf("this project was saved by a newer version of %s", AppName)
	}
	p := c64.NewPicture(f.Background, f.Border)
	for m, n := range c64.ModeNames {
		if m > 0 && n == f.Mode {
			p = c64.NewHiresPicture(c64.Mode(m), f.Background, f.Border)
		}
	}
	p.ToLayers()
	n := min(max(len(f.Layers), c64.DefaultLayers), c64.MaxLayers)
	for p.LayerCount() < n {
		p.InsertLayer(p.LayerCount())
	}
	for l := 0; l < n && l < len(f.Layers); l++ {
		px := f.Layers[l].Pixels
		if len(px) != p.Width()*c64.H {
			return nil, nil, nil, fmt.Errorf("damaged project file (layer %d)", l+2)
		}
		for i, v := range px {
			if v > c64.LayerBG {
				v = c64.LayerClear
			}
			p.L[l][i] = v
		}
		p.Hide[l] = !f.Layers[l].Visible
		p.Free[l] = f.Layers[l].Free && p.Mode != c64.ModeFree
		if f.Layers[l].Custom {
			p.Names[l] = f.Layers[l].Name
		}
	}
	if f.Active >= 0 && f.Active < p.LayerCount() {
		p.Active = f.Active
	}
	if f.Version == 2 {
		// version 2 stacked the layers the other way round: keep the look
		p.L[0], p.L[2] = p.L[2], p.L[0]
		p.Hide[0], p.Hide[2] = p.Hide[2], p.Hide[0]
		p.Active = 2 - p.Active
	}
	p.Recomposite()
	if sd := f.Side; sd != nil && !p.Hires() {
		p.SideOn = sd.On
		p.Side.MC1, p.Side.MC2 = sd.MC1&15, sd.MC2&15
		for s := 0; s < c64.SideCount; s++ {
			if len(sd.Pixels[s]) != c64.SideW*c64.H || len(sd.Colors[s]) != c64.SideRows {
				return nil, nil, nil, fmt.Errorf("damaged project file (side border)")
			}
			for i, c := range sd.Colors[s] {
				p.Side.Col[s][i] = c & 15
			}
			for i, v := range sd.Pixels[s] {
				if v > 16 {
					v = 0
				}
				p.Side.Pix[s][i] = v
			}
		}
	}
	var img image.Image
	if f.Template != nil && len(f.Template.PNG) > 0 {
		img, err = png.Decode(bytes.NewReader(f.Template.PNG))
		if err != nil {
			img = nil
		}
	}
	return p, f.Template, img, nil
}

// loadProject replaces the current page by a project file.
func (a *App) loadProject(data []byte, path string) bool {
	p, t, img, err := decodeProject(data)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return false
	}
	if !a.confirmDiscard() {
		return false
	}
	a.pushUndo(a.pic.Clone())
	a.pic.CopyFrom(p)
	an, ov := readExtras(data)
	a.loadAnim(an)
	a.loadOverlay(ov)
	a.ditherRes = nil
	// layers 3 + 4 are switched on when the project uses them
	a.extraLayers = usesExtraLayers(p)
	a.syncExtraLayers()
	if img != nil {
		a.tpl.src = img
		a.tpl.name = t.Name
		a.tpl.visible = t.Visible
		a.tpl.opacity = clampI(t.Opacity, 0, 100)
		a.tpl.under = t.Below
		a.tpl.fit = c64.FitMode(clampI(t.Fit, 0, 2))
		a.tpl.rebuild()
	}
	return true
}
