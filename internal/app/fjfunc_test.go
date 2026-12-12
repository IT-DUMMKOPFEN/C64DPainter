package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"c64dpainter/internal/fli"
)

type fjHost struct {
	nullHost
	save string
	open string
}

func (h *fjHost) WriteFile(p string, d []byte) error { return os.WriteFile(p, d, 0o644) }
func (h *fjHost) SaveFile(string, []Filter, string, string, string) (string, bool) {
	return h.save, h.save != ""
}
func (h *fjHost) OpenFile(string, []Filter, string) (string, bool) { return h.open, h.open != "" }

func TestFlipperJFiles(t *testing.T) {
	a := newTestApp(t)
	h := &fjHost{}
	a.host = h
	dir := t.TempDir()
	a.set.FlipperJ = defaultFJSettings()
	a.set.FlipperJ.ProjectDir = filepath.Join(dir, "Projects")
	pic, _ := os.ReadFile("../fli/testdata/test320.png")
	os.WriteFile(filepath.Join(dir, "sun.png"), pic, 0o644)
	a.openFlipperJ()
	a.fjLoadPicture(filepath.Join(dir, "sun.png"), nil, true)
	e := a.fj
	for _, mode := range []fli.Mode{fli.FLI, fli.NUFLI, fli.MUIFLI} {
		e.st.Mode = mode
		e.st.WriteRaw = true
		a.fjConvertOrCancel()
		fjRun(a, 3)
		if e.saveAfter || !e.upToDate() {
			t.Fatal("not converted", mode)
		}
		ents, _ := os.ReadDir(dir)
		var names []string
		for _, x := range ents {
			names = append(names, x.Name())
		}
		t.Log(mode, names, e.status)
	}
	e.st.Mode = fli.AFLI
	e.st.Contrast = 20
	e.st.Fit.Fill = 0x123456
	fjRun(a, 3)
	if !a.fjSaveProject(false) {
		t.Fatal("save")
	}
	fjRun(a, 3)
	pf := e.projFile
	b, _ := os.ReadFile(pf)
	t.Logf("%s\n%s", pf, b)
	ex, _ := os.ReadDir(filepath.Join(filepath.Dir(pf), "export"))
	for _, x := range ex {
		t.Log("export:", x.Name())
	}
	// acme
	if acme := "/tmp/claude-0/acme-src/src/acme"; fileExists(acme) {
		base := filepath.Join(filepath.Dir(pf), "export", "sun")
		out := filepath.Join(dir, "x.prg")
		if o, err := exec.Command(acme, "-f", "cbm", "-o", out, base+".asm").CombinedOutput(); err != nil {
			t.Fatal(string(o), err)
		}
		x, _ := os.ReadFile(out)
		y, _ := os.ReadFile(base + ".prg")
		if !bytes.Equal(x, y) {
			t.Fatal("acme differs")
		}
	}
	st := e.st
	a.fj = nil
	a.openFlipperJ()
	a.fjLoadProject(pf)
	if a.fj.st != st {
		t.Fatalf("state\n%+v\n%+v", a.fj.st, st)
	}
	if a.fj.dirty() {
		t.Fatal("dirty after load")
	}
	// undo
	a.fj.st.Gamma = 150
	fjRun(a, 1)
	a.fjUndo()
	if a.fj.st.Gamma != st.Gamma {
		t.Fatal("undo")
	}
	t.Log(a.fj.redoLabel())
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func TestFJProperties(t *testing.T) {
	src := "#FlipperJ project\n#Mon Nov 23\napp=FlipperJ\nmenu.file.crop=;FIT;AREA;PAL;000000\npicture=import/a b.png\nsrc.title=Pepto (PAL)|000000,FFFFFF\nx\\:y=1\\=2\n"
	p := fjReadProperties([]byte(src))
	if p["picture"] != "import/a b.png" || p["x:y"] != "1=2" || p["menu.file.crop"] != ";FIT;AREA;PAL;000000" {
		t.Fatalf("%q", p)
	}
	q := fjReadProperties(fjWriteProperties(p, "c"))
	for k, v := range p {
		if q[k] != v {
			t.Fatal(k, q[k])
		}
	}
}

func fjRun(a *App, n int) {
	for i := 0; i < n; i++ {
		a.Tick(a.now + 100)
		a.Frame()
		if a.fj.job != nil {
			time.Sleep(50 * time.Millisecond)
			i--
			if i < -400 {
				break
			}
		}
	}
}
