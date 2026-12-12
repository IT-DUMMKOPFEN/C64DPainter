package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mufRun(a *App, n int) {
	for i := 0; i < n; i++ {
		a.Tick(a.now + 200)
		a.Frame()
		if e := a.mf; e.pjob != nil || e.cjob != nil {
			time.Sleep(50 * time.Millisecond)
			i--
			if i < -4000 {
				break
			}
		}
	}
}

// TestMufflonWindow: open, convert NUFLI and MUIFLI, write the files, undo, drazlace input.
func TestMufflonWindow(t *testing.T) {
	a := newTestApp(t)
	a.host = &fjHost{}
	dir := t.TempDir()
	pic, _ := os.ReadFile("../fli/testdata/test320.png")
	os.WriteFile(filepath.Join(dir, "sun.png"), pic, 0o644)
	a.openMufflon()
	a.mufLoadPicture(filepath.Join(dir, "sun.png"))
	mufRun(a, 3)
	e := a.mf
	if e.prep == nil {
		t.Fatal("no pre-convert preview")
	}
	e.st.Tab = 1
	a.mufConvertOrCancel()
	mufRun(a, 3)
	if !e.upToDate() || e.res.FlickMap == nil {
		t.Fatal("MUIFLI not converted")
	}
	for _, f := range []string{"sun.mui", "sun.prg", "sun.asm"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatal(f, "missing")
		}
	}
	mui, _ := os.ReadFile(filepath.Join(dir, "sun.mui"))
	prg, _ := os.ReadFile(filepath.Join(dir, "sun.prg"))
	if !bytes.Contains(prg, mui[2:]) {
		t.Fatal(".prg does not contain the picture")
	}
	e.tab().Gamma = 150
	mufRun(a, 1)
	if e.upToDate() {
		t.Fatal("result should be outdated")
	}
	a.mufUndo()
	if e.tab().Gamma != 100 || !e.upToDate() {
		t.Fatal("undo")
	}
	if !strings.Contains(e.cmdLine(), "--otype muifli") {
		t.Fatal(e.cmdLine())
	}
	d, _ := os.ReadFile("../muf/testdata/d.drl")
	os.WriteFile(filepath.Join(dir, "d.drl"), d, 0o644)
	a.mufLoadPicture(filepath.Join(dir, "d.drl"))
	if e.raw == nil || e.src != nil {
		t.Fatal("drazlace input")
	}
	mufRun(a, 3)
	a.closeMufflon()
	a.Frame()
}

// TestMufflonCLI: the command line gives the files of the original mufflon3.
func TestMufflonCLI(t *testing.T) {
	dir := t.TempDir()
	var out strings.Builder
	args := strings.Fields("--itype bmp --otype muifli --src-palette pepto --dest-palette pepto --bugcol 0 ../muf/testdata/c.png -o")
	if MufflonCLI(append(args, filepath.Join(dir, "m1.mui")), &out) != 0 {
		t.Fatal(out.String())
	}
	if !strings.Contains(out.String(), "itsdone") {
		t.Fatal(out.String())
	}
	b, _ := os.ReadFile(filepath.Join(dir, "m1.mui"))
	h := sha256.Sum256(b)
	if hex.EncodeToString(h[:]) != "64d72541371a5547890b452975e378ccdacf7192e7fe87936fc8cce21548f877" {
		t.Fatal("m1.mui differs from the original")
	}
	for _, f := range []string{"m1.prg", "m1.asm", "m1_result.bmp", "m1_errormap.bmp", "m1_flickermap.bmp"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatal(f, "missing")
		}
	}
}
