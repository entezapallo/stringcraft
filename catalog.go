package stringcraft

import (
	"context"
	"sort"
	"strings"

	"stringcraft/algo"
)

// ---------------------------------------------------------------- tabla (dato)

const blosumAlphabet = "ARNDCQEGHILKMFPSTWYV"
const blosum62Data = `
4 -1 -2 -2 0 -1 -1 0 -2 -1 -1 -1 -1 -2 -1 1 0 -3 -2 0
-1 5 0 -2 -3 1 0 -2 0 -3 -2 2 -1 -3 -2 -1 -1 -3 -2 -3
-2 0 6 1 -3 0 0 0 1 -3 -3 0 -2 -3 -2 1 0 -4 -2 -3
-2 -2 1 6 -3 0 2 -1 -1 -3 -4 -1 -3 -3 -1 0 -1 -4 -3 -3
0 -3 -3 -3 9 -3 -4 -3 -3 -1 -1 -3 -1 -2 -3 -1 -1 -2 -2 -1
-1 1 0 0 -3 5 2 -2 0 -3 -2 1 0 -3 -1 0 -1 -2 -1 -2
-1 0 0 2 -4 2 5 -2 0 -3 -3 1 -2 -3 -1 0 -1 -3 -2 -2
0 -2 0 -1 -3 -2 -2 6 -2 -4 -4 -2 -3 -3 -2 0 -2 -2 -3 -3
-2 0 1 -1 -3 0 0 -2 8 -3 -3 -1 -2 -1 -2 -1 -2 -2 2 -3
-1 -3 -3 -3 -1 -3 -3 -4 -3 4 2 -3 1 0 -3 -2 -1 -3 -1 3
-1 -2 -3 -4 -1 -2 -3 -4 -3 2 4 -2 2 0 -3 -2 -1 -2 -1 1
-1 2 0 -1 -3 1 1 -2 -1 -3 -2 5 -1 -3 -1 0 -1 -3 -2 -2
-1 -1 -2 -3 -1 0 -2 -3 -2 1 2 -1 5 0 -2 -1 -1 -1 -1 1
-2 -3 -3 -3 -2 -3 -3 -3 -1 0 0 -3 0 6 -4 -2 -2 1 3 -1
-1 -2 -2 -1 -3 -1 -1 -2 -2 -3 -3 -1 -2 -4 7 -1 -1 -4 -3 -2
1 -1 1 0 -1 0 0 0 -1 -2 -2 0 -1 -2 -1 4 1 -3 -2 -2
0 -1 0 -1 -1 -1 -1 -2 -2 -1 -1 -1 -1 -2 -1 1 5 -2 -2 0
-3 -3 -4 -4 -2 -2 -3 -2 -2 -3 -2 -3 -1 1 -4 -3 -2 11 2 -3
-2 -2 -2 -3 -2 -1 -2 -3 2 -1 -1 -2 -1 3 -3 -2 -2 2 7 -1
0 -3 -3 -3 -1 -2 -2 -3 -3 3 1 -2 1 -1 -2 -2 0 -3 -1 4
`

// Table: interfaz de datos (inyectada en el engine de alineamiento).
type Table interface {
	Alphabet() string
	Domain() string
	Score(a, b ClassifiedToken) (float64, bool)
}

type matrixTable struct {
	alphabet, domain string
	m                map[rune]map[rune]float64
}

func (t *matrixTable) Alphabet() string { return t.alphabet }
func (t *matrixTable) Domain() string   { return t.domain }
func (t *matrixTable) Score(a, b ClassifiedToken) (float64, bool) {
	row, ok := t.m[a.Rune]
	if !ok {
		return 0, false
	}
	v, ok := row[b.Rune]
	return v, ok
}

// BLOSUM62 devuelve una Table (dato), no un engine: se inyecta en AlignEngine.
func BLOSUM62() Table {
	return &matrixTable{blosumAlphabet, "protein", algo.ParseMatrix(blosumAlphabet, blosum62Data)}
}

// ---------------------------------------------------------------- params

