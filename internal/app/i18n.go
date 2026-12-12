package app

import (
	"embed"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"c64dpainter/internal/font"
	"c64dpainter/internal/gfx"
)

// --- Languages (1.2) -----------------------------------------------------------------------
//
// The interface is written in English. i18n/en.txt lists every text with a
// number, the other files give the translation of the same numbers. Texts
// are translated when they are measured or drawn (font.Tr), so the code
// keeps its English strings. Texts with numbers use templates ("Frame %d"),
// texts put together from parts are translated part by part. Help and About
// exist in English and German only.

//go:embed i18n/*.txt
var i18nFiles embed.FS

// Language is one language of the interface.
type Language struct{ Code, Name string }

// Languages: the interface languages.
var Languages = []Language{
	{"en", "English"}, {"de", "Deutsch"}, {"es", "Español"}, {"fr", "Français"}, {"nl", "Nederlands"},
	{"it", "Italiano"}, {"da", "Dansk"}, {"no", "Norsk"}, {"fi", "Suomi"}, {"sv", "Svenska"},
}

type trTemplate struct {
	re  *regexp.Regexp
	out string
	lit int // length of the literal text (more specific first)
}

type trFrag struct{ en, out string }

type translator struct {
	lang  string
	exact map[string]string
	tmpls []trTemplate
	pre   []trFrag // texts that start a longer text ("Color 1: ")
	suf   []trFrag // texts that end a longer text (" moved up")
	cache map[string]string
	off   int // > 0: no translation (help and About in other languages)
}

var tr = &translator{}

