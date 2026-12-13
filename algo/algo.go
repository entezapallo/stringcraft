// Package algo: pure string algorithms. No pipeline concepts, no state.
package algo

import (
	"context"
	"math"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// ---------------------------------------------------------------- normalize

var latinBase = func() map[rune]rune {
	m := map[rune]rune{}
	groups := map[rune]string{
		'a': "àáâãäåāăąǎạảấầẩẫậắằẳẵặ",
		'e': "èéêëēĕėęěẻẽếềểễệ",
		'i': "ìíîïĩīĭįıỉị",
		'o': "òóôõöōŏőǒọỏốồổỗộớờởỡợơ",
		'u': "ùúûüũūŭůűųủứừửữựư",
		'y': "ýÿŷỳỵỷỹ", 'n': "ñńņň", 'c': "çćĉċč",
		'l': "ĺļľŀł", 'r': "ŕř", 's': "śŝşšș", 'z': "źżž",
	}
	for base, letters := range groups {
		for _, r := range letters {
			m[r] = base
			m[unicode.ToUpper(r)] = unicode.ToUpper(base)
		}
	}
	return m
}()

// Normalize: NFD -> strip accents -> lowercase -> collapse spaces -> form.
func Normalize(s string, lowercase, stripAccents, collapseSpaces bool, form string) string {
	if form == "" {
		form = "NFC"
	}
	rs := []rune(norm.NFD.String(s))
	if stripAccents {
		kept := rs[:0]
		for _, r := range rs {
			if !unicode.Is(unicode.Mn, r) {
				kept = append(kept, r)
			}
		}
		rs = kept
	}
	if lowercase {
		for i := range rs {
			rs[i] = unicode.ToLower(rs[i])
		}
	}
	if collapseSpaces {
		out := make([]rune, 0, len(rs))
		space := false
		for _, r := range rs {
			if unicode.IsSpace(r) {
				if !space {
					out = append(out, ' ')
				}
				space = true
			} else {
				out = append(out, r)
				space = false
			}
		}
		rs = out
	}
	var f norm.Form
	switch form {
	case "NFD":
		f = norm.NFD
	case "NFKC":
		f = norm.NFKC
	case "NFKD":
		f = norm.NFKD
	default:
		f = norm.NFC
	}
	return f.String(string(rs))
}

func ToASCII(s string, drop bool) string {
	var b strings.Builder
	for _, r := range s {
		if r < 128 {
			b.WriteRune(r)
		} else if !drop {
			if base, ok := latinBase[r]; ok && base < 128 {
				b.WriteRune(base)
			}
		}
	}
	return b.String()
}

// ---------------------------------------------------------------- tokenize

type Token struct {
	Value      string
	Start, End int
}

func Atoms(s string) []Token {
	out := make([]Token, 0, len([]rune(s)))
	for i, r := range []rune(s) {
		out = append(out, Token{string(r), i, i + 1})
	}
	return out
}

func Ngrams(s string, n, skip int, unit string) []Token {
	if n < 1 {
		n = 3
	}
	if unit == "" {
		unit = "rune"
	}
	var units []Token
	if unit == "word" {
		units = Words(s, false)
	} else {
		units = Atoms(s)
	}
	joiner := ""
	if unit == "word" {
		joiner = " "
	}
	var out []Token
	for start := 0; start < len(units); start++ {
		parts := make([]string, 0, n)
		last := 0
		for i := 0; i < n; i++ {
			pos := start + i*(skip+1)
			if pos >= len(units) {
				break
			}
			parts = append(parts, units[pos].Value)
			last = units[pos].End
		}
		if len(parts) == n {
			out = append(out, Token{strings.Join(parts, joiner), units[start].Start, last})
		}
	}
	if out == nil {
		out = []Token{}
	}
	return out
}

func Words(s string, lowercase bool) []Token {
	var out []Token
	rs := []rune(s)
	start := 0
	for i := 0; i <= len(rs); i++ {
		if i < len(rs) && !unicode.IsSpace(rs[i]) {
			continue
		}
		if i > start {
			v := string(rs[start:i])
			if lowercase {
				v = strings.ToLower(v)
			}
			out = append(out, Token{v, start, i})
		}
		start = i + 1
	}
	return out
}

// ---------------------------------------------------------------- classify

var iupac = map[rune]string{
	'R': "AG", 'Y': "CT", 'S': "GC", 'W': "AT", 'K': "GT", 'M': "AC",
	'B': "CGT", 'D': "AGT", 'H': "ACT", 'V': "ACG", 'N': "ACGT",
}

type Classified struct {
	Value, Raw, Class string
	Rune              rune
	ExpandsTo         string
	Start, End        int
}

func (t Classified) Canonical() string {
	if t.Value != "" {
		return t.Value
	}
	return string(t.Rune)
}

type ClassifyError struct {
	Rune   rune
	Domain string
}

func (e *ClassifyError) Error() string {
	return "rune outside alphabet for domain " + e.Domain
}

func inAlphabet(r rune, alphabet string) bool { return strings.ContainsRune(alphabet, r) }

func Classify(toks []Token, domain string) ([]Classified, error) {
	out := make([]Classified, 0, len(toks))
	for _, t := range toks {
		rs := []rune(t.Value)
		if len(rs) != 1 {
			out = append(out, Classified{Value: t.Value, Raw: t.Value, Class: "rune", Rune: rs[0], Start: t.Start, End: t.End})
			continue
		}
		r := rs[0]
		switch domain {
		case "protein":
			up := unicode.ToUpper(r)
			if !inAlphabet(up, "ARNDCQEGHILKMFPSTWYV") {
				return nil, &ClassifyError{r, domain}
			}
			out = append(out, Classified{Value: string(up), Raw: string(r), Rune: up, Class: "aminoacid", Start: t.Start, End: t.End})
		case "dna":
			up := unicode.ToUpper(r)
			if !inAlphabet(up, "ACGTURYSWKMBDHVN") {
				return nil, &ClassifyError{r, domain}
			}
			c := Classified{Value: string(up), Raw: string(r), Rune: up, Class: "base", Start: t.Start, End: t.End}
			if exp, amb := iupac[up]; amb {
				c.Class, c.ExpandsTo = "ambiguity", exp
			}
			out = append(out, c)
		case "text":
			out = append(out, Classified{Value: string(r), Raw: string(r), Rune: r, Class: "rune", Start: t.Start, End: t.End})
		default:
			return nil, &ClassifyError{r, domain}
		}
	}
	return out, nil
}

// ---------------------------------------------------------------- scoring

func JaroWinkler(a, b []string, weight float64) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	if weight == 0 {
		weight = 0.1
	}
	dist := max(len(a), len(b))/2 - 1
	if dist < 0 {
		dist = 0
	}
	am, bm := make([]bool, len(a)), make([]bool, len(b))
	matches := 0
	for i := range a {
		for j := max(0, i-dist); j < min(len(b), i+dist+1); j++ {
			if !bm[j] && a[i] == b[j] {
				am[i], bm[j], matches = true, true, matches+1
				break
			}
		}
	}
	if matches == 0 {
		return 0
	}
	t, k := 0, 0
	for i := range a {
		if !am[i] {
			continue
		}
		for !bm[k] {
			k++
		}
		if a[i] != b[k] {
			t++
		}
		k++
	}
	m := float64(matches)
	jaro := (m/float64(len(a)) + m/float64(len(b)) + (m-float64(t)/2)/m) / 3
	p := 0
	for p < min(4, min(len(a), len(b))) && a[p] == b[p] {
		p++
	}
	return jaro + float64(p)*weight*(1-jaro)
}