type NormalizeParams struct {
	Lowercase, StripAccents, CollapseSpaces bool
}
type TopKParams struct{ Limit int }
type ThresholdParams struct{ Threshold float64 }

// ---------------------------------------------------------------- actions

func NormalizeAction(p NormalizeParams) Action {
	return ActionOf[string, string]("normalize_text",
		Signature{Arity: "unary", In: KindString, Out: KindString},
		func(ctx context.Context, s string, _ any) (string, error) {
			return algo.Normalize(s, p.Lowercase, p.StripAccents, p.CollapseSpaces, "NFC"), nil
		})
}
func AtomsAction() Action {
	return ActionOf[string, []algo.Token]("tokenize_atoms",
		Signature{Arity: "unary", In: KindString, Out: KindTokenList},
		func(ctx context.Context, s string, _ any) ([]algo.Token, error) { return algo.Atoms(s), nil })
}
func ClassifyAction(domain string) Action {
	return ActionOf[[]algo.Token, []algo.Classified]("classify_atoms",
		Signature{Arity: "unary", In: KindTokenList, Out: KindTokenStream},
		func(ctx context.Context, ts []algo.Token, _ any) ([]algo.Classified, error) {
			out, err := algo.Classify(ts, domain)
			if err != nil {
				return nil, dataErr(-1, -1, -1, "%v", err)
			}
			return out, nil
		})
}
func FrequencyAction() Action {
	return ActionOf[[]algo.Classified, Histogram]("token_frequency",
		Signature{Arity: "unary", In: KindTokenStream, Out: KindHistogram},
		func(ctx context.Context, ts []algo.Classified, _ any) (Histogram, error) {
			h := Histogram{}
			for _, t := range ts {
				h[t.Canonical()]++
			}
			return h, nil
		})
}
func IdentityAction() Action {
	return ActionOf[any, any]("identity", Signature{Arity: "unary", In: KindAny, Out: KindAny},
		func(ctx context.Context, v any, _ any) (any, error) { return v, nil })
}
func ReverseComplementAction(lut map[rune]rune) Action {
	return ActionOf[string, string]("reverse_complement",
		Signature{Arity: "unary", In: KindString, Out: KindString},
		func(ctx context.Context, s string, _ any) (string, error) {
			rs := []rune(s)
			out := make([]rune, len(rs))
			for i, r := range rs {
				if rep, ok := lut[r]; ok {
					out[len(rs)-1-i] = rep
				} else {
					out[len(rs)-1-i] = r
				}
			}
			return string(out), nil
		})
}

// ---------------------------------------------------------------- engines (constructores de Dataset)

// buildMatrix construye la matriz mask×base usando un kernel serial `cell`.
// El kernel se replica con Map: serial adentro, paralelo afuera, sin que el
// kernel sepa que se replica (ejemplo: match(string,string)->bool).
func buildMatrix(ctx context.Context, ins []any, mapper Mapper, kind ScoreKind,
	cell func(context.Context, any, any) (PairResult, error)) (*ScoreMatrix, error) {
	if len(ins) == 0 {
		return &ScoreMatrix{}, nil
	}
	mask := ins[0].([]any)
	bases := ins[1:]
	type flat struct {
		b, v int
		val  any
	}
	var fs []flat
	for vi, vals := range bases {
		for bi, v := range vals.([]any) {
			fs = append(fs, flat{bi, vi, v})
		}
	}
	if mapper == nil {
		mapper = func(ctx context.Context, n int, work func(int) error) error {
			for i := 0; i < n; i++ {
				if err := work(i); err != nil {
					return err
				}
			}
			return ctx.Err()
		}
	}
	m := &ScoreMatrix{
		Kind: kind, ctx: ctx, mapper: mapper,
		A: len(mask), B: len(fs),
		AIdx: make([]int, len(mask)), BIdx: make([]int, len(fs)), Variant: make([]int, len(fs)),
	}
	for i := range mask {
		m.AIdx[i] = i
	}
	for j, f := range fs {
		m.BIdx[j] = f.b
		m.Variant[j] = f.v
	}
	// Cell is the raw kernel: calls to it are grouped by Row through Mapper,
	// so there is one bounded parallel round per row, not one per cell.
	m.Cell = func(a, b int) (PairResult, error) {
		return cell(ctx, mask[a], fs[b].val)
	}
	return m, nil
}

