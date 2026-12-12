package intro

// Preset: a named colour pattern.
type Preset struct {
	Name   string
	Colors []byte
}

// BarPresets: raster bar patterns, one colour per raster line (repeated over the bar area).
var BarPresets = []Preset{
	{"Blue bars", []byte{6, 6, 14, 14, 3, 1, 1, 3, 14, 14, 6, 6, 0, 0, 0, 0}},
	{"Red bars", []byte{9, 2, 2, 8, 10, 7, 1, 1, 7, 10, 8, 2, 2, 9, 0, 0}},
	{"Green bars", []byte{11, 5, 5, 13, 13, 1, 1, 13, 13, 5, 5, 11, 0, 0, 0, 0}},
	{"Metal bars", []byte{11, 11, 12, 12, 15, 1, 1, 15, 12, 12, 11, 11, 0, 0, 0, 0}},
	{"Purple bars", []byte{6, 4, 4, 10, 10, 1, 1, 10, 10, 4, 4, 6, 0, 0, 0, 0}},
	{"Fire bars", []byte{9, 2, 8, 8, 10, 7, 7, 1, 1, 7, 7, 10, 8, 8, 2, 9}},
	{"Rainbow", []byte{2, 2, 8, 8, 7, 7, 5, 5, 3, 3, 14, 14, 6, 6, 4, 4}},
	{"Blue to white", []byte{6, 6, 6, 14, 14, 14, 3, 3, 3, 1, 1, 1, 3, 3, 14, 14}},
	{"Copper", []byte{9, 9, 2, 8, 8, 10, 15, 7, 1, 7, 15, 10, 8, 8, 2, 9}},
	{"Grey scale", []byte{0, 11, 11, 12, 12, 15, 15, 1, 1, 15, 15, 12, 12, 11, 11, 0}},
	{"Thin blue lines", []byte{14, 0, 0, 0}},
	{"No bars", nil},
}
