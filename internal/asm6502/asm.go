// Package asm6502 assembles the subset of ACME syntax that the intro generator writes, so the program
// it builds and the ACME source it saves are the same text: labels, anonymous labels (- and +),
// "NAME = value", "*= address", !byte, !word, !fill, all 6502 addressing modes, and expressions with
// numbers ($hex, %binary, decimal), labels, + - * / & | and the low/high byte operators < and >.
package asm6502

import (
	"fmt"
	"strconv"
	"strings"

	"c64dpainter/internal/m6502"
)

// Result of an assembly.
type Result struct {
	Origin int
	Code   []byte
	Labels map[string]int
}

// PRG: the code with its load address in front.
func (r *Result) PRG() []byte {
	return append([]byte{byte(r.Origin), byte(r.Origin >> 8)}, r.Code...)
}

type opKey struct {
	name string
	mode int
}

var opcodes = map[opKey]byte{}

// documented opcodes are preferred where the table has several (NOP, SBC)
func init() {
	for i := 255; i >= 0; i-- {
		o := m6502.Opcodes[i]
		if o.Name == "" {
			continue
		}
		k := opKey{o.Name, o.Mode}
		if _, ok := opcodes[k]; ok && !preferred(byte(i)) {
			continue
		}
		opcodes[k] = byte(i)
	}
}

func preferred(op byte) bool { return op == 0xEA || op == 0xE9 }

const (
	mImp, mAcc, mImm, mZp, mZpX, mZpY, mAbs, mAbsX, mAbsY, mIndX, mIndY, mRel, mInd = m6502.ModeImp, m6502.ModeAcc,
		m6502.ModeImm, m6502.ModeZp, m6502.ModeZpX, m6502.ModeZpY, m6502.ModeAbs, m6502.ModeAbsX, m6502.ModeAbsY,
		m6502.ModeIndX, m6502.ModeIndY, m6502.ModeRel, m6502.ModeInd
)

type assembler struct {
	labels  map[string]int
	anonB   map[int][]int // addresses of "-", "--", … labels in order (by length)
	anonF   map[int][]int // addresses of "+", "++", … labels in order
	pass    int
	pc      int
	origin  int
	out     []byte
	started bool
	known   bool        // the last evaluated expression was fully known
	anonFi  map[int]int // index of the next "+" label per length
	lineNo  int
	modes   map[int]int // addressing mode chosen in pass 1, per line
}

// Error with the line number.
type Error struct {
	Line int
	Text string
	Msg  string
}

func (e *Error) Error() string {
	return fmt.Sprintf("line %d: %s (%s)", e.Line, e.Msg, strings.TrimSpace(e.Text))
}

// Assemble the source.
func Assemble(src string) (*Result, error) {
	a := &assembler{labels: map[string]int{}, modes: map[int]int{}, anonF: map[int][]int{}}
	lines := strings.Split(src, "\n")
	for a.pass = 1; a.pass <= 2; a.pass++ {
		a.pc, a.out, a.started, a.anonFi = 0, nil, false, map[int]int{}
		a.anonB = map[int][]int{}
		for i, ln := range lines {
			a.lineNo = i
			if err := a.line(ln); err != nil {
				return nil, &Error{i + 1, ln, err.Error()}
			}
		}
	}
	return &Result{Origin: a.origin, Code: a.out, Labels: a.labels}, nil
}

func stripComment(s string) string {
	inq := false
	for i, r := range s {
		switch r {
		case '"':
			inq = !inq
		case ';':
			if !inq {
				return s[:i]
			}
		}
	}
	return s
}

func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func (a *assembler) define(name string, v int) error {
	if old, ok := a.labels[name]; ok && a.pass == 1 && old != v {
		return fmt.Errorf("label %s defined twice", name)
	}
	a.labels[name] = v
	return nil
}