func JWEngine() Engine[*ScoreMatrix] {
	return EngineOf[*ScoreMatrix]("jaro_winkler",
		func(ctx context.Context, ins []any, mapper Mapper, _ any) (*ScoreMatrix, error) {
			return buildMatrix(ctx, ins, mapper, Similarity, func(c context.Context, a, b any) (PairResult, error) {
				x := a.([]algo.Classified)
				y := b.([]algo.Classified)
				keys := func(ts []algo.Classified) []string {
					out := make([]string, len(ts))
					for i, t := range ts {
						out[i] = t.Canonical()
					}
					return out
				}
				return PairResult{Score: algo.JaroWinkler(keys(x), keys(y), 0.1)}, nil
			})
		})
}

func HammingEngine() Engine[*ScoreMatrix] {
	return EngineOf[*ScoreMatrix]("hamming_ambiguo",
		func(ctx context.Context, ins []any, mapper Mapper, _ any) (*ScoreMatrix, error) {
			return buildMatrix(ctx, ins, mapper, Similarity, func(c context.Context, a, b any) (PairResult, error) {
				x := a.([]algo.Classified)
				y := b.([]algo.Classified)
				s, ok := algo.Hamming(x, y, true, true)
				if !ok {
					return PairResult{}, dataErr(-1, -1, -1, "hamming: unequal lengths")
				}
				return PairResult{Score: s}, nil
			})
		})
}

// AlignEngine construye una matriz con alineamientos usando una Table inyectada [M1].
func AlignEngine(t Table, gap float64) Engine[*ScoreMatrix] {
	return EngineOf[*ScoreMatrix]("nw_blosum62",
		func(ctx context.Context, ins []any, mapper Mapper, _ any) (*ScoreMatrix, error) {
			sc := algo.Scorer(func(a, b algo.Classified) (float64, bool) { return t.Score(ClassifiedToken(a), ClassifiedToken(b)) })
			return buildMatrix(ctx, ins, mapper, SimilarityUnbounded, func(c context.Context, a, b any) (PairResult, error) {
				x := a.([]algo.Classified)
				y := b.([]algo.Classified)
				al, err := algo.Align(c, x, y, sc, gap)
				if err != nil {
					return PairResult{}, err
				}
				return PairResult{Score: al.Score, Alignment: &Alignment{Score: al.Score, A: al.A, B: al.B}}, nil
			})
		})
}

// JaccardEngine: el histograma es una action; el engine construye la matriz
// a partir de token_streams (repr = canonical atoms count).
func JaccardEngine() Engine[*ScoreMatrix] {
	return EngineOf[*ScoreMatrix]("jaccard",
		func(ctx context.Context, ins []any, mapper Mapper, _ any) (*ScoreMatrix, error) {
			return buildMatrix(ctx, ins, mapper, Similarity, func(c context.Context, a, b any) (PairResult, error) {
				ha, hb := counts(a), counts(b)
				return PairResult{Score: algo.Jaccard(ha, hb)}, nil
			})
		})
}

func counts(v any) Histogram {
	if h, ok := v.(Histogram); ok {
		return h
	}
	return Histogram{}
}

// LevenshteinEngine: distancia sobre token_stream, otra implementacion que
// alimenta la MISMA matriz que Jaccard/JW/Hamming.
func LevenshteinEngine() Engine[*ScoreMatrix] {
	return EngineOf[*ScoreMatrix]("levenshtein",
		func(ctx context.Context, ins []any, mapper Mapper, _ any) (*ScoreMatrix, error) {
			return buildMatrix(ctx, ins, mapper, Distance, func(c context.Context, a, b any) (PairResult, error) {
				ca, cb := counts(a), counts(b)
				// distancia de edicion simple sobre conteos (ejemplo de otra metrica)
				d := 0
				for k, va := range ca {
					if vb := cb[k]; va > vb {
						d += va - vb
					}
				}
				for k, vb := range cb {
					if va := ca[k]; vb > va {
						d += vb - va
					}
				}
				return PairResult{Score: float64(d)}, nil
			})
		})
}

