package c64

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"sort"
)

// --- Color cycling (1.2) ------------------------------------------------------------------
//
// A port of "C64 Color Cycling" 0.14 by IT-DUMMKOPFEN (JavaScript) to Go. In
// a multicolor picture every 4 × 8 cell has three color slots of its own
// (screen RAM high / low nibble, color RAM). The player changes only these
// slot colors every frame – the bitmap stays. Regions (masks) say which
// pixels move; a region either runs through a color chain or through fixed
// steps (blink, flicker …). The C64 program is made by the same emitter as
// the ACME source, so both give the same bytes.

// CycleImage is a multicolor picture in Koala layout.
type CycleImage struct {
	Bitmap [8000]byte
	Screen [1000]byte
	Color  [1000]byte
	BG     uint8
}

// CycleStep is one state of a "steps" region.
type CycleStep struct {
	Frames  int   `json:"frames"`
	Targets []int `json:"targets"` // target color per animated color (<0: unchanged)
}

// CycleRegion is one animated area.
type CycleRegion struct {
	ID          string      `json:"-"`
	Name        string      `json:"name"`
	Mode        string      `json:"mode"` // "cycle" or "steps"
	Chain       []int       `json:"chain"`
	Speed       int         `json:"speed"`
	Direction   string      `json:"direction"` // forward, backward, pingpong, flicker
	Seed        int         `json:"seed"`
	Streaks     bool        `json:"streaks"`
	Colors      []int       `json:"colors"`
	Steps       []CycleStep `json:"steps"`
	RowOffset   int         `json:"rowOffset"`
	ColOffset   int         `json:"colOffset"`
	StartOffset int         `json:"startOffset"`
	Enabled     bool        `json:"enabled"`
	Overlay     string      `json:"overlay"`
	Sources     []int       `json:"-"` // optional: only these chain colors animate
	Mask        []byte      `json:"-"` // 160 × 200
}

// CycleProject is the whole state.
type CycleProject struct {
	Name     string
	Original CycleImage
	Image    CycleImage
	Regions  []*CycleRegion
	Border   int // -1: like the background
	Compress bool
	Video    string // PAL or NTSC
}

const (
	cycW, cycH, cycCW = 160, 200, 40
	// MaxCycleRegions is the most regions a program can drive.
	MaxCycleRegions = 8
)

// RegionOverlayColors are the mask colors of the regions on screen.
var RegionOverlayColors = []string{"#ff4d6d", "#4dd2ff", "#ffd24d", "#7dff4d", "#c44dff", "#ff9a4d", "#4dffc3", "#ff4dd2"}

// Darker: "off" colors, one step darker, in the same hue where possible.
var Darker = [16]int{0, 15, 9, 14, 6, 11, 0, 8, 9, 0, 2, 0, 11, 5, 6, 12}

func cmod(a, n int) int { return ((a % n) + n) % n }

// cycRng is the same xorshift as the JavaScript original (same values in
// preview and export).
func cycRng(seed int64) func() float64 {
	s := uint32(seed)
	if s == 0 {
		s = 1
	}
	return func() float64 {
		s ^= s << 13
		s ^= s >> 17
		s ^= s << 5
		return float64(s) / 4294967296
	}
}

// NewCycleRegion makes a region (preset may be nil).
func NewCycleRegion(index int, p *CyclePreset) *CycleRegion {
	r := &CycleRegion{Name: "Region " + itoa64(index+1), Mode: "cycle", Chain: []int{6, 14, 3, 1}, Speed: 4, Direction: "forward",
		Seed: 1, Enabled: true, Overlay: RegionOverlayColors[index%len(RegionOverlayColors)], Mask: make([]byte, cycW*cycH)}
	if p != nil {
		r.Name = p.En
		r.Chain = append([]int(nil), p.Chain...)
		if p.Speed > 0 {
			r.Speed = p.Speed
		}
		r.Direction = p.Direction
		r.Streaks = p.Streaks
	}
	return r
}

