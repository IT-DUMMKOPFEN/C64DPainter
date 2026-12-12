package c64

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

// --- Color cycling: the C64 program ---------------------------------------------------------
//
// A small "double emitter" makes machine code and readable ACME source at
// the same time – both give exactly the same bytes.

type cexpr struct {
	t string
	f func(L map[string]int) (int, error)
}

func hex2(v int) string { return fmt.Sprintf("$%02x", v&0xff) }
func hex4(v int) string { return fmt.Sprintf("$%04x", v&0xffff) }

func toCexpr(x any) *cexpr {
	switch v := x.(type) {
	case nil:
		return nil
	case int:
		t := hex2(v)
		if v > 255 {
			t = hex4(v)
		}
		return &cexpr{t, func(map[string]int) (int, error) { return v, nil }}
	case string:
		return &cexpr{v, func(L map[string]int) (int, error) {
			n, ok := L[v]
			if !ok {
				return 0, fmt.Errorf("unknown label %s", v)
			}
			return n, nil
		}}
	case *cexpr:
		return v
	}
	panic("bad operand")
}

func lbl(name string, fn func(int) int, text string) *cexpr {
	return &cexpr{text, func(L map[string]int) (int, error) {
		n, ok := L[name]
		if !ok {
			return 0, fmt.Errorf("unknown label %s", name)
		}
		return fn(n), nil
	}}
}

func loOf(n string) *cexpr { return lbl(n, func(v int) int { return v & 255 }, "<"+n) }
func hiOf(n string) *cexpr { return lbl(n, func(v int) int { return (v >> 8) & 255 }, ">"+n) }
func symOf(n string, off int) *cexpr {
	t := n
	if off != 0 {
		t = fmt.Sprintf("%s+%d", n, off)
	}
	return lbl(n, func(v int) int { return v + off }, t)
}

type casmItem struct {
	k       string
	addr    int
	name    string
	value   int
	comment string
	text    string
	mn      string
	mode    string
	e       *cexpr
	code    byte
	arr     []byte
	perLine int
}

type casm struct {
	items []casmItem
	lang  string
}

var c6502Modes = map[string]asmMode{"imp": amImp, "acc": amImp, "imm": amImm, "zp": amZp, "zpx": amZpX, "zpy": amZpY,
	"abs": amAbs, "abx": amAbsX, "aby": amAbsY, "ind": amInd, "izx": amIndX, "izy": amIndY, "rel": amRel}

var c6502Size = map[string]int{"imp": 1, "acc": 1, "imm": 2, "zp": 2, "zpx": 2, "zpy": 2, "abs": 3, "abx": 3, "aby": 3, "ind": 3, "izx": 2, "izy": 2, "rel": 2}

func (a *casm) org(addr int, c string) {
	a.items = append(a.items, casmItem{k: "org", addr: addr, comment: c})
}
func (a *casm) equ(name string, v int, c string) {
	a.items = append(a.items, casmItem{k: "equ", name: name, value: v, comment: c})
}
func (a *casm) label(name string, c string) {
	a.items = append(a.items, casmItem{k: "label", name: name, comment: c})
}
func (a *casm) comment(t string) { a.items = append(a.items, casmItem{k: "comment", text: t}) }
func (a *casm) blank()           { a.items = append(a.items, casmItem{k: "blank"}) }
func (a *casm) raw(t string)     { a.items = append(a.items, casmItem{k: "raw", text: t}) }
func (a *casm) bytes(b []byte, c string, per int) {
	a.items = append(a.items, casmItem{k: "bytes", arr: append([]byte(nil), b...), comment: c, perLine: per})
}
func (a *casm) op(mn, mode string, operand any, c ...string) {
	m, ok := c6502Modes[mode]
	if !ok {
		panic("mode " + mode)
	}
	code, ok := opTable[mn][m]
	if mn == "asl" || mn == "lsr" || mn == "rol" || mn == "ror" {
		if mode == "acc" {
			code, ok = opTable[mn][amImp], true
		}
	}
	if !ok {
		panic(fmt.Sprintf("invalid: %s %s", mn, mode))
	}
	cm := ""
	if len(c) > 0 {
		cm = c[0]
	}
	a.items = append(a.items, casmItem{k: "op", mn: mn, mode: mode, e: toCexpr(operand), code: code, comment: cm})
}

func padEnd(s string, n int) string {
	if l := len([]rune(s)); l < n {
		return s + strings.Repeat(" ", n-l)
	}
	return s
}

