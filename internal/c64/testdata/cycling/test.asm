; ==============================================================
; Testbild – erzeugt mit C64 Color Cycling v0.14.0
; done by IT-DUMMKOPFEN
; ==============================================================
; Assemblieren:  acme test.asm   (erzeugt test.prg)
; Start:         LOAD"TEST",8,1  und  RUN
;
; Speicher-Belegung zur Laufzeit (VIC-Bank 1, $4000-$7FFF):
;   $0801-....  BASIC-Zeile, Programm, Cycle-Routine, Farbtabellen
;   $5C00-$5FE7 Screen-RAM  (Farben für Bitpaar 01 = oberes Nibble, 10 = unteres Nibble)
;   $6000-$7F3F Bitmap      (Koala-Layout)
;   $D800-$DBE7 Color-RAM   (Farbe für Bitpaar 11)
;   $D021       Hintergrund (Bitpaar 00, global)
;   Gepackte Bilddaten werden beim Start ans Ende ($CFFF) geschoben
;   und nach $6000-$8710 entpackt (Koala-Reihenfolge).
;
; Bereiche:
;   0: "Wasser"  Kette 6=Blau > 14=Hellblau > 3=Cyan > 1=Weiß, Richtung forward
;      4 Phasen, Zyklus 12 Frames, Start bei Phase 0, 140 Slots in 89 Zellen
;   1: "Feuer"  Kette 9=Braun > 2=Rot > 8=Orange > 10=Hellrot, Richtung pingpong
;      6 Phasen, Zyklus 12 Frames, Start bei Phase 0, 180 Slots in 144 Zellen
;   2: "Rück"  Kette 5=Grün > 11=Dunkelgrau > 0=Schwarz, Richtung backward
;      3 Phasen, Zyklus 15 Frames, Start bei Phase 1, 21 Slots in 21 Zellen
;   3: "Blinker"  Schritte, Farben 8=Orange, 10=Hellrot
;      2 Phasen, Zyklus 14 Frames, Start bei Phase 1, 21 Slots in 19 Zellen
;   4: "Scheinwerfer"  Schritte, Farben 1=Weiß, 14=Hellblau
;      19 Phasen, Zyklus 475 Frames, Start bei Phase 0, 0 Slots in 0 Zellen
;   5: "Lodern"  Kette 2=Rot > 8=Orange > 10=Hellrot > 7=Gelb, Richtung flicker
;      24 Phasen, Zyklus 71 Frames, Start bei Phase 3, 21 Slots in 18 Zellen
; ==============================================================

        !cpu 6510
        !to "test.prg", cbm

; ---- Konstanten ----
BITMAP          = $6000 ; Bitmap (8000 Bytes)
SCREEN_TMP      = $7f40 ; entpacktes Screen-RAM (wird nach SCREEN kopiert)
COLOR_TMP       = $8328 ; entpacktes Color-RAM (wird nach $D800 kopiert)
BG_TMP          = $8710 ; entpackte Hintergrundfarbe
SCREEN          = $5c00 ; Screen-RAM in VIC-Bank 1
COLRAM          = $d800 ; Color-RAM
BLOB_DEST       = $bf36 ; Ziel der gepackten Daten (endet bei $CFFF)
BLOB_PAGES      = $11 ; Anzahl zu verschiebender Pages
RASTER          = $fb ; Rasterzeile des Interrupts (unterer Rahmen)
SRC             = $fb ; Zeropage: Quellzeiger
DST             = $fd ; Zeropage: Zielzeiger
REF             = $f9 ; Zeropage: Zeiger für Wiederholungen
PHASE0          = $10 ; aktuelle Phase Bereich 0 (0..3)
CNT0            = $20 ; Frame-Zähler Bereich 0
CHG0            = $30 ; 1 = Bereich 0 hat in diesem Frame weitergeschaltet
PHASE1          = $11 ; aktuelle Phase Bereich 1 (0..5)
CNT1            = $21 ; Frame-Zähler Bereich 1
CHG1            = $31 ; 1 = Bereich 1 hat in diesem Frame weitergeschaltet
PHASE2          = $12 ; aktuelle Phase Bereich 2 (0..2)
CNT2            = $22 ; Frame-Zähler Bereich 2
CHG2            = $32 ; 1 = Bereich 2 hat in diesem Frame weitergeschaltet
PHASE3          = $13 ; aktuelle Phase Bereich 3 (0..1)
CNT3            = $23 ; Frame-Zähler Bereich 3
CHG3            = $33 ; 1 = Bereich 3 hat in diesem Frame weitergeschaltet
PHASE4          = $14 ; aktuelle Phase Bereich 4 (0..18)
CNT4            = $24 ; Frame-Zähler Bereich 4
CHG4            = $34 ; 1 = Bereich 4 hat in diesem Frame weitergeschaltet
PHASE5          = $15 ; aktuelle Phase Bereich 5 (0..23)
CNT5            = $25 ; Frame-Zähler Bereich 5
CHG5            = $35 ; 1 = Bereich 5 hat in diesem Frame weitergeschaltet

        * = $0801 ; BASIC-Start
        ; 10 SYS2061
        !byte $0b,$08,$0a,$00,$9e,$32,$30,$36,$31,$00,$00,$00

start              ; Einsprung (SYS 2061)
        sei                         ; keine Interrupts während der Initialisierung
        lda #$35
        sta $01                     ; BASIC + KERNAL aus, I/O an (alles RAM)
        lda #$7f
        sta $dc0d                   ; CIA-Interrupts aus
        sta $dd0d
        lda $dc0d                   ; anstehende CIA-Interrupts quittieren
        lda $dd0d
        lda #<nmi
        sta $fffa                   ; NMI (RESTORE) ignorieren
        lda #>nmi
        sta $fffb
        lda #$0b
        sta $d011                   ; Bildschirm aus während des Entpackens
        lda #$00
        sta $d020
        sta $d021

; ---- gepackte Daten ans Speicherende schieben (rückwärts, Page für Page) ----
        ldx #BLOB_PAGES
        lda #<(blob_end-$100)
        sta SRC
        lda #>(blob_end-$100)
        sta SRC+1
        lda #$00
        sta DST
        lda #$cf
        sta DST+1                   ; letzte Page vor $D000
mv_page
        ldy #$ff
mv_byte
        lda (SRC),y
        sta (DST),y
        dey
        cpy #$ff
        bne mv_byte
        dec SRC+1
        dec DST+1
        dex
        bne mv_page

; ---- entpacken nach BITMAP (Bitmap, Screen, Color, Hintergrund) ----
        lda #<BLOB_DEST
        sta SRC
        lda #>BLOB_DEST
        sta SRC+1
        lda #<BITMAP
        sta DST
        lda #>BITMAP
        sta DST+1
        jsr unpack

; ---- Screen-RAM nach SCREEN, Color-RAM nach $D800 kopieren ----
        ldx #$00
cp_loop
        lda SCREEN_TMP,x
        sta SCREEN,x
        lda SCREEN_TMP+250,x
        sta SCREEN+250,x
        lda SCREEN_TMP+500,x
        sta SCREEN+500,x
        lda SCREEN_TMP+750,x
        sta SCREEN+750,x
        lda COLOR_TMP,x
        sta COLRAM,x
        lda COLOR_TMP+250,x
        sta COLRAM+250,x
        lda COLOR_TMP+500,x
        sta COLRAM+500,x
        lda COLOR_TMP+750,x
        sta COLRAM+750,x
        inx
        cpx #$fa
        bne cp_loop

; ---- VIC-II einstellen ----
        lda $dd00
        and #$fc
        ora #$02
        sta $dd00                   ; VIC-Bank 1 ($4000-$7FFF)
        lda #$78
        sta $d018                   ; Screen $5C00, Bitmap $6000
        lda #$d8
        sta $d016                   ; Multicolor an, 40 Spalten
        lda BG_TMP
        sta $d021                   ; Hintergrundfarbe
        sta $d020                   ; Rahmen = Hintergrund

; ---- Cycle-Zustand initialisieren und ersten Frame zeichnen ----
        lda #$00
        sta PHASE0
        lda #$03
        sta CNT0                    ; Dauer der ersten Phase
        lda #$01
        sta CHG0                    ; beim ersten Mal alles schreiben
        lda #$00
        sta PHASE1
        lda #$02
        sta CNT1                    ; Dauer der ersten Phase
        lda #$01
        sta CHG1                    ; beim ersten Mal alles schreiben
        lda #$01
        sta PHASE2                  ; Startversatz
        lda #$05
        sta CNT2                    ; Dauer der ersten Phase
        lda #$01
        sta CHG2                    ; beim ersten Mal alles schreiben
        lda #$01
        sta PHASE3                  ; Startversatz
        lda #$07
        sta CNT3                    ; Dauer der ersten Phase
        lda #$01
        sta CHG3                    ; beim ersten Mal alles schreiben
        lda #$00
        sta PHASE4
        lda #$50
        sta CNT4                    ; Dauer der ersten Phase
        lda #$01
        sta CHG4                    ; beim ersten Mal alles schreiben
        lda #$03
        sta PHASE5                  ; Startversatz
        lda #$05
        sta CNT5                    ; Dauer der ersten Phase
        lda #$01
        sta CHG5                    ; beim ersten Mal alles schreiben
        jsr update

