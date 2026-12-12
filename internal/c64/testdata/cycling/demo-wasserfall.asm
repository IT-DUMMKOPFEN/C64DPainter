; ==============================================================
; demo-wasserfall – erzeugt mit C64 Color Cycling v0.14.0
; done by IT-DUMMKOPFEN
; ==============================================================
; Assemblieren:  acme demo-wasserfall.asm   (erzeugt demo-wasserfall.prg)
; Start:         LOAD"DEMO-WASSERFALL",8,1  und  RUN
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
;   0: "Wasserfall"  Kette 6=Blau > 14=Hellblau > 3=Cyan > 1=Weiß, Richtung backward
;      4 Phasen, Zyklus 16 Frames, Start bei Phase 0, 1008 Slots in 336 Zellen
;   1: "Fackeln"  Kette 2=Rot > 10=Hellrot > 7=Gelb > 1=Weiß, Richtung pingpong
;      6 Phasen, Zyklus 18 Frames, Start bei Phase 0, 30 Slots in 18 Zellen
; ==============================================================

        !cpu 6510
        !to "demo-wasserfall.prg", cbm

; ---- Konstanten ----
BITMAP          = $6000 ; Bitmap (8000 Bytes)
SCREEN_TMP      = $7f40 ; entpacktes Screen-RAM (wird nach SCREEN kopiert)
COLOR_TMP       = $8328 ; entpacktes Color-RAM (wird nach $D800 kopiert)
BG_TMP          = $8710 ; entpackte Hintergrundfarbe
SCREEN          = $5c00 ; Screen-RAM in VIC-Bank 1
COLRAM          = $d800 ; Color-RAM
BLOB_DEST       = $c1d0 ; Ziel der gepackten Daten (endet bei $CFFF)
BLOB_PAGES      = $0f ; Anzahl zu verschiebender Pages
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
        lda #$04
        sta CNT0                    ; Dauer der ersten Phase
        lda #$01
        sta CHG0                    ; beim ersten Mal alles schreiben
        lda #$00
        sta PHASE1
        lda #$03
        sta CNT1                    ; Dauer der ersten Phase
        lda #$01
        sta CHG1                    ; beim ersten Mal alles schreiben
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
; Bereich 0: "Wasserfall"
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
        lda #$04                    ; alle 4 Frames
        sta CNT0
irq_t0
; Bereich 1: "Fackeln"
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
        lda #$03                    ; alle 3 Frames
        sta CNT1