func (a *casm) build() (bin []byte, start int, labels map[string]int, src string, err error) {
	L := map[string]int{}
	pc, st := 0, -1
	for _, it := range a.items {
		switch it.k {
		case "org":
			pc = it.addr
			if st < 0 {
				st = pc
			}
		case "equ":
			L[it.name] = it.value
		case "label":
			if _, dup := L[it.name]; dup {
				return nil, 0, nil, "", fmt.Errorf("duplicate label %s", it.name)
			}
			L[it.name] = pc
		case "op":
			pc += c6502Size[it.mode]
		case "bytes":
			pc += len(it.arr)
		}
	}
	end := pc
	bin = make([]byte, end-st)
	pc = st
	var lines []string
	cm := func(c string) string {
		if c != "" {
			return " ; " + c
		}
		return ""
	}
	for _, it := range a.items {
		switch it.k {
		case "org":
			pc = it.addr
			lines = append(lines, "        * = "+hex4(it.addr)+cm(it.comment))
		case "equ":
			v := hex2(it.value)
			if it.value > 255 {
				v = hex4(it.value)
			}
			lines = append(lines, padEnd(it.name, 16)+"= "+v+cm(it.comment))
		case "label":
			l := it.name
			if it.comment != "" {
				l += "              ; " + it.comment
			}
			lines = append(lines, l)
		case "comment":
			if it.text == "" {
				lines = append(lines, ";")
			} else {
				lines = append(lines, "; "+it.text)
			}
		case "blank":
			lines = append(lines, "")
		case "raw":
			lines = append(lines, it.text)
		case "bytes":
			copy(bin[pc-st:], it.arr)
			if it.comment != "" {
				lines = append(lines, "        ; "+it.comment)
			}
			for i := 0; i < len(it.arr); i += it.perLine {
				var parts []string
				for _, b := range it.arr[i:min(i+it.perLine, len(it.arr))] {
					parts = append(parts, hex2(int(b)))
				}
				lines = append(lines, "        !byte "+strings.Join(parts, ","))
			}
			pc += len(it.arr)
		case "op":
			o := pc - st
			bin[o] = it.code
			v := 0
			t := ""
			if it.e != nil {
				if v, err = it.e.f(L); err != nil {
					return
				}
				t = it.e.t
			}
			txt := ""
			switch it.mode {
			case "imm":
				txt = "#" + t
				if v < 0 || v > 255 {
					return nil, 0, nil, "", fmt.Errorf("immediate out of range: %s=%d", t, v)
				}
				bin[o+1] = byte(v)
			case "zp", "zpx", "zpy", "izx", "izy":
				if v < 0 || v > 255 {
					return nil, 0, nil, "", fmt.Errorf("zero page out of range: %s", t)
				}
				bin[o+1] = byte(v)
				txt = map[string]string{"zp": t, "zpx": t + ",x", "zpy": t + ",y", "izx": "(" + t + ",x)", "izy": "(" + t + "),y"}[it.mode]
			case "abs", "abx", "aby", "ind":
				if v < 0x100 || v > 0xffff {
					return nil, 0, nil, "", fmt.Errorf("absolute address must be >= $100: %s=%d", t, v)
				}
				bin[o+1], bin[o+2] = byte(v), byte(v>>8)
				txt = map[string]string{"abs": t, "abx": t + ",x", "aby": t + ",y", "ind": "(" + t + ")"}[it.mode]
			case "rel":
				d := v - (pc + 2)
				if d < -128 || d > 127 {
					return nil, 0, nil, "", fmt.Errorf("branch too far: %s", t)
				}
				bin[o+1] = byte(d)
				txt = t
			}
			line := "        " + it.mn
			if txt != "" {
				line += " " + txt
			}
			line = padEnd(line, 36)
			if it.comment != "" {
				line += "; " + it.comment
			}
			lines = append(lines, strings.TrimRight(line, " "))
			pc += c6502Size[it.mode]
		}
	}
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return bin, st, L, strings.Join(lines, "\n") + "\n", nil
}

// --- CCPack ------------------------------------------------------------------------------
//
//   $00            end
//   $01..$7F (n)   n literal bytes follow
//   $80..$FF (c)   repeat: length (c & $7F) + 3, then 2 bytes distance back

// CCPack packs data (compress = false: literal blocks only, same unpacker).
func CCPack(src []byte, compress bool) []byte {
	const minMatch, maxMatch, maxLit, maxDist = 4, 130, 127, 0xffff
	var out []byte
	var lit []byte
	flush := func() {
		for len(lit) > 0 {
			n := min(maxLit, len(lit))
			out = append(out, byte(n))
			out = append(out, lit[:n]...)
			lit = lit[n:]
		}
	}
	if !compress {
		lit = append([]byte(nil), src...)
		flush()
		return append(out, 0)
	}
	const hsize = 1 << 15
	head := make([]int, hsize)
	for i := range head {
		head[i] = -1
	}
	prev := make([]int, len(src))
	for i := range prev {
		prev[i] = -1
	}
	hash := func(i int) int { return (int(src[i])<<10 ^ int(src[i+1])<<5 ^ int(src[i+2])) & (hsize - 1) }
	insert := func(i int) {
		if i+2 < len(src) {
			h := hash(i)
			prev[i] = head[h]
			head[h] = i
		}
	}
	find := func(i int) (int, int) {
		best, bestDist := 0, 0
		if i+2 >= len(src) {
			return 0, 0
		}
		cand, tries := head[hash(i)], 0
		maxLen := min(maxMatch, len(src)-i)
		for cand >= 0 && tries < 256 {
			tries++
			dist := i - cand
			if dist > maxDist {
				break
			}
			l := 0
			for l < maxLen && src[cand+l] == src[i+l] {
				l++
			}
			if l > best {
				best, bestDist = l, dist
				if l == maxLen {
					break
				}
			}
			cand = prev[cand]
		}
		return best, bestDist
	}
	i := 0
	for i < len(src) {
		l, dist := find(i)
		if l >= minMatch {
			insert(i)
			if l2, _ := find(i + 1); l2 > l+1 {
				lit = append(lit, src[i])
				i++
				continue
			}
			flush()
			out = append(out, byte(0x80|(l-3)), byte(dist), byte(dist>>8))
			for k := 1; k < l; k++ {
				insert(i + k)
			}
			i += l
		} else {
			insert(i)
			lit = append(lit, src[i])
			i++
		}
	}
	flush()
	return append(out, 0)
}

// CCUnpack reverses CCPack.
func CCUnpack(p []byte) []byte {
	var out []byte
	for i := 0; i < len(p); {
		c := p[i]
		i++
		if c == 0 {
			break
		}
		if c < 0x80 {
			out = append(out, p[i:i+int(c)]...)
			i += int(c)
			continue
		}
		l := int(c&0x7f) + 3
		dist := int(p[i]) | int(p[i+1])<<8
		i += 2
		s := len(out) - dist
		for k := 0; k < l; k++ {
			out = append(out, out[s+k])
		}
	}
	return out
}