; ---- Raster-Interrupt einrichten ----
        lda #<irq
        sta $fffe
        lda #>irq
        sta $ffff
        lda #$01
        sta $d01a                   ; Raster-IRQ an
        lda #RASTER
        sta $d012
        lda #$3b
        sta $d011                   ; Bitmap-Modus, Bildschirm an
        lda #$ff
        sta $d019                   ; alte VIC-IRQs quittieren
        cli
main_loop              ; Hauptprogramm: nichts tun – alles passiert im Interrupt
        jmp main_loop

nmi
        rti

; ==============================================================
; Raster-Interrupt: einmal pro Frame (50 Hz PAL / 60 Hz NTSC)
; 1. Frame-Zähler jedes Bereichs herunterzählen, ggf. Phase weiterschalten
; 2. update: geänderte Farben ins Screen-/Color-RAM schreiben
; ==============================================================
irq
        pha
        txa
        pha
        tya
        pha
; Bereich 0: "Wasser"
        lda #$00
        sta CHG0
        dec CNT0
        bne irq_t0
        inc CHG0
        ldx PHASE0
        inx
        cpx #$04                    ; Periode 4
        bne irq_p0
        ldx #$00
irq_p0
        stx PHASE0
        lda #$03                    ; alle 3 Frames
        sta CNT0
irq_t0
; Bereich 1: "Feuer"
        lda #$00
        sta CHG1
        dec CNT1
        bne irq_t1
        inc CHG1
        ldx PHASE1
        inx
        cpx #$06                    ; Periode 6
        bne irq_p1
        ldx #$00
irq_p1
        stx PHASE1
        lda #$02                    ; alle 2 Frames
        sta CNT1
irq_t1
; Bereich 2: "Rück"
        lda #$00
        sta CHG2
        dec CNT2
        bne irq_t2
        inc CHG2
        ldx PHASE2
        inx
        cpx #$03                    ; Periode 3
        bne irq_p2
        ldx #$00
irq_p2
        stx PHASE2
        lda #$05                    ; alle 5 Frames
        sta CNT2
irq_t2
; Bereich 3: "Blinker"
        lda #$00
        sta CHG3
        dec CNT3
        bne irq_t3
        inc CHG3
        ldx PHASE3
        inx
        cpx #$02                    ; Periode 2
        bne irq_p3
        ldx #$00
irq_p3
        stx PHASE3
        lda #$07                    ; alle 7 Frames
        sta CNT3
irq_t3
; Bereich 4: "Scheinwerfer"
        lda #$00
        sta CHG4
        dec CNT4
        bne irq_t4
        inc CHG4
        ldx PHASE4
        inx
        cpx #$13                    ; Periode 19
        bne irq_p4
        ldx #$00
irq_p4
        stx PHASE4
        lda dur4,x                  ; Dauer der neuen Phase
        sta CNT4
irq_t4
; Bereich 5: "Lodern"
        lda #$00
        sta CHG5
        dec CNT5
        bne irq_t5
        inc CHG5
        ldx PHASE5
        inx
        cpx #$18                    ; Periode 24
        bne irq_p5
        ldx #$00
irq_p5
        stx PHASE5
        lda dur5,x                  ; Dauer der neuen Phase
        sta CNT5
irq_t5
        jsr update
        lda #$ff
        sta $d019                   ; IRQ quittieren
        pla
        tay
        pla
        tax
        pla
        rti

; ==============================================================
; update: entrollte Schleife. Für jede Gruppe gleicher Farben wird der
; neue Wert EINMAL aus der Tabelle geholt (Index = Phase) und dann an
; alle Adressen der Gruppe geschrieben (je 4 Takte pro STA).
; Ein Block wird übersprungen, wenn sich seine Bereiche nicht geändert haben.
; ==============================================================
update
; Block 0: hängt von Bereich 0 ab
        lda CHG0
        bne b0_go
        jmp b0_end
b0_go
        ldx PHASE0                  ; X = Phase 0
        lda t0_g1_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora t0_g3_lo,x
        sta $5c02
        sta $5de8
        sta $5e38
        lda t0_g3_lo,x              ; Color-RAM, 12 Zelle(n)
        sta $d802
        sta $d831
        sta $d87f
        sta $d8d1
        sta $d8f2
        sta $d8f8
        sta $d948
        sta $d9e6
        sta $da0d
        sta $da11
        sta $da36
        sta $da38
        lda t0_g0_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$80                    ; statisches oberes Nibble
        sta $5c03
        sta $5c30
        lda t0_g1_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$80                    ; statisches oberes Nibble
        sta $5c04
        lda t0_g3_hi,x              ; Screen-RAM, 5 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5c08
        sta $5c56
        sta $5ca4
        sta $5e0b
        sta $5e34
        lda t0_g3_lo,x              ; Screen-RAM, 5 Zelle(n)
        ora #$90                    ; statisches oberes Nibble
        sta $5c2b
        sta $5ccd
        sta $5cd1
        sta $5d46
        sta $5dbf
        lda t0_g1_lo,x              ; Color-RAM, 13 Zelle(n)
        sta $d82b
        sta $d82d
        sta $d82f
        sta $d858
        sta $d87b
        sta $d87d
        sta $d8a2
        sta $d921
        sta $d96b
        sta $d996
        sta $d9bf
        sta $d9c1
        sta $d9e4
        lda t0_g2_lo,x              ; Color-RAM, 15 Zelle(n)
        sta $d82c
        sta $d82e
        sta $d853
        sta $d855
        sta $d87e
        sta $d8a5
        sta $d8cc
        sta $d8d0
        sta $d91a
        sta $d91e
        sta $d947
        sta $d96c
        sta $d997
        sta $da0c
        sta $da33
        lda t0_g0_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora t0_g0_lo,x
        sta $5c2e
        sta $5e37
        lda t0_g1_hi,x              ; Screen-RAM, 5 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5c2f
        sta $5ca6
        sta $5d1f
        sta $5d48
        sta $5d71
        lda t0_g2_lo,x              ; Screen-RAM, 5 Zelle(n)
        ora #$50                    ; statisches oberes Nibble
        sta $5c53
        sta $5d47
        sta $5d97
        sta $5e0a
        sta $5e0c
        lda t0_g0_hi,x              ; Screen-RAM, 6 Zelle(n)
        ora t0_g2_lo,x
        sta $5c57
        sta $5ca3
        sta $5cf5
        sta $5d1e
        sta $5d20
        sta $5d99
        lda t0_g0_lo,x              ; Screen-RAM, 3 Zelle(n)
        ora #$90                    ; statisches oberes Nibble
        sta $5c59
        sta $5c7e
        sta $5d45
        lda t0_g2_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5c7a
        lda t0_g1_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5c7b
        lda t0_g2_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5c7c
        sta $5d95
        lda t0_g3_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora t0_g1_lo,x
        sta $5c7d
        sta $5d92
        lda t0_g3_lo,x              ; Screen-RAM, 4 Zelle(n)
        ora #$80                    ; statisches oberes Nibble
        sta $5c7f
        sta $5cf8
        sta $5d42
        sta $5d6b
        lda t0_g2_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$90                    ; statisches oberes Nibble
        sta $5c80
        lda t0_g1_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$50                    ; statisches oberes Nibble
        sta $5c81
        sta $5d6d
        lda t0_g0_lo,x              ; Screen-RAM, 3 Zelle(n)
        ora #$50                    ; statisches oberes Nibble
        sta $5ca5
        sta $5ca7
        sta $5ccc
        lda t0_g0_lo,x              ; Color-RAM, 5 Zelle(n)
        sta $d8a7
        sta $d91c
        sta $d96e
        sta $d9e7
        sta $da10
        lda t0_g3_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora t0_g3_lo,x
        sta $5ca8
        sta $5d21
        lda t0_g1_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$90                    ; statisches oberes Nibble
        sta $5ccb
        lda t0_g2_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora t0_g2_lo,x
        sta $5cce
        sta $5dba
        lda t0_g2_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5cd0
        sta $5d6c
        lda t0_g3_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5cf4
        sta $5de6
        lda t0_g1_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5cf6
        sta $5d1d
        lda t0_g0_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5cf7
        sta $5d6a
        sta $5dbe
        lda t0_g2_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$80                    ; statisches oberes Nibble
        sta $5d1a
        sta $5d6e
        lda t0_g3_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$50                    ; statisches oberes Nibble
        sta $5d94
        sta $5de4
        lda t0_g0_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5dc0
        sta $5de7
        sta $5e33
        lda t0_g1_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora t0_g1_lo,x
        sta $5dc1
        lda t0_g0_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5e0e