func Hamming(a, b []Classified, ambiguous, mean bool) (float64, bool) {
	if len(a) != len(b) {
		return 0, false
	}
	if len(a) == 0 {
		return 1, true
	}
	match := 0.0
	for i := range a {
		if a[i].Canonical() == b[i].Canonical() || (ambiguous && ambiguousMatch(a[i], b[i])) {
			match++
		}
	}
	if mean {
		return match / float64(len(a)), true
	}
	return float64(len(a)) - match, true
}

func ambiguousMatch(x, y Classified) bool {
	if x.Canonical() == y.Canonical() {
		return true
	}
	if x.ExpandsTo != "" && hasRune(x.ExpandsTo, y.Rune) {
		return true
	}
	return y.ExpandsTo != "" && hasRune(y.ExpandsTo, x.Rune)
}

func hasRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}

func Jaccard(a, b map[string]int) float64 {
	inter, union := 0, 0
	for k, va := range a {
		if b[k] > 0 {
			inter++
		}
		if va > 0 {
			union++
		}
	}
	for k, vb := range b {
		if a[k] == 0 && vb > 0 {
			union++
		}
	}
	if union == 0 {
		return 1
	}
	return float64(inter) / float64(union)
}

// ---------------------------------------------------------------- align

type Scorer func(a, b Classified) (float64, bool)