// --- program ------------------------------------------------------------------------------

// Memory of the color cycling program.
const (
	ccBitmap, ccScreenTmp, ccColorTmp, ccBGTmp = 0x6000, 0x7f40, 0x8328, 0x8710
	ccScreen, ccColRAM, ccTop                  = 0x5c00, 0xd800, 0xd000
	ccSRC, ccDST, ccREF                        = 0xfb, 0xfd, 0xf9
	ccPhase, ccCnt, ccChg                      = 0x10, 0x20, 0x30
	ccRaster                                   = 251
)

// CycleProgram is the made program.
type CycleProgram struct {
	PRG    []byte
	ASM    string
	Labels map[string]int
	Name   string
	Info   CycleInfo
}

// CycleInfo: numbers about the program.
type CycleInfo struct {
	RawSize, PackedSize, PRGSize, CodeEnd, CycledScreen, CycledColor, Blocks, Groups int
}

// CycleGenOptions: Lang "de" or "en" for the comments; Generator is the
// line "made with …".
type CycleGenOptions struct {
	BaseName  string
	Lang      string
	Generator string
}

var reNonName = regexp.MustCompile(`[^a-z0-9_-]+`)

func sanitizeCycleName(s string) string {
	if s == "" {
		s = "cycling"
	}
	s = reNonName.ReplaceAllString(strings.ToLower(s), "_")
	s = strings.Trim(s, "_")
	if s == "" {
		return "cycling"
	}
	return s
}

var colorNamesDE = [16]string{"Schwarz", "Weiß", "Rot", "Cyan", "Lila", "Grün", "Blau", "Gelb", "Orange", "Braun", "Hellrot", "Dunkelgrau", "Grau", "Hellgrün", "Hellblau", "Hellgrau"}

