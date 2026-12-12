package muf

import (
	"errors"

	"c64dpainter/internal/fli"
)

// Program: a runnable C64 program for a Mufflon file and the ACME source that assembles to the same bytes.
type Program struct {
	PRG  []byte
	ACME string
}

// BuildProgram turns a .nuf or .mui file of Mufflon (with load address) into a program that starts with RUN:
// a BASIC line jumps to the displayer at $3000 that Mufflon writes into every file.
func BuildProgram(file []byte, name string) (*Program, error) {
	if len(file) < 3 {
		return nil, errors.New("empty file")
	}
	load := int(file[0]) | int(file[1])<<8
	if load != 0x2000 && load != 0x2100 {
		return nil, errors.New("not a NUFLI or MUIFLI file of Mufflon")
	}
	data := file[2:]
	kind := "NUFLI"
	if load == 0x2100 {
		kind = "MUIFLI"
	}
	a := fli.NewAsm(0x0801)
	a.Comment("BASIC line: 10 SYS2061")
	a.Bytes(0x0B, 0x08, 0x0A, 0x00, 0x9E)
	a.Text("2061")
	a.Bytes(0x00, 0x00, 0x00)
	a.Note("start the displayer of the picture").Abs("jmp", 0x3000, "")
	a.Raw("\n")
	a.Comment("The " + kind + " picture as Mufflon writes it (" + kind + " editor format), loaded at " +
		hex4(load) + ".\nIt contains its own displayer and speedcode generator at $3000 (SYS 12288).")
	a.Org(load)
	sections := nufliSections
	if load == 0x2100 {
		sections = muifliSections
	}
	pos := 0
	for _, s := range sections {
		if s.off > pos {
			a.Bytes(data[pos:min(s.off, len(data))]...)
			pos = s.off
		}
		if pos >= len(data) {
			break
		}
		a.Raw("\n")
		a.Comment(hex4(load+s.off) + ": " + s.what)
	}
	if pos < len(data) {
		a.Bytes(data[pos:]...)
	}
	return &Program{PRG: a.PRG(), ACME: a.ACME("C64 DPainter – "+kind+" picture made with Mufflon 3.0 (port)\n"+name+".prg: LOAD and RUN", name+".prg")}, nil
}

type section struct {
	off  int
	what string
}

// Rough map of the files (offsets from the load address), for the comments of the source.
var nufliSections = []section{
	{0x0000, "screens, sprite colour tables, sprite pointers and sprite data"},
	{0x1000, "displayer code (start $3000)"},
	{0x1400, "bitmap, lines 128-199"},
	{0x1f40, "displayer code"},
	{0x2000, "screens, sprite data, displayer code"},
	{0x4000, "bitmap, lines 0-127"},
	{0x5400, "sprite data"},
}

var muifliSections = []section{
	{0x0000, "frame 1: screens, sprite colour tables, sprite pointers and sprite data"},
	{0x0f00, "displayer code (start $3000)"},
	{0x1300, "frame 1: bitmap, lines 128-199"},
	{0x2000, "frame 1: screens and sprite data"},
	{0x3f00, "frame 1: bitmap, lines 0-127"},
	{0x5600, "frame 2 data (moved into place by the displayer)"},
	{0x8000, "frame 2: screens, sprite colour tables, sprite pointers and sprite data"},
	{0x8f00, "displayer code, frame 2"},
}

func hex4(v int) string {
	const h = "0123456789ABCDEF"
	return "$" + string([]byte{h[v>>12&15], h[v>>8&15], h[v>>4&15], h[v&15]})
}