b0_end
; Block 1: hängt von Bereich 0 + 1 ab
        lda CHG0
        ora CHG1
        bne b1_go
        jmp b1_end
b1_go
        ldx PHASE0                  ; X = Phase 0
        ldy PHASE1                  ; Y = Phase 1
        lda t1_g0_hi,y              ; Screen-RAM, 1 Zelle(n)
        ora t0_g0_lo,x
        sta $5e10
b1_end
; Block 2: hängt von Bereich 1 ab
        lda CHG1
        bne b2_go
        jmp b2_end
b2_go
        ldx PHASE1                  ; X = Phase 1
        lda t1_g0_lo,x              ; Color-RAM, 12 Zelle(n)
        sta $d9e8
        sta $da43
        sta $dabf
        sta $dadc
        sta $db06
        sta $db09
        sta $db0b
        sta $db50
        sta $db56
        sta $db80
        sta $dbcc
        sta $dbd1
        lda t1_g3_lo,x              ; Color-RAM, 7 Zelle(n)
        sta $d9e9
        sta $da0f
        sta $da39
        sta $da94
        sta $daea
        sta $db60
        sta $db7f
        lda t1_g3_hi,x              ; Screen-RAM, 4 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5deb
        sta $5def
        sta $5e3b
        sta $5fcf
        lda t1_g0_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$80                    ; statisches oberes Nibble
        sta $5dee
        sta $5df5
        lda t1_g2_lo,x              ; Color-RAM, 8 Zelle(n)
        sta $d9ee
        sta $dabd
        sta $dae7
        sta $db11
        sta $db65
        sta $db83
        sta $dbd3
        sta $dbd7
        lda t1_g1_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$80                    ; statisches oberes Nibble
        sta $5df2
        lda t1_g2_hi,x              ; Screen-RAM, 5 Zelle(n)
        ora #$06                    ; statisches unteres Nibble
        sta $5df7
        sta $5e47
        sta $5f09
        sta $5f0f
        sta $5fd9
        lda t1_g1_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora #$06                    ; statisches unteres Nibble
        sta $5df8
        sta $5e96
        sta $5eb1
        lda t1_g3_hi,x              ; Screen-RAM, 6 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5dfc
        sta $5e0f
        sta $5eba
        sta $5eea
        sta $5f12
        sta $5fd4
        lda t1_g3_lo,x              ; Screen-RAM, 5 Zelle(n)
        ora #$50                    ; statisches oberes Nibble
        sta $5e11
        sta $5e63
        sta $5e92
        sta $5fa5
        sta $5fcd
        lda t1_g2_hi,x              ; Screen-RAM, 8 Zelle(n)
        ora #$03                    ; statisches unteres Nibble
        sta $5e14
        sta $5e18
        sta $5e60
        sta $5e91
        sta $5eb2
        sta $5f5b
        sta $5f85
        sta $5fd5
        lda t1_g3_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora #$06                    ; statisches unteres Nibble
        sta $5e1c
        sta $5f79
        sta $5f82
        lda t1_g0_hi,x              ; Screen-RAM, 9 Zelle(n)
        ora #$06                    ; statisches unteres Nibble
        sta $5e1d
        sta $5e71
        sta $5e90
        sta $5ee1
        sta $5ee9
        sta $5eeb
        sta $5f00
        sta $5f5f
        sta $5f78
        lda t1_g2_hi,x              ; Screen-RAM, 5 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5e21
        sta $5e25
        sta $5f2a
        sta $5f39
        sta $5fb5
        lda t1_g1_lo,x              ; Screen-RAM, 4 Zelle(n)
        ora #$60                    ; statisches oberes Nibble
        sta $5e24
        sta $5e44
        sta $5e8d
        sta $5f01
        lda t1_g1_lo,x              ; Color-RAM, 8 Zelle(n)
        sta $da37
        sta $da3d
        sta $db0a
        sta $db2f
        sta $db36
        sta $db64
        sta $dba3
        sta $dbd2
        lda t1_g3_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora t1_g1_lo,x
        sta $5e39
        sta $5f3a
        lda t1_g1_hi,x              ; Screen-RAM, 5 Zelle(n)
        ora #$03                    ; statisches unteres Nibble
        sta $5e3d
        sta $5e70
        sta $5e74
        sta $5f5a
        sta $5fb4
        lda t1_g2_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$50                    ; statisches oberes Nibble
        sta $5e43
        sta $5eed
        lda t1_g0_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5e45
        sta $5ed8
        sta $5f65
        lda t1_g2_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5e49
        sta $5f04
        lda t1_g0_hi,x              ; Screen-RAM, 4 Zelle(n)
        ora #$03                    ; statisches unteres Nibble
        sta $5e64
        sta $5ebf
        sta $5fa2
        sta $5fa9
        lda t1_g2_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5e69
        sta $5f35
        sta $5f7e
        lda t1_g2_lo,x              ; Screen-RAM, 3 Zelle(n)
        ora #$60                    ; statisches oberes Nibble
        sta $5e6d
        sta $5ee5
        sta $5f83
        lda t1_g3_lo,x              ; Screen-RAM, 4 Zelle(n)
        ora #$30                    ; statisches oberes Nibble
        sta $5e72
        sta $5f51
        sta $5faa
        sta $5fac
        lda t1_g0_lo,x              ; Screen-RAM, 4 Zelle(n)
        ora #$50                    ; statisches oberes Nibble
        sta $5e88
        sta $5e9d
        sta $5f50
        sta $5f7a
        lda t1_g0_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora t1_g0_lo,x
        sta $5e8a
        sta $5f2e
        sta $5fd1
        lda t1_g2_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$90                    ; statisches oberes Nibble
        sta $5e97
        lda t1_g2_hi,x              ; Screen-RAM, 4 Zelle(n)
        ora t1_g0_lo,x
        sta $5e9b
        sta $5edc
        sta $5f5d
        sta $5f8b
        lda t1_g0_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora t1_g2_lo,x
        sta $5eb4
        lda t1_g0_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$60                    ; statisches oberes Nibble
        sta $5eb9
        lda t1_g1_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5ebc
        sta $5f2b
        lda t1_g3_hi,x              ; Screen-RAM, 5 Zelle(n)
        ora #$03                    ; statisches unteres Nibble
        sta $5ec0
        sta $5ee6
        sta $5f7d
        sta $5fa7
        sta $5fd2
        lda t1_g0_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5ec1
        sta $5f52
        lda t1_g0_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$30                    ; statisches oberes Nibble
        sta $5ec3
        sta $5f59
        lda t1_g2_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora t1_g2_lo,x
        sta $5ec5
        lda t1_g1_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora t1_g3_lo,x
        sta $5edb
        sta $5f55
        sta $5f7f
        lda t1_g1_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora t1_g1_lo,x
        sta $5ee4
        sta $5f14
        lda t1_g3_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora t1_g3_lo,x
        sta $5f07
        sta $5f84
        lda t1_g1_hi,x              ; Screen-RAM, 3 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5f0a
        sta $5f5c
        sta $5f64
        lda t1_g1_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$30                    ; statisches oberes Nibble
        sta $5f10
        sta $5fd7
        lda t1_g2_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$30                    ; statisches oberes Nibble
        sta $5f30
        sta $5fca
        lda t1_g1_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$90                    ; statisches oberes Nibble
        sta $5f8a
        lda t1_g0_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5fa8
        sta $5faf
b2_end
; Block 3: hängt von Bereich 2 ab
        lda CHG2
        bne b3_go
        jmp b3_end
b3_go
        ldx PHASE2                  ; X = Phase 2
        lda t2_g0_lo,x              ; Color-RAM, 8 Zelle(n)
        sta $d825
        sta $d876
        sta $d8c1
        sta $d8c4
        sta $d8e9
        sta $d911
        sta $d915
        sta $d93f
        lda t2_g0_hi,x              ; Screen-RAM, 4 Zelle(n)
        ora #$06                    ; statisches unteres Nibble
        sta $5c48
        sta $5c4e
        sta $5ce6
        sta $5d17
        lda t2_g0_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5c4c
        lda t2_g0_lo,x              ; Screen-RAM, 3 Zelle(n)
        ora #$80                    ; statisches oberes Nibble
        sta $5c70
        sta $5cec
        sta $5d36
        lda t2_g0_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5c9d
        sta $5d3b
        lda t2_g0_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5cbe
        lda t2_g0_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$03                    ; statisches unteres Nibble
        sta $5cc2
        sta $5ceb