// MatchEngine: tu ejemplo literal — match(string,string)->bool es serial,
// pero se replica sobre las celdas de la matriz mediante Mapper (Map).
func MatchEngine(match func(a, b string) bool) Engine[*ScoreMatrix] {
	return EngineOf[*ScoreMatrix]("match", func(ctx context.Context, ins []any, mapper Mapper, _ any) (*ScoreMatrix, error) {
		return buildMatrix(ctx, ins, mapper, Similarity, func(c context.Context, a, b any) (PairResult, error) {
			x, y := stringAtoms(a), stringAtoms(b)
			s := 0.0
			if match(x, y) {
				s = 1
			}
			return PairResult{Score: s}, nil
		})
	})
}

func stringAtoms(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []algo.Classified:
		var b strings.Builder
		for _, t := range x {
			b.WriteString(t.Canonical())
		}
		return b.String()
	case []any:
		var b strings.Builder
		for _, e := range x {
			if s, ok := e.(string); ok {
				b.WriteString(s)
			}
		}
		return b.String()
	default:
		return ""
	}
}

// ---------------------------------------------------------------- machines (operan el Dataset)

func TopKMachine(limit int) Machine[*ScoreMatrix, []OutputItem] {
	return MachineOf[*ScoreMatrix, []OutputItem]("select_top_k",
		func(ctx context.Context, m *ScoreMatrix, _ any) ([]OutputItem, error) {
			items := []OutputItem{}
			for a := 0; a < m.A; a++ {
				row, err := m.Row(a)
				if err != nil {
					return nil, err
				}
				for f, pr := range row {
					items = append(items, OutputItem{AIdx: a, BIdx: m.BIdx[f], Variant: m.Variant[f], Score: pr.Score})
				}
			}
			sort.SliceStable(items, func(i, j int) bool {
				if items[i].Score != items[j].Score {
					return m.Kind.Better(items[i].Score, items[j].Score)
				}
				if items[i].AIdx != items[j].AIdx {
					return items[i].AIdx < items[j].AIdx
				}
				return items[i].BIdx < items[j].BIdx
			})
			if limit > len(items) {
				limit = len(items)
			}
			return items[:limit], nil
		})
}

func ThresholdMachine(threshold float64) Machine[*ScoreMatrix, []OutputItem] {
	return MachineOf[*ScoreMatrix, []OutputItem]("filter_by_threshold",
		func(ctx context.Context, m *ScoreMatrix, _ any) ([]OutputItem, error) {
			out := []OutputItem{}
			for a := 0; a < m.A; a++ {
				row, err := m.Row(a)
				if err != nil {
					return nil, err
				}
				for f, pr := range row {
					if m.Kind.Pass(pr.Score, threshold) {
						out = append(out, OutputItem{AIdx: a, BIdx: m.BIdx[f], Variant: m.Variant[f], Score: pr.Score})
					}
				}
			}
			return out, nil
		})
}

// UnmatchedMachine stops asking for cells at the first match: early-exit.
func UnmatchedMachine(threshold float64) Machine[*ScoreMatrix, []OutputItem] {
	return MachineOf[*ScoreMatrix, []OutputItem]("filter_unmatched",
		func(ctx context.Context, m *ScoreMatrix, _ any) ([]OutputItem, error) {
			out := []OutputItem{}
			for a := 0; a < m.A; a++ {
				matched := false
				best := 0.0
				for f := 0; f < m.B; f++ {
					pr, err := m.At(a, f)
					if err != nil {
						return nil, err
					}
					if f == 0 || m.Kind.Better(pr.Score, best) {
						best = pr.Score
					}
					if m.Kind.Pass(pr.Score, threshold) {
						matched = true
						break
					}
				}
				if !matched {
					out = append(out, OutputItem{AIdx: a, BIdx: -1, Score: best})
				}
			}
			return out, nil
		})
}

