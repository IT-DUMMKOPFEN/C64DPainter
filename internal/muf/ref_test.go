package muf

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// readBMP24 reads a 24-bit BMP as Mufflon does (320×200 RGB).
func readBMP24(t testing.TB, p string) []byte {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	w := int(b[18]) | int(b[19])<<8
	h := int(int32(uint32(b[22]) | uint32(b[23])<<8 | uint32(b[24])<<16 | uint32(b[25])<<24))
	off := int(b[10]) | int(b[11])<<8
	flip := h < 0
	if flip {
		h = -h
	}
	pad := (w*3 + 3) &^ 3
	out := make([]byte, xres*yres*3)
	for row := 0; row < h; row++ {
		y := h - 1 - row
		if flip {
			y = row
		}
		for x := 0; x < w && x < xres; x++ {
			s := off + row*pad + x*3
			if y < yres {
				out[(y*xres+x)*3], out[(y*xres+x)*3+1], out[(y*xres+x)*3+2] = b[s+2], b[s+1], b[s]
			}
		}
	}
	return out
}

func diffCount(a, b []byte) int {
	n := 0
	for i := range a {
		if i >= len(b) || a[i] != b[i] {
			n++
		}
	}
	return n + max(0, len(b)-len(a))
}

// TestAgainstC compares with the outputs of the original mufflon3 (MUF_REF = folder made by run.sh).
func TestAgainstC(t *testing.T) {
	dir := os.Getenv("MUF_REF")
	if dir == "" {
		t.Skip("MUF_REF not set")
	}
	var cases map[string][2]string
	b, err := os.ReadFile(filepath.Join(dir, "..", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	json.Unmarshal(b, &cases)
	only := os.Getenv("MUF_CASE")
	for n, c := range cases {
		if only != "" && !strings.Contains(","+only+",", ","+n+",") {
			continue
		}
		d := filepath.Join(dir, n)
		ext := filepath.Ext(c[0])
		o, _, err := ParseArgs(strings.Fields(c[1]))
		if err != nil {
			t.Fatal(n, err)
		}
		var in []byte
		if o.In == InRGB {
			in = readBMP24(t, filepath.Join(d, "in"+ext))
		} else {
			in, _ = os.ReadFile(filepath.Join(d, "in"+ext))
		}
		t0 := time.Now()
		r, err := Convert(in, o, nil)
		if err != nil {
			t.Fatal(n, err)
		}
		el := time.Since(t0)
		if o.Out == OutBMP {
			want := readBMP24(t, filepath.Join(d, "out.bmp"))
			if k := diffCount(r.Prepared, want); k > 0 {
				t.Errorf("%s: prepared differs in %d bytes", n, k)
			} else {
				t.Logf("%s ok (%v)", n, el)
			}
			continue
		}
		oe := ".nuf"
		if o.Out == OutMUIFLI {
			oe = ".mui"
		}
		want, _ := os.ReadFile(filepath.Join(d, "out"+oe))
		ok := true
		if !bytes.Equal(r.File, want) {
			ok = false
			t.Errorf("%s: %s differs in %d bytes", n, oe, diffCount(r.File, want))
		}
		for _, m := range []struct {
			name string
			got  []byte
		}{{"result", r.Rendered}, {"errormap", r.ErrorMap}, {"flickermap", r.FlickMap}} {
			if m.got == nil {
				continue
			}
			w := readBMP24(t, filepath.Join(d, "out_"+m.name+".bmp"))
			if k := diffCount(m.got, w); k > 0 {
				ok = false
				t.Errorf("%s: %s differs in %d bytes", n, m.name, k)
			}
		}
		if ok {
			t.Logf("%s ok (%v)", n, el)
		}
	}
}

func TestProgramACME(t *testing.T) {
	acme := "/tmp/claude-0/acme-src/src/acme"
	if _, err := os.Stat(acme); err != nil {
		t.Skip("no acme")
	}
	for _, f := range []string{"/tmp/claude-0/mcase/q/n5/out.nuf", "/tmp/claude-0/mcase/q/m1/out.mui"} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		p, err := BuildProgram(b, "pic")
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "pic.asm"), []byte(p.ACME), 0o644)
		out, err := exec.Command(acme, "-f", "cbm", "-o", filepath.Join(dir, "x.prg"), filepath.Join(dir, "pic.asm")).CombinedOutput()
		if err != nil {
			t.Fatal(string(out))
		}
		x, _ := os.ReadFile(filepath.Join(dir, "x.prg"))
		if !bytes.Equal(x, p.PRG) {
			t.Fatal("acme differs")
		}
		load := int(b[0]) | int(b[1])<<8
		if !bytes.Equal(p.PRG[2+load-0x0801:], b[2:]) {
			t.Fatal("data not in place")
		}
		t.Logf("%s: %d bytes, ok", f, len(p.PRG))
	}
}