b3_end
; Block 4: hängt von Bereich 3 ab
        lda CHG3
        bne b4_go
        jmp b4_end
b4_go
        ldx PHASE3                  ; X = Phase 3
        lda t3_g1_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$06                    ; statisches unteres Nibble
        sta $5d37
        lda t3_g1_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$60                    ; statisches oberes Nibble
        sta $5d3f
        lda t3_g0_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5d61
        lda t3_g0_lo,x              ; Color-RAM, 1 Zelle(n)
        sta $d961
        lda t3_g0_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5d62
        lda t3_g0_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$06                    ; statisches unteres Nibble
        sta $5d65
        sta $5db2
        lda t3_g0_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$03                    ; statisches unteres Nibble
        sta $5d67
        lda t3_g1_lo,x              ; Screen-RAM, 4 Zelle(n)
        ora #$90                    ; statisches oberes Nibble
        sta $5d86
        sta $5d8a
        sta $5d8c
        sta $5dd7
        lda t3_g1_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5d87
        sta $5d8d
        lda t3_g1_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$30                    ; statisches oberes Nibble
        sta $5d8f
        lda t3_g1_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5dd9
        lda t3_g0_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5dff
        lda t3_g0_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora t3_g0_lo,x
        sta $5e03
        lda t3_g0_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$80                    ; statisches oberes Nibble
        sta $5e04
        lda t3_g0_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$60                    ; statisches oberes Nibble
        sta $5e06
b4_end
; Block 5: hängt von Bereich 5 ab
        lda CHG5
        bne b5_go
        jmp b5_end
b5_go
        ldx PHASE5                  ; X = Phase 5
        lda t5_g1_hi,x              ; Screen-RAM, 5 Zelle(n)
        ora #$08                    ; statisches unteres Nibble
        sta $5c14
        sta $5c35
        sta $5c5b
        sta $5c5d
        sta $5c65
        lda t5_g1_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$03                    ; statisches unteres Nibble
        sta $5c33
        sta $5c83
        lda t5_g1_lo,x              ; Color-RAM, 5 Zelle(n)
        sta $d837
        sta $d83f
        sta $d862
        sta $d884
        sta $d887
        lda t5_g1_lo,x              ; Screen-RAM, 2 Zelle(n)
        ora #$50                    ; statisches oberes Nibble
        sta $5c39
        sta $5c62
        lda t5_g1_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$30                    ; statisches oberes Nibble
        sta $5c67
        lda t5_g1_lo,x              ; Screen-RAM, 1 Zelle(n)
        ora #$60                    ; statisches oberes Nibble
        sta $5c84
        lda t5_g1_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora t5_g1_lo,x
        sta $5c86
        lda t5_g1_hi,x              ; Screen-RAM, 1 Zelle(n)
        ora #$05                    ; statisches unteres Nibble
        sta $5c8b
        lda t5_g1_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora #$09                    ; statisches unteres Nibble
        sta $5c8f
        sta $5c90
b5_end
        rts

; ==============================================================
; Farbtabellen: pro Bereich und Gruppe (Startfarbe + Versatz) ein Eintrag pro Phase.
; _hi = Farbe im oberen Nibble (Screen-RAM Bitpaar 01), _lo = unteres Nibble
; ==============================================================
t0_g0_hi
        !byte $60,$e0,$30,$10
t0_g0_lo
        !byte $06,$0e,$03,$01
t0_g1_hi
        !byte $e0,$30,$10,$60
t0_g1_lo
        !byte $0e,$03,$01,$06
t0_g2_hi
        !byte $30,$10,$60,$e0
t0_g2_lo
        !byte $03,$01,$06,$0e
t0_g3_hi
        !byte $10,$60,$e0,$30
t0_g3_lo
        !byte $01,$06,$0e,$03
t1_g0_hi
        !byte $90,$20,$80,$a0,$80,$20
t1_g0_lo
        !byte $09,$02,$08,$0a,$08,$02
t1_g1_hi
        !byte $20,$80,$a0,$90,$a0,$80
t1_g1_lo
        !byte $02,$08,$0a,$09,$0a,$08
t1_g2_hi
        !byte $80,$a0,$90,$20,$90,$a0
t1_g2_lo
        !byte $08,$0a,$09,$02,$09,$0a
t1_g3_hi
        !byte $a0,$90,$20,$80,$20,$90
t1_g3_lo
        !byte $0a,$09,$02,$08,$02,$09
t2_g0_hi
        !byte $50,$00,$b0
t2_g0_lo
        !byte $05,$00,$0b
t3_g0_hi
        !byte $80,$00
t3_g0_lo
        !byte $08,$00
t3_g1_hi
        !byte $00,$80
t3_g1_lo
        !byte $00,$08
dur4              ; Dauer jeder Phase in Frames (Bereich 4)
        !byte $50,$04,$04,$02,$03,$79,$05,$05,$04,$03,$05,$02,$05,$04,$d6,$03
        !byte $04,$04,$03
dur5              ; Dauer jeder Phase in Frames (Bereich 5)
        !byte $02,$02,$02,$05,$02,$02,$02,$02,$04,$04,$02,$05,$02,$04,$02,$04
        !byte $02,$04,$02,$05,$03,$03,$04,$02
t5_g1_hi
        !byte $a0,$20,$a0,$20,$70,$80,$20,$70,$80,$a0,$80,$a0,$80,$a0,$20,$70
        !byte $80,$70,$a0,$80,$20,$80,$70,$80
t5_g1_lo
        !byte $0a,$02,$0a,$02,$07,$08,$02,$07,$08,$0a,$08,$0a,$08,$0a,$02,$07
        !byte $08,$07,$0a,$08,$02,$08,$07,$08

; ==============================================================
; unpack: CCPack-Entpacker (SRC -> DST)
;   $00 = Ende | $01-$7F = n Literal-Bytes | $80-$FF = Wiederholung
;   Länge (c & $7F)+3, danach 16-Bit-Abstand rückwärts
; ==============================================================
unpack
        ldy #$00
up_next
        lda (SRC),y                 ; Steuerbyte
        jsr up_inc_src
        tax
        beq up_done
        bmi up_match
up_lit
        lda (SRC),y
        sta (DST),y
        jsr up_inc_src
        jsr up_inc_dst
        dex
        bne up_lit
        beq up_next
up_match
        txa
        and #$7f
        clc
        adc #$03
        tax                         ; X = Länge
        sec
        lda DST
        sbc (SRC),y
        sta REF
        jsr up_inc_src
        lda DST+1
        sbc (SRC),y
        sta REF+1
        jsr up_inc_src
up_copy
        lda (REF),y
        sta (DST),y
        inc REF
        bne up_c1
        inc REF+1
up_c1
        jsr up_inc_dst
        dex
        bne up_copy
        beq up_next
up_done
        rts
up_inc_src
        inc SRC
        bne up_is1
        inc SRC+1
up_is1
        rts
up_inc_dst
        inc DST
        bne up_id1
        inc DST+1
up_id1
        rts