func (a *assembler) line(raw string) error {
	s := strings.TrimRight(stripComment(raw), " \t\r")
	if strings.TrimSpace(s) == "" {
		return nil
	}
	// label in column 0
	if s[0] != ' ' && s[0] != '\t' {
		f := strings.Fields(s)
		lab := f[0]
		rest := strings.TrimSpace(s[len(lab):])
		switch {
		case strings.Trim(lab, "-") == "":
			a.anonB[len(lab)] = append(a.anonB[len(lab)], a.pc)
		case strings.Trim(lab, "+") == "":
			if a.pass == 1 {
				a.anonF[len(lab)] = append(a.anonF[len(lab)], a.pc)
			}
			a.anonFi[len(lab)]++
		case strings.HasPrefix(lab, "*="):
			v, err := a.eval(strings.TrimSpace(s[2:]))
			if err != nil {
				return err
			}
			return a.org(v)
		case lab == "*" && strings.HasPrefix(rest, "="):
			v, err := a.eval(strings.TrimSpace(rest[1:]))
			if err != nil {
				return err
			}
			return a.org(v)
		case isIdent(lab) && strings.HasPrefix(rest, "="):
			v, err := a.eval(strings.TrimSpace(rest[1:]))
			if err != nil {
				return err
			}
			return a.define(lab, v)
		case isIdent(lab):
			if err := a.define(lab, a.pc); err != nil {
				return err
			}
		default:
			return fmt.Errorf("bad label %q", lab)
		}
		s = rest
		if s == "" {
			return nil
		}
	}
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "*=") {
		v, err := a.eval(strings.TrimSpace(s[2:]))
		if err != nil {
			return err
		}
		return a.org(v)
	}
	if strings.HasPrefix(s, "!") {
		return a.directive(s)
	}
	f := strings.SplitN(s, " ", 2)
	mn := strings.ToUpper(f[0])
	arg := ""
	if len(f) > 1 {
		arg = strings.TrimSpace(f[1])
	}
	return a.instr(mn, arg)
}

func (a *assembler) org(v int) error {
	if !a.started {
		a.origin, a.pc, a.started = v, v, true
		return nil
	}
	if v < a.pc {
		return fmt.Errorf("*= %04X is below the current address %04X", v, a.pc)
	}
	for a.pc < v {
		a.emit(0)
	}
	return nil
}

func (a *assembler) emit(b ...byte) {
	if !a.started {
		a.started = true
	}
	a.out = append(a.out, b...)
	a.pc += len(b)
}

