// Package stringcraft: structural orchestrator for text pipelines.
//
// Model (Ley 4 del spec):
//
//	Action  -> transforma valores (string -> token_stream -> histogram, ...)
//	Engine  -> CREA un Dataset opaco a partir de uno o mas token_stream/histogram
//	Machine -> MANIPULA ese Dataset y produce OutputItem
//
// El core trata el Dataset como opaco: solo quien lo produce (Engine) y quien
// lo consume (Machine) saben que hay adentro. No hay pipeline unico.
package stringcraft

import (
	"context"
	"sync"

	"stringcraft/algo"
)

// Kind identifica un tipo registered en el lattice.
type Kind string

const (
	KindString      Kind = "string"
	KindStringList  Kind = "string_list"
	KindBool        Kind = "bool"
	KindTokenList   Kind = "token_list"
	KindTokenStream Kind = "token_stream"
	KindHistogram   Kind = "histogram"
	KindMatchResult Kind = "match_result"
	KindAny         Kind = "*"
)

// Token: atomo con coordenadas en runes sobre la entrada del tokenizador.
type Token struct {
	Value      string
	Start, End int
}

// ClassifiedToken: atomo del token_stream (contrato hacia el engine).
type ClassifiedToken struct {
	Value, Raw, Class string
	Rune              rune
	ExpandsTo         string
	Start, End        int
}

func (t ClassifiedToken) Canonical() string {
	if t.Value != "" {
		return t.Value
	}
	return string(t.Rune)
}

type TokenList []Token
type TokenStream []ClassifiedToken
type Histogram = map[string]int

func (ts TokenStream) Atoms() []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.Canonical()
	}
	return out
}

type Alignment = algo.Alignment

type PairResult struct {
	Score     float64
	Alignment *Alignment
	Value     string
	Position  *int
}

// ScoreKind tells a Machine how to interpret a raw score.
type ScoreKind string

const (
	Distance            ScoreKind = "distance"
	Similarity          ScoreKind = "similarity"
	SimilarityUnbounded ScoreKind = "similarity_unbounded"
)

// Normalize maps a raw score to [0,1] similarity, upper always better.
func (k ScoreKind) Normalize(raw float64) float64 {
	if k == Distance {
		return 1 / (1 + raw)
	}
	if raw < 0 {
		return 0
	}
	if raw > 1 && k == Similarity {
		return 1
	}
	return raw
}

// Pass reports whether a raw score meets a normalized threshold.
func (k ScoreKind) Pass(raw, threshold float64) bool {
	return k.Normalize(raw) >= threshold
}

// Better reports whether x outranks y for this kind (higher is better
// after normalization, always).
func (k ScoreKind) Better(x, y float64) bool {
	return k.Normalize(x) > k.Normalize(y)
}

// ScoreMatrix: dataset the Engine builds lazily. Cell produces one cell
// on demand (capturing the metric kernel + the inputs); At memoizes it.
// The same Cell function can run against two different datasets — it holds
// no global state, only the closure given by its Engine.
type ScoreMatrix struct {
	A, B    int
	Cell    func(a, b int) (PairResult, error) // on-demand kernel
	AIdx    []int
	BIdx    []int
	Variant []int
	cache   sync.Map        // map[int64]PairResult, key = a<<32|b
	Kind    ScoreKind       // how to interpret Score (distance vs similarity)
	ctx     context.Context // cancellation for lazy cell computation
	mapper  Mapper          // parallel policy injected by Execute
}