func itoa64(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

// RegionActive: the region animates something.
func RegionActive(r *CycleRegion) bool {
	if !r.Enabled {
		return false
	}
	if r.Mode == "steps" {
		return len(r.Colors) > 0 && len(r.Steps) > 0
	}
	return len(r.Chain) > 0
}

// --- compiled regions -----------------------------------------------------------------

type cycleComp struct {
	P       int
	Dur     []int
	sources map[int]bool
	group   func(c, cx, cy int) int
	color   func(g, p int) int
	start   int
	cum     []int
	total   int
}

func flickerSequence(r *CycleRegion) (shifts, dur []int) {
	n := len(r.Chain)
	const L = 24
	seed := r.Seed
	if seed == 0 {
		seed = 1
	}
	rand := cycRng(int64(seed)*7919 + int64(n))
	cur := 0
	for i := 0; i < L; i++ {
		step := int(math.Floor(rand()*3)) - 1
		if step == 0 {
			if rand() < 0.5 {
				step = 1
			} else {
				step = -1
			}
		}
		if rand() < 0.25 {
			step *= 2
		}
		cur = cmod(cur+step, n)
		sp := max(1, r.Speed)
		d := max(1, min(255, int(math.Round(float64(sp)*(0.5+rand()*1.1)))))
		shifts = append(shifts, cur)
		dur = append(dur, d)
	}
	return
}

// StreakOffsets: a random but fixed offset per cell column ("streaks", e.g.
// for waterfalls).
func StreakOffsets(r *CycleRegion, n int) [40]int {
	var out [40]int
	if !r.Streaks || n <= 1 {
		return out
	}
	seed := r.Seed
	if seed == 0 {
		seed = 1
	}
	rand := cycRng(int64(seed)*104729 + 17)
	cur := int(math.Floor(rand() * float64(n)))
	for i := 0; i < 40; i++ {
		d := rand()
		switch {
		case d < 0.4:
			cur++
		case d < 0.8:
			cur--
		case d < 0.9:
			cur += 2
		default:
			cur -= 2
		}
		out[i] = cmod(cur, n)
	}
	return out
}

func indexOf(s []int, v int) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

func compileRegion(r *CycleRegion) *cycleComp {
	ro, co := r.RowOffset, r.ColOffset
	c := &cycleComp{sources: map[int]bool{}}
	if r.Mode == "steps" {
		colors := r.Colors
		steps := r.Steps
		P := max(1, len(steps))
		for _, s := range steps {
			c.Dur = append(c.Dur, max(1, min(255, s.Frames)))
		}
		if len(c.Dur) == 0 {
			c.Dur = []int{1}
		}
		st := StreakOffsets(r, P)
		c.P = P
		for _, v := range colors {
			c.sources[v] = true
		}
		c.group = func(col, cx, cy int) int {
			ci := indexOf(colors, col)
			return ci*256 + cmod(ro*cy+co*cx+st[cx], P)
		}
		c.color = func(g, p int) int {
			ci, k := g>>8, g&255
			if len(steps) == 0 {
				return colors[ci]
			}
			s := steps[cmod(p+k, P)]
			if ci < len(s.Targets) && s.Targets[ci] >= 0 {
				return s.Targets[ci] & 15
			}
			return colors[ci]
		}
	} else {
		chain := r.Chain
		n := max(1, len(chain))
		sp := max(1, min(255, r.Speed))
		var shifts, dur []int
		switch {
		case r.Direction == "flicker" && n > 1:
			shifts, dur = flickerSequence(r)
		case r.Direction == "pingpong" && n > 1:
			for p := 0; p < 2*n-2; p++ {
				if p < n {
					shifts = append(shifts, p)
				} else {
					shifts = append(shifts, 2*n-2-p)
				}
			}
		case r.Direction == "backward":
			for p := 0; p < n; p++ {
				shifts = append(shifts, cmod(-p, n))
			}
		default:
			for p := 0; p < n; p++ {
				shifts = append(shifts, p)
			}
		}
		if dur == nil {
			for range shifts {
				dur = append(dur, sp)
			}
		}
		for _, v := range chain {
			c.sources[v] = true
		}
		if r.Sources != nil {
			c.sources = map[int]bool{}
			for _, v := range r.Sources {
				if indexOf(chain, v) >= 0 {
					c.sources[v] = true
				}
			}
		}
		st := StreakOffsets(r, n)
		c.P, c.Dur = len(shifts), dur
		c.group = func(col, cx, cy int) int { return cmod(indexOf(chain, col)+ro*cy+co*cx+st[cx], n) }
		c.color = func(g, p int) int { return chain[cmod(g+shifts[p], n)] }
	}
	// timing
	c.start = cmod(r.StartOffset, c.P)
	c.cum = []int{0}
	for _, d := range c.Dur {
		c.cum = append(c.cum, c.cum[len(c.cum)-1]+d)
	}
	c.total = c.cum[len(c.cum)-1]
	return c
}

func (c *cycleComp) phaseAt(frame int) int {
	t := (frame + c.cum[c.start]) % c.total
	lo, hi := 0, c.P-1
	for lo < hi {
		m := (lo + hi + 1) >> 1
		if c.cum[m] <= t {
			lo = m
		} else {
			hi = m - 1
		}
	}
	return lo
}

func (c *cycleComp) uniformDuration() int {
	for _, d := range c.Dur {
		if d != c.Dur[0] {
			return -1
		}
	}
	return c.Dur[0]
}

// --- step presets -----------------------------------------------------------------------

// StepPresetKinds are the templates of the steps mode.
var StepPresetKinds = []string{"blink", "pulse", "flicker", "onoff", "chase", "doubleflash", "alternate", "heartbeat", "strobe", "fade", "traffic", "neon", "sparkle"}

// StepPresetNames: English names of the templates.
var StepPresetNames = map[string]string{"blink": "Blink", "pulse": "Pulse", "flicker": "Flicker now and then", "onoff": "On / off (black)",
	"chase": "Chaser", "doubleflash": "Double flash", "alternate": "Alternating", "heartbeat": "Heartbeat", "strobe": "Strobe",
	"fade": "Fade in and out", "traffic": "Traffic light", "neon": "Neon tube", "sparkle": "Sparkle"}

// StepPreset makes the steps of a template.
func StepPreset(kind string, colors []int, frames, seed int) []CycleStep {
	id := append([]int(nil), colors...)
	dark := make([]int, len(colors))
	off := make([]int, len(colors))
	zero := make([]int, len(colors))
	for i, c := range colors {
		dark[i] = Darker[c&15]
		off[i] = Darker[Darker[c&15]]
	}
	f := frames
	if f == 0 {
		f = 25
	}
	st := func(fr int, t []int) CycleStep { return CycleStep{Frames: fr, Targets: append([]int(nil), t...)} }
	pick := func(fn func(i, c int) int) []int {
		out := make([]int, len(colors))
		for i, c := range colors {
			out[i] = fn(i, c)
		}
		return out
	}
	switch kind {
	case "blink":
		return []CycleStep{st(f, id), st(f, off)}
	case "pulse":
		return []CycleStep{st(f, id), st(max(1, f>>1), dark), st(f, off), st(max(1, f>>1), dark)}
	case "flicker":
		if seed == 0 {
			seed = 4711
		}
		rand := cycRng(int64(seed))
		var steps []CycleStep
		for burst := 0; burst < 3; burst++ {
			steps = append(steps, st(80+int(math.Floor(rand()*170)), id))
			k := 2 + int(math.Floor(rand()*3))
			for i := 0; i < k; i++ {
				fr := 2 + int(math.Floor(rand()*4))
				t := dark
				if rand() < 0.5 {
					t = off
				}
				steps = append(steps, st(fr, t))
				steps = append(steps, st(2+int(math.Floor(rand()*5)), id))
			}
		}
		return steps
	case "onoff":
		return []CycleStep{st(f, id), st(f, zero)}
	case "chase":
		if len(colors) < 2 {
			return []CycleStep{st(f, id), st(f, off)}
		}
		var steps []CycleStep
		for k := range colors {
			steps = append(steps, st(f, pick(func(i, c int) int {
				if i == k {
					return c
				}
				return off[i]
			})))
		}
		return steps
	case "doubleflash":
		return []CycleStep{st(3, id), st(3, off), st(3, id), st(max(6, f), off)}
	case "alternate":
		if len(colors) < 2 {
			return []CycleStep{st(f, id), st(f, off)}
		}
		h := (len(colors) + 1) / 2
		return []CycleStep{
			st(f, pick(func(i, c int) int {
				if i < h {
					return c
				}
				return off[i]
			})),
			st(f, pick(func(i, c int) int {
				if i < h {
					return off[i]
				}
				return c
			})),
		}
	case "heartbeat":
		return []CycleStep{st(4, id), st(4, dark), st(5, id), st(max(12, f*2), off)}
	case "strobe":
		return []CycleStep{st(1, id), st(max(2, int(math.Round(float64(f)/3))), zero)}
	case "fade":
		h := max(1, f>>1)
		return []CycleStep{st(f, id), st(h, dark), st(h, off), st(f, zero), st(h, off), st(h, dark)}
	case "traffic":
		on := func(set ...int) []int {
			return pick(func(i, c int) int {
				if i < 3 && indexOf(set, i%3) >= 0 {
					return c
				}
				return off[i]
			})
		}
		return []CycleStep{st(f*3, on(0)), st(f, on(0, 1)), st(f*3, on(2)), st(f, on(1))}
	case "neon":
		if seed == 0 {
			seed = 1234
		}
		rand := cycRng(int64(seed))
		var steps []CycleStep
		for k := 0; k < 4; k++ {
			steps = append(steps, st(30+int(math.Floor(rand()*120)), id))
			n := 1 + int(math.Floor(rand()*3))
			for i := 0; i < n; i++ {
				fr := 1 + int(math.Floor(rand()*3))
				t := off
				if rand() < 0.6 {
					t = zero
				}
				steps = append(steps, st(fr, t))
				steps = append(steps, st(1+int(math.Floor(rand()*4)), id))
			}
		}
		return steps
	case "sparkle":
		if seed == 0 {
			seed = 999
		}
		rand := cycRng(int64(seed))
		var steps []CycleStep
		for k := 0; k < 12; k++ {
			fr := max(1, int(math.Round(float64(f)*(0.3+rand()*0.7))))
			steps = append(steps, st(fr, pick(func(i, c int) int {
				v := rand()
				switch {
				case v < 0.45:
					return c
				case v < 0.75:
					return dark[i]
				}
				return off[i]
			})))
		}
		return steps
	}
	return []CycleStep{st(f, id)}
}

// --- presets ------------------------------------------------------------------------------

// CyclePreset is a ready-made color chain.
type CyclePreset struct {
	Group, De, En string
	Chain         []int
	Direction     string
	Speed         int
	Streaks       bool
}

// CyclePresetGroups: id, German, English.
var CyclePresetGroups = [][3]string{{"water", "Wasser", "Water"}, {"fire", "Feuer", "Fire"}, {"light", "Licht", "Light"}, {"color", "Bunt", "Colorful"}}

// CyclePresets are the chains of the original.
var CyclePresets = []CyclePreset{
	{"water", "Wasser", "Water", []int{6, 14, 3, 1}, "forward", 0, false},
	{"water", "Wasserfall", "Waterfall", []int{6, 6, 14, 14, 3, 1, 3, 14}, "forward", 2, true},
	{"water", "Wasser (weich)", "Water (soft)", []int{6, 14, 3, 13, 1, 13, 3, 14}, "forward", 0, false},
	{"water", "Ozean (tief)", "Ocean (deep)", []int{0, 6, 6, 14, 3, 14, 6}, "forward", 6, false},
	{"water", "Eis", "Ice", []int{14, 3, 15, 1, 15, 3}, "forward", 5, false},
	{"water", "Regen", "Rain", []int{6, 6, 6, 14, 3, 14}, "forward", 2, true},
	{"fire", "Feuer", "Fire", []int{9, 2, 8, 10, 7, 1}, "pingpong", 0, false},
	{"fire", "Glut", "Embers", []int{0, 9, 2, 8, 10}, "pingpong", 0, false},
	{"fire", "Lagerfeuer", "Campfire", []int{2, 8, 10, 7, 1}, "flicker", 3, false},
	{"fire", "Lava", "Lava", []int{0, 9, 2, 10, 8, 7}, "pingpong", 6, false},
	{"fire", "Rost / Herbst", "Rust / autumn", []int{9, 2, 8, 10, 8, 2}, "pingpong", 7, false},
	{"light", "Neon", "Neon", []int{4, 10, 7, 13, 3, 14}, "forward", 0, false},
	{"light", "Gold-Glanz", "Gold shine", []int{9, 8, 7, 1, 7, 8}, "forward", 4, false},
	{"light", "Sonnenuntergang", "Sunset", []int{6, 4, 2, 10, 8, 7}, "pingpong", 8, false},
	{"light", "Nordlicht", "Aurora", []int{6, 5, 13, 3, 14, 4}, "pingpong", 6, true},
	{"light", "Stroboskop", "Strobe", []int{0, 0, 0, 1}, "forward", 2, false},
	{"light", "Grünes Leuchten", "Green glow", []int{9, 5, 13, 1}, "pingpong", 0, false},
	{"color", "Regenbogen", "Rainbow", []int{2, 8, 7, 5, 3, 14, 4}, "forward", 0, false},
	{"color", "Plasma", "Plasma", []int{6, 4, 10, 7, 13, 3, 14}, "pingpong", 3, false},
	{"color", "Disco", "Disco", []int{2, 7, 5, 4, 3, 10, 13, 14}, "forward", 3, false},
	{"color", "Gift / Säure", "Toxic / acid", []int{9, 5, 13, 7, 13, 5}, "pingpong", 4, false},
	{"color", "Graustufen", "Greyscale", []int{0, 11, 12, 15, 1}, "pingpong", 0, false},
	{"color", "Rauch", "Smoke", []int{11, 12, 15, 12}, "pingpong", 8, false},
}

// --- picture helpers ----------------------------------------------------------------------

func cycCell(x, y int) int { return (y>>3)*cycCW + x>>2 }

// Bits returns the bit pair of a pixel.
func (img *CycleImage) Bits(x, y int) int {
	c := cycCell(x, y)
	return int(img.Bitmap[c*8+y&7]>>(6-2*(x&3))) & 3
}

// SetBits sets the bit pair of a pixel.
func (img *CycleImage) SetBits(x, y, v int) {
	c := cycCell(x, y)
	i := c*8 + y&7
	sh := 6 - 2*(x&3)
	img.Bitmap[i] = img.Bitmap[i]&^(3<<sh) | byte(v&3)<<sh
}

// SlotColor: the color of a slot of a cell.
func (img *CycleImage) SlotColor(cell, slot int) int {
	switch slot {
	case 0:
		return int(img.BG)
	case 1:
		return int(img.Screen[cell]>>4) & 15
	case 2:
		return int(img.Screen[cell]) & 15
	}
	return int(img.Color[cell]) & 15
}

// SetSlotColor changes a slot color of a cell.
func (img *CycleImage) SetSlotColor(cell, slot, c int) {
	switch slot {
	case 1:
		img.Screen[cell] = img.Screen[cell]&0x0f | byte(c&15)<<4
	case 2:
		img.Screen[cell] = img.Screen[cell]&0xf0 | byte(c&15)
	case 3:
		img.Color[cell] = byte(c & 15)
	}
}

// PixelColor: the visible color of a pixel.
func (img *CycleImage) PixelColor(x, y int) int {
	return img.SlotColor(cycCell(x, y), img.Bits(x, y))
}

// CycleImageFrom takes a multicolor picture.
func CycleImageFrom(p *Picture) CycleImage {
	var img CycleImage
	copy(img.Bitmap[:], p.Bitmap())
	copy(img.Screen[:], p.Screen[:])
	for i := range img.Color {
		img.Color[i] = p.ColorRAM[i] & 15
	}
	img.BG = p.BG & 15
	return img
}

// KoalaBytes: the picture as Koala file (with load address).
func (img *CycleImage) KoalaBytes() []byte {
	out := []byte{0x00, 0x60}
	out = append(out, img.Bitmap[:]...)
	out = append(out, img.Screen[:]...)
	out = append(out, img.Color[:]...)
	return append(out, img.BG&15)
}

// ParseCycleKoala reads a Koala file.
func ParseCycleKoala(b []byte) (CycleImage, error) {
	var img CycleImage
	off := 0
	switch {
	case len(b) >= 10003 && b[0] == 0 && (b[1] == 0x60 || b[1] == 0x40 || b[1] == 0x20):
		off = 2
	case len(b) == 10001 || len(b) == 10002:
		off = 0
	case len(b) >= 10003:
		off = 2
	default:
		return img, errors.New("not a Koala picture")
	}
	copy(img.Bitmap[:], b[off:off+8000])
	copy(img.Screen[:], b[off+8000:off+9000])
	for i := range img.Color {
		img.Color[i] = b[off+9000+i] & 15
	}
	img.BG = b[off+10000] & 15
	return img, nil
}

// --- analysis -------------------------------------------------------------------------------

// CycleIssue is a conflict: "double" (two regions want a slot), "leak"
// (pixels of an animated slot outside the region), "bg" (the background is
// global and cannot cycle per cell).
type CycleIssue struct {
	Type    string
	Cell    int
	Slot    int
	Region  int
	Other   int
	Pixels  int
	Fixable bool
}

// CycleStats per region.
type CycleStats struct{ Cells, Slots, Pixels, MaskPixels int }

// CycleAnalysis is the result of Analyze.
type CycleAnalysis struct {
	Claims        []int16 // per cell*4+slot: region or -1
	Groups        []int32
	Issues        []CycleIssue
	Stats         []CycleStats
	ConflictCells map[int]bool
	comps         []*cycleComp
}

func cellPixels(cell int) [][2]int {
	cx, cy := cell%cycCW, cell/cycCW
	out := make([][2]int, 0, 32)
	for y := 0; y < 8; y++ {
		for x := 0; x < 4; x++ {
			out = append(out, [2]int{cx*4 + x, cy*8 + y})
		}
	}
	return out
}

// Analyze finds the slots every region animates and the conflicts.
func (p *CycleProject) Analyze() *CycleAnalysis {
	img := &p.Image
	R := len(p.Regions)
	an := &CycleAnalysis{Claims: make([]int16, Cells*4), Groups: make([]int32, Cells*4), Stats: make([]CycleStats, R), ConflictCells: map[int]bool{}}
	for i := range an.Claims {
		an.Claims[i] = -1
	}
	active := make([]bool, R)
	for i, r := range p.Regions {
		an.comps = append(an.comps, compileRegion(r))
		active[i] = RegionActive(r)
		n := 0
		for _, v := range r.Mask {
			n += int(v)
		}
		an.Stats[i].MaskPixels = n
	}
	for cell := 0; cell < Cells; cell++ {
		var total [4]int
		inside := make([][4]int, R)
		for _, xy := range cellPixels(cell) {
			b := img.Bits(xy[0], xy[1])
			total[b]++
			pi := xy[1]*cycW + xy[0]
			for r := 0; r < R; r++ {
				if active[r] && p.Regions[r].Mask[pi] != 0 {
					inside[r][b]++
				}
			}
		}
		free := 0
		for k := 1; k <= 3; k++ {
			if total[k] == 0 {
				free++
			}
		}
		touched := map[int]bool{}
		var order []int
		cx, cy := cell%cycCW, cell/cycCW
		for k := 1; k <= 3; k++ {
			if total[k] == 0 {
				continue
			}
			c := img.SlotColor(cell, k)
			var cand []int
			for r := 0; r < R; r++ {
				if active[r] && inside[r][k] > 0 && an.comps[r].sources[c] {
					cand = append(cand, r)
				}
			}
			if len(cand) == 0 {
				continue
			}
			r := cand[0]
			an.Claims[cell*4+k] = int16(r)
			an.Groups[cell*4+k] = int32(an.comps[r].group(c, cx, cy))
			an.Stats[r].Slots++
			an.Stats[r].Pixels += total[k]
			if !touched[r] {
				touched[r] = true
				order = append(order, r)
			}
			if len(cand) > 1 {
				an.Issues = append(an.Issues, CycleIssue{Type: "double", Cell: cell, Slot: k, Region: r, Other: cand[1]})
			}
			if leak := total[k] - inside[r][k]; leak > 0 {
				an.Issues = append(an.Issues, CycleIssue{Type: "leak", Cell: cell, Slot: k, Region: r, Pixels: leak, Fixable: free > 0})
			}
		}
		for r := 0; r < R; r++ {
			if active[r] && inside[r][0] > 0 && an.comps[r].sources[int(img.BG)] {
				an.Issues = append(an.Issues, CycleIssue{Type: "bg", Cell: cell, Region: r, Pixels: inside[r][0], Fixable: free > 0})
			}
		}
		for _, r := range order {
			an.Stats[r].Cells++
		}
	}
	for _, is := range an.Issues {
		an.ConflictCells[is.Cell] = true
	}
	return an
}

func colorDist(a, b int) int {
	p, q := peptoRGB[a&15], peptoRGB[b&15]
	dr, dg, db := p[0]-q[0], p[1]-q[1], p[2]-q[2]
	return dr*dr + dg*dg + db*db
}

// peptoRGB: the palette the original uses for its decisions.
var peptoRGB = [16][3]int{{0, 0, 0}, {255, 255, 255}, {0x68, 0x37, 0x2B}, {0x70, 0xA4, 0xB2}, {0x6F, 0x3D, 0x86}, {0x58, 0x8D, 0x43},
	{0x35, 0x28, 0x79}, {0xB8, 0xC7, 0x6F}, {0x6F, 0x4F, 0x25}, {0x43, 0x39, 0x00}, {0x9A, 0x67, 0x59}, {0x44, 0x44, 0x44},
	{0x6C, 0x6C, 0x6C}, {0x9A, 0xD2, 0x84}, {0x6C, 0x5E, 0xB5}, {0x95, 0x95, 0x95}}

// CycleRepairResult counts what Repair did.
type CycleRepairResult struct{ Fixed, Failed, ChangedPixels int }

// Repair moves pixels to free slots ("bg": background pixels inside a
// region get a free slot of the same color, "leak": pixels outside the
// region move to a free slot). Without force nothing visible changes; with
// force the rarest static slot of a full cell is freed (its pixels take the
// most similar other color of the cell).
func (p *CycleProject) Repair(force bool) CycleRepairResult {
	img := &p.Image
	an := p.Analyze()
	var cells []int
	byCell := map[int][]CycleIssue{}
	for _, is := range an.Issues {
		if is.Type == "double" {
			continue
		}
		if _, ok := byCell[is.Cell]; !ok {
			cells = append(cells, is.Cell)
		}
		byCell[is.Cell] = append(byCell[is.Cell], is)
	}
	var res CycleRepairResult
	for _, cell := range cells {
		list := byCell[cell]
		px := cellPixels(cell)
		count := func() (t [4]int) {
			for _, xy := range px {
				t[img.Bits(xy[0], xy[1])]++
			}
			return
		}
		sort.SliceStable(list, func(i, j int) bool {
			return boolRank(list[i].Type != "bg") < boolRank(list[j].Type != "bg")
		})
		reserved := map[int]bool{}
		for _, is := range list {
			total := count()
			freeList := func() (f []int) {
				for k := 1; k <= 3; k++ {
					if total[k] == 0 {
						f = append(f, k)
					}
				}
				return
			}
			free := freeList()
			if len(free) == 0 && force {
				claimed := func(k int) bool { return an.Claims[cell*4+k] >= 0 || reserved[k] }
				var victims []int
				for k := 1; k <= 3; k++ {
					if !claimed(k) && k != is.Slot {
						victims = append(victims, k)
					}
				}
				sort.SliceStable(victims, func(i, j int) bool { return total[victims[i]] < total[victims[j]] })
				if len(victims) > 0 {
					v := victims[0]
					vc := img.SlotColor(cell, v)
					var targets []int
					for k := 0; k <= 3; k++ {
						if k != v && (k == 0 || (total[k] > 0 && !claimed(k))) {
							targets = append(targets, k)
						}
					}
					if len(targets) > 0 {
						sort.SliceStable(targets, func(i, j int) bool {
							return colorDist(vc, img.SlotColor(cell, targets[i])) < colorDist(vc, img.SlotColor(cell, targets[j]))
						})
						t := targets[0]
						same := img.SlotColor(cell, t) == vc
						for _, xy := range px {
							if img.Bits(xy[0], xy[1]) == v {
								img.SetBits(xy[0], xy[1], t)
								if !same {
									res.ChangedPixels++
								}
							}
						}
						total = count()
						free = freeList()
					}
				}
			}
			if len(free) == 0 {
				res.Failed++
				continue
			}
			f := free[0]
			mask := p.Regions[is.Region].Mask
			if is.Type == "bg" {
				img.SetSlotColor(cell, f, int(img.BG))
				for _, xy := range px {
					if img.Bits(xy[0], xy[1]) == 0 && mask[xy[1]*cycW+xy[0]] != 0 {
						img.SetBits(xy[0], xy[1], f)
					}
				}
			} else {
				c := img.SlotColor(cell, is.Slot)
				img.SetSlotColor(cell, f, c)
				for _, xy := range px {
					if img.Bits(xy[0], xy[1]) == is.Slot && mask[xy[1]*cycW+xy[0]] == 0 {
						img.SetBits(xy[0], xy[1], f)
					}
				}
			}
			reserved[f] = true
			reserved[is.Slot] = true
			res.Fixed++
		}
	}
	return res
}

func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ExpandMasks adds the pixels that move anyway ("leak") to the regions
// (only = -1: all regions). The picture stays as it is.
func (p *CycleProject) ExpandMasks(only int) int {
	an := p.Analyze()
	pixels := 0
	for _, is := range an.Issues {
		if is.Type != "leak" || (only >= 0 && is.Region != only) {
			continue
		}
		mask := p.Regions[is.Region].Mask
		for _, xy := range cellPixels(is.Cell) {
			i := xy[1]*cycW + xy[0]
			if p.Image.Bits(xy[0], xy[1]) == is.Slot && mask[i] == 0 {
				mask[i] = 1
				pixels++
			}
		}
	}
	return pixels
}

// FrameState returns screen and color RAM of a frame (what the C64 shows).
func (p *CycleProject) FrameState(an *CycleAnalysis, frame int) (screen [1000]byte, color [1000]byte, phases []int) {
	img := p.Image
	screen, color = img.Screen, img.Color
	for i, r := range p.Regions {
		ph := 0
		if RegionActive(r) {
			ph = an.comps[i].phaseAt(frame)
		}
		phases = append(phases, ph)
	}
	tmp := CycleImage{Screen: screen, Color: color}
	for cell := 0; cell < Cells; cell++ {
		for k := 1; k <= 3; k++ {
			r := an.Claims[cell*4+k]
			if r < 0 {
				continue
			}
			c := an.comps[r].color(int(an.Groups[cell*4+k]), phases[r])
			tmp.SetSlotColor(cell, k, c)
		}
	}
	return tmp.Screen, tmp.Color, phases
}

// RegionPhases: phases and durations of a region (for the panel).
func RegionTiming(r *CycleRegion) (phases, total int) {
	c := compileRegion(r)
	return c.P, c.total
}

// --- mask operations ---------------------------------------------------------------------------

// SetMaskCell sets or clears a whole 4 × 8 cell.
func SetMaskCell(mask []byte, cx, cy int, v byte) int {
	if cx < 0 || cy < 0 || cx >= 40 || cy >= 25 {
		return 0
	}
	n := 0
	for y := cy * 8; y < cy*8+8; y++ {
		for x := cx * 4; x < cx*4+4; x++ {
			if mask[y*cycW+x] != v {
				mask[y*cycW+x] = v
				n++
			}
		}
	}
	return n
}

func maskCellCount(mask []byte, cx, cy int) int {
	n := 0
	for y := cy * 8; y < cy*8+8; y++ {
		for x := cx * 4; x < cx*4+4; x++ {
			if mask[y*cycW+x] != 0 {
				n++
			}
		}
	}
	return n
}

// CleanupMask removes small islands and nearly empty cells.
func CleanupMask(mask []byte, minIsland, minCell int) int {
	removed := 0
	for cy := 0; cy < 25; cy++ {
		for cx := 0; cx < 40; cx++ {
			if n := maskCellCount(mask, cx, cy); n > 0 && n < minCell {
				removed += SetMaskCell(mask, cx, cy, 0)
			}
		}
	}
	seen := make([]bool, cycW*cycH)
	for s := range mask {
		if mask[s] == 0 || seen[s] {
			continue
		}
		comp := []int{s}
		seen[s] = true
		for k := 0; k < len(comp); k++ {
			i := comp[k]
			x, y := i%cycW, i/cycW
			var nb []int
			if x > 0 {
				nb = append(nb, i-1)
			}
			if x < cycW-1 {
				nb = append(nb, i+1)
			}
			if y > 0 {
				nb = append(nb, i-cycW)
			}
			if y < cycH-1 {
				nb = append(nb, i+cycW)
			}
			for _, j := range nb {
				if mask[j] != 0 && !seen[j] {
					seen[j] = true
					comp = append(comp, j)
				}
			}
		}
		if len(comp) < minIsland {
			for _, i := range comp {
				mask[i] = 0
			}
			removed += len(comp)
		}
	}
	return removed
}

// SnapMaskToCells: cells at least half marked become full, the others empty.
func SnapMaskToCells(mask []byte, threshold int) (added, removed int) {
	for cy := 0; cy < 25; cy++ {
		for cx := 0; cx < 40; cx++ {
			n := maskCellCount(mask, cx, cy)
			if n == 0 || n == 32 {
				continue
			}
			if n >= threshold {
				added += SetMaskCell(mask, cx, cy, 1)
			} else {
				removed += SetMaskCell(mask, cx, cy, 0)
			}
		}
	}
	return
}

// --- project file (.d64cc, compatible with C64 Color Cycling) --------------------------------

type d64ccRegion struct {
	Name        string      `json:"name"`
	Mode        string      `json:"mode"`
	Chain       []int       `json:"chain"`
	Speed       int         `json:"speed"`
	Direction   string      `json:"direction"`
	Seed        int         `json:"seed"`
	Streaks     bool        `json:"streaks"`
	Colors      []int       `json:"colors"`
	Steps       []CycleStep `json:"steps"`
	RowOffset   int         `json:"rowOffset"`
	ColOffset   int         `json:"colOffset"`
	StartOffset int         `json:"startOffset"`
	Enabled     *bool       `json:"enabled"`
	Overlay     string      `json:"overlay"`
	Mask        string      `json:"mask"`
}

type d64ccFile struct {
	Format   string `json:"format"`
	Version  int    `json:"version"`
	App      string `json:"app"`
	Name     string `json:"name"`
	Settings struct {
		BorderColor *int   `json:"borderColor"`
		Compress    *bool  `json:"compress"`
		Video       string `json:"video"`
	} `json:"settings"`
	Original string        `json:"original"`
	Image    string        `json:"image"`
	Regions  []d64ccRegion `json:"regions"`
}

func packMask(m []byte) []byte {
	out := make([]byte, cycW*cycH/8)
	for i, v := range m {
		if v != 0 {
			out[i>>3] |= 0x80 >> (i & 7)
		}
	}
	return out
}

func unpackMask(u []byte) []byte {
	m := make([]byte, cycW*cycH)
	for i := range m {
		if i>>3 < len(u) {
			m[i] = (u[i>>3] >> (7 - (i & 7))) & 1
		}
	}
	return m
}

// LoadCycleProject reads a .d64cc file.
func LoadCycleProject(data []byte) (*CycleProject, error) {
	var f d64ccFile
	if err := json.Unmarshal(data, &f); err != nil || f.Format != "c64-color-cycling" {
		return nil, errors.New("not a color cycling project (.d64cc)")
	}
	if f.Version > 2 {
		return nil, errors.New("the project was saved by a newer version")
	}
	dec := func(s string) (CycleImage, error) {
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return CycleImage{}, err
		}
		return ParseCycleKoala(b)
	}
	p := &CycleProject{Name: f.Name, Border: -1, Compress: true, Video: "PAL"}
	if p.Name == "" {
		p.Name = "Unbenannt"
	}
	var err error
	if p.Original, err = dec(f.Original); err != nil {
		return nil, err
	}
	if p.Image, err = dec(f.Image); err != nil {
		return nil, err
	}
	if f.Settings.BorderColor != nil {
		p.Border = *f.Settings.BorderColor & 15
	}
	if f.Settings.Compress != nil {
		p.Compress = *f.Settings.Compress
	}
	if f.Settings.Video != "" {
		p.Video = f.Settings.Video
	}
	for i, r := range f.Regions {
		n := NewCycleRegion(i, nil)
		n.Name, n.Mode = r.Name, "cycle"
		if r.Mode == "steps" {
			n.Mode = "steps"
		}
		n.Chain, n.Speed, n.Direction, n.Seed, n.Streaks = r.Chain, r.Speed, r.Direction, r.Seed, r.Streaks
		if n.Chain == nil {
			n.Chain = []int{}
		}
		if n.Speed == 0 {
			n.Speed = 4
		}
		if n.Direction == "" {
			n.Direction = "forward"
		}
		if n.Seed == 0 {
			n.Seed = 1
		}
		n.Colors = r.Colors
		for _, s := range r.Steps {
			fr := s.Frames
			if fr == 0 {
				fr = 1
			}
			n.Steps = append(n.Steps, CycleStep{Frames: fr, Targets: append([]int(nil), s.Targets...)})
		}
		n.RowOffset, n.ColOffset, n.StartOffset = r.RowOffset, r.ColOffset, r.StartOffset
		n.Enabled = r.Enabled == nil || *r.Enabled
		if r.Overlay != "" {
			n.Overlay = r.Overlay
		}
		mb, err := base64.StdEncoding.DecodeString(r.Mask)
		if err != nil {
			return nil, err
		}
		n.Mask = unpackMask(mb)
		p.Regions = append(p.Regions, n)
	}
	return p, nil
}

