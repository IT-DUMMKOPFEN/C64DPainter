Mufflon 3.0 in C64 DPainter
===========================

internal/muf is an ALTERED VERSION of Mufflon 3.0, the High Quality Commodore 64 Imageconverter
(NUFLI and MUIFLI). It is not the original software.

Original authors
  Mufflon v2.0 (c) 2008-2014 by Crest & Metalvotze
    Bitbreaker/Metalvotze (Tobias Bindhammer) - Mufflon CLI code
    Crossbow/Crest (Roland Toegel)            - NUFLI and MUIFLI format definitions and C64 editors code
    DeeKay/Crest (Daniel Kottmair)            - idea, beta testing, converter strategies, GUI design,
                                                sample pictures, readme
  Mufflon converter GUI (c) 2010 Martin Wendt (enthusi/Onslaught) - cross-platform Python GUI
  Mr.SID/HVSC - MacOS X GUI code
  A Life in Hell - Windows standalone EXE, CLI debugging
  v3.0 modified in 2023 by daddlerTL (Tobias Lassmann) - palettes PALette, Colodore and custom,
    fix for saturation > 1 with changed gamma
  Original source of v2.0: https://svn.sngs.de/metalvotze/svn/repo/mufflon/

What was changed (2026, IT-Dummkoepfen, for C64 DPainter)
  - The converter (mufflon3.c / mufflon3.h) was translated from C to Go (internal/muf). The algorithms,
    tables and the 6502 displayer code are the same; the .nuf and .mui files, result maps, error maps and
    flicker maps are byte-identical to the original (see internal/muf/c_test.go; compared with mufflon3.c
    compiled with gcc). Where the original reads outside its arrays, the port reproduces what a 64-bit build
    reads, with one exception: a Drazlace background byte above 15 is read as its low nibble (the original
    read past its palette and drew black). pow() is computed correctly rounded.
  - The tries of the sprite colours run in parallel; the results are looked at in the original order.
  - The GUI (mufflon3gui.py) was rebuilt as a window of C64 DPainter (Tools -> Mufflon) with the same options,
    live pre-convert preview and the result, error and flicker maps.
  - New: every picture can also be saved as a runnable .prg (LOAD and RUN; it jumps to the displayer at
    $3000 that Mufflon puts into every file) and as an ACME source that assembles to exactly that .prg.

The license texts of the original are in LICENSE.txt. As its condition 4 asks, the source of this altered
version is part of the C64 DPainter source code, and it stays platform independent (pure Go, no assembly).
The original source files are in the folder "original" for reference.

Thank you to Bitbreaker, Crossbow, DeeKay, enthusi, Mr.SID, A Life in Hell and daddlerTL for Mufflon and for
making it free to use!