; ==============================================================
; Bilddaten: 10001 Bytes -> 4298 Bytes (gepackt)
; ==============================================================
blob
        !byte $06,$00,$00,$40,$00,$40,$00,$87,$01,$00,$08,$55,$55,$aa,$aa,$ff
        !byte $ff,$55,$55,$b5,$08,$00,$83,$46,$00,$01,$40,$83,$56,$00,$84,$59
        !byte $00,$02,$40,$78,$88,$61,$00,$88,$17,$00,$02,$00,$38,$82,$0b,$00
        !byte $03,$40,$80,$c0,$82,$10,$00,$01,$38,$83,$16,$00,$01,$80,$85,$0a
        !byte $00,$88,$33,$00,$83,$35,$00,$01,$38,$82,$03,$00,$02,$40,$80,$83
        !byte $41,$00,$01,$38,$82,$2b,$00,$8b,$28,$00,$86,$1d,$00,$84,$82,$00
        !byte $84,$22,$00,$81,$62,$00,$01,$40,$85,$ea,$00,$85,$20,$00,$8c,$3c
        !byte $00,$01,$80,$89,$84,$00,$88,$43,$00,$03,$38,$20,$e0,$86,$5c,$00
        !byte $05,$c0,$f8,$80,$80,$80,$87,$22,$00,$84,$3a,$01,$88,$4b,$00,$02
        !byte $40,$80,$83,$06,$01,$02,$aa,$aa,$b5,$08,$00,$8a,$51,$00,$86,$af
        !byte $00,$01,$40,$8e,$b1,$00,$01,$40,$84,$11,$01,$81,$b8,$00,$01,$40
        !byte $87,$c0,$00,$88,$cc,$00,$85,$39,$00,$01,$38,$83,$0b,$00,$01,$38
        !byte $8b,$7e,$01,$85,$75,$01,$86,$33,$01,$81,$07,$00,$01,$80,$86,$15
        !byte $00,$86,$39,$00,$05,$40,$00,$00,$39,$80,$87,$ef,$00,$81,$53,$01
        !byte $04,$c0,$00,$38,$20,$84,$6c,$01,$89,$68,$00,$8a,$0a,$01,$89,$1c
        !byte $00,$90,$6f,$01,$86,$6e,$01,$85,$8d,$00,$02,$80,$b8,$84,$25,$00
        !byte $83,$06,$01,$02,$ff,$ff,$b5,$08,$00,$01,$00,$94,$72,$00,$01,$00
        !byte $89,$b1,$01,$83,$0f,$02,$8b,$3a,$02,$89,$34,$00,$81,$b1,$02,$01
        !byte $40,$8b,$84,$01,$01,$40,$8a,$11,$00,$88,$23,$01,$90,$d9,$00,$88
        !byte $52,$03,$01,$40,$81,$31,$02,$8b,$26,$02,$86,$1a,$03,$01,$40,$87
        !byte $33,$00,$84,$32,$00,$83,$4f,$00,$01,$38,$83,$08,$00,$02,$38,$20
        !byte $88,$5f,$01,$01,$78,$88,$31,$00,$83,$37,$01,$85,$31,$00,$87,$e5
        !byte $02,$01,$78,$81,$d8,$00,$bd,$c0,$03,$01,$40,$89,$cc,$01,$86,$e2
        !byte $00,$01,$40,$86,$c6,$00,$01,$78,$85,$bd,$01,$01,$38,$87,$fb,$01
        !byte $01,$38,$89,$d0,$00,$81,$32,$03,$81,$2d,$00,$86,$33,$00,$90,$f9
        !byte $01,$01,$40,$8c,$0b,$00,$86,$01,$00,$01,$38,$86,$57,$00,$86,$34
        !byte $01,$01,$38,$8a,$bb,$01,$87,$e8,$02,$01,$40,$8c,$bd,$01,$01,$40
        !byte $86,$25,$00,$86,$e6,$01,$85,$a5,$00,$88,$06,$04,$8a,$a3,$02,$01
        !byte $80,$83,$7a,$01,$87,$0a,$03,$03,$00,$00,$00,$c1,$c0,$03,$87,$61
        !byte $00,$90,$6b,$02,$8e,$12,$01,$85,$34,$02,$86,$7f,$03,$01,$40,$8d
        !byte $20,$00,$01,$00,$8c,$36,$05,$01,$20,$81,$29,$00,$01,$38,$8b,$ff
        !byte $00,$88,$20,$00,$85,$d1,$03,$88,$62,$02,$81,$31,$00,$92,$93,$03
        !byte $86,$e2,$01,$02,$00,$39,$85,$1a,$00,$04,$38,$20,$e0,$a0,$84,$3d
        !byte $00,$01,$40,$88,$a3,$03,$86,$13,$00,$86,$88,$01,$83,$0e,$00,$88
        !byte $34,$04,$81,$10,$00,$be,$c0,$03,$02,$38,$00,$88,$bc,$00,$85,$24
        !byte $02,$81,$53,$02,$8a,$b7,$00,$01,$80,$88,$9c,$02,$81,$bc,$00,$8a
        !byte $d7,$00,$84,$14,$05,$83,$b3,$00,$83,$e5,$01,$8b,$20,$05,$88,$84
        !byte $03,$82,$be,$00,$82,$31,$00,$82,$c9,$00,$01,$40,$91,$cf,$04,$87
        !byte $7e,$03,$03,$38,$10,$00,$89,$97,$00,$86,$01,$00,$83,$93,$01,$87
        !byte $1b,$00,$88,$a9,$00,$01,$80,$87,$7f,$02,$01,$00,$8b,$69,$04,$01
        !byte $40,$91,$a5,$04,$bd,$c0,$03,$01,$80,$88,$32,$03,$8a,$24,$01,$89
        !byte $ad,$04,$86,$c5,$01,$87,$fd,$02,$8a,$78,$03,$8c,$0c,$00,$88,$e8
        !byte $00,$87,$20,$00,$01,$80,$89,$30,$01,$8c,$fb,$00,$86,$62,$01,$02
        !byte $80,$b8,$85,$33,$01,$8a,$50,$01,$88,$68,$01,$01,$40,$88,$4f,$01
        !byte $85,$83,$01,$84,$6d,$07,$8a,$7a,$00,$02,$40,$79,$8c,$9c,$07,$8a
        !byte $84,$07,$87,$4b,$01,$bf,$c0,$03,$01,$38,$88,$22,$01,$01,$40,$89
        !byte $43,$03,$85,$0d,$02,$8b,$47,$01,$8b,$25,$01,$85,$7c,$01,$8e,$f6
        !byte $05,$89,$13,$07,$8a,$10,$09,$8a,$e5,$00,$8c,$6b,$06,$8a,$1a,$00
        !byte $88,$c7,$02,$84,$0a,$01,$02,$78,$60,$88,$65,$00,$8b,$e1,$02,$85
        !byte $9c,$00,$85,$5f,$01,$01,$40,$88,$e3,$01,$85,$01,$00,$01,$39,$86
        !byte $d1,$01,$86,$16,$00,$01,$38,$c1,$80,$07,$02,$39,$80,$8c,$fa,$00
        !byte $87,$9d,$00,$85,$5c,$01,$01,$80,$8c,$36,$04,$8d,$06,$00,$8f,$18
        !byte $00,$8d,$6e,$01,$88,$b7,$00,$86,$17,$01,$01,$00,$8c,$8e,$04,$89
        !byte $19,$02,$83,$06,$00,$02,$39,$80,$88,$06,$06,$8b,$6e,$01,$01,$40
        !byte $87,$dc,$01,$86,$3f,$01,$85,$67,$05,$86,$6d,$00,$01,$38,$87,$4e
        !byte $06,$85,$53,$01,$85,$5e,$01,$84,$df,$00,$be,$40,$0b,$84,$8e,$00
        !byte $88,$c8,$00,$01,$40,$90,$17,$01,$01,$40,$8e,$f8,$05,$86,$23,$01
        !byte $8e,$1d,$01,$8c,$10,$01,$89,$b5,$08,$01,$40,$86,$0a,$02,$01,$38
        !byte $8c,$6d,$00,$82,$62,$05,$8c,$a9,$02,$83,$5b,$06,$01,$80,$92,$89
        !byte $00,$88,$6f,$00,$81,$de,$01,$86,$0f,$05,$88,$96,$01,$8a,$bb,$07
        !byte $84,$87,$01,$01,$40,$87,$ae,$04,$82,$29,$04,$01,$40,$bd,$c0,$03
        !byte $85,$f6,$07,$01,$38,$84,$79,$04,$02,$39,$80,$88,$a1,$00,$84,$1a
        !byte $07,$86,$86,$02,$01,$c0,$86,$13,$00,$8a,$e7,$00,$85,$f6,$00,$8d
        !byte $60,$0c,$87,$06,$01,$86,$55,$00,$01,$80,$83,$56,$03,$01,$78,$88
        !byte $7b,$01,$87,$24,$05,$82,$a2,$03,$8e,$cb,$04,$82,$0e,$01,$02,$39
        !byte $00,$8a,$54,$0b,$87,$8f,$06,$01,$80,$90,$00,$04,$82,$32,$00,$01
        !byte $40,$84,$ff,$0c,$84,$c8,$03,$82,$a2,$0a,$01,$38,$8a,$11,$03,$82
        !byte $18,$00,$c6,$40,$0b,$84,$7a,$00,$86,$c7,$01,$01,$40,$89,$fc,$07
        !byte $83,$0d,$05,$85,$dd,$08,$01,$40,$89,$12,$02,$89,$03,$00,$85,$4e
        !byte $01,$01,$40,$8b,$70,$02,$86,$24,$01,$01,$40,$8c,$4a,$02,$87,$52
        !byte $01,$85,$01,$00,$81,$e5,$0d,$01,$80,$85,$0b,$0b,$89,$a6,$02,$01
        !byte $40,$86,$0a,$01,$86,$f4,$09,$01,$40,$8a,$bd,$01,$85,$fe,$06,$8b
        !byte $df,$09,$01,$00,$8c,$4f,$03,$8a,$e3,$01,$81,$b5,$00,$bf,$00,$0f
        !byte $01,$40,$8d,$d9,$00,$8c,$79,$00,$81,$07,$00,$01,$38,$84,$bb,$01
        !byte $01,$40,$89,$63,$09,$86,$24,$00,$02,$80,$00,$88,$da,$01,$01,$40
        !byte $8a,$aa,$00,$01,$38,$8a,$21,$06,$8d,$d3,$09,$8a,$0e,$00,$01,$38
        !byte $88,$9d,$03,$87,$57,$02,$01,$40,$8d,$29,$00,$83,$08,$03,$84,$68
        !byte $01,$8a,$87,$00,$02,$79,$c0,$89,$73,$01,$87,$54,$01,$01,$20,$87
        !byte $e6,$06,$85,$5f,$00,$01,$c0,$83,$29,$00,$03,$38,$00,$38,$c0,$40
        !byte $0b,$82,$d6,$00,$01,$38,$8e,$bc,$05,$8c,$0f,$01,$8d,$61,$01,$01
        !byte $40,$8c,$39,$03,$8a,$28,$01,$82,$0c,$00,$01,$78,$92,$5a,$07,$8d
        !byte $ba,$04,$87,$02,$05,$89,$25,$00,$01,$38,$89,$e8,$05,$82,$d3,$02
        !byte $01,$78,$88,$21,$00,$01,$38,$86,$62,$01,$88,$16,$00,$84,$9c,$0d
        !byte $01,$b8,$87,$93,$06,$85,$c1,$08,$81,$2d,$00,$01,$39,$8b,$84,$01
        !byte $01,$00,$85,$ae,$00,$be,$c0,$03,$87,$a8,$00,$01,$40,$86,$00,$0b
        !byte $84,$17,$03,$02,$40,$00,$8a,$46,$07,$81,$9e,$09,$85,$26,$01,$86
        !byte $83,$09,$01,$00,$85,$58,$04,$01,$78,$87,$39,$02,$01,$80,$8f,$7f
        !byte $01,$88,$af,$03,$01,$00,$87,$3c,$0c,$89,$8c,$03,$92,$6c,$01,$85
        !byte $00,$01,$86,$78,$0b,$8d,$9d,$03,$89,$28,$00,$01,$80,$85,$b9,$01
        !byte $01,$80,$8b,$eb,$01,$8f,$f9,$11,$8a,$fb,$01,$8c,$bc,$01,$85,$dd
        !byte $00,$89,$20,$00,$02,$38,$00,$8e,$7e,$01,$87,$3a,$00,$86,$c6,$01
        !byte $87,$17,$01,$01,$80,$8a,$5a,$07,$8f,$0a,$01,$87,$c0,$01,$01,$40
        !byte $90,$98,$00,$84,$02,$00,$01,$80,$8f,$a0,$00,$82,$ce,$03,$01,$39
        !byte $82,$79,$03,$01,$40,$8a,$a2,$06,$88,$4c,$01,$82,$43,$02,$8b,$7e
        !byte $00,$85,$ba,$0e,$8b,$3b,$04,$01,$39,$88,$7f,$01,$85,$68,$01,$01
        !byte $80,$89,$ed,$08,$88,$53,$01,$92,$27,$01,$87,$c5,$00,$86,$88,$0e
        !byte $01,$40,$92,$9d,$01,$01,$39,$85,$b6,$01,$85,$87,$0d,$86,$91,$00
        !byte $85,$c6,$07,$8a,$16,$09,$86,$68,$01,$87,$5e,$09,$8b,$00,$0a,$88
        !byte $cd,$03,$01,$38,$85,$19,$03,$88,$d7,$00,$8c,$29,$00,$85,$3c,$01
        !byte $01,$20,$8b,$7d,$01,$85,$40,$00,$89,$7f,$06,$86,$bd,$09,$81,$47
        !byte $00,$01,$38,$8b,$5a,$01,$01,$00,$8f,$11,$0b,$8b,$20,$00,$83,$8d
        !byte $00,$01,$40,$85,$49,$01,$83,$2d,$03,$92,$6c,$05,$85,$16,$09,$84
        !byte $c1,$01,$01,$00,$88,$dd,$01,$88,$55,$01,$8e,$66,$00,$01,$00,$8c
        !byte $8f,$00,$01,$00,$86,$ae,$03,$8c,$ca,$04,$01,$80,$87,$8d,$01,$01
        !byte $40,$8e,$73,$12,$83,$16,$00,$81,$23,$0f,$01,$c0,$8a,$39,$00,$87
        !byte $57,$12,$84,$ce,$00,$02,$40,$80,$89,$76,$01,$01,$38,$87,$5c,$03
        !byte $87,$f0,$08,$8c,$d5,$00,$01,$00,$85,$0b,$02,$83,$b3,$01,$84,$58
        !byte $09,$87,$8e,$08,$86,$4b,$00,$01,$00,$90,$94,$00,$83,$09,$00,$02
        !byte $78,$00,$8b,$72,$02,$85,$29,$05,$01,$38,$8a,$88,$03,$89,$01,$05
        !byte $01,$00,$83,$12,$03,$85,$32,$00,$89,$b6,$06,$85,$cc,$04,$89,$33
        !byte $00,$83,$7e,$01,$8f,$64,$08,$85,$bc,$00,$86,$31,$07,$88,$a6,$03
        !byte $91,$8b,$01,$85,$47,$01,$8e,$06,$01,$01,$80,$89,$2e,$02,$88,$8d
        !byte $01,$02,$79,$80,$8a,$f0,$00,$01,$40,$86,$1d,$00,$01,$39,$84,$9b
        !byte $02,$8c,$e1,$01,$85,$db,$01,$8c,$e2,$12,$90,$f0,$01,$88,$ed,$01
        !byte $01,$40,$86,$3c,$02,$01,$40,$8e,$5f,$01,$8a,$1a,$00,$86,$3b,$0f
        !byte $89,$26,$00,$87,$ca,$00,$84,$0b,$01,$89,$f4,$00,$8b,$ee,$07,$85
        !byte $48,$00,$8b,$40,$03,$89,$dc,$04,$01,$80,$89,$6b,$03,$83,$d9,$0a
        !byte $8b,$98,$00,$87,$60,$07,$84,$51,$02,$86,$60,$00,$8b,$44,$0d,$8a
        !byte $63,$01,$86,$2b,$00,$02,$40,$78,$86,$e6,$09,$02,$40,$00,$8a,$3f
        !byte $04,$8d,$dd,$01,$83,$42,$02,$01,$78,$8d,$80,$00,$84,$8b,$0d,$01
        !byte $38,$87,$a4,$01,$01,$40,$8a,$7c,$00,$8d,$7f,$00,$87,$3b,$15,$8b
        !byte $60,$06,$01,$80,$89,$41,$11,$8e,$97,$01,$89,$d2,$00,$01,$39,$82
        !byte $b6,$16,$8d,$74,$01,$01,$80,$86,$b7,$02,$01,$40,$8e,$38,$00,$85
        !byte $d8,$01,$8c,$8e,$01,$01,$40,$81,$de,$10,$8b,$c9,$04,$86,$e2,$05
        !byte $89,$29,$00,$01,$40,$88,$f8,$00,$8a,$e2,$01,$88,$b0,$00,$85,$d1
        !byte $00,$01,$40,$87,$33,$00,$89,$2a,$00,$8c,$ec,$00,$01,$80,$8a,$9c
        !byte $04,$89,$d7,$12,$02,$38,$00,$87,$49,$00,$86,$38,$0d,$01,$10,$8d
        !byte $74,$00,$01,$40,$88,$79,$00,$01,$c0,$8f,$89,$00,$8b,$2a,$00,$8b
        !byte $50,$01,$85,$e9,$00,$84,$b9,$04,$91,$d9,$15,$8f,$01,$00,$01,$40
        !byte $87,$c8,$14,$88,$2a,$00,$87,$6d,$01,$86,$c2,$00,$88,$d5,$00,$88
        !byte $9f,$08,$83,$1e,$00,$01,$79,$89,$01,$01,$01,$c0,$8a,$4d,$00,$01
        !byte $40,$8a,$5e,$01,$86,$1b,$00,$02,$78,$00,$88,$2d,$06,$01,$38,$8a
        !byte $09,$03,$8f,$3f,$00,$a6,$01,$00,$89,$be,$0b,$01,$38,$8d,$8c,$07
        !byte $88,$b1,$04,$86,$50,$01,$01,$40,$85,$00,$06,$84,$ba,$0e,$01,$c0
        !byte $84,$45,$05,$88,$c4,$01,$86,$2a,$0d,$82,$93,$14,$82,$2e,$01,$01
        !byte $80,$87,$87,$05,$89,$b4,$00,$83,$85,$02,$01,$20,$83,$11,$01,$8c
        !byte $4a,$02,$83,$68,$00,$86,$83,$00,$01,$39,$8a,$13,$03,$8d,$c3,$00
        !byte $01,$40,$8a,$be,$01,$84,$7c,$00,$02,$e0,$a0,$8b,$9b,$01,$86,$39
        !byte $00,$88,$85,$14,$02,$79,$c0,$8a,$04,$06,$84,$ec,$00,$01,$78,$84
        !byte $e5,$01,$02,$c0,$00,$8d,$11,$01,$01,$00,$88,$0f,$01,$88,$c7,$00
        !byte $8c,$ac,$01,$8b,$78,$05,$01,$40,$87,$c1,$01,$02,$40,$00,$87,$c6
        !byte $13,$8a,$93,$00,$8b,$6d,$01,$85,$d9,$00,$8a,$6a,$02,$90,$61,$05
        !byte $01,$40,$96,$9a,$00,$87,$ed,$12,$87,$2f,$11,$8b,$5e,$00,$01,$38
        !byte $8e,$75,$00,$03,$40,$00,$00,$8b,$a2,$06,$01,$40,$92,$68,$01,$02
        !byte $40,$00,$88,$3b,$0f,$82,$96,$03,$01,$38,$8a,$57,$01,$85,$36,$00
        !byte $86,$1b,$14,$03,$00,$38,$11,$85,$00,$01,$87,$1b,$02,$92,$cb,$01
        !byte $8c,$72,$0e,$01,$40,$92,$d2,$02,$84,$44,$01,$83,$47,$01,$90,$21
        !byte $00,$8b,$93,$10,$87,$35,$00,$89,$a8,$1a,$84,$1b,$01,$8c,$c4,$01
        !byte $87,$90,$06,$85,$8f,$08,$85,$22,$12,$8f,$2a,$14,$85,$f3,$07,$89
        !byte $a5,$06,$01,$40,$89,$a3,$00,$89,$99,$00,$01,$39,$89,$3c,$00,$8e
        !byte $b3,$00,$82,$9c,$00,$81,$1a,$01,$87,$38,$10,$01,$40,$86,$c9,$00
        !byte $04,$00,$38,$20,$d9,$8d,$de,$01,$8b,$d7,$1a,$7f,$38,$00,$99,$33
        !byte $63,$83,$83,$95,$55,$98,$69,$89,$59,$56,$66,$86,$38,$65,$53,$35
        !byte $93,$98,$88,$96,$35,$95,$39,$88,$66,$69,$39,$36,$99,$99,$89,$33
        !byte $63,$33,$66,$61,$99,$36,$85,$66,$88,$96,$59,$99,$66,$65,$86,$99
        !byte $66,$83,$33,$88,$85,$36,$63,$58,$33,$39,$95,$63,$68,$55,$56,$93
        !byte $59,$53,$35,$88,$89,$69,$56,$95,$85,$38,$55,$65,$56,$36,$89,$99
        !byte $95,$53,$55,$95,$39,$36,$88,$93,$53,$88,$36,$88,$69,$99,$65,$36
        !byte $58,$96,$38,$88,$96,$38,$56,$93,$68,$65,$93,$68,$99,$68,$85,$39
        !byte $69,$33,$88,$38,$98,$63,$35,$99,$39,$68,$68,$7f,$63,$93,$86,$96
        !byte $53,$99,$83,$68,$59,$88,$33,$93,$36,$39,$85,$53,$55,$99,$89,$89
        !byte $68,$95,$59,$89,$85,$96,$33,$95,$33,$85,$93,$98,$59,$86,$36,$69
        !byte $85,$55,$36,$69,$56,$35,$56,$66,$99,$89,$99,$69,$39,$86,$86,$69
        !byte $63,$95,$35,$56,$66,$88,$89,$85,$69,$33,$89,$66,$35,$58,$96,$88
        !byte $96,$53,$39,$33,$38,$93,$68,$68,$39,$58,$93,$56,$93,$33,$98,$35
        !byte $93,$65,$69,$35,$89,$56,$58,$56,$99,$69,$93,$99,$69,$86,$58,$95
        !byte $93,$53,$36,$83,$66,$56,$89,$39,$98,$96,$53,$85,$38,$99,$95,$56
        !byte $59,$85,$95,$35,$36,$69,$38,$83,$95,$58,$95,$7f,$89,$83,$83,$68
        !byte $65,$35,$83,$98,$93,$33,$38,$39,$93,$93,$83,$55,$56,$36,$89,$35
        !byte $83,$93,$66,$68,$98,$66,$96,$56,$55,$65,$83,$98,$55,$39,$36,$35
        !byte $36,$66,$63,$53,$36,$96,$65,$38,$55,$68,$e5,$66,$53,$89,$98,$99
        !byte $66,$36,$36,$69,$99,$39,$85,$86,$35,$89,$36,$59,$63,$59,$65,$68
        !byte $55,$59,$83,$a5,$88,$96,$96,$53,$35,$99,$89,$63,$56,$88,$59,$38
        !byte $39,$63,$53,$35,$95,$98,$88,$86,$88,$85,$69,$68,$95,$98,$96,$63
        !byte $99,$85,$89,$69,$55,$86,$35,$83,$95,$86,$38,$86,$35,$56,$83,$59
        !byte $58,$65,$53,$86,$33,$56,$36,$89,$88,$86,$69,$7f,$99,$35,$55,$63
        !byte $86,$55,$96,$98,$38,$85,$68,$98,$89,$65,$65,$98,$53,$98,$89,$59
        !byte $38,$99,$93,$63,$85,$53,$68,$85,$56,$95,$36,$53,$33,$53,$86,$58
        !byte $96,$86,$63,$53,$83,$88,$89,$85,$63,$99,$68,$85,$58,$86,$95,$35
        !byte $63,$99,$95,$86,$68,$65,$95,$96,$59,$56,$58,$33,$88,$89,$55,$38
        !byte $96,$35,$33,$58,$53,$36,$93,$38,$63,$63,$53,$88,$59,$93,$39,$39
        !byte $56,$96,$89,$99,$66,$95,$98,$59,$98,$36,$88,$95,$65,$69,$35,$39
        !byte $96,$38,$58,$59,$85,$56,$88,$65,$65,$36,$55,$63,$98,$53,$35,$89
        !byte $98,$66,$38,$89,$66,$98,$88,$59,$86,$86,$36,$7f,$95,$59,$95,$69
        !byte $35,$88,$68,$63,$93,$88,$88,$95,$68,$39,$65,$33,$56,$69,$53,$58
        !byte $69,$95,$86,$58,$35,$63,$83,$35,$68,$38,$93,$69,$99,$55,$96,$86
        !byte $68,$89,$68,$85,$55,$58,$68,$95,$96,$99,$66,$89,$38,$83,$63,$68
        !byte $99,$59,$96,$56,$98,$65,$39,$95,$88,$33,$63,$89,$66,$98,$56,$93
        !byte $59,$63,$39,$56,$65,$58,$68,$85,$85,$86,$53,$89,$33,$66,$69,$99
        !byte $68,$98,$39,$59,$55,$66,$96,$66,$88,$56,$39,$89,$99,$63,$39,$69
        !byte $53,$95,$93,$68,$56,$59,$93,$63,$98,$63,$39,$98,$35,$63,$53,$69
        !byte $65,$33,$83,$96,$39,$59,$83,$58,$55,$86,$36,$7f,$96,$89,$86,$96
        !byte $96,$88,$85,$38,$88,$59,$83,$86,$38,$35,$65,$58,$33,$88,$33,$56
        !byte $69,$65,$95,$86,$93,$58,$89,$35,$58,$96,$98,$63,$36,$35,$89,$39
        !byte $58,$85,$93,$95,$88,$93,$85,$59,$35,$36,$55,$63,$38,$55,$65,$66
        !byte $33,$35,$66,$33,$96,$93,$59,$98,$55,$85,$55,$56,$68,$85,$66,$88
        !byte $55,$95,$93,$93,$98,$38,$39,$66,$99,$63,$36,$96,$89,$89,$93,$33
        !byte $85,$55,$96,$58,$58,$85,$96,$89,$36,$99,$58,$85,$59,$69,$89,$89
        !byte $39,$63,$59,$35,$86,$69,$55,$88,$69,$83,$36,$55,$96,$95,$96,$36
        !byte $59,$38,$98,$85,$69,$88,$86,$98,$56,$55,$58,$7f,$96,$65,$96,$69
        !byte $63,$36,$83,$65,$86,$69,$65,$38,$89,$35,$36,$99,$66,$96,$95,$83
        !byte $95,$59,$63,$86,$38,$55,$95,$35,$88,$63,$33,$58,$36,$96,$88,$56
        !byte $88,$98,$99,$83,$33,$96,$36,$36,$36,$96,$38,$66,$38,$55,$95,$88
        !byte $53,$53,$99,$53,$39,$59,$35,$65,$65,$98,$63,$35,$83,$85,$98,$65
        !byte $33,$59,$89,$38,$56,$85,$99,$55,$63,$55,$95,$83,$93,$96,$85,$66
        !byte $96,$36,$56,$95,$58,$38,$88,$96,$68,$98,$35,$53,$55,$38,$93,$83
        !byte $85,$98,$36,$96,$88,$39,$38,$35,$85,$85,$98,$65,$99,$88,$58,$85
        !byte $33,$55,$65,$39,$63,$53,$89,$99,$35,$89,$83,$05,$99,$86,$86,$58
        !byte $33,$81,$da,$01,$7f,$33,$66,$86,$68,$99,$93,$66,$33,$69,$53,$98
        !byte $89,$38,$59,$83,$93,$53,$58,$85,$95,$33,$98,$58,$96,$99,$86,$58
        !byte $53,$55,$68,$85,$65,$38,$68,$83,$63,$56,$58,$59,$93,$89,$83,$38
        !byte $56,$39,$69,$85,$99,$39,$66,$58,$66,$83,$95,$89,$38,$99,$36,$35
        !byte $39,$58,$33,$69,$33,$99,$35,$53,$39,$68,$69,$96,$65,$66,$39,$39
        !byte $53,$53,$58,$65,$98,$33,$88,$83,$33,$95,$93,$65,$32,$58,$86,$55
        !byte $65,$33,$69,$56,$98,$69,$39,$56,$93,$38,$95,$83,$98,$06,$03,$03
        !byte $05,$08,$05,$08,$09,$05,$08,$05,$06,$06,$06,$06,$09,$03,$03,$03
        !byte $09,$06,$09,$09,$26,$06,$08,$03,$09,$06,$05,$08,$06,$06,$08,$08
        !byte $06,$06,$06,$05,$06,$09,$09,$09,$09,$03,$03,$06,$03,$06,$09,$03
        !byte $06,$03,$05,$0b,$09,$08,$08,$05,$06,$09,$06,$81,$22,$00,$0b,$08
        !byte $05,$05,$08,$08,$09,$05,$05,$05,$09,$03,$81,$12,$00,$03,$03,$08
        !byte $08,$83,$41,$00,$01,$05,$81,$29,$00,$18,$05,$09,$03,$05,$08,$08
        !byte $06,$05,$05,$03,$05,$09,$05,$03,$05,$05,$03,$06,$08,$09,$06,$06
        !byte $08,$09,$81,$3d,$00,$82,$23,$00,$06,$06,$09,$05,$05,$03,$08,$82
        !byte $03,$00,$02,$05,$05,$81,$11,$00,$15,$09,$08,$08,$09,$09,$08,$05
        !byte $03,$03,$09,$09,$08,$08,$08,$05,$09,$09,$08,$06,$08,$09,$81,$52
        !byte $00,$81,$88,$00,$11,$08,$03,$06,$05,$03,$03,$03,$08,$05,$09,$06
        !byte $03,$08,$05,$05,$09,$05,$81,$83,$00,$07,$09,$08,$05,$06,$03,$09
        !byte $09,$81,$5e,$00,$05,$05,$05,$05,$03,$03,$81,$22,$00,$81,$d5,$00
        !byte $02,$03,$08,$81,$d4,$00,$06,$09,$09,$06,$03,$05,$09,$81,$73,$00
        !byte $03,$08,$06,$05,$81,$1c,$00,$01,$08,$81,$63,$00,$04,$05,$05,$03
        !byte $09,$81,$68,$00,$01,$06,$82,$04,$00,$04,$05,$06,$05,$08,$81,$40
        !byte $00,$01,$08,$81,$0c,$00,$02,$05,$05,$82,$99,$00,$81,$40,$00,$06
        !byte $03,$08,$06,$08,$08,$03,$82,$b2,$00,$06,$05,$09,$09,$03,$06,$08
        !byte $81,$20,$01,$81,$2a,$01,$03,$05,$05,$05,$81,$38,$01,$02,$06,$08
        !byte $82,$5b,$00,$81,$b2,$00,$81,$99,$00,$82,$36,$01,$82,$6e,$00,$05
        !byte $09,$06,$09,$05,$09,$81,$21,$00,$82,$67,$00,$01,$06,$81,$97,$00
        !byte $03,$08,$09,$08,$81,$7c,$00,$01,$08,$81,$12,$01,$06,$03,$05,$08
        !byte $09,$08,$08,$81,$63,$01,$03,$08,$06,$09,$81,$49,$00,$02,$09,$08
        !byte $81,$c1,$00,$09,$06,$03,$03,$08,$03,$03,$09,$08,$05,$81,$ec,$00
        !byte $81,$bd,$00,$02,$08,$09,$83,$7f,$01,$02,$08,$05,$81,$f9,$00,$82
        !byte $22,$01,$81,$33,$00,$01,$08,$81,$9f,$00,$02,$05,$08,$81,$78,$00
        !byte $82,$a5,$00,$82,$24,$01,$81,$1c,$00,$01,$06,$83,$cb,$01,$01,$03
        !byte $81,$d1,$00,$81,$8e,$01,$02,$09,$08,$81,$90,$00,$82,$3f,$01,$82
        !byte $49,$00,$82,$2e,$00,$81,$4b,$00,$83,$f5,$01,$81,$68,$01,$01,$09
        !byte $81,$0c,$00,$01,$09,$82,$20,$00,$81,$e1,$01,$81,$59,$01,$01,$05
        !byte $81,$d5,$01,$82,$01,$01,$83,$2f,$01,$01,$08,$81,$cc,$00,$81,$d1
        !byte $01,$81,$4c,$01,$81,$0d,$02,$82,$b0,$01,$81,$48,$01,$02,$06,$09
        !byte $81,$0c,$00,$02,$05,$09,$81,$83,$00,$82,$1b,$01,$04,$09,$08,$06
        !byte $05,$81,$29,$02,$81,$cf,$00,$03,$06,$09,$08,$81,$65,$00,$82,$92
        !byte $01,$01,$06,$83,$67,$00,$82,$0d,$00,$82,$63,$01,$01,$03,$81,$59
        !byte $01,$82,$76,$00,$82,$4b,$00,$01,$09,$81,$6d,$00,$03,$03,$09,$09
        !byte $81,$00,$02,$05,$05,$06,$08,$09,$08,$82,$43,$00,$81,$91,$02,$81
        !byte $b7,$01,$01,$06,$81,$69,$01,$01,$09,$81,$87,$00,$01,$08,$81,$aa
        !byte $01,$07,$08,$03,$09,$03,$03,$08,$08,$81,$ed,$00,$02,$09,$06,$81
        !byte $60,$02,$04,$09,$05,$06,$01,$81,$36,$00,$05,$03,$05,$03,$08,$08
        !byte $81,$c5,$00,$81,$8b,$01,$01,$03,$81,$ad,$01,$81,$f1,$01,$82,$68
        !byte $02,$83,$3e,$00,$01,$09,$81,$13,$02,$81,$33,$02,$03,$03,$05,$09
        !byte $81,$59,$00,$81,$af,$00,$81,$2d,$00,$01,$06,$81,$ac,$00,$81,$00
        !byte $01,$85,$cc,$00,$82,$02,$02,$81,$2f,$00,$81,$af,$01,$82,$69,$01
        !byte $81,$86,$01,$82,$89,$00,$81,$e1,$00,$01,$06,$81,$73,$01,$01,$08
        !byte $81,$62,$01,$82,$db,$02,$83,$cf,$02,$81,$e2,$02,$02,$09,$05,$82
        !byte $aa,$01,$01,$03,$81,$a2,$00,$81,$fe,$01,$82,$88,$01,$81,$42,$01
        !byte $81,$7f,$01,$81,$37,$00,$03,$06,$03,$02,$82,$94,$02,$81,$b3,$02
        !byte $01,$02,$82,$19,$01,$01,$08,$82,$76,$02,$02,$03,$08,$83,$2d,$02
        !byte $81,$a2,$00,$81,$3e,$00,$82,$91,$03,$82,$55,$01,$02,$05,$05,$82
        !byte $af,$02,$05,$05,$08,$06,$03,$03,$81,$5e,$03,$81,$ab,$00,$81,$8b
        !byte $02,$01,$09,$81,$29,$02,$01,$03,$81,$33,$00,$81,$40,$00,$01,$08
        !byte $82,$5e,$03,$82,$a4,$01,$82,$15,$02,$81,$dd,$00,$81,$24,$02,$01
        !byte $05,$81,$2d,$00,$82,$8a,$02,$01,$00,$00
blob_end
