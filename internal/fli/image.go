package fli

import (
	"image"
	"image/color"
	"math"
)

// Picture size of all modes.
const W, H = 320, 200

// Adjust: "Prepare" – brightness -100..100, contrast -100..100, gamma % (100 neutral), saturation % (100 neutral).
type Adjust struct {
	Brightness, Contrast, Gamma, Saturation int
}

// NeutralAdjust changes nothing.
var NeutralAdjust = Adjust{0, 0, 100, 100}

// AdjustedRGB: 320×200 RGB pixels (0xRRGGBB) as float RGB, adjusted if enabled (C64GfxLib ImageAdjust).
func AdjustedRGB(px []uint32, s Adjust, enabled bool) []float32 {
	out := make([]float32, len(px)*3)
	contrast := (100 + float32(s.Contrast)) / 100
	contrast = contrast * contrast
	gamma := float32(math.Max(0.05, float64(float32(s.Gamma)/100)))
	sat := float32(s.Saturation) / 100
	bright := float32(s.Brightness) * 1.28
	for i, c := range px {
		r, g, b := float32((c>>16)&0xFF), float32((c>>8)&0xFF), float32(c&0xFF)
		if enabled {
			if gamma != 1 {
				r = float32(255.0 * math.Pow(float64(r)/255.0, 1.0/float64(gamma)))
				g = float32(255.0 * math.Pow(float64(g)/255.0, 1.0/float64(gamma)))
				b = float32(255.0 * math.Pow(float64(b)/255.0, 1.0/float64(gamma)))
			}
			r = (r-128)*contrast + 128 + bright
			g = (g-128)*contrast + 128 + bright
			b = (b-128)*contrast + 128 + bright
			l := luma(r, g, b)
			r = l + (r-l)*sat
			g = l + (g-l)*sat
			b = l + (b-l)*sat
		}
		out[i*3] = clampF(r)
		out[i*3+1] = clampF(g)
		out[i*3+2] = clampF(b)
	}
	return out
}

// HalveWidth averages neighbouring pixels (multicolour pixels).
func HalveWidth(rgb []float32, w, h int) []float32 {
	nw := w / 2
	out := make([]float32, nw*h*3)
	for y := 0; y < h; y++ {
		for x := 0; x < nw; x++ {
			for c := 0; c < 3; c++ {
				out[(y*nw+x)*3+c] = (rgb[(y*w+2*x)*3+c] + rgb[(y*w+2*x+1)*3+c]) * 0.5
			}
		}
	}
	return out
}

// FloatToRGB: float RGB back to 0xRRGGBB pixels.
func FloatToRGB(rgb []float32) []uint32 {
	out := make([]uint32, len(rgb)/3)
	for i := range out {
		out[i] = uint32(clampF(rgb[i*3]))<<16 | uint32(clampF(rgb[i*3+1]))<<8 | uint32(clampF(rgb[i*3+2]))
	}
	return out
}

// RGBImage: pixels (0xRRGGBB) in an image.RGBA.
func RGBImage(px []uint32, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, c := range px {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = uint8(c>>16), uint8(c>>8), uint8(c), 255
	}
	return img
}

// Source: any picture as 0xRRGGBB pixels (transparent parts become white, like FlipperJ).
type Source struct {
	W, H int
	Px   []uint32
}

// SourceFrom converts an image.
func SourceFrom(img image.Image) *Source {
	b := img.Bounds()
	s := &Source{W: b.Dx(), H: b.Dy(), Px: make([]uint32, b.Dx()*b.Dy())}
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			c := color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
			a := uint32(c.A)
			mix := func(v uint8) uint32 { return (uint32(v)*a + 255*(255-a) + 127) / 255 }
			s.Px[y*s.W+x] = mix(c.R)<<16 | mix(c.G)<<8 | mix(c.B)
		}
	}
	return s
}

func (s *Source) at(x, y int) uint32 {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= s.W {
		x = s.W - 1
	}
	if y >= s.H {
		y = s.H - 1
	}
	return s.Px[y*s.W+x]
}