// At returns cell (a,b), computing it at most once. Context-free by design:
// cancellation is handled by the engine's Mapper when it builds Cell.
// Row computes cells [a,0..B) through the injected Mapper: one parallel
// round per row instead of one errgroup per cell. Results are memoized by At.
func (m *ScoreMatrix) Row(a int) ([]PairResult, error) {
	out := make([]PairResult, m.B)
	run := func(f int) error {
		pr, err := m.At(a, f)
		if err != nil {
			return err
		}
		out[f] = pr
		return nil
	}
	if m.mapper == nil {
		for f := 0; f < m.B; f++ {
			if err := run(f); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	if err := m.mapper(m.ctx, m.B, run); err != nil {
		return nil, err
	}
	return out, nil
}

func (m *ScoreMatrix) At(a, b int) (PairResult, error) {
	if m.ctx != nil {
		if err := m.ctx.Err(); err != nil {
			return PairResult{}, err
		}
	}
	key := int64(a)<<32 | int64(b)
	if v, ok := m.cache.Load(key); ok {
		return v.(PairResult), nil
	}
	pr, err := m.Cell(a, b)
	if err != nil {
		return PairResult{}, err
	}
	m.cache.Store(key, pr)
	return pr, nil
}

// OutputItem: contrato uniforme de salida de las machines.
type OutputItem struct {
	AIdx     int      `json:"a_idx"`
	BIdx     int      `json:"b_idx"`
	Variant  int      `json:"variant"`
	Score    float64  `json:"score"`
	Norm     *float64 `json:"norm,omitempty"`
	Value    string   `json:"value,omitempty"`
	Position *int     `json:"position,omitempty"`
}

type Output struct {
	Data []OutputItem `json:"data"`
	Meta OutputMeta   `json:"meta"`
}

type OutputMeta struct {
	Instance string `json:"instance"`
	Machine  string `json:"machine"`
	Engine   string `json:"engine"`
	NMask    int    `json:"n_mask"`
	NBase    int    `json:"n_base"`
}

// Signature declara los kinds que una action consume y produce.
type Signature struct {
	Arity   string
	In, Out Kind
}

type Step struct {
	Action Action
	Params any
}

// Action: transformacion pura y tipada.
type Action interface {
	ID() string
	Signature() Signature
	Apply(ctx context.Context, in any, params any) (any, error)
}

// Engine[D]: crea un conjunto de datos D a partir de token_stream/histogram.
// D es el esquema: el compilador verifica que coincida con la Machine.
type Engine[D any] interface {
	ID() string
	Build(ctx context.Context, ins []any, mapper Mapper, params any) (D, error)
}

// Machine[D, O]: manipula el conjunto D produce O. Caso comun = especializacion
// de este caso base: MatrixMachine = Machine[ScoreMatrix, []OutputItem].
type Machine[D, O any] interface {
	ID() string
	Apply(ctx context.Context, ds D, params any) (O, error)
}

// Mapper: paralelismo inyectado en el Engine (Limits -> Map). El kernel no
// sabe si se replica; el llamador decide con Limits en Execute.
type Mapper func(ctx context.Context, n int, work func(int) error) error

// Instance guarda piezas ya enlazadas: Go resolvio los tipos en compile-time.
// El campo de salida de la machine se guarda como []OutputItem via un adaptador.
type Instance struct {
	ID            string
	Steps         []Step
	Build         func(ctx context.Context, ins []any, mapper Mapper, params any) (any, error)
	Reduce        func(ctx context.Context, ds any, params any) ([]OutputItem, error)
	EngineID      string
	MachineID     string
	EngineParams  any
	MachineParams any
	BaseVariants  []Step // string -> string, pre-pipeline [S3]
}

// BindInstance tipado: construye una Instance a partir de Engine[D] y Machine[D,O].
// El compilador garantiza que el D del engine es el D de la machine.
func BindInstance[D, O any](id string, steps []Step, eng Engine[D], mach Machine[D, O],
	variants []Step, toItems func(O) []OutputItem) Instance {
	return Instance{
		ID: id, Steps: steps, EngineID: eng.ID(), MachineID: mach.ID(),
		BaseVariants: variants,
		Build: func(ctx context.Context, ins []any, mapper Mapper, params any) (any, error) {
			return eng.Build(ctx, ins, mapper, params)
		},
		Reduce: func(ctx context.Context, ds any, params any) ([]OutputItem, error) {
			out, err := mach.Apply(ctx, ds.(D), params)
			if err != nil {
				return nil, err
			}
			return toItems(out), nil
		},
	}
}