irq_t1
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
        lda t0_g1_hi,x              ; Screen-RAM, 56 Zelle(n)
        ora t0_g0_lo,x
        sta $5cae
        sta $5cb4
        sta $5cb9
        sta $5cda
        sta $5d00
        sta $5d26
        sta $5d2c
        sta $5d31
        sta $5d52
        sta $5d78
        sta $5d9e
        sta $5da4
        sta $5da9
        sta $5dca
        sta $5df0
        sta $5e16
        sta $5e1c
        sta $5e21
        sta $5e42
        sta $5e68
        sta $5e8e
        sta $5e94
        sta $5e99
        sta $5eba
        sta $5ee0
        sta $5f06
        sta $5f0c
        sta $5f11
        sta $5f32
        sta $5f58
        sta $5f71
        sta $5f77
        sta $5f79
        sta $5f7a
        sta $5f7c
        sta $5f82
        sta $5f84
        sta $5f8a
        sta $5f8c
        sta $5f96
        sta $5faf
        sta $5fb3
        sta $5fb7
        sta $5fbb
        sta $5fbf
        sta $5fc0
        sta $5fc3
        sta $5fc5
        sta $5fc6
        sta $5fc8
        sta $5fcb
        sta $5fcd
        sta $5fce
        sta $5fd0
        sta $5fd3
        sta $5fd5
        lda t0_g2_lo,x              ; Color-RAM, 112 Zelle(n)
        sta $d8ae
        sta $d8b3
        sta $d8b4
        sta $d8b5
        sta $d8b9
        sta $d8d9
        sta $d8da
        sta $d8de
        sta $d8df
        sta $d8ff
        sta $d900
        sta $d908
        sta $d926
        sta $d92b
        sta $d92c
        sta $d92d
        sta $d931
        sta $d951
        sta $d952
        sta $d956
        sta $d957
        sta $d977
        sta $d978
        sta $d980
        sta $d99e
        sta $d9a3
        sta $d9a4
        sta $d9a5
        sta $d9a9
        sta $d9c9
        sta $d9ca
        sta $d9ce
        sta $d9cf
        sta $d9ef
        sta $d9f0
        sta $d9f8
        sta $da16
        sta $da1b
        sta $da1c
        sta $da1d
        sta $da21
        sta $da41
        sta $da42
        sta $da46
        sta $da47
        sta $da67
        sta $da68
        sta $da70
        sta $da8e
        sta $da93
        sta $da94
        sta $da95
        sta $da99
        sta $dab9
        sta $daba
        sta $dabe
        sta $dabf
        sta $dadf
        sta $dae0
        sta $dae8
        sta $db06
        sta $db0b
        sta $db0c
        sta $db0d
        sta $db11
        sta $db31
        sta $db32
        sta $db36
        sta $db37
        sta $db57
        sta $db58
        sta $db60
        sta $db71
        sta $db77
        sta $db79
        sta $db7a
        sta $db7c
        sta $db82
        sta $db84
        sta $db86
        sta $db88
        sta $db8a
        sta $db8c
        sta $db8e
        sta $db90
        sta $db92
        sta $db94
        sta $db96
        sta $db9a
        sta $db9c
        sta $dba7
        sta $dba9
        sta $dbaf
        sta $dbb1
        sta $dbb3
        sta $dbb7
        sta $dbb9
        sta $dbbb
        sta $dbbf
        sta $dbc0
        sta $dbc3
        sta $dbc5
        sta $dbc6
        sta $dbc8
        sta $dbcb
        sta $dbcd
        sta $dbce
        sta $dbd0
        sta $dbd3
        sta $dbd5
        sta $dbdd
        sta $dbe5
        lda t0_g1_hi,x              ; Screen-RAM, 56 Zelle(n)
        ora t0_g2_lo,x
        sta $5caf
        sta $5cb8
        sta $5cdb
        sta $5cdd
        sta $5d01
        sta $5d06
        sta $5d07
        sta $5d27
        sta $5d30
        sta $5d53
        sta $5d55
        sta $5d79
        sta $5d7e
        sta $5d7f
        sta $5d9f
        sta $5da8
        sta $5dcb
        sta $5dcd
        sta $5df1
        sta $5df6
        sta $5df7
        sta $5e17
        sta $5e20
        sta $5e43
        sta $5e45
        sta $5e69
        sta $5e6e
        sta $5e6f
        sta $5e8f
        sta $5e98
        sta $5ebb
        sta $5ebd
        sta $5ee1
        sta $5ee6
        sta $5ee7
        sta $5f07
        sta $5f10
        sta $5f33
        sta $5f35
        sta $5f59
        sta $5f5e
        sta $5f5f
        sta $5f72
        sta $5f74
        sta $5f7f
        sta $5f81
        sta $5f89
        sta $5f91
        sta $5fb5
        sta $5fbd
        sta $5fd6
        sta $5fd8
        sta $5fde
        sta $5fe0
        sta $5fe2
        sta $5fe4
        lda t0_g0_lo,x              ; Color-RAM, 112 Zelle(n)
        sta $d8af
        sta $d8b0
        sta $d8b8
        sta $d8d6
        sta $d8db
        sta $d8dc
        sta $d8dd
        sta $d8e1
        sta $d901
        sta $d902
        sta $d906
        sta $d907
        sta $d927
        sta $d928
        sta $d930
        sta $d94e
        sta $d953
        sta $d954
        sta $d955
        sta $d959
        sta $d979
        sta $d97a
        sta $d97e
        sta $d97f
        sta $d99f
        sta $d9a0
        sta $d9a8
        sta $d9c6
        sta $d9cb
        sta $d9cc
        sta $d9cd
        sta $d9d1
        sta $d9f1
        sta $d9f2
        sta $d9f6
        sta $d9f7
        sta $da17
        sta $da18
        sta $da20
        sta $da3e
        sta $da43
        sta $da44
        sta $da45
        sta $da49
        sta $da69
        sta $da6a
        sta $da6e
        sta $da6f
        sta $da8f
        sta $da90
        sta $da98
        sta $dab6
        sta $dabb
        sta $dabc
        sta $dabd
        sta $dac1
        sta $dae1
        sta $dae2
        sta $dae6
        sta $dae7
        sta $db07
        sta $db08
        sta $db10
        sta $db2e
        sta $db33
        sta $db34
        sta $db35
        sta $db39
        sta $db59
        sta $db5a
        sta $db5e
        sta $db5f
        sta $db72
        sta $db74
        sta $db7f
        sta $db81
        sta $db87
        sta $db89
        sta $db8b
        sta $db8f
        sta $db91
        sta $db93
        sta $db97
        sta $db98
        sta $db9b
        sta $db9d
        sta $db9e
        sta $dba0
        sta $dba3
        sta $dba5
        sta $dba6
        sta $dba8
        sta $dbab
        sta $dbad
        sta $dbb5
        sta $dbbd
        sta $dbc1
        sta $dbc7
        sta $dbc9
        sta $dbca
        sta $dbcc
        sta $dbd2
        sta $dbd4
        sta $dbd6
        sta $dbd8
        sta $dbda
        sta $dbdc
        sta $dbde
        sta $dbe0
        sta $dbe2
        sta $dbe4
        sta $dbe6
        lda t0_g2_hi,x              ; Screen-RAM, 56 Zelle(n)
        ora t0_g1_lo,x
        sta $5cb0
        sta $5cd6
        sta $5cdc
        sta $5ce1
        sta $5d02
        sta $5d28
        sta $5d4e
        sta $5d54
        sta $5d59
        sta $5d7a
        sta $5da0
        sta $5dc6
        sta $5dcc
        sta $5dd1
        sta $5df2
        sta $5e18
        sta $5e3e
        sta $5e44
        sta $5e49
        sta $5e6a
        sta $5e90
        sta $5eb6
        sta $5ebc
        sta $5ec1
        sta $5ee2
        sta $5f08
        sta $5f2e
        sta $5f34
        sta $5f39
        sta $5f5a
        sta $5f87
        sta $5f8b
        sta $5f8f
        sta $5f93
        sta $5f97
        sta $5f98
        sta $5f9b
        sta $5f9d
        sta $5f9e
        sta $5fa0
        sta $5fa3
        sta $5fa5
        sta $5fa6
        sta $5fa8
        sta $5fab
        sta $5fad
        sta $5fc1
        sta $5fc7
        sta $5fc9
        sta $5fca
        sta $5fcc
        sta $5fd2
        sta $5fd4
        sta $5fda
        sta $5fdc
        sta $5fe6
        lda t0_g2_hi,x              ; Screen-RAM, 56 Zelle(n)
        ora t0_g0_lo,x
        sta $5cb1
        sta $5cb6
        sta $5cb7
        sta $5cd7
        sta $5ce0
        sta $5d03
        sta $5d05
        sta $5d29
        sta $5d2e
        sta $5d2f
        sta $5d4f
        sta $5d58
        sta $5d7b
        sta $5d7d
        sta $5da1
        sta $5da6
        sta $5da7
        sta $5dc7
        sta $5dd0
        sta $5df3
        sta $5df5
        sta $5e19
        sta $5e1e
        sta $5e1f
        sta $5e3f
        sta $5e48
        sta $5e6b
        sta $5e6d
        sta $5e91
        sta $5e96
        sta $5e97
        sta $5eb7
        sta $5ec0
        sta $5ee3
        sta $5ee5
        sta $5f09
        sta $5f0e
        sta $5f0f
        sta $5f2f
        sta $5f38
        sta $5f5b
        sta $5f5d
        sta $5f8d
        sta $5f95
        sta $5fae
        sta $5fb0
        sta $5fb6
        sta $5fb8
        sta $5fba
        sta $5fbc
        sta $5fc2
        sta $5fc4
        sta $5fcf
        sta $5fd1
        sta $5fd9
        sta $5fe1
        lda t0_g1_lo,x              ; Color-RAM, 112 Zelle(n)
        sta $d8b1
        sta $d8b2
        sta $d8b6
        sta $d8b7
        sta $d8d7
        sta $d8d8
        sta $d8e0
        sta $d8fe
        sta $d903
        sta $d904
        sta $d905
        sta $d909
        sta $d929
        sta $d92a
        sta $d92e
        sta $d92f
        sta $d94f
        sta $d950
        sta $d958
        sta $d976
        sta $d97b
        sta $d97c
        sta $d97d
        sta $d981
        sta $d9a1
        sta $d9a2
        sta $d9a6
        sta $d9a7
        sta $d9c7
        sta $d9c8
        sta $d9d0
        sta $d9ee
        sta $d9f3
        sta $d9f4
        sta $d9f5
        sta $d9f9
        sta $da19
        sta $da1a
        sta $da1e
        sta $da1f
        sta $da3f
        sta $da40
        sta $da48
        sta $da66
        sta $da6b
        sta $da6c
        sta $da6d
        sta $da71
        sta $da91
        sta $da92
        sta $da96
        sta $da97
        sta $dab7
        sta $dab8
        sta $dac0
        sta $dade
        sta $dae3
        sta $dae4
        sta $dae5
        sta $dae9
        sta $db09
        sta $db0a
        sta $db0e
        sta $db0f
        sta $db2f
        sta $db30
        sta $db38
        sta $db56
        sta $db5b
        sta $db5c
        sta $db5d
        sta $db61
        sta $db70
        sta $db73
        sta $db75
        sta $db76
        sta $db78
        sta $db7b
        sta $db7d
        sta $db7e
        sta $db80
        sta $db83
        sta $db85
        sta $db8d
        sta $db95
        sta $db99
        sta $db9f
        sta $dba1
        sta $dba2
        sta $dba4
        sta $dbaa
        sta $dbac
        sta $dbae
        sta $dbb0
        sta $dbb2
        sta $dbb4
        sta $dbb6
        sta $dbb8
        sta $dbba
        sta $dbbc
        sta $dbbe
        sta $dbc2
        sta $dbc4
        sta $dbcf
        sta $dbd1
        sta $dbd7
        sta $dbd9
        sta $dbdb
        sta $dbdf
        sta $dbe1
        sta $dbe3
        sta $dbe7
        lda t0_g0_hi,x              ; Screen-RAM, 56 Zelle(n)
        ora t0_g2_lo,x
        sta $5cb2
        sta $5cd8
        sta $5cfe
        sta $5d04
        sta $5d09
        sta $5d2a
        sta $5d50
        sta $5d76
        sta $5d7c
        sta $5d81
        sta $5da2
        sta $5dc8
        sta $5dee
        sta $5df4
        sta $5df9
        sta $5e1a
        sta $5e40
        sta $5e66
        sta $5e6c
        sta $5e71
        sta $5e92
        sta $5eb8
        sta $5ede
        sta $5ee4
        sta $5ee9
        sta $5f0a
        sta $5f30
        sta $5f56
        sta $5f5c
        sta $5f61
        sta $5f70
        sta $5f73
        sta $5f75
        sta $5f76
        sta $5f78
        sta $5f7b
        sta $5f7d
        sta $5f7e
        sta $5f80
        sta $5f83
        sta $5f85
        sta $5f99
        sta $5f9f
        sta $5fa1
        sta $5fa2
        sta $5fa4
        sta $5faa
        sta $5fac
        sta $5fb2
        sta $5fb4
        sta $5fbe
        sta $5fd7
        sta $5fdb
        sta $5fdf
        sta $5fe3
        sta $5fe7
        lda t0_g0_hi,x              ; Screen-RAM, 56 Zelle(n)
        ora t0_g1_lo,x
        sta $5cb3
        sta $5cb5
        sta $5cd9
        sta $5cde
        sta $5cdf
        sta $5cff
        sta $5d08
        sta $5d2b
        sta $5d2d
        sta $5d51
        sta $5d56
        sta $5d57
        sta $5d77
        sta $5d80
        sta $5da3
        sta $5da5
        sta $5dc9
        sta $5dce
        sta $5dcf
        sta $5def
        sta $5df8
        sta $5e1b
        sta $5e1d
        sta $5e41
        sta $5e46
        sta $5e47
        sta $5e67
        sta $5e70
        sta $5e93
        sta $5e95
        sta $5eb9
        sta $5ebe
        sta $5ebf
        sta $5edf
        sta $5ee8
        sta $5f0b
        sta $5f0d
        sta $5f31
        sta $5f36
        sta $5f37
        sta $5f57
        sta $5f60
        sta $5f86
        sta $5f88
        sta $5f8e
        sta $5f90
        sta $5f92
        sta $5f94
        sta $5f9a
        sta $5f9c
        sta $5fa7
        sta $5fa9
        sta $5fb1
        sta $5fb9
        sta $5fdd
        sta $5fe5
