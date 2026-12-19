// Package d64 reads and writes C64 disk images (.d64, 35 tracks, 1541 format): the directory
// with its files, the disk name and ID. Writing makes a new image: the files are laid out
// again (interleave 10, directory interleave 3), so special formats (own loaders, files linked
// to the same sectors) are not kept.
package d64

import (
	"errors"
	"fmt"
)

// File types.
const (
	DEL = 0
	SEQ = 1
	PRG = 2
	USR = 3
	REL = 4
)

// TypeNames as shown in the directory.
var TypeNames = [...]string{"DEL", "SEQ", "PRG", "USR", "REL"}

// File is one directory entry.
type File struct {
	Name   []byte // PETSCII, up to 16 bytes
	Type   int
	Closed bool // (unclosed files show with "*")
	Locked bool // ("<")
	Data   []byte
	Blocks int // shown size of entries without data (DEL lines of directory art)
}

// Size: the blocks the file takes (as shown in the directory).
func (f *File) Size() int {
	if len(f.Data) == 0 {
		return f.Blocks
	}
	return (len(f.Data) + 253) / 254
}

// Disk is the content of a disk image.
type Disk struct {
	Name  []byte // PETSCII, up to 16
	ID    []byte // up to 5 bytes (usually 2 + $A0 + "2A")
	Files []*File
}

const (
	Tracks    = 35
	ImageSize = 174848
	dirTrack  = 18
)

// SectorsOf: sectors of track t (1..35).
func SectorsOf(t int) int {
	switch {
	case t <= 17:
		return 21
	case t <= 24:
		return 19
	case t <= 30:
		return 18
	}
	return 17
}

// offset of track t, sector s in the image.
func offset(t, s int) int {
	o := 0
	for i := 1; i < t; i++ {
		o += SectorsOf(i) * 256
	}
	return o + s*256
}

// TotalFree: blocks free on an empty disk.
const TotalFree = 664

// New: an empty disk.
func New(name, id string) *Disk {
	return &Disk{Name: ASCIIToPETSCII(name), ID: ASCIIToPETSCII(id)}
}

// Free: blocks still free with the files of the disk.
func (d *Disk) Free() int {
	n := TotalFree
	for _, f := range d.Files {
		if len(f.Data) > 0 {
			n -= f.Size()
		}
	}
	return n
}

// Read reads a .d64 image (35 tracks, with or without error bytes; 40 tracks are read as 35).
func Read(img []byte) (*Disk, error) {
	if len(img) < ImageSize {
		return nil, errors.New("not a D64 image (too short)")
	}
	sec := func(t, s int) []byte {
		if t < 1 || t > Tracks || s < 0 || s >= SectorsOf(t) {
			return nil
		}
		o := offset(t, s)
		return img[o : o+256]
	}
	bam := sec(18, 0)
	d := &Disk{Name: trimA0(bam[0x90:0xA0]), ID: trimA0(bam[0xA2:0xA7])}
	seen := map[int]bool{}
	t, s := int(bam[0]), int(bam[1])
	if t == 0 {
		t, s = 18, 1
	}
	for t != 0 {
		if seen[t*256+s] {
			break
		}
		seen[t*256+s] = true
		b := sec(t, s)
		if b == nil {
			return d, errors.New("the directory is damaged")
		}
		for e := 0; e < 8; e++ {
			en := b[e*32 : e*32+32]
			typ := en[2]
			if typ == 0 && en[3] == 0 && en[5] == 0 {
				continue // empty entry
			}
			f := &File{Name: trimA0(en[5:21]), Type: int(typ & 7), Closed: typ&0x80 != 0, Locked: typ&0x40 != 0,
				Blocks: int(en[30]) | int(en[31])<<8}
			if f.Type > REL {
				f.Type = USR
			}
			if typ&0x80 == 0 && typ&7 == 0 {
				continue // scratched
			}
			if f.Type != DEL && en[3] != 0 {
				data, err := chain(sec, int(en[3]), int(en[4]))
				if err != nil {
					return d, fmt.Errorf("%s: %v", PETSCIIToASCII(f.Name), err)
				}
				f.Data = data
			}
			d.Files = append(d.Files, f)
		}
		t, s = int(b[0]), int(b[1])
	}
	return d, nil
}

