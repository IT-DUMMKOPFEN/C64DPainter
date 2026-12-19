package d64

import (
	"bytes"
	"os"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	d := New("MY DISK", "C6")
	big := make([]byte, 30000)
	for i := range big {
		big[i] = byte(i * 7)
	}
	d.Files = append(d.Files,
		&File{Name: ASCIIToPETSCII("viewer"), Type: PRG, Data: []byte{1, 8, 3, 4, 5}},
		&File{Name: []byte{0x12, 0xA6, 0x60, 0x7E}, Type: DEL},
		&File{Name: ASCIIToPETSCII("big"), Type: PRG, Data: big},
		&File{Name: ASCIIToPETSCII("exact"), Type: SEQ, Data: make([]byte, 254)},
	)
	for i := 0; i < 20; i++ {
		d.Files = append(d.Files, &File{Name: []byte{0x60 + byte(i)}, Type: DEL})
	}
	img, err := d.Write()
	if err != nil {
		t.Fatal(err)
	}
	if len(img) != ImageSize {
		t.Fatal(len(img))
	}
	if free := BlocksFree(img); free != TotalFree-1-119-1 {
		t.Fatalf("free %d", free)
	}
	if d.Free() != BlocksFree(img) {
		t.Fatalf("Free %d vs %d", d.Free(), BlocksFree(img))
	}
	q, err := Read(img)
	if err != nil {
		t.Fatal(err)
	}
	if string(q.Name) != string(d.Name) || string(q.ID) != "C6\xa02A" || len(q.Files) != len(d.Files) {
		t.Fatalf("read back: %q %q %d", q.Name, q.ID, len(q.Files))
	}
	for i, f := range d.Files {
		g := q.Files[i]
		if !bytes.Equal(f.Name, g.Name) || f.Type != g.Type || !bytes.Equal(f.Data, g.Data) || f.Size() != g.Size() {
			t.Fatalf("file %d differs", i)
		}
	}
	if out := os.Getenv("D64_OUT"); out != "" {
		os.WriteFile(out, img, 0o644)
	}
}

func TestFull(t *testing.T) {
	d := New("FULL", "01")
	d.Files = append(d.Files, &File{Name: []byte("A"), Type: PRG, Data: make([]byte, 664*254)})
	if _, err := d.Write(); err != nil {
		t.Fatal(err)
	}
	d.Files[0].Data = make([]byte, 664*254+1)
	if _, err := d.Write(); err == nil {
		t.Fatal("665 blocks fit?")
	}
}