b0_end
; Block 1: hängt von Bereich 1 ab
        lda CHG1
        bne b1_go
        jmp b1_end
b1_go
        ldx PHASE1                  ; X = Phase 1
        lda t1_g0_hi,x              ; Screen-RAM, 4 Zelle(n)
        sta $5de4
        sta $5de6
        sta $5e01
        sta $5e03
        lda t1_g1_hi,x              ; Screen-RAM, 4 Zelle(n)
        ora t1_g0_lo,x
        sta $5de5
        sta $5e02
        sta $5e36
        sta $5e53
        lda t1_g0_hi,x              ; Screen-RAM, 6 Zelle(n)
        ora t1_g1_lo,x
        sta $5e0c
        sta $5e0e
        sta $5e29
        sta $5e2b
        sta $5e34
        sta $5e51
        lda t1_g2_hi,x              ; Screen-RAM, 2 Zelle(n)
        ora t1_g1_lo,x
        sta $5e0d
        sta $5e2a
        lda t1_g2_hi,x              ; Screen-RAM, 2 Zelle(n)
        sta $5e35
        sta $5e52
b1_end
        rts

; ==============================================================
; Farbtabellen: pro Bereich und Gruppe (Startfarbe + Versatz) ein Eintrag pro Phase.
; _hi = Farbe im oberen Nibble (Screen-RAM Bitpaar 01), _lo = unteres Nibble
; ==============================================================
t0_g0_hi
        !byte $60,$10,$30,$e0
t0_g0_lo
        !byte $06,$01,$03,$0e
t0_g1_hi
        !byte $e0,$60,$10,$30
t0_g1_lo
        !byte $0e,$06,$01,$03
t0_g2_hi
        !byte $30,$e0,$60,$10
t0_g2_lo
        !byte $03,$0e,$06,$01
t1_g0_hi
        !byte $20,$a0,$70,$10,$70,$a0
t1_g0_lo
        !byte $02,$0a,$07,$01,$07,$0a
t1_g1_hi
        !byte $a0,$70,$10,$20,$10,$70