func splitArgs(s string) []string {
	var out []string
	depth, inq, start := 0, false, 0
	for i, r := range s {
		switch {
		case r == '"':
			inq = !inq
		case inq:
		case r == '(':
			depth++
		case r == ')':
			depth--
		case r == ',' && depth == 0:
			out = append(out, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	return append(out, strings.TrimSpace(s[start:]))
}

func (a *assembler) directive(s string) error {
	f := strings.SplitN(s, " ", 2)
	d := strings.ToLower(f[0])
	arg := ""
	if len(f) > 1 {
		arg = strings.TrimSpace(f[1])
	}
	switch d {
	case "!byte", "!by", "!8":
		for _, x := range splitArgs(arg) {
			v, err := a.eval(x)
			if err != nil {
				return err
			}
			if a.pass == 2 && (v < -128 || v > 255) {
				return fmt.Errorf("byte value %d out of range", v)
			}
			a.emit(byte(v))
		}
	case "!word", "!wo", "!16":
		for _, x := range splitArgs(arg) {
			v, err := a.eval(x)
			if err != nil {
				return err
			}
			a.emit(byte(v), byte(v>>8))
		}
	case "!fill", "!fi":
		p := splitArgs(arg)
		n, err := a.eval(p[0])
		if err != nil {
			return err
		}
		v := 0
		if len(p) > 1 {
			if v, err = a.eval(p[1]); err != nil {
				return err
			}
		}
		for i := 0; i < n; i++ {
			a.emit(byte(v))
		}
	case "!cpu", "!to", "!sl":
	default:
		return fmt.Errorf("unknown directive %s", d)
	}
	return nil
}

func (a *assembler) instr(mn, arg string) error {
	low := strings.ToLower(arg)
	var mode int
	var expr string
	switch {
	case arg == "":
		mode = mImp
		if _, ok := opcodes[opKey{mn, mImp}]; !ok {
			mode = mAcc
		}
	case low == "a":
		mode = mAcc
	case strings.HasPrefix(arg, "#"):
		mode, expr = mImm, arg[1:]
	case strings.HasPrefix(arg, "(") && strings.HasSuffix(low, ",x)"):
		mode, expr = mIndX, arg[1:len(arg)-3]
	case strings.HasPrefix(arg, "(") && strings.HasSuffix(low, "),y"):
		mode, expr = mIndY, arg[1:len(arg)-3]
	case strings.HasPrefix(arg, "(") && strings.HasSuffix(arg, ")") && mn == "JMP":
		mode, expr = mInd, arg[1:len(arg)-1]
	case strings.HasSuffix(low, ",x"):
		mode, expr = mAbsX, arg[:len(arg)-2]
	case strings.HasSuffix(low, ",y"):
		mode, expr = mAbsY, arg[:len(arg)-2]
	default:
		mode, expr = mAbs, arg
	}
	if _, ok := opcodes[opKey{mn, mRel}]; ok {
		target, err := a.eval(expr)
		if err != nil {
			return err
		}
		off := target - (a.pc + 2)
		if a.pass == 2 && (off < -128 || off > 127) {
			return fmt.Errorf("branch out of range (%d)", off)
		}
		a.emit(opcodes[opKey{mn, mRel}], byte(off))
		return nil
	}
	v := 0
	if mode != mImp && mode != mAcc {
		var err error
		if v, err = a.eval(strings.TrimSpace(expr)); err != nil {
			return err
		}
	}
	// zero page when the value is known in the first pass and fits (as ACME does); pass 2 keeps that choice
	if a.pass == 1 {
		if a.known && v >= 0 && v < 256 {
			zm := map[int]int{mAbs: mZp, mAbsX: mZpX, mAbsY: mZpY}[mode]
			if _, ok := opcodes[opKey{mn, zm}]; ok && (mode == mAbs || mode == mAbsX || mode == mAbsY) {
				mode = zm
			}
		}
		a.modes[a.lineNo] = mode
	} else {
		mode = a.modes[a.lineNo]
	}
	op, ok := opcodes[opKey{mn, mode}]
	if !ok {
		return fmt.Errorf("%s has no such addressing mode", mn)
	}
	switch mode {
	case mImp, mAcc:
		a.emit(op)
	case mImm, mZp, mZpX, mZpY, mIndX, mIndY:
		if a.pass == 2 && (v < -128 || v > 255) {
			return fmt.Errorf("value %d does not fit in a byte", v)
		}
		a.emit(op, byte(v))
	default:
		a.emit(op, byte(v), byte(v>>8))
	}
	return nil
}

// --- expressions ---------------------------------------------------------------------------------

func (a *assembler) eval(s string) (int, error) {
	a.known = true
	p := &parser{a: a, s: strings.TrimSpace(s)}
	v, err := p.expr()
	if err != nil {
		return 0, err
	}
	if p.i < len(p.s) {
		return 0, fmt.Errorf("unexpected %q", p.s[p.i:])
	}
	return v, nil
}

type parser struct {
	a *assembler
	s string
	i int
}

func (p *parser) skip() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t') {
		p.i++
	}
}

func (p *parser) expr() (int, error) {
	v, err := p.term()
	if err != nil {
		return 0, err
	}
	for {
		p.skip()
		if p.i >= len(p.s) {
			return v, nil
		}
		op := p.s[p.i]
		if op != '+' && op != '-' && op != '|' && op != '&' {
			return v, nil
		}
		p.i++
		w, err := p.term()
		if err != nil {
			return 0, err
		}
		switch op {
		case '+':
			v += w
		case '-':
			v -= w
		case '|':
			v |= w
		case '&':
			v &= w
		}
	}
}

func (p *parser) term() (int, error) {
	v, err := p.unary()
	if err != nil {
		return 0, err
	}
	for {
		p.skip()
		if p.i >= len(p.s) || (p.s[p.i] != '*' && p.s[p.i] != '/') {
			return v, nil
		}
		op := p.s[p.i]
		p.i++
		w, err := p.unary()
		if err != nil {
			return 0, err
		}
		if op == '*' {
			v *= w
		} else if w != 0 {
			v /= w
		}
	}
}

func (p *parser) unary() (int, error) {
	p.skip()
	if p.i >= len(p.s) {
		return 0, fmt.Errorf("missing value")
	}
	switch p.s[p.i] {
	case '<':
		p.i++
		v, err := p.unary()
		return v & 0xFF, err
	case '>':
		p.i++
		v, err := p.unary()
		return (v >> 8) & 0xFF, err
	case '-':
		// anonymous backward label "-", "--", … or negation
		if rest := strings.TrimSpace(p.s[p.i:]); strings.Trim(rest, "-") == "" {
			p.i = len(p.s)
			return p.anonBack(len(rest))
		}
		p.i++
		v, err := p.unary()
		return -v, err
	case '+':
		if rest := strings.TrimSpace(p.s[p.i:]); strings.Trim(rest, "+") == "" {
			p.i = len(p.s)
			return p.anonFwd(len(rest))
		}
		p.i++
		return p.unary()
	}
	return p.atom()
}

func (p *parser) anonBack(n int) (int, error) {
	l := p.a.anonB[n]
	if len(l) == 0 {
		return 0, fmt.Errorf("no %s label before", strings.Repeat("-", n))
	}
	return l[len(l)-1], nil
}

func (p *parser) anonFwd(n int) (int, error) {
	a := p.a
	if a.pass == 1 {
		a.known = false
		return a.pc, nil
	}
	if a.anonFi[n] >= len(a.anonF[n]) {
		return 0, fmt.Errorf("no %s label after", strings.Repeat("+", n))
	}
	return a.anonF[n][a.anonFi[n]], nil
}

func (p *parser) atom() (int, error) {
	p.skip()
	s := p.s[p.i:]
	switch {
	case s[0] == '$':
		j := 1
		for j < len(s) && strings.ContainsRune("0123456789abcdefABCDEF", rune(s[j])) {
			j++
		}
		v, err := strconv.ParseInt(s[1:j], 16, 32)
		p.i += j
		return int(v), err
	case s[0] == '%':
		j := 1
		for j < len(s) && (s[j] == '0' || s[j] == '1') {
			j++
		}
		v, err := strconv.ParseInt(s[1:j], 2, 32)
		p.i += j
		return int(v), err
	case s[0] >= '0' && s[0] <= '9':
		j := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		v, err := strconv.Atoi(s[:j])
		p.i += j
		return v, err
	case s[0] == '*':
		p.i++
		return p.a.pc, nil
	case s[0] == '(':
		p.i++
		v, err := p.expr()
		if err != nil {
			return 0, err
		}
		p.skip()
		if p.i >= len(p.s) || p.s[p.i] != ')' {
			return 0, fmt.Errorf("missing )")
		}
		p.i++
		return v, nil
	}
	j := 0
	for j < len(s) && (s[j] == '_' || s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || j > 0 && s[j] >= '0' && s[j] <= '9') {
		j++
	}
	if j == 0 {
		return 0, fmt.Errorf("unexpected %q", s)
	}
	name := s[:j]
	p.i += j
	v, ok := p.a.labels[name]
	if !ok {
		if p.a.pass == 2 {
			return 0, fmt.Errorf("unknown label %s", name)
		}
		p.a.known = false
		return 0x1000, nil // placeholder: forces absolute addressing
	}
	return v, nil
}