func chain(sec func(t, s int) []byte, t, s int) ([]byte, error) {
	var out []byte
	seen := map[int]bool{}
	for t != 0 {
		if seen[t*256+s] {
			return out, errors.New("the file links in a circle")
		}
		seen[t*256+s] = true
		b := sec(t, s)
		if b == nil {
			return out, errors.New("the file points outside the disk")
		}
		if b[0] == 0 {
			n := int(b[1])
			if n < 1 {
				n = 1
			}
			out = append(out, b[2:n+1]...)
			break
		}
		out = append(out, b[2:]...)
		t, s = int(b[0]), int(b[1])
	}
	return out, nil
}

func trimA0(b []byte) []byte {
	n := len(b)
	for n > 0 && b[n-1] == 0xA0 {
		n--
	}
	return append([]byte(nil), b[:n]...)
}

func padA0(b []byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = 0xA0
	}
	copy(out, b[:min(len(b), n)])
	return out
}

// Write makes the .d64 image (174848 bytes).
func (d *Disk) Write() ([]byte, error) {
	img := make([]byte, ImageSize)
	used := make([][]bool, Tracks+1)
	for t := 1; t <= Tracks; t++ {
		used[t] = make([]bool, SectorsOf(t))
	}
	used[18][0] = true
	sec := func(t, s int) []byte { o := offset(t, s); return img[o : o+256] }
	// directory sectors: 8 entries each, track 18 interleave 3
	nDir := max(1, (len(d.Files)+7)/8)
	if nDir > 18 {
		return nil, errors.New("too many files: a 1541 directory holds 144")
	}
	dirSecs := []int{}
	s := 1
	for len(dirSecs) < nDir {
		for used[18][s] {
			s = (s + 1) % SectorsOf(18)
		}
		used[18][s] = true
		dirSecs = append(dirSecs, s)
		s = (s + 3) % SectorsOf(18)
	}
	// track order for files: 17, 19, 16, 20, … (close to the directory)
	var order []int
	for i := 1; i <= 17; i++ {
		order = append(order, 18-i)
		if 18+i <= Tracks {
			order = append(order, 18+i)
		}
	}
	ti, ns := 0, 0
	alloc := func() (int, int, bool) {
		for ti < len(order) {
			t := order[ti]
			n := SectorsOf(t)
			for k := 0; k < n; k++ {
				c := (ns + k) % n
				if !used[t][c] {
					used[t][c] = true
					ns = (c + 10) % n
					return t, c, true
				}
			}
			ti++
			ns = 0
		}
		return 0, 0, false
	}
	type entryPos struct{ t, s int }
	starts := make([]entryPos, len(d.Files))
	for i, f := range d.Files {
		if len(f.Data) == 0 {
			continue
		}
		var prevT, prevS int
		for o := 0; o < len(f.Data); o += 254 {
			t, s, ok := alloc()
			if !ok {
				return nil, fmt.Errorf("the disk is full (%s)", PETSCIIToASCII(f.Name))
			}
			if o == 0 {
				starts[i] = entryPos{t, s}
			} else {
				p := sec(prevT, prevS)
				p[0], p[1] = byte(t), byte(s)
			}
			b := sec(t, s)
			n := copy(b[2:], f.Data[o:])
			b[0], b[1] = 0, byte(n+1)
			prevT, prevS = t, s
		}
	}
	// directory
	for k, ds := range dirSecs {
		b := sec(18, ds)
		if k+1 < len(dirSecs) {
			b[0], b[1] = 18, byte(dirSecs[k+1])
		} else {
			b[0], b[1] = 0, 0xFF
		}
		for e := 0; e < 8; e++ {
			i := k*8 + e
			if i >= len(d.Files) {
				break
			}
			f := d.Files[i]
			en := b[e*32 : e*32+32]
			typ := byte(f.Type & 7)
			if f.Closed || len(f.Data) > 0 || f.Type == DEL {
				typ |= 0x80
			}
			if f.Locked {
				typ |= 0x40
			}
			en[2] = typ
			en[3], en[4] = byte(starts[i].t), byte(starts[i].s)
			copy(en[5:21], padA0(f.Name, 16))
			sz := f.Size()
			en[30], en[31] = byte(sz), byte(sz>>8)
		}
	}
	// BAM
	bam := sec(18, 0)
	bam[0], bam[1], bam[2], bam[3] = 18, 1, 0x41, 0
	for t := 1; t <= Tracks; t++ {
		e := bam[4*t : 4*t+4]
		free := 0
		for s := 0; s < SectorsOf(t); s++ {
			if !used[t][s] {
				free++
				e[1+s/8] |= 1 << uint(s%8)
			}
		}
		e[0] = byte(free)
	}
	copy(bam[0x90:0xA0], padA0(d.Name, 16))
	bam[0xA0], bam[0xA1] = 0xA0, 0xA0
	id := d.ID
	if len(id) == 0 {
		id = []byte("01")
	}
	idp := padA0(id, 5)
	if len(id) <= 2 {
		idp[3], idp[4] = '2', 'A'
	}
	copy(bam[0xA2:0xA7], idp)
	for i := 0xA7; i <= 0xAA; i++ {
		bam[i] = 0xA0
	}
	return img, nil
}

