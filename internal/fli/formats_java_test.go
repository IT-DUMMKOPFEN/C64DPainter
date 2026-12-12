package fli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Reads the files of $FLI_FMT_REF with ReadC64 and compares with the *.out files the Java original wrote.
func TestFormatsAgainstJava(t *testing.T) {
	dir := os.Getenv("FLI_FMT_REF")
	if dir == "" {
		t.Skip("FLI_FMT_REF not set")
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*"))
	for _, p := range names {
		if strings.HasSuffix(p, ".out") {
			continue
		}
		want, err := os.ReadFile(p + ".out")
		if err != nil {
			continue
		}
		d, _ := os.ReadFile(p)
		var sb strings.Builder
		pic, err := ReadC64(filepath.Base(p), d)
		if err != nil {
			sb.WriteString("ERROR")
		} else {
			mc := "false"
			if pic.Multicolor {
				mc = "true"
			}
			sb.WriteString(pic.Format + " " + mc + "\n")
			for _, v := range pic.Frame1 {
				sb.WriteByte(byte('a' + v))
			}
			sb.WriteString("\n")
			for _, v := range pic.Frame2 {
				sb.WriteByte(byte('a' + v))
			}
		}
		if sb.String() != string(want) {
			t.Errorf("%s: differs (%q…)", filepath.Base(p), strings.SplitN(sb.String(), "\n", 2)[0])
		}
	}
}