// Generate makes the C64 program and its ACME source.
func (p *CycleProject) Generate(o CycleGenOptions) (*CycleProgram, error) {
	de := o.Lang == "de"
	tr := func(d, e string) string {
		if de {
			return d
		}
		return e
	}
	an := p.Analyze()
	regions := p.Regions
	if len(regions) > MaxCycleRegions {
		return nil, fmt.Errorf("at most %d regions", MaxCycleRegions)
	}
	img := &p.Image
	base := o.BaseName
	if base == "" {
		base = p.Name
	}
	name := sanitizeCycleName(base)
	border := p.Border
	raw := make([]byte, 10001)
	copy(raw, img.Bitmap[:])
	copy(raw[8000:], img.Screen[:])
	for i, v := range img.Color {
		raw[9000+i] = v & 15
	}
	raw[10000] = img.BG
	blob := CCPack(raw, p.Compress)

	// cycle groups: the source of a nibble is static {s} or cycled {r, g}
	type nib struct {
		r, g, s int // r < 0: static value s
	}
	type group struct {
		kind  string
		h, l  nib
		r, g  int
		addrs []int
	}
	type block struct {
		deps   []int
		keys   []string
		groups map[string]*group
	}
	used := make([]map[int]bool, len(regions))
	for i := range used {
		used[i] = map[int]bool{}
	}
	blocks := map[string]*block{}
	var blockOrder []string
	addTo := func(deps []int, gkey string, def group, addr int) {
		parts := make([]string, len(deps))
		for i, d := range deps {
			parts[i] = itoa64(d)
		}
		bk := strings.Join(parts, ",")
		b, ok := blocks[bk]
		if !ok {
			b = &block{deps: deps, groups: map[string]*group{}}
			blocks[bk] = b
			blockOrder = append(blockOrder, bk)
		}
		g, ok := b.groups[gkey]
		if !ok {
			d := def
			g = &d
			b.groups[gkey] = g
			b.keys = append(b.keys, gkey)
		}
		g.addrs = append(g.addrs, addr)
	}
	nibKey := func(n nib) string {
		if n.r >= 0 {
			return fmt.Sprintf("%d:%d", n.r, n.g)
		}
		return fmt.Sprintf("s:%d", n.s)
	}
	cycledScreen, cycledColor := 0, 0
	for cell := 0; cell < Cells; cell++ {
		r1, r2, r3 := int(an.Claims[cell*4+1]), int(an.Claims[cell*4+2]), int(an.Claims[cell*4+3])
		if r1 >= 0 || r2 >= 0 {
			h := nib{r: -1, s: int(img.Screen[cell]>>4) & 15}
			if r1 >= 0 {
				h = nib{r: r1, g: int(an.Groups[cell*4+1])}
				used[r1][h.g] = true
			}
			l := nib{r: -1, s: int(img.Screen[cell]) & 15}
			if r2 >= 0 {
				l = nib{r: r2, g: int(an.Groups[cell*4+2])}
				used[r2][l.g] = true
			}
			var deps []int
			if h.r >= 0 {
				deps = append(deps, h.r)
			}
			if l.r >= 0 && l.r != h.r {
				deps = append(deps, l.r)
			}
			sort.Ints(deps)
			addTo(deps, "S|"+nibKey(h)+"|"+nibKey(l), group{kind: "screen", h: h, l: l}, ccScreen+cell)
			cycledScreen++
		}
		if r3 >= 0 {
			g := int(an.Groups[cell*4+3])
			used[r3][g] = true
			addTo([]int{r3}, fmt.Sprintf("C|%d:%d", r3, g), group{kind: "color", r: r3, g: g}, ccColRAM+cell)
			cycledColor++
		}
	}

	a := &casm{lang: o.Lang}
	regionName := func(i int) string {
		if regions[i].Name != "" {
			return regions[i].Name
		}
		return tr("Bereich ", "Region ") + itoa64(i+1)
	}
	pname := p.Name
	if pname == "" {
		pname = tr("Unbenannt", "Untitled")
	}
	gen := o.Generator
	if gen == "" {
		gen = "C64 DPainter"
	}
	a.comment("==============================================================")
	a.comment(pname + tr(" – erzeugt mit ", " – made with ") + gen)
	a.comment("done by IT-DUMMKOPFEN")
	a.comment("==============================================================")
	a.comment(tr("Assemblieren:  acme ", "Assemble:      acme ") + name + ".asm   " + tr("(erzeugt ", "(makes ") + name + ".prg)")
	a.comment(tr("Start:         LOAD\"", "Start:         LOAD\"") + strings.ToUpper(name) + "\",8,1  " + tr("und", "and") + "  RUN")
	a.comment("")
	a.comment(tr("Speicher-Belegung zur Laufzeit (VIC-Bank 1, $4000-$7FFF):", "Memory while running (VIC bank 1, $4000-$7FFF):"))
	a.comment(tr("  $0801-....  BASIC-Zeile, Programm, Cycle-Routine, Farbtabellen", "  $0801-....  BASIC line, program, cycle routine, color tables"))
	a.comment(tr("  $5C00-$5FE7 Screen-RAM  (Farben für Bitpaar 01 = oberes Nibble, 10 = unteres Nibble)", "  $5C00-$5FE7 screen RAM  (colors of bit pair 01 = high nibble, 10 = low nibble)"))
	a.comment(tr("  $6000-$7F3F Bitmap      (Koala-Layout)", "  $6000-$7F3F bitmap      (Koala layout)"))
	a.comment(tr("  $D800-$DBE7 Color-RAM   (Farbe für Bitpaar 11)", "  $D800-$DBE7 color RAM   (color of bit pair 11)"))
	a.comment(tr("  $D021       Hintergrund (Bitpaar 00, global)", "  $D021       background  (bit pair 00, global)"))
	a.comment(tr("  Gepackte Bilddaten werden beim Start ans Ende ($CFFF) geschoben", "  The packed picture is moved to the end ($CFFF) at the start"))
	a.comment(tr("  und nach $6000-$8710 entpackt (Koala-Reihenfolge).", "  and unpacked to $6000-$8710 (Koala order)."))
	a.comment("")
	a.comment(tr("Bereiche:", "Regions:"))
	comps := an.comps
	colorName := func(c int) string {
		if de {
			return colorNamesDE[c&15]
		}
		return ColorNames[c&15]
	}
	for i, r := range regions {
		cp := comps[i]
		var stl string
		if de {
			stl = fmt.Sprintf("%d Phasen, Zyklus %d Frames, Start bei Phase %d, %d Slots in %d Zellen", cp.P, cp.total, cp.start, an.Stats[i].Slots, an.Stats[i].Cells)
		} else {
			stl = fmt.Sprintf("%d phases, cycle %d frames, starts at phase %d, %d slots in %d cells", cp.P, cp.total, cp.start, an.Stats[i].Slots, an.Stats[i].Cells)
		}
		inactive := ""
		if !RegionActive(r) {
			inactive = tr("(inaktiv) ", "(inactive) ")
		}
		if r.Mode == "steps" {
			var cs []string
			for _, c := range r.Colors {
				cs = append(cs, fmt.Sprintf("%d=%s", c, colorName(c)))
			}
			a.comment(fmt.Sprintf("  %d: \"%s\"  %s%s%s", i, regionName(i), inactive, tr("Schritte, Farben ", "steps, colors "), strings.Join(cs, ", ")))
		} else {
			var cs []string
			for _, c := range r.Chain {
				cs = append(cs, fmt.Sprintf("%d=%s", c, colorName(c)))
			}
			a.comment(fmt.Sprintf("  %d: \"%s\"  %s%s%s%s%s", i, regionName(i), inactive, tr("Kette ", "chain "), strings.Join(cs, " > "), tr(", Richtung ", ", direction "), r.Direction))
		}
		a.comment("     " + stl)
	}
	a.comment("==============================================================")
	a.blank()
	a.raw("        !cpu 6510")
	a.raw(fmt.Sprintf("        !to \"%s.prg\", cbm", name))
	a.blank()
	a.comment(tr("---- Konstanten ----", "---- constants ----"))
	a.equ("BITMAP", ccBitmap, tr("Bitmap (8000 Bytes)", "bitmap (8000 bytes)"))
	a.equ("SCREEN_TMP", ccScreenTmp, tr("entpacktes Screen-RAM (wird nach SCREEN kopiert)", "unpacked screen RAM (copied to SCREEN)"))
	a.equ("COLOR_TMP", ccColorTmp, tr("entpacktes Color-RAM (wird nach $D800 kopiert)", "unpacked color RAM (copied to $D800)"))
	a.equ("BG_TMP", ccBGTmp, tr("entpackte Hintergrundfarbe", "unpacked background color"))
	a.equ("SCREEN", ccScreen, tr("Screen-RAM in VIC-Bank 1", "screen RAM in VIC bank 1"))
	a.equ("COLRAM", ccColRAM, "Color-RAM")
	a.equ("BLOB_DEST", ccTop-len(blob), tr("Ziel der gepackten Daten (endet bei $CFFF)", "target of the packed data (ends at $CFFF)"))
	a.equ("BLOB_PAGES", int(math.Ceil(float64(len(blob))/256)), tr("Anzahl zu verschiebender Pages", "pages to move"))
	a.equ("RASTER", ccRaster, tr("Rasterzeile des Interrupts (unterer Rahmen)", "raster line of the interrupt (lower border)"))
	a.equ("SRC", ccSRC, tr("Zeropage: Quellzeiger", "zero page: source pointer"))
	a.equ("DST", ccDST, tr("Zeropage: Zielzeiger", "zero page: target pointer"))
	a.equ("REF", ccREF, tr("Zeropage: Zeiger für Wiederholungen", "zero page: pointer for repeats"))
	for i := range regions {
		a.equ(fmt.Sprintf("PHASE%d", i), ccPhase+i, fmt.Sprintf(tr("aktuelle Phase Bereich %d (0..%d)", "current phase of region %d (0..%d)"), i, comps[i].P-1))
		a.equ(fmt.Sprintf("CNT%d", i), ccCnt+i, fmt.Sprintf(tr("Frame-Zähler Bereich %d", "frame counter of region %d"), i))
		a.equ(fmt.Sprintf("CHG%d", i), ccChg+i, fmt.Sprintf(tr("1 = Bereich %d hat in diesem Frame weitergeschaltet", "1 = region %d stepped on in this frame"), i))
	}
	a.blank()
	a.org(0x0801, tr("BASIC-Start", "BASIC start"))
	a.bytes([]byte{0x0b, 0x08, 0x0a, 0x00, 0x9e, 0x32, 0x30, 0x36, 0x31, 0x00, 0x00, 0x00}, "10 SYS2061", 16)
	a.blank()
	a.label("start", tr("Einsprung (SYS 2061)", "entry (SYS 2061)"))
	a.op("sei", "imp", nil, tr("keine Interrupts während der Initialisierung", "no interrupts while setting up"))
	a.op("lda", "imm", 0x35)
	a.op("sta", "zp", 0x01, tr("BASIC + KERNAL aus, I/O an (alles RAM)", "BASIC + KERNAL off, I/O on (all RAM)"))
	a.op("lda", "imm", 0x7f)
	a.op("sta", "abs", 0xdc0d, tr("CIA-Interrupts aus", "CIA interrupts off"))
	a.op("sta", "abs", 0xdd0d)
	a.op("lda", "abs", 0xdc0d, tr("anstehende CIA-Interrupts quittieren", "acknowledge pending CIA interrupts"))
	a.op("lda", "abs", 0xdd0d)
	a.op("lda", "imm", loOf("nmi"))
	a.op("sta", "abs", 0xfffa, tr("NMI (RESTORE) ignorieren", "ignore NMI (RESTORE)"))
	a.op("lda", "imm", hiOf("nmi"))
	a.op("sta", "abs", 0xfffb)
	a.op("lda", "imm", 0x0b)
	a.op("sta", "abs", 0xd011, tr("Bildschirm aus während des Entpackens", "screen off while unpacking"))
	a.op("lda", "imm", 0x00)
	a.op("sta", "abs", 0xd020)
	a.op("sta", "abs", 0xd021)
	a.blank()
	a.comment(tr("---- gepackte Daten ans Speicherende schieben (rückwärts, Page für Page) ----", "---- move the packed data to the end of memory (backwards, page by page) ----"))
	a.op("ldx", "imm", "BLOB_PAGES")
	a.op("lda", "imm", lbl("blob_end", func(v int) int { return (v - 256) & 255 }, "<(blob_end-$100)"))
	a.op("sta", "zp", "SRC")
	a.op("lda", "imm", lbl("blob_end", func(v int) int { return ((v - 256) >> 8) & 255 }, ">(blob_end-$100)"))
	a.op("sta", "zp", symOf("SRC", 1))
	a.op("lda", "imm", 0x00)
	a.op("sta", "zp", "DST")
	a.op("lda", "imm", 0xcf)
	a.op("sta", "zp", symOf("DST", 1), tr("letzte Page vor $D000", "last page before $D000"))
	a.label("mv_page", "")
	a.op("ldy", "imm", 0xff)
	a.label("mv_byte", "")
	a.op("lda", "izy", "SRC")
	a.op("sta", "izy", "DST")
	a.op("dey", "imp", nil)
	a.op("cpy", "imm", 0xff)
	a.op("bne", "rel", "mv_byte")
	a.op("dec", "zp", symOf("SRC", 1))
	a.op("dec", "zp", symOf("DST", 1))
	a.op("dex", "imp", nil)
	a.op("bne", "rel", "mv_page")
	a.blank()
	a.comment(tr("---- entpacken nach BITMAP (Bitmap, Screen, Color, Hintergrund) ----", "---- unpack to BITMAP (bitmap, screen, color, background) ----"))
	a.op("lda", "imm", lbl("BLOB_DEST", func(v int) int { return v & 255 }, "<BLOB_DEST"))
	a.op("sta", "zp", "SRC")
	a.op("lda", "imm", lbl("BLOB_DEST", func(v int) int { return v >> 8 }, ">BLOB_DEST"))
	a.op("sta", "zp", symOf("SRC", 1))
	a.op("lda", "imm", lbl("BITMAP", func(v int) int { return v & 255 }, "<BITMAP"))
	a.op("sta", "zp", "DST")
	a.op("lda", "imm", lbl("BITMAP", func(v int) int { return v >> 8 }, ">BITMAP"))
	a.op("sta", "zp", symOf("DST", 1))
	a.op("jsr", "abs", "unpack")
	a.blank()
	a.comment(tr("---- Screen-RAM nach SCREEN, Color-RAM nach $D800 kopieren ----", "---- copy screen RAM to SCREEN, color RAM to $D800 ----"))
	a.op("ldx", "imm", 0x00)
	a.label("cp_loop", "")
	for k := 0; k < 4; k++ {
		a.op("lda", "abx", symOf("SCREEN_TMP", k*250))
		a.op("sta", "abx", symOf("SCREEN", k*250))
	}
	for k := 0; k < 4; k++ {
		a.op("lda", "abx", symOf("COLOR_TMP", k*250))
		a.op("sta", "abx", symOf("COLRAM", k*250))
	}
	a.op("inx", "imp", nil)
	a.op("cpx", "imm", 250)
	a.op("bne", "rel", "cp_loop")
	a.blank()
	a.comment(tr("---- VIC-II einstellen ----", "---- set up the VIC-II ----"))
	a.op("lda", "abs", 0xdd00)
	a.op("and", "imm", 0xfc)
	a.op("ora", "imm", 0x02)
	a.op("sta", "abs", 0xdd00, tr("VIC-Bank 1 ($4000-$7FFF)", "VIC bank 1 ($4000-$7FFF)"))
	a.op("lda", "imm", 0x78)
	a.op("sta", "abs", 0xd018, tr("Screen $5C00, Bitmap $6000", "screen $5C00, bitmap $6000"))
	a.op("lda", "imm", 0xd8)
	a.op("sta", "abs", 0xd016, tr("Multicolor an, 40 Spalten", "multicolor on, 40 columns"))
	a.op("lda", "abs", "BG_TMP")
	a.op("sta", "abs", 0xd021, tr("Hintergrundfarbe", "background color"))
	if border < 0 {
		a.op("sta", "abs", 0xd020, tr("Rahmen = Hintergrund", "border = background"))
	} else {
		a.op("lda", "imm", border&15)
		a.op("sta", "abs", 0xd020, tr("Rahmenfarbe", "border color"))
	}
	a.blank()
	a.comment(tr("---- Cycle-Zustand initialisieren und ersten Frame zeichnen ----", "---- set up the cycle state and draw the first frame ----"))
	for i := range regions {
		cp := comps[i]
		a.op("lda", "imm", cp.start)
		if cp.start != 0 {
			a.op("sta", "zp", fmt.Sprintf("PHASE%d", i), tr("Startversatz", "start offset"))
		} else {
			a.op("sta", "zp", fmt.Sprintf("PHASE%d", i))
		}
		a.op("lda", "imm", cp.Dur[cp.start])
		a.op("sta", "zp", fmt.Sprintf("CNT%d", i), tr("Dauer der ersten Phase", "length of the first phase"))
		a.op("lda", "imm", 0x01)
		a.op("sta", "zp", fmt.Sprintf("CHG%d", i), tr("beim ersten Mal alles schreiben", "write everything the first time"))
	}
	a.op("jsr", "abs", "update")
	a.blank()
	a.comment(tr("---- Raster-Interrupt einrichten ----", "---- set up the raster interrupt ----"))
	a.op("lda", "imm", loOf("irq"))
	a.op("sta", "abs", 0xfffe)
	a.op("lda", "imm", hiOf("irq"))
	a.op("sta", "abs", 0xffff)
	a.op("lda", "imm", 0x01)
	a.op("sta", "abs", 0xd01a, tr("Raster-IRQ an", "raster IRQ on"))
	a.op("lda", "imm", "RASTER")
	a.op("sta", "abs", 0xd012)
	a.op("lda", "imm", 0x3b)
	a.op("sta", "abs", 0xd011, tr("Bitmap-Modus, Bildschirm an", "bitmap mode, screen on"))
	a.op("lda", "imm", 0xff)
	a.op("sta", "abs", 0xd019, tr("alte VIC-IRQs quittieren", "acknowledge old VIC IRQs"))
	a.op("cli", "imp", nil)
	a.label("main_loop", tr("Hauptprogramm: nichts tun – alles passiert im Interrupt", "main program: nothing to do – everything happens in the interrupt"))
	a.op("jmp", "abs", "main_loop")
	a.blank()
	a.label("nmi", "")
	a.op("rti", "imp", nil)
	a.blank()

	a.comment("==============================================================")
	a.comment(tr("Raster-Interrupt: einmal pro Frame (50 Hz PAL / 60 Hz NTSC)", "raster interrupt: once per frame (50 Hz PAL / 60 Hz NTSC)"))
	a.comment(tr("1. Frame-Zähler jedes Bereichs herunterzählen, ggf. Phase weiterschalten", "1. count down the frame counter of every region, step the phase on"))
	a.comment(tr("2. update: geänderte Farben ins Screen-/Color-RAM schreiben", "2. update: write the changed colors into screen / color RAM"))
	a.comment("==============================================================")
	a.label("irq", "")
	a.op("pha", "imp", nil)
	a.op("txa", "imp", nil)
	a.op("pha", "imp", nil)
	a.op("tya", "imp", nil)
	a.op("pha", "imp", nil)
	for i := range regions {
		cp := comps[i]
		P := cp.P
		ud := cp.uniformDuration()
		a.comment(fmt.Sprintf("%s%d: \"%s\"", tr("Bereich ", "Region "), i, regionName(i)))
		a.op("lda", "imm", 0x00)
		a.op("sta", "zp", fmt.Sprintf("CHG%d", i))
		a.op("dec", "zp", fmt.Sprintf("CNT%d", i))
		a.op("bne", "rel", fmt.Sprintf("irq_t%d", i))
		a.op("inc", "zp", fmt.Sprintf("CHG%d", i))
		a.op("ldx", "zp", fmt.Sprintf("PHASE%d", i))
		a.op("inx", "imp", nil)
		a.op("cpx", "imm", P, fmt.Sprintf(tr("Periode %d", "period %d"), P))
		a.op("bne", "rel", fmt.Sprintf("irq_p%d", i))
		a.op("ldx", "imm", 0x00)
		a.label(fmt.Sprintf("irq_p%d", i), "")
		a.op("stx", "zp", fmt.Sprintf("PHASE%d", i))
		if ud >= 0 {
			a.op("lda", "imm", ud, fmt.Sprintf(tr("alle %d Frames", "every %d frames"), ud))
		} else {
			a.op("lda", "abx", fmt.Sprintf("dur%d", i), tr("Dauer der neuen Phase", "length of the new phase"))
		}
		a.op("sta", "zp", fmt.Sprintf("CNT%d", i))
		a.label(fmt.Sprintf("irq_t%d", i), "")
	}
	a.op("jsr", "abs", "update")
	a.op("lda", "imm", 0xff)
	a.op("sta", "abs", 0xd019, tr("IRQ quittieren", "acknowledge the IRQ"))
	a.op("pla", "imp", nil)
	a.op("tay", "imp", nil)
	a.op("pla", "imp", nil)
	a.op("tax", "imp", nil)
	a.op("pla", "imp", nil)
	a.op("rti", "imp", nil)
	a.blank()

	a.comment("==============================================================")
	a.comment(tr("update: entrollte Schleife. Für jede Gruppe gleicher Farben wird der", "update: unrolled loop. For every group of equal colors the new value"))
	a.comment(tr("neue Wert EINMAL aus der Tabelle geholt (Index = Phase) und dann an", "is fetched ONCE from the table (index = phase) and then written to"))
	a.comment(tr("alle Adressen der Gruppe geschrieben (je 4 Takte pro STA).", "all addresses of the group (4 cycles per STA)."))
	a.comment(tr("Ein Block wird übersprungen, wenn sich seine Bereiche nicht geändert haben.", "A block is skipped when its regions did not change."))
	a.comment("==============================================================")
	a.label("update", "")
	tabName := func(r, g int, part string) string { return fmt.Sprintf("t%d_g%d_%s", r, g, part) }
	sorted := append([]string(nil), blockOrder...)
	sort.SliceStable(sorted, func(i, j int) bool { return jsLocaleLess(sorted[i], sorted[j]) })
	groupsTotal := 0
	for bi, bk := range sorted {
		b := blocks[bk]
		ra := b.deps[0]
		rb := -1
		if len(b.deps) > 1 {
			rb = b.deps[1]
		}
		var ds []string
		for _, d := range b.deps {
			ds = append(ds, itoa64(d))
		}
		a.comment(fmt.Sprintf(tr("Block %d: hängt von Bereich %s ab", "block %d: depends on region %s"), bi, strings.Join(ds, " + ")))
		a.op("lda", "zp", fmt.Sprintf("CHG%d", ra))
		if rb >= 0 {
			a.op("ora", "zp", fmt.Sprintf("CHG%d", rb))
		}
		a.op("bne", "rel", fmt.Sprintf("b%d_go", bi))
		a.op("jmp", "abs", fmt.Sprintf("b%d_end", bi))
		a.label(fmt.Sprintf("b%d_go", bi), "")
		a.op("ldx", "zp", fmt.Sprintf("PHASE%d", ra), fmt.Sprintf(tr("X = Phase %d", "X = phase %d"), ra))
		if rb >= 0 {
			a.op("ldy", "zp", fmt.Sprintf("PHASE%d", rb), fmt.Sprintf(tr("Y = Phase %d", "Y = phase %d"), rb))
		}
		idx := func(r int) string {
			if r == ra {
				return "abx"
			}
			return "aby"
		}
		for _, gk := range b.keys {
			grp := b.groups[gk]
			groupsTotal++
			if grp.kind == "color" {
				a.op("lda", idx(grp.r), tabName(grp.r, grp.g, "lo"), fmt.Sprintf(tr("Color-RAM, %d Zelle(n)", "color RAM, %d cell(s)"), len(grp.addrs)))
			} else {
				h, l := grp.h, grp.l
				desc := fmt.Sprintf(tr("Screen-RAM, %d Zelle(n)", "screen RAM, %d cell(s)"), len(grp.addrs))
				if h.r >= 0 {
					a.op("lda", idx(h.r), tabName(h.r, h.g, "hi"), desc)
					if l.r >= 0 {
						a.op("ora", idx(l.r), tabName(l.r, l.g, "lo"))
					} else if l.s != 0 {
						a.op("ora", "imm", l.s, tr("statisches unteres Nibble", "static low nibble"))
					}
				} else {
					a.op("lda", idx(l.r), tabName(l.r, l.g, "lo"), desc)
					if h.s != 0 {
						a.op("ora", "imm", h.s<<4, tr("statisches oberes Nibble", "static high nibble"))
					}
				}
			}
			for _, ad := range grp.addrs {
				a.op("sta", "abs", ad)
			}
		}
		a.label(fmt.Sprintf("b%d_end", bi), "")
	}
	a.op("rts", "imp", nil)
	a.blank()

	a.comment("==============================================================")
	a.comment(tr("Farbtabellen: pro Bereich und Gruppe (Startfarbe + Versatz) ein Eintrag pro Phase.", "color tables: per region and group (start color + offset) one entry per phase."))
	a.comment(tr("_hi = Farbe im oberen Nibble (Screen-RAM Bitpaar 01), _lo = unteres Nibble", "_hi = color in the high nibble (screen RAM bit pair 01), _lo = low nibble"))
	a.comment("==============================================================")
	for i := range regions {
		cp := comps[i]
		if cp.uniformDuration() < 0 {
			a.label(fmt.Sprintf("dur%d", i), fmt.Sprintf(tr("Dauer jeder Phase in Frames (Bereich %d)", "length of every phase in frames (region %d)"), i))
			db := make([]byte, len(cp.Dur))
			for k, d := range cp.Dur {
				db[k] = byte(d)
			}
			a.bytes(db, "", 16)
		}
		var gs []int
		for g := range used[i] {
			gs = append(gs, g)
		}
		sort.Ints(gs)
		for _, g := range gs {
			hiV := make([]byte, cp.P)
			loV := make([]byte, cp.P)
			for ph := 0; ph < cp.P; ph++ {
				v := cp.color(g, ph)
				hiV[ph], loV[ph] = byte(v<<4), byte(v)
			}
			a.label(tabName(i, g, "hi"), "")
			a.bytes(hiV, "", 16)
			a.label(tabName(i, g, "lo"), "")
			a.bytes(loV, "", 16)
		}
	}
	a.blank()

	a.comment("==============================================================")
	a.comment(tr("unpack: CCPack-Entpacker (SRC -> DST)", "unpack: CCPack unpacker (SRC -> DST)"))
	a.comment(tr("  $00 = Ende | $01-$7F = n Literal-Bytes | $80-$FF = Wiederholung", "  $00 = end | $01-$7F = n literal bytes | $80-$FF = repeat"))
	a.comment(tr("  Länge (c & $7F)+3, danach 16-Bit-Abstand rückwärts", "  length (c & $7F)+3, then a 16 bit distance back"))
	a.comment("==============================================================")
	a.label("unpack", "")
	a.op("ldy", "imm", 0x00)
	a.label("up_next", "")
	a.op("lda", "izy", "SRC", tr("Steuerbyte", "control byte"))
	a.op("jsr", "abs", "up_inc_src")
	a.op("tax", "imp", nil)
	a.op("beq", "rel", "up_done")
	a.op("bmi", "rel", "up_match")
	a.label("up_lit", "")
	a.op("lda", "izy", "SRC")
	a.op("sta", "izy", "DST")
	a.op("jsr", "abs", "up_inc_src")
	a.op("jsr", "abs", "up_inc_dst")
	a.op("dex", "imp", nil)
	a.op("bne", "rel", "up_lit")
	a.op("beq", "rel", "up_next")
	a.label("up_match", "")
	a.op("txa", "imp", nil)
	a.op("and", "imm", 0x7f)
	a.op("clc", "imp", nil)
	a.op("adc", "imm", 0x03)
	a.op("tax", "imp", nil, tr("X = Länge", "X = length"))
	a.op("sec", "imp", nil)
	a.op("lda", "zp", "DST")
	a.op("sbc", "izy", "SRC")
	a.op("sta", "zp", "REF")
	a.op("jsr", "abs", "up_inc_src")
	a.op("lda", "zp", symOf("DST", 1))
	a.op("sbc", "izy", "SRC")
	a.op("sta", "zp", symOf("REF", 1))
	a.op("jsr", "abs", "up_inc_src")
	a.label("up_copy", "")
	a.op("lda", "izy", "REF")
	a.op("sta", "izy", "DST")
	a.op("inc", "zp", "REF")
	a.op("bne", "rel", "up_c1")
	a.op("inc", "zp", symOf("REF", 1))
	a.label("up_c1", "")
	a.op("jsr", "abs", "up_inc_dst")
	a.op("dex", "imp", nil)
	a.op("bne", "rel", "up_copy")
	a.op("beq", "rel", "up_next")
	a.label("up_done", "")
	a.op("rts", "imp", nil)
	a.label("up_inc_src", "")
	a.op("inc", "zp", "SRC")
	a.op("bne", "rel", "up_is1")
	a.op("inc", "zp", symOf("SRC", 1))
	a.label("up_is1", "")
	a.op("rts", "imp", nil)
	a.label("up_inc_dst", "")
	a.op("inc", "zp", "DST")
	a.op("bne", "rel", "up_id1")
	a.op("inc", "zp", symOf("DST", 1))
	a.label("up_id1", "")
	a.op("rts", "imp", nil)
	a.blank()

	a.comment("==============================================================")
	packed := tr("(ohne Kompression)", "(not compressed)")
	if p.Compress {
		packed = tr("(gepackt)", "(packed)")
	}
	a.comment(fmt.Sprintf(tr("Bilddaten: %d Bytes -> %d Bytes %s", "picture data: %d bytes -> %d bytes %s"), len(raw), len(blob), packed))
	a.comment("==============================================================")
	a.label("blob", "")
	a.bytes(blob, "", 16)
	a.label("blob_end", "")

	bin, _, L, src, err := a.build()
	if err != nil {
		return nil, err
	}
	if L["blob"] > ccScreen {
		return nil, fmt.Errorf(tr("Programm zu groß (Code endet bei %s, muss unter $5C00 bleiben). Bitte weniger Zellen cyclen.", "the program is too large (the code ends at %s, it must stay below $5C00) – cycle fewer cells"), hex4(L["blob"]))
	}
	if L["blob_end"] > ccTop {
		return nil, fmt.Errorf(tr("Programm + Daten zu groß.", "program and data are too large"))
	}
	prg := append([]byte{0x01, 0x08}, bin...)
	return &CycleProgram{PRG: prg, ASM: src, Labels: L, Name: name, Info: CycleInfo{
		RawSize: len(raw), PackedSize: len(blob), PRGSize: len(prg), CodeEnd: L["blob"], CycledScreen: cycledScreen,
		CycledColor: cycledColor, Blocks: len(sorted), Groups: groupsTotal}}, nil
}

// jsLocaleLess compares block keys like JavaScript's localeCompare does for
// "0", "0,1", "1" … (digits and commas: the comma sorts before digits).
func jsLocaleLess(a, b string) bool {
	return strings.Compare(a, b) < 0
}