// BlocksFree of a written image (from the BAM, without track 18).
func BlocksFree(img []byte) int {
	bam := img[offset(18, 0):]
	n := 0
	for t := 1; t <= Tracks; t++ {
		if t != 18 {
			n += int(bam[4*t])
		}
	}
	return n
}

// ASCIIToPETSCII: letters (either case) become the letters of the upper case set; other
// bytes stay.
func ASCIIToPETSCII(s string) []byte {
	var out []byte
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			out = append(out, byte(r-'a'+'A'))
		case r < 128:
			out = append(out, byte(r))
		default:
			out = append(out, '?')
		}
	}
	return out
}

// PETSCIIToASCII: for file names on the PC (letters lower case, others as '_').
func PETSCIIToASCII(b []byte) string {
	out := make([]byte, 0, len(b))
	for _, c := range b {
		switch {
		case c >= 'A' && c <= 'Z':
			out = append(out, c-'A'+'a')
		case c >= 0xC1 && c <= 0xDA:
			out = append(out, c-0xC1+'A')
		case c >= 0x20 && c < 0x7F && c != '/' && c != '\\' && c != ':' && c != '*' && c != '?' && c != '"' && c != '<' && c != '>' && c != '|':
			out = append(out, c)
		default:
			out = append(out, '_')
		}
	}
	return string(out)
}

// ScreenCode: the screen code (upper case / graphics set) the C64 shows for a PETSCII byte.
func ScreenCode(c byte) byte {
	switch {
	case c < 0x20:
		return c + 0x80 // control codes in quotes: reversed letters
	case c < 0x40:
		return c
	case c < 0x60:
		return c - 0x40
	case c < 0x80:
		return c - 0x20
	case c < 0xA0:
		return c + 0x40 // control codes in quotes: reversed graphics
	case c < 0xC0:
		return c - 0x40
	case c == 0xFF:
		return 0x5E
	}
	return c - 0x80
}

// ArtCode: the byte can stand in a file name for directory art (not the quote, RETURN,
// DEL, and not shift-space, which ends a name).
func ArtCode(c byte) bool {
	switch c {
	case 0x22, 0x0D, 0x8D, 0x14, 0xA0, 0x00:
		return false
	}
	return true
}