t1_g1_lo
        !byte $0a,$07,$01,$02,$01,$07
t1_g2_hi
        !byte $70,$10,$20,$a0,$20,$10
t1_g2_lo
        !byte $07,$01,$02,$0a,$02,$01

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
; Bilddaten: 10001 Bytes -> 3632 Bytes (gepackt)
; ==============================================================
blob
        !byte $02,$40,$00,$87,$01,$00,$01,$01,$82,$06,$00,$02,$10,$00,$a2,$01
        !byte $00,$93,$27,$00,$82,$43,$00,$02,$01,$04,$90,$20,$00,$05,$01,$00
        !byte $00,$10,$44,$85,$0d,$00,$83,$76,$00,$03,$01,$01,$40,$93,$49,$00
        !byte $01,$01,$8c,$0e,$00,$01,$04,$88,$0e,$00,$01,$05,$89,$1b,$00,$01
        !byte $40,$84,$2e,$00,$03,$01,$04,$04,$84,$2a,$00,$03,$10,$00,$04,$87
        !byte $2f,$00,$01,$40,$81,$5d,$00,$01,$01,$82,$62,$00,$85,$14,$00,$01
        !byte $04,$91,$b5,$00,$93,$cc,$00,$01,$40,$93,$f9,$00,$82,$b5,$00,$03
        !byte $00,$00,$41,$8b,$4c,$00,$01,$04,$9b,$1f,$01,$02,$01,$40,$8a,$de
        !byte $00,$01,$04,$95,$8b,$00,$02,$10,$40,$8c,$03,$01,$01,$01,$83,$88
        !byte $00,$01,$04,$91,$68,$00,$01,$04,$91,$aa,$00,$01,$04,$8b,$39,$00
        !byte $8c,$01,$00,$81,$1e,$00,$01,$04,$83,$9d,$00,$01,$01,$96,$73,$01
        !byte $01,$01,$8b,$2e,$00,$92,$e2,$00,$01,$10,$8e,$0b,$00,$01,$40,$85
        !byte $3c,$00,$86,$ec,$00,$01,$04,$8f,$7c,$00,$85,$32,$00,$01,$40,$86
        !byte $34,$00,$01,$04,$81,$f5,$00,$86,$7a,$02,$81,$24,$00,$05,$40,$01
        !byte $04,$00,$44,$83,$86,$00,$81,$5b,$00,$01,$10,$84,$15,$01,$06,$80
        !byte $20,$01,$40,$11,$46,$84,$64,$00,$01,$20,$82,$d8,$01,$82,$18,$00
        !byte $81,$20,$00,$07,$11,$00,$08,$00,$01,$40,$10,$86,$34,$00,$01,$11
        !byte $81,$1a,$00,$03,$40,$00,$48,$82,$08,$00,$07,$00,$00,$40,$10,$40
        !byte $08,$04,$84,$0a,$02,$81,$1f,$02,$82,$88,$02,$81,$0e,$00,$84,$ea
        !byte $00,$01,$42,$81,$4a,$00,$01,$08,$84,$a7,$01,$08,$01,$84,$00,$00
        !byte $11,$44,$00,$20,$81,$66,$00,$81,$ca,$02,$05,$01,$40,$00,$44,$11
        !byte $88,$c6,$00,$0f,$10,$04,$00,$00,$02,$40,$00,$40,$01,$00,$11,$00
        !byte $10,$40,$02,$81,$6e,$00,$81,$6c,$00,$01,$20,$81,$1c,$00,$01,$01
        !byte $83,$d1,$00,$02,$01,$22,$83,$14,$01,$03,$04,$11,$04,$82,$63,$00
        !byte $82,$26,$00,$05,$00,$04,$10,$44,$01,$82,$66,$00,$84,$a0,$00,$0a
        !byte $04,$10,$00,$80,$06,$00,$00,$21,$40,$11,$81,$28,$00,$81,$c8,$00
        !byte $01,$44,$85,$d1,$02,$81,$3f,$00,$04,$20,$40,$00,$00,$81,$18,$00
        !byte $04,$12,$00,$10,$42,$83,$d8,$00,$84,$20,$01,$06,$10,$00,$80,$00
        !byte $00,$88,$81,$09,$00,$0b,$44,$00,$44,$00,$40,$01,$44,$10,$44,$11
        !byte $44,$82,$8e,$00,$0f,$44,$11,$44,$10,$40,$10,$04,$11,$00,$11,$44
        !byte $11,$00,$11,$40,$81,$10,$00,$81,$5c,$00,$09,$01,$44,$19,$44,$11
        !byte $04,$00,$40,$11,$81,$20,$00,$83,$14,$00,$02,$44,$00,$81,$04,$00
        !byte $82,$10,$00,$04,$10,$24,$01,$44,$85,$0c,$00,$81,$48,$00,$03,$01
        !byte $24,$10,$82,$2a,$00,$81,$22,$00,$03,$01,$44,$01,$81,$0c,$00,$82
        !byte $10,$00,$83,$68,$00,$07,$10,$04,$11,$40,$10,$04,$10,$82,$44,$00
        !byte $04,$11,$04,$10,$64,$81,$56,$00,$05,$01,$44,$10,$40,$01,$81,$82
        !byte $00,$02,$40,$91,$81,$20,$00,$81,$62,$00,$03,$44,$01,$42,$82,$06
        !byte $00,$81,$2a,$00,$82,$02,$00,$81,$f4,$00,$82,$80,$00,$01,$40,$81
        !byte $b6,$00,$01,$11,$84,$72,$00,$04,$11,$44,$00,$0a,$83,$60,$00,$04
        !byte $20,$40,$00,$04,$81,$46,$00,$03,$10,$46,$91,$83,$70,$00,$01,$40
        !byte $81,$86,$00,$04,$01,$44,$11,$04,$81,$44,$00,$04,$01,$44,$01,$04
        !byte $83,$28,$00,$0e,$01,$04,$11,$04,$10,$40,$90,$44,$00,$04,$01,$44
        !byte $10,$00,$81,$10,$00,$0b,$01,$44,$11,$40,$99,$44,$11,$06,$11,$04
        !byte $10,$81,$ce,$00,$02,$44,$00,$81,$50,$01,$08,$44,$01,$40,$01,$40
        !byte $01,$04,$19,$83,$b4,$00,$81,$6a,$00,$82,$1e,$01,$82,$c0,$00,$06
        !byte $44,$11,$24,$00,$40,$12,$81,$b2,$00,$04,$40,$01,$44,$55,$81,$01
        !byte $00,$04,$56,$56,$5a,$55,$84,$01,$00,$01,$a9,$82,$06,$00,$0e,$57
        !byte $57,$aa,$aa,$aa,$a5,$95,$55,$55,$55,$aa,$aa,$5a,$56,$83,$23,$00
        !byte $06,$56,$56,$55,$d5,$d5,$d5,$84,$27,$00,$01,$95,$85,$30,$00,$09
        !byte $95,$95,$a5,$a5,$a5,$95,$95,$55,$6a,$84,$42,$00,$02,$aa,$a5,$81
        !byte $3f,$00,$02,$5f,$5f,$81,$0c,$00,$04,$6a,$aa,$aa,$aa,$82,$24,$00
        !byte $10,$a5,$a5,$a9,$97,$97,$95,$95,$97,$97,$a7,$a5,$a5,$55,$5f,$ff
        !byte $fa,$81,$25,$00,$0e,$5a,$aa,$af,$ff,$f5,$55,$5a,$95,$55,$7f,$ff
        !byte $ea,$aa,$95,$81,$2d,$00,$05,$bf,$ff,$d5,$55,$6a,$8d,$10,$00,$07
        !byte $6a,$55,$d5,$ff,$bf,$aa,$6a,$82,$8a,$00,$02,$ff,$ff,$86,$07,$00
        !byte $01,$aa,$86,$10,$00,$15,$a9,$aa,$fe,$ff,$57,$55,$a9,$56,$55,$fd
        !byte $ff,$ab,$aa,$56,$55,$b5,$95,$55,$95,$95,$96,$83,$78,$00,$02,$55
        !byte $55,$82,$9c,$00,$01,$95,$81,$a4,$00,$85,$b0,$00,$01,$56,$84,$08
        !byte $00,$02,$57,$57,$81,$bc,$00,$04,$95,$95,$aa,$aa,$82,$5d,$00,$03
        !byte $55,$aa,$a9,$83,$b9,$00,$82,$1d,$00,$01,$69,$85,$40,$00,$81,$23
        !byte $00,$90,$f0,$00,$07,$a5,$a9,$a5,$aa,$6a,$6a,$5a,$84,$f3,$00,$03
        !byte $56,$5a,$aa,$82,$01,$00,$82,$29,$01,$01,$56,$84,$29,$01,$8d,$28
        !byte $01,$01,$a5,$83,$01,$00,$01,$95,$85,$69,$01,$01,$fd,$83,$3a,$00
        !byte $81,$23,$01,$85,$24,$00,$81,$27,$01,$02,$a9,$95,$84,$61,$00,$86
        !byte $b0,$00,$85,$7e,$01,$07,$57,$56,$56,$55,$56,$55,$56,$dd,$40,$01
        !byte $8b,$78,$00,$04,$55,$55,$5a,$56,$87,$14,$00,$01,$96,$82,$e7,$00
        !byte $01,$a9,$81,$b0,$00,$01,$57,$84,$2e,$02,$01,$aa,$85,$2b,$00,$86
        !byte $e9,$00,$84,$01,$00,$03,$6a,$5a,$5a,$82,$0b,$01,$03,$6a,$6a,$5a
        !byte $86,$41,$00,$81,$28,$01,$01,$a5,$82,$56,$02,$02,$57,$7f,$84,$16
        !byte $01,$84,$e8,$00,$01,$95,$87,$60,$01,$01,$a5,$90,$50,$02,$84,$98
        !byte $01,$89,$50,$02,$84,$d7,$01,$01,$a5,$8c,$77,$00,$01,$55,$83,$d7
        !byte $01,$81,$de,$00,$83,$10,$00,$02,$f5,$d5,$83,$67,$01,$08,$57,$57
        !byte $55,$57,$ab,$aa,$ab,$ab,$e1,$40,$01,$04,$6a,$aa,$6a,$aa,$95,$50
        !byte $02,$01,$a5,$8c,$50,$02,$81,$47,$02,$81,$2a,$01,$01,$aa,$88,$29
        !byte $01,$01,$56,$81,$66,$01,$01,$a9,$82,$2a,$00,$01,$5f,$85,$3f,$02
        !byte $03,$55,$56,$5a,$82,$01,$00,$8d,$c8,$02,$9a,$50,$02,$04,$a9,$a9
        !byte $aa,$5a,$81,$60,$00,$88,$c5,$01,$01,$56,$8b,$df,$01,$01,$55,$84
        !byte $53,$01,$03,$55,$fd,$f5,$83,$40,$00,$85,$15,$00,$83,$c8,$02,$02
        !byte $55,$d5,$89,$10,$02,$03,$56,$55,$56,$e2,$80,$02,$81,$c0,$01,$8d
        !byte $50,$02,$01,$5a,$a6,$50,$02,$02,$56,$56,$81,$2b,$00,$01,$95,$91
        !byte $c8,$02,$85,$c0,$04,$01,$95,$83,$f5,$00,$02,$56,$6a,$85,$50,$02
        !byte $01,$a9,$85,$50,$02,$02,$a9,$55,$8f,$01,$00,$83,$50,$02,$83,$1a
        !byte $01,$01,$55,$84,$27,$01,$01,$aa,$84,$27,$01,$83,$3d,$01,$03,$95
        !byte $95,$a5,$92,$c8,$02,$03,$a5,$a5,$a5,$85,$b0,$00,$08,$ab,$ab,$ab
        !byte $a7,$55,$57,$57,$57,$dd,$40,$01,$84,$4f,$02,$02,$56,$6a,$b4,$50
        !byte $02,$03,$57,$57,$55,$86,$30,$05,$01,$95,$83,$e0,$00,$82,$e0,$04
        !byte $84,$3a,$01,$85,$c8,$02,$81,$30,$05,$82,$33,$01,$01,$55,$8e,$50
        !byte $02,$01,$6a,$8e,$50,$02,$01,$65,$84,$50,$02,$01,$55,$90,$18,$05
        !byte $84,$d7,$01,$81,$b4,$01,$84,$40,$00,$83,$f1,$03,$01,$d5,$8c,$a0
        !byte $01,$83,$af,$00,$df,$80,$02,$82,$7d,$04,$03,$95,$97,$bf,$89,$50
        !byte $02,$81,$01,$00,$8d,$e9,$00,$01,$57,$83,$29,$01,$82,$17,$00,$01
        !byte $95,$88,$50,$02,$02,$a5,$95,$8b,$ba,$02,$83,$77,$01,$87,$01,$00
        !byte $83,$18,$05,$83,$f8,$03,$01,$56,$a8,$50,$02,$83,$ae,$01,$02,$5a
        !byte $5a,$85,$76,$06,$85,$e8,$03,$81,$e0,$04,$01,$55,$84,$40,$00,$81
        !byte $29,$01,$84,$27,$00,$01,$56,$8d,$c5,$02,$08,$56,$55,$d6,$d6,$d6
        !byte $d5,$d6,$d6,$de,$c0,$03,$02,$95,$55,$88,$17,$02,$81,$90,$05,$86
        !byte $a8,$05,$02,$95,$a5,$97,$50,$02,$01,$95,$8c,$50,$02,$83,$20,$01
        !byte $84,$c8,$02,$87,$ce,$00,$02,$56,$aa,$82,$e0,$03,$01,$6a,$86,$50
        !byte $05,$01,$55,$95,$50,$02,$01,$00,$a4,$01,$00,$8d,$28,$01,$85,$d7
        !byte $01,$86,$18,$08,$84,$f0,$06,$01,$d6,$84,$49,$03,$dd,$40,$01,$08
        !byte $d5,$d5,$55,$d5,$d5,$a5,$ea,$ea,$98,$50,$02,$01,$95,$89,$f0,$00
        !byte $a9,$e8,$00,$81,$18,$01,$83,$d6,$09,$81,$10,$05,$86,$90,$02,$92
        !byte $50,$02,$8a,$1c,$0d,$06,$01,$01,$01,$28,$96,$96,$86,$70,$00,$03
        !byte $40,$40,$40,$85,$e3,$0c,$03,$00,$aa,$aa,$83,$aa,$07,$8a,$f0,$06
        !byte $86,$a0,$01,$01,$95,$84,$80,$09,$87,$c5,$00,$df,$80,$02,$01,$95
        !byte $81,$1d,$01,$01,$d5,$8e,$50,$02,$83,$19,$02,$84,$58,$02,$87,$50
        !byte $02,$a5,$e8,$00,$01,$57,$84,$fb,$09,$84,$67,$03,$83,$e0,$00,$01
        !byte $56,$83,$78,$03,$81,$68,$07,$81,$c2,$04,$83,$da,$03,$8b,$98,$01
        !byte $03,$01,$01,$06,$82,$01,$00,$03,$aa,$96,$96,$82,$5a,$00,$03,$40
        !byte $40,$90,$82,$01,$00,$8c,$80,$02,$85,$a9,$00,$87,$c8,$02,$83,$31
        !byte $05,$01,$55,$89,$ae,$00,$81,$20,$04,$dd,$40,$01,$04,$5a,$da,$56
        !byte $d6,$81,$86,$02,$8c,$27,$01,$03,$aa,$a9,$a9,$8a,$ca,$04,$83,$a0
        !byte $04,$88,$68,$03,$9d,$e8,$00,$82,$d7,$09,$8b,$92,$04,$05,$5a,$6a
        !byte $6a,$6a,$6a,$87,$c2,$03,$82,$28,$04,$01,$95,$85,$40,$06,$85,$38
        !byte $00,$83,$56,$00,$02,$06,$06,$85,$27,$00,$01,$60,$84,$01,$00,$85
        !byte $20,$00,$86,$18,$08,$8a,$26,$04,$8e,$f0,$06,$08,$a9,$57,$57,$56
        !byte $5a,$5b,$5b,$57,$de,$40,$06,$06,$d5,$d5,$d5,$d6,$5a,$ea,$83,$c0
        !byte $03,$85,$8f,$00,$81,$01,$00,$85,$fd,$00,$87,$99,$05,$83,$e9,$0b
        !byte $a5,$e8,$00,$85,$d6,$09,$01,$aa,$84,$99,$01,$84,$38,$0a,$86,$a0
        !byte $04,$01,$d5,$84,$22,$02,$85,$5d,$00,$8d,$00,$04,$01,$14,$84,$01
        !byte $00,$8d,$18,$00,$01,$a9,$8a,$40,$09,$81,$d8,$02,$8c,$f0,$06,$87
        !byte $08,$00,$03,$96,$96,$96,$81,$99,$06,$db,$40,$01,$83,$ff,$07,$87
        !byte $d8,$0a,$8a,$90,$08,$02,$95,$a5,$84,$e0,$00,$02,$56,$aa,$85,$50
        !byte $02,$a5,$e8,$00,$85,$43,$03,$84,$7a,$02,$86,$40,$06,$84,$a0,$04
        !byte $86,$48,$0c,$95,$40,$06,$9c,$58,$00,$01,$55,$89,$c8,$02,$81,$9c
        !byte $00,$83,$ae,$00,$87,$f0,$06,$02,$96,$95,$81,$5a,$01,$02,$57,$fe
        !byte $e2,$c0,$0d,$02,$65,$6a,$86,$a0,$04,$8e,$77,$03,$01,$55,$83,$fa
        !byte $09,$85,$50,$02,$ab,$e8,$00,$02,$56,$56,$84,$17,$10,$86,$b9,$07
        !byte $89,$6b,$08,$82,$1e,$0e,$84,$50,$02,$a8,$58,$00,$03,$95,$95,$a9
        !byte $88,$40,$09,$83,$5f,$00,$85,$b8,$03,$01,$55,$84,$c7,$05,$01,$95
        !byte $81,$fd,$0e,$e2,$00,$0f,$83,$5f,$07,$81,$ae,$01,$01,$5a,$81,$a1
        !byte $04,$85,$19,$02,$01,$6a,$84,$0f,$05,$84,$4d,$0d,$83,$6f,$03,$03
        !byte $55,$95,$aa,$a5,$e8,$00,$01,$57,$84,$f2,$03,$85,$23,$02,$8b,$93
        !byte $01,$02,$a5,$a9,$84,$77,$03,$8e,$40,$06,$8b,$58,$00,$8d,$16,$00
        !byte $86,$80,$02,$01,$a5,$84,$af,$00,$86,$d0,$0b,$01,$6a,$84,$8d,$06
        !byte $85,$c8,$05,$81,$b0,$0a,$03,$57,$55,$ab,$de,$40,$06,$01,$aa,$84
        !byte $29,$01,$01,$6a,$8a,$76,$0e,$84,$d8,$06,$03,$56,$5a,$aa,$8a,$1d
        !byte $0a,$01,$55,$95,$68,$03,$8f,$e8,$00,$03,$a5,$a9,$a9,$82,$1b,$02
        !byte $85,$53,$00,$01,$f5,$83,$3f,$00,$86,$f0,$00,$8a,$68,$0a,$97,$50
        !byte $02,$01,$95,$85,$50,$02,$86,$f0,$03,$84,$a5,$00,$84,$ae,$00,$83
        !byte $d8,$01,$01,$96,$87,$ca,$02,$85,$87,$02,$85,$9f,$01,$e1,$c0,$03
        !byte $81,$1a,$07,$8d,$57,$04,$85,$90,$00,$88,$fa,$0a,$87,$90,$08,$89
        !byte $e0,$12,$82,$4d,$0d,$02,$6a,$aa,$8d,$f1,$03,$84,$58,$0d,$86,$d0
        !byte $13,$84,$ad,$08,$01,$d5,$84,$27,$01,$01,$aa,$82,$f8,$09,$02,$55
        !byte $5a,$86,$b8,$09,$8d,$20,$0e,$01,$5a,$8b,$00,$03,$86,$96,$00,$83
        !byte $af,$00,$87,$75,$10,$85,$84,$00,$8d,$76,$04,$06,$aa,$6b,$6b,$5b
        !byte $5b,$5a,$df,$00,$0f,$04,$ea,$aa,$a5,$d5,$81,$e7,$0f,$8b,$27,$01
        !byte $02,$a9,$a9,$84,$99,$05,$85,$e0,$0f,$02,$56,$a9,$94,$50,$02,$84
        !byte $50,$07,$81,$c8,$0e,$82,$29,$01,$8b,$3e,$11,$87,$e3,$00,$81,$4e
        !byte $00,$81,$46,$02,$9b,$50,$02,$84,$e6,$0c,$01,$a6,$8f,$50,$02,$86
        !byte $09,$00,$84,$16,$00,$8d,$18,$08,$83,$09,$00,$84,$68,$0a,$09,$55
        !byte $5a,$aa,$ab,$ab,$a9,$a5,$97,$57,$e0,$40,$0b,$82,$c1,$0d,$02,$b5
        !byte $fd,$a6,$50,$02,$02,$6a,$56,$88,$50,$02,$8d,$e0,$0f,$02,$56,$5a
        !byte $85,$1d,$01,$85,$9a,$04,$01,$f5,$84,$e0,$02,$85,$70,$0c,$03,$a9
        !byte $57,$fe,$82,$03,$00,$03,$a5,$5f,$fa,$82,$03,$00,$03,$57,$a9,$fe
        !byte $82,$03,$00,$03,$5a,$f5,$af,$82,$03,$00,$8d,$10,$00,$85,$28,$00
        !byte $95,$08,$00,$85,$28,$00,$03,$6a,$d5,$bf,$82,$03,$00,$8d,$10,$00
        !byte $85,$28,$00,$03,$d6,$6b,$bd,$82,$03,$00,$85,$10,$00,$03,$d5,$6a
        !byte $bf,$82,$03,$00,$85,$28,$00,$03,$6b,$d6,$bd,$82,$03,$00,$85,$10
        !byte $00,$85,$08,$00,$85,$28,$00,$85,$b8,$00,$85,$10,$00,$03,$55,$aa
        !byte $ff,$82,$03,$00,$95,$78,$00,$85,$20,$00,$85,$08,$00,$8d,$78,$00
        !byte $8d,$20,$00,$85,$40,$00,$8d,$18,$00,$8d,$30,$01,$ff,$40,$01,$ff
        !byte $40,$01,$ff,$40,$01,$ff,$40,$01,$f5,$40,$01,$02,$10,$10,$82,$eb
        !byte $1b,$02,$10,$00,$81,$09,$00,$01,$10,$82,$05,$00,$83,$0d,$00,$83
        !byte $01,$00,$81,$b4,$1b,$81,$03,$00,$86,$15,$00,$84,$24,$00,$82,$04
        !byte $00,$86,$34,$00,$88,$06,$00,$82,$f5,$0c,$05,$61,$61,$60,$60,$61
        !byte $82,$02,$00,$0e,$60,$61,$61,$61,$61,$60,$00,$61,$60,$61,$61,$16
        !byte $60,$16,$81,$0e,$00,$82,$1e,$00,$02,$16,$61,$82,$27,$00,$82,$04
        !byte $00,$84,$0b,$00,$85,$09,$00,$01,$61,$84,$16,$00,$84,$3e,$00,$24
        !byte $cb,$b0,$b9,$cb,$cb,$b9,$9b,$90,$b9,$bc,$bc,$b9,$b9,$cb,$e6,$e3
        !byte $3e,$36,$63,$6e,$e6,$6e,$36,$36,$e3,$e6,$b9,$b9,$cb,$c0,$cb,$bc
        !byte $b9,$b9,$bc,$bc,$81,$1e,$00,$0e,$b9,$9b,$bc,$cb,$c0,$bc,$b9,$bc
        !byte $cb,$bc,$9b,$90,$9b,$b9,$82,$26,$00,$0b,$e3,$3e,$e3,$6e,$6e,$36
        !byte $3e,$90,$9b,$bc,$cb,$81,$19,$00,$06,$c0,$cb,$b9,$9b,$b9,$bc,$85
        !byte $4a,$00,$01,$c0,$81,$2d,$00,$01,$bc,$82,$26,$00,$08,$36,$63,$36
        !byte $e3,$e3,$6e,$63,$9b,$82,$4a,$00,$83,$2d,$00,$02,$c0,$cb,$81,$4a
        !byte $00,$03,$b9,$90,$9b,$81,$2c,$00,$03,$bc,$c0,$c9,$8a,$78,$00,$84
        !byte $4a,$00,$06,$b9,$9b,$9b,$bc,$cb,$cb,$85,$4a,$00,$83,$59,$00,$89
        !byte $78,$00,$85,$4a,$00,$06,$bc,$9b,$9b,$bc,$b0,$9b,$83,$4a,$00,$81
        !byte $3b,$00,$81,$80,$00,$89,$78,$00,$82,$4a,$00,$05,$b9,$cb,$cb,$bc
        !byte $b0,$81,$1e,$00,$82,$4a,$00,$84,$77,$00,$02,$c0,$b9,$89,$78,$00
        !byte $02,$c9,$c0,$81,$4a,$00,$83,$a3,$00,$01,$cb,$81,$2c,$00,$82,$58
        !byte $09,$01,$90,$82,$d0,$00,$89,$78,$00,$83,$4a,$00,$82,$1d,$00,$81
        !byte $a3,$00,$07,$bc,$b9,$00,$20,$a2,$20,$00,$83,$28,$01,$8a,$78,$00
        !byte $82,$4a,$00,$82,$1d,$00,$81,$59,$00,$07,$b9,$90,$00,$2a,$7a,$2a
        !byte $00,$83,$de,$00,$89,$78,$00,$83,$ed,$00,$82,$1d,$00,$04,$bc,$b0
        !byte $bc,$c0,$81,$0b,$00,$03,$70,$a2,$00,$83,$de,$00,$8a,$78,$00,$05
        !byte $b0,$bc,$cb,$cb,$bc,$83,$1d,$00,$82,$c1,$00,$05,$00,$00,$90,$00
        !byte $00,$83,$de,$00,$8a,$68,$01,$82,$ed,$00,$82,$1d,$00,$06,$9b,$9b
        !byte $b0,$9b,$90,$9b,$82,$0b,$00,$01,$c0,$81,$de,$00,$8a,$f0,$00,$05
        !byte $9b,$9b,$b9,$b0,$b9,$83,$1d,$00,$81,$68,$01,$01,$9b,$83,$50,$00
        !byte $82,$de,$00,$01,$c9,$89,$78,$00,$01,$b9,$82,$1e,$00,$83,$6d,$00
        !byte $05,$cb,$c0,$b9,$bc,$c0,$83,$33,$00,$81,$bd,$01,$01,$cb,$8a,$78
        !byte $00,$81,$9f,$00,$01,$bc,$85,$95,$00,$01,$90,$81,$85,$00,$86,$cb
        !byte $01,$8a,$78,$00,$02,$b0,$b0,$81,$a3,$00,$01,$c0,$82,$d0,$00,$01
        !byte $b9,$81,$ca,$00,$82,$72,$01,$01,$bc,$81,$bd,$01,$8c,$68,$01,$01
        !byte $9b,$84,$07,$02,$02,$c0,$cb,$85,$5f,$02,$82,$3b,$00,$01,$cb,$8a
        !byte $58,$02,$01,$c9,$85,$4a,$00,$82,$2d,$00,$12,$63,$e6,$e3,$63,$e3
        !byte $63,$63,$e6,$63,$e6,$e6,$63,$e6,$63,$63,$e3,$63,$e3,$81,$08,$00
        !byte $08,$6e,$3e,$6e,$e3,$e6,$3e,$e6,$36,$81,$08,$00,$07,$6e,$3e,$6e
        !byte $36,$e6,$3e,$3e,$81,$14,$00,$0d,$3e,$3e,$63,$3e,$63,$63,$3e,$63
        !byte $3e,$3e,$6e,$3e,$6e,$81,$08,$00,$08,$36,$e6,$36,$6e,$63,$e6,$63
        !byte $e3,$81,$08,$00,$07,$36,$e6,$36,$e3,$63,$e6,$e6,$81,$14,$00,$0d
        !byte $e6,$e6,$3e,$e6,$3e,$3e,$e6,$3e,$e6,$e6,$36,$e6,$36,$81,$08,$00
        !byte $08,$e3,$63,$e3,$36,$3e,$63,$3e,$6e,$81,$08,$00,$07,$e3,$63,$e3
        !byte $6e,$3e,$63,$00,$ff,$01,$00,$9c,$01,$00,$01,$0c,$82,$03,$00,$12
        !byte $00,$00,$09,$00,$00,$09,$03,$06,$06,$0e,$0e,$03,$03,$03,$0e,$0e
        !byte $06,$03,$84,$15,$00,$01,$0c,$85,$28,$00,$01,$09,$86,$05,$00,$02
        !byte $00,$0c,$82,$26,$00,$07,$06,$06,$06,$03,$03,$0e,$06,$87,$17,$00
        !byte $84,$49,$00,$84,$0e,$00,$04,$09,$00,$09,$09,$82,$26,$00,$07,$0e
        !byte $0e,$0e,$06,$06,$03,$0e,$86,$4a,$00,$02,$09,$00,$8b,$33,$00,$03
        !byte $09,$00,$00,$89,$78,$00,$88,$4a,$00,$01,$09,$8a,$7c,$00,$03,$00
        !byte $00,$09,$8c,$78,$00,$85,$93,$00,$01,$09,$87,$4a,$00,$06,$00,$00
        !byte $0c,$09,$00,$00,$89,$78,$00,$01,$0c,$87,$99,$00,$8d,$aa,$00,$01
        !byte $0c,$8b,$78,$00,$01,$09,$88,$72,$00,$89,$20,$01,$01,$09,$8a,$f0
        !byte $00,$01,$09,$8f,$40,$01,$86,$07,$00,$8e,$78,$00,$8b,$75,$00,$86
        !byte $01,$00,$89,$78,$00,$01,$09,$95,$99,$01,$01,$09,$8b,$f0,$00,$8b
        !byte $28,$00,$01,$09,$89,$77,$00,$8a,$78,$00,$88,$ed,$00,$8e,$cb,$00
        !byte $8f,$68,$01,$8e,$c8,$00,$82,$ad,$00,$8d,$e0,$01,$8a,$6d,$00,$88
        !byte $85,$00,$8b,$78,$00,$8a,$4d,$00,$01,$0c,$84,$f7,$00,$01,$0c,$8d
        !byte $f0,$00,$8d,$5d,$01,$89,$50,$00,$90,$f0,$00,$01,$0c,$8e,$a1,$00
        !byte $8c,$78,$00,$01,$0b,$89,$d1,$01,$05,$00,$0e,$03,$06,$0e,$81,$46
        !byte $00,$04,$0e,$03,$03,$0e,$81,$6f,$00,$02,$0e,$06,$81,$08,$00,$02
        !byte $03,$06,$82,$02,$00,$88,$08,$00,$01,$06,$82,$0c,$00,$82,$2c,$00
        !byte $01,$06,$81,$47,$00,$02,$06,$03,$81,$08,$00,$81,$2b,$00,$02,$0e
        !byte $03,$89,$08,$00,$01,$03,$82,$0c,$00,$82,$2c,$00,$01,$03,$81,$97
        !byte $00,$02,$03,$0e,$82,$43,$00,$82,$2d,$00,$89,$08,$00,$01,$00,$00
blob_end