func EqualityScorer() Scorer {
	return func(a, b Classified) (float64, bool) {
		return boolFloat(a.Canonical() == b.Canonical()), true
	}
}

func boolFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

type Table struct {
	Alphabet, Domain string
	Matrix           map[rune]map[rune]float64
}

func TableScorer(t *Table) Scorer {
	return func(a, b Classified) (float64, bool) {
		row, ok := t.Matrix[a.Rune]
		if !ok {
			return 0, false
		}
		v, ok := row[b.Rune]
		return v, ok
	}
}

func ParseMatrix(alphabet, data string) map[rune]map[rune]float64 {
	alpha := []rune(alphabet)
	fields := strings.Fields(data)
	m := map[rune]map[rune]float64{}
	for i, a := range alpha {
		m[a] = map[rune]float64{}
		for j, b := range alpha {
			v, _ := strconv.ParseFloat(fields[i*len(alpha)+j], 64)
			m[a][b] = v
		}
	}
	return m
}

type Alignment struct {
	Score float64
	A, B  string
}

// NeedlemanWunsch global alignment. Pure: its DP buffer is local.
func Align(ctx context.Context, a, b []Classified, s Scorer, gap float64) (Alignment, error) {
	n, m := len(a), len(b)
	w := m + 1
	dp := make([]float64, (n+1)*w)
	at := func(i, j int) float64 { return dp[i*w+j] }
	set := func(i, j int, v float64) { dp[i*w+j] = v }
	for i := 1; i <= n; i++ {
		set(i, 0, gap*float64(i))
	}
	for j := 1; j <= m; j++ {
		set(0, j, gap*float64(j))
	}
	for i := 1; i <= n; i++ {
		if err := ctx.Err(); err != nil {
			return Alignment{}, err
		}
		for j := 1; j <= m; j++ {
			sv, ok := s(a[i-1], b[j-1])
			if !ok {
				return Alignment{}, &ClassifyError{rune(0), "substitution table"}
			}
			set(i, j, math.Max(at(i-1, j-1)+sv, math.Max(at(i-1, j)+gap, at(i, j-1)+gap)))
		}
	}
	var ra, rb []rune
	for i, j := n, m; i > 0 || j > 0; {
		switch {
		case i > 0 && j > 0 && func() bool { sv, ok := s(a[i-1], b[j-1]); return ok && at(i, j) == at(i-1, j-1)+sv }():
			ra = append(ra, a[i-1].Rune)
			rb = append(rb, b[j-1].Rune)
			i--
			j--
		case i > 0 && (j == 0 || at(i, j) == at(i-1, j)+gap):
			ra = append(ra, a[i-1].Rune)
			rb = append(rb, '-')
			i--
		default:
			ra = append(ra, '-')
			rb = append(rb, b[j-1].Rune)
			j--
		}
	}
	reverseRunes(ra)
	reverseRunes(rb)
	return Alignment{Score: at(n, m), A: string(ra), B: string(rb)}, nil
}

func reverseRunes(r []rune) {
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
}

func Consensus(al Alignment, minFreq float64, amb rune) string {
	ar, br := []rune(al.A), []rune(al.B)
	out := make([]rune, 0, len(ar))
	for i := range ar {
		if ar[i] == br[i] && ar[i] != '-' {
			out = append(out, ar[i])
		} else {
			out = append(out, amb)
		}
	}
	return string(out)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
