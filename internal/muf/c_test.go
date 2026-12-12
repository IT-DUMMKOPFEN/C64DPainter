package muf

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The checksums in testdata/c_ref.sha256 come from the original mufflon3.c (compiled with gcc, pow computed
// correctly rounded) for the cases in testdata/cases.json. The slow cases run only with MUF_SLOW=1.
var fastCases = map[string]bool{"n2": true, "n4": true, "n5": true, "n9": true, "p1": true, "p2": true, "p3": true,
	"m1": true, "m2": true, "m5": true}

func pngRGB(t *testing.T, p string) []byte {
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	rgba := image.NewRGBA(image.Rect(0, 0, xres, yres))
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	out := make([]byte, xres*yres*3)
	for i := 0; i < xres*yres; i++ {
		copy(out[i*3:i*3+3], rgba.Pix[i*4:i*4+3])
	}
	return out
}

func TestAgainstOriginal(t *testing.T) {
	var cases map[string][2]string
	b, _ := os.ReadFile("testdata/cases.json")
	if err := json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	f, _ := os.Open("testdata/c_ref.sha256")
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Fields(sc.Text())
		if len(p) == 3 {
			want[p[0]+" "+p[1]] = p[2]
		}
	}
	f.Close()
	slow := os.Getenv("MUF_SLOW") != ""
	sum := func(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
	for n, c := range cases {
		if !fastCases[n] && !slow {
			continue
		}
		if _, ok := want[n+" file"]; !ok {
			if _, ok := want[n+" prepared"]; !ok {
				continue
			}
		}
		o, _, err := ParseArgs(strings.Fields(c[1]))
		if err != nil {
			t.Fatal(err)
		}
		var in []byte
		switch c[0] {
		case "a.bmp":
			in = pngRGB(t, "../fli/testdata/test320.png")
		case "b.bmp", "c.bmp":
			in = pngRGB(t, filepath.Join("testdata", strings.TrimSuffix(c[0], ".bmp")+".png"))
		default:
			in, _ = os.ReadFile(filepath.Join("testdata", c[0]))
		}
		r, err := Convert(in, o, nil)
		if err != nil {
			t.Fatal(n, err)
		}
		check := func(what string, b []byte) {
			if w, ok := want[n+" "+what]; ok && sum(b) != w {
				t.Errorf("%s: %s differs from the original", n, what)
			}
		}
		if o.Out == OutBMP {
			check("prepared", r.Prepared)
			continue
		}
		check("file", r.File)
		check("result", r.Rendered)
		check("errormap", r.ErrorMap)
		if r.FlickMap != nil {
			check("flickermap", r.FlickMap)
		}
	}
}