func readTexts(name string) map[int]string {
	b, err := i18nFiles.ReadFile("i18n/" + name + ".txt")
	if err != nil {
		return nil
	}
	out := map[int]string{}
	for _, ln := range strings.Split(string(b), "\n") {
		if ln == "" || ln[0] == '#' {
			continue
		}
		t := strings.IndexByte(ln, '\t')
		if t < 0 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSpace(ln[:t]))
		if err != nil {
			continue
		}
		s := strings.NewReplacer(`\n`, "\n", `\t`, "\t", `\\`, `\`).Replace(ln[t+1:])
		out[id] = s
	}
	return out
}

var reVerb = regexp.MustCompile(`%(\[\d+\])?[-+# 0]*\d*(\.\d+)?[a-zA-Z%]`)

// templateRegexp makes a regexp from an English text with verbs.
func templateRegexp(en string) (*regexp.Regexp, int) {
	var b strings.Builder
	b.WriteString("^")
	lit := 0
	last := 0
	for _, m := range reVerb.FindAllStringIndex(en, -1) {
		b.WriteString(regexp.QuoteMeta(en[last:m[0]]))
		lit += m[0] - last
		v := en[m[0]:m[1]]
		switch v[len(v)-1] {
		case '%':
			b.WriteString("%")
		case 'd':
			b.WriteString(`(-?\d+)`)
		case 'x', 'X':
			b.WriteString(`([0-9A-Fa-f]+)`)
		case 'b':
			b.WriteString(`([01]+)`)
		case 'f', 'g':
			b.WriteString(`(-?[\d.]+)`)
		default:
			b.WriteString(`(.+?)`)
		}
		last = m[1]
	}
	b.WriteString(regexp.QuoteMeta(en[last:]))
	lit += len(en) - last
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, 0
	}
	return re, lit
}

// fill puts the captured values into a translated template.
func fillTemplate(out string, caps []string) string {
	var b strings.Builder
	k := 0
	last := 0
	for _, m := range reVerb.FindAllStringSubmatchIndex(out, -1) {
		b.WriteString(out[last:m[0]])
		v := out[m[0]:m[1]]
		last = m[1]
		if v == "%%" {
			b.WriteString("%")
			continue
		}
		idx := k
		if m[2] >= 0 {
			n, _ := strconv.Atoi(out[m[2]+1 : m[3]-1])
			idx = n - 1
		} else {
			k++
		}
		if idx >= 0 && idx < len(caps) {
			b.WriteString(caps[idx])
		}
	}
	b.WriteString(out[last:])
	return b.String()
}

// setLanguage loads a language ("" or "en": English).
func (t *translator) setLanguage(code string) {
	t.lang = code
	t.exact, t.tmpls, t.pre, t.suf, t.cache = nil, nil, nil, nil, map[string]string{}
	if code == "" || code == "en" {
		font.Tr = nil
		return
	}
	en := readTexts("en")
	lt := readTexts(code)
	if lt == nil {
		font.Tr = nil
		return
	}
	t.exact = map[string]string{}
	for id, s := range en {
		o, ok := lt[id]
		if !ok || o == "" {
			continue
		}
		// the editors drop spaces at the ends of lines: keep those of the English text
		if strings.HasSuffix(s, " ") && !strings.HasSuffix(o, " ") {
			o += " "
		}
		if r, _ := utf8.DecodeRuneInString(o); strings.HasPrefix(s, " ") && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			o = " " + o
		}
		if strings.Contains(s, "%") && reVerb.MatchString(s) && !strings.Contains(s, "%APPDATA%") {
			if re, lit := templateRegexp(s); re != nil {
				t.tmpls = append(t.tmpls, trTemplate{re, o, lit})
			}
			continue
		}
		t.exact[s] = o
		if strings.HasPrefix(s, " ") || strings.HasPrefix(s, ",") || strings.HasPrefix(s, ".") || strings.HasPrefix(s, ")") || strings.HasPrefix(s, "!") || strings.HasPrefix(s, ":") {
			t.suf = append(t.suf, trFrag{s, o})
		}
		if strings.HasSuffix(s, " ") || strings.HasSuffix(s, "(") || strings.HasSuffix(s, "\n") {
			t.pre = append(t.pre, trFrag{s, o})
		}
	}
	sort.SliceStable(t.tmpls, func(i, j int) bool { return t.tmpls[i].lit > t.tmpls[j].lit })
	sort.SliceStable(t.pre, func(i, j int) bool { return len(t.pre[i].en) > len(t.pre[j].en) })
	sort.SliceStable(t.suf, func(i, j int) bool { return len(t.suf[i].en) > len(t.suf[j].en) })
	font.Tr = t.translate
}

// translate is font.Tr.
func (t *translator) translate(s string) string {
	if t.off > 0 || s == "" || t.exact == nil {
		return s
	}
	if o, ok := t.cache[s]; ok {
		return o
	}
	o := t.find(s, 0)
	if len(t.cache) > 40000 {
		t.cache = map[string]string{}
	}
	t.cache[s] = o
	return o
}

func (t *translator) find(s string, depth int) string {
	if o, ok := t.exact[s]; ok {
		return o
	}
	if len(s) < 2 || depth > 3 {
		return s
	}
	// a symbol in front ("▾ Brush", "• Colors"): translate the rest
	if r, n := utf8.DecodeRuneInString(s); n < len(s) && !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '%' && r != '$' && r != '(' {
		if rest := s[n:]; strings.HasPrefix(rest, " ") {
			if o := t.find(strings.TrimLeft(rest, " "), depth+1); o != strings.TrimLeft(rest, " ") {
				return s[:n] + rest[:len(rest)-len(strings.TrimLeft(rest, " "))] + o
			}
		}
	}
	// a text with a leading or trailing space: translate the core
	if c := strings.TrimSpace(s); c != s && c != "" {
		if o, ok := t.exact[c]; ok {
			i := strings.Index(s, c)
			return s[:i] + o + s[i+len(c):]
		}
	}
	for _, tp := range t.tmpls {
		if m := tp.re.FindStringSubmatch(s); m != nil {
			caps := m[1:]
			for i, c := range caps {
				caps[i] = t.find(c, depth+1)
			}
			return fillTemplate(tp.out, caps)
		}
	}
	for _, f := range t.pre {
		if len(s) > len(f.en) && strings.HasPrefix(s, f.en) {
			return f.out + t.find(s[len(f.en):], depth+1)
		}
	}
	for _, f := range t.suf {
		if len(s) > len(f.en) && strings.HasSuffix(s, f.en) {
			return t.find(s[:len(s)-len(f.en)], depth+1) + f.out
		}
	}
	return s
}

// trOff switches the translation off for texts that stay English (help and
// About in languages other than German).
func (a *App) trOff() func() {
	if a.set.Lang == "de" {
		return func() {}
	}
	tr.off++
	return func() { tr.off-- }
}

// T translates a text now (for texts that are measured before they are drawn
// in parts).
func T(s string) string {
	if font.Tr != nil {
		return font.Tr(s)
	}
	return s
}

// setLang changes the interface language.
func (a *App) setLang(code string) {
	if code == "en" {
		code = ""
	}
	a.set.Lang = code
	tr.setLanguage(code)
	a.saveSettings()
	a.buildMenus()
}

func (a *App) langName() string {
	for _, l := range Languages {
		if l.Code == a.set.Lang || (a.set.Lang == "" && l.Code == "en") {
			return l.Name
		}
	}
	return "English"
}

// --- the language dialog -------------------------------------------------------------------

type langDialog struct{}

func (d *langDialog) Title() string          { return "Language" }
func (d *langDialog) Size(a *App) (int, int) { return 320, 60 + len(Languages)*30 }
func (d *langDialog) Draw(a *App, r gfx.Rect) {
	cur := a.set.Lang
	if cur == "" {
		cur = "en"
	}
	for i, l := range Languages {
		br := gfx.Rect{X: r.X, Y: r.Y + i*30, W: r.W, H: 26}
		if a.ui.ButtonEx("lang_"+l.Code, br, l.Name, l.Code == cur, true) {
			code := l.Code
			a.closeModal(false)
			a.later(func() { a.setLang(code) })
		}
	}
}