func ConsensusMachine(minFreq float64, amb rune) Machine[*ScoreMatrix, []OutputItem] {
	return MachineOf[*ScoreMatrix, []OutputItem]("consensus_pairwise",
		func(ctx context.Context, m *ScoreMatrix, _ any) ([]OutputItem, error) {
			out := []OutputItem{}
			for a := 0; a < m.A; a++ {
				row, err := m.Row(a)
				if err != nil {
					return nil, err
				}
				for f, pr := range row {
					if pr.Alignment == nil {
						continue
					}
					out = append(out, OutputItem{
						AIdx: a, BIdx: m.BIdx[f], Variant: m.Variant[f], Score: pr.Score,
						Value: algo.Consensus(*pr.Alignment, minFreq, amb),
					})
				}
			}
			return out, nil
		})
}

// MatrixMachine materializes all cells on demand — the raw matrix contract.
func MatrixMachine() Machine[*ScoreMatrix, []OutputItem] {
	return MachineOf[*ScoreMatrix, []OutputItem]("matrix",
		func(ctx context.Context, m *ScoreMatrix, _ any) ([]OutputItem, error) {
			out := make([]OutputItem, 0, m.A*m.B)
			for a := 0; a < m.A; a++ {
				row, err := m.Row(a)
				if err != nil {
					return nil, err
				}
				for f, pr := range row {
					out = append(out, OutputItem{AIdx: a, BIdx: m.BIdx[f], Variant: m.Variant[f], Score: pr.Score})
				}
			}
			return out, nil
		})
}

// ---------------------------------------------------------------- instances

func fuzzySteps() []Step {
	return []Step{
		{Action: NormalizeAction(NormalizeParams{true, true, true})},
		{Action: AtomsAction()},
		{Action: ClassifyAction("text")},
	}
}
func dnaSteps() []Step {
	return []Step{{Action: AtomsAction()}, {Action: ClassifyAction("dna")}}
}
func proteinSteps() []Step {
	return []Step{{Action: AtomsAction()}, {Action: ClassifyAction("protein")}}
}

func FuzzyInstance() Instance {
	return BindInstance("fuzzy_search", fuzzySteps(), JWEngine(), TopKMachine(1), nil, identityItems)
}
func BothStrandInstance() Instance {
	return BindInstance("both_strand_dna_search", dnaSteps(), JWEngine(), TopKMachine(1),
		[]Step{{Action: IdentityAction()}, {Action: ReverseComplementAction(map[rune]rune{'A': 'T', 'T': 'A', 'C': 'G', 'G': 'C'})}}, identityItems)
}
func AlignInstance() Instance {
	return BindInstance("align_blosum", proteinSteps(), AlignEngine(BLOSUM62(), -11), ConsensusMachine(0.5, 'N'), nil, identityItems)
}
func ReadsInstance() Instance {
	return BindInstance("dedup_reads_ambiguos", dnaSteps(), HammingEngine(), ThresholdMachine(0.85), nil, identityItems)
}
func KmerInstance() Instance {
	return BindInstance("kmer_spectrum_cluster", []Step{
		{Action: ActionOf[string, []algo.Token]("tokenize_ngrams", Signature{Arity: "unary", In: KindString, Out: KindTokenList},
			func(ctx context.Context, s string, _ any) ([]algo.Token, error) {
				return algo.Ngrams(s, 3, 0, "rune"), nil
			})},
		{Action: ClassifyAction("text")},
		{Action: FrequencyAction()},
	}, JaccardEngine(), TopKMachine(1), nil, identityItems)
}
func OrphanInstance() Instance {
	return BindInstance("orphan_detection", fuzzySteps(), JWEngine(), UnmatchedMachine(0.8), nil, identityItems)
}

func identityItems(items []OutputItem) []OutputItem { return items }
