package asm6502

import (
	"bytes"
	"testing"
)

func TestAssemble(t *testing.T) {
	src := `; test
*= $0801
        !word basend, 10
        !byte $9e, $32, $30, $36, $31, 0
basend  !word 0
start   sei
        lda #$35
        sta $01
        ldx #0
-       lda table,x
        sta $0400,x
        inx
        cpx #len
        bne -
        lda (ptr),y
        sta (ptr,x)
        jmp (vec)
        asl
        lsr a
        lda #<table
        ldy #>table
        beq +
        nop
+       rts
ptr = $fb
vec     !word start
len = 3
table   !byte 1, 2, 3
        !fill 2, $ea
`
	r, err := Assemble(src)
	if err != nil {
		t.Fatal(err)
	}
	if r.Origin != 0x801 {
		t.Fatalf("origin %X", r.Origin)
	}
	want := []byte{0x0B, 0x08, 10, 0, 0x9E, 0x32, 0x30, 0x36, 0x31, 0, 0, 0,
		0x78, 0xA9, 0x35, 0x85, 0x01, 0xA2, 0x00}
	if !bytes.HasPrefix(r.Code, want) {
		t.Fatalf("got % X", r.Code[:len(want)])
	}
	if r.Labels["start"] != 0x80D {
		t.Fatalf("start at %X", r.Labels["start"])
	}
	tab := r.Labels["table"]
	// lda table,x is absolute,x with the table address
	i := 0x80D - 0x801 + 7
	if r.Code[i] != 0xBD || int(r.Code[i+1])|int(r.Code[i+2])<<8 != tab {
		t.Fatalf("lda table,x: % X (table %X)", r.Code[i:i+3], tab)
	}
	// bne - goes back to the loop
	if !bytes.Contains(r.Code, []byte{0xE0, 0x03, 0xD0, 0xF5}) {
		t.Fatalf("cpx/bne: % X", r.Code)
	}
	if !bytes.Contains(r.Code, []byte{0xB1, 0xFB, 0x81, 0xFB, 0x6C}) {
		t.Fatalf("indirect modes: % X", r.Code)
	}
	if !bytes.HasSuffix(r.Code, []byte{1, 2, 3, 0xEA, 0xEA}) {
		t.Fatalf("data: % X", r.Code)
	}
}
