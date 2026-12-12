package fli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Assembles the ACME sources with a real ACME ($ACME) and compares with our PRG files.
func TestACMESourceMatchesPRG(t *testing.T) {
	acme := os.Getenv("ACME")
	if acme == "" {
		t.Skip("ACME not set")
	}
	px := testPicture(t)
	dir := t.TempDir()
	progs := map[string]*Program{}
	tp, err := BuildProgram(TestPicture(), "fli-test")
	if err != nil {
		t.Fatal(err)
	}
	progs["test"] = tp
	for _, c := range jcases {
		if !c.mode.HasPRG() || c.name > "c6" && c.name != "c10" {
			continue
		}
		s := Settings{c.mode, c.src, c.space, c.wu, c.wv, c.luma, c.dither, c.strength, c.bleed, c.serp, c.bug, c.passes, c.bg}
		r, err := Convert(AdjustedRGB(px, c.adj, true), s, nil)
		if err != nil {
			t.Fatal(err)
		}
		p, err := BuildProgram(r, c.name)
		if err != nil {
			t.Fatal(err)
		}
		progs[c.name] = p
	}
	for name, p := range progs {
		src := filepath.Join(dir, name+".asm")
		out := filepath.Join(dir, name+".prg")
		if err := os.WriteFile(src, []byte(p.ACME), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(acme, "--cpu", "6510", "--format", "cbm", "--outfile", out, src)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: acme: %v\n%s", name, err, b)
		}
		got, _ := os.ReadFile(out)
		if !bytes.Equal(got, p.PRG) {
			t.Errorf("%s: ACME output differs at byte %d (%d / %d bytes)", name, firstDiff(got, p.PRG), len(got), len(p.PRG))
		}
	}
}