// Marshal writes the project as .d64cc (readable by C64 Color Cycling).
func (p *CycleProject) Marshal() ([]byte, error) {
	var f d64ccFile
	f.Format, f.Version, f.App, f.Name = "c64-color-cycling", 2, "C64 DPainter 1.3.1", p.Name
	if p.Border >= 0 {
		b := p.Border
		f.Settings.BorderColor = &b
	}
	c := p.Compress
	f.Settings.Compress = &c
	f.Settings.Video = p.Video
	f.Original = base64.StdEncoding.EncodeToString(p.Original.KoalaBytes())
	f.Image = base64.StdEncoding.EncodeToString(p.Image.KoalaBytes())
	for _, r := range p.Regions {
		en := r.Enabled
		f.Regions = append(f.Regions, d64ccRegion{Name: r.Name, Mode: r.Mode, Chain: r.Chain, Speed: r.Speed, Direction: r.Direction,
			Seed: r.Seed, Streaks: r.Streaks, Colors: r.Colors, Steps: r.Steps, RowOffset: r.RowOffset, ColOffset: r.ColOffset,
			StartOffset: r.StartOffset, Enabled: &en, Overlay: r.Overlay, Mask: base64.StdEncoding.EncodeToString(packMask(r.Mask))})
	}
	return json.MarshalIndent(f, "", "  ")
}

// UnmarshalJSON reads a step; missing or null targets mean "unchanged" (-1).
func (s *CycleStep) UnmarshalJSON(b []byte) error {
	var raw struct {
		Frames  float64    `json:"frames"`
		Targets []*float64 `json:"targets"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	s.Frames = int(raw.Frames)
	s.Targets = nil
	for _, t := range raw.Targets {
		if t == nil {
			s.Targets = append(s.Targets, -1)
		} else {
			s.Targets = append(s.Targets, int(*t))
		}
	}
	return nil
}
