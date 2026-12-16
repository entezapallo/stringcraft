package stringcraft

import (
	"context"
	"errors"
	"iter"
	"strings"
	"sync"
	"testing"

	"stringcraft/algo"
)

func ctx() context.Context { return context.Background() }

// --- Compile: lo que Go no puede verificar (firmas declaradas de actions) ---

func TestCompileSignatures(t *testing.T) {
	if err := Compile(FuzzyInstance()); err != nil {
		t.Fatalf("valid instance failed: %v", err)
	}
	bad := Instance{ID: "bad", Steps: []Step{
		{Action: AtomsAction()}, // string -> token_list
		{Action: NormalizeAction(NormalizeParams{true, true, true})}, // wants string
	}, Build: FuzzyInstance().Build, Reduce: FuzzyInstance().Reduce}
	err := Compile(bad)
	if err == nil || !strings.Contains(err.Error(), "in=string, previous out=token_list") {
		t.Fatalf("signature mismatch must be reported, got %v", err)
	}
}

func TestCompileBaseVariants(t *testing.T) {
	bad := Instance{ID: "bad", Steps: fuzzySteps(),
		Build: FuzzyInstance().Build, Reduce: FuzzyInstance().Reduce,
		BaseVariants: []Step{{Action: ClassifyAction("text")}}}
	err := Compile(bad)
	if err == nil || !strings.Contains(err.Error(), "[S3]") {
		t.Fatalf("base variant must be string->string [S3], got %v", err)
	}
}

// --- Execute: instancias de referencia ---

func TestFuzzyEndToEnd(t *testing.T) {
	out, err := Execute(ctx(), FuzzyInstance(), []string{"hello"}, []string{"hallo", "bye", "hell"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 1 || out.Data[0].BIdx != 2 {
		t.Fatalf("want best=hell (idx2), got %+v", out.Data)
	}
	if out.Meta.NMask != 1 || out.Meta.NBase != 3 {
		t.Fatalf("bad meta %+v", out.Meta)
	}
}

func TestBothStrand(t *testing.T) {
	out, err := Execute(ctx(), BothStrandInstance(), []string{"AAAC"}, []string{"GTTT"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 1 || out.Data[0].Variant != 1 {
		t.Fatalf("reverse-complement variant must win, got %+v", out.Data)
	}
}

func TestAlignBlosumConsensus(t *testing.T) {
	out, err := Execute(ctx(), AlignInstance(), []string{"ARND"}, []string{"ARND"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 1 || out.Data[0].Value != "ARND" || out.Data[0].Score != 21 {
		t.Fatalf("want ARND/21, got %+v", out.Data)
	}
}

func TestAmbiguousReads(t *testing.T) {
	out, err := Execute(ctx(), ReadsInstance(), []string{"ACNT"}, []string{"ACGT", "TTTT"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 1 || out.Data[0].BIdx != 0 {
		t.Fatalf("N must match ACGT, got %+v", out.Data)
	}
}

func TestKmerSpectrum(t *testing.T) {
	out, err := Execute(ctx(), KmerInstance(), []string{"abcdef"}, []string{"abcxyz", "abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 1 || out.Data[0].BIdx != 1 {
		t.Fatalf("identical must win, got %+v", out.Data)
	}
}

func TestOrphanDetection(t *testing.T) {
	out, err := Execute(ctx(), OrphanInstance(), []string{"hello", "zzzzz"}, []string{"hallo"})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range out.Data {
		if it.AIdx == 1 && it.BIdx == -1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("orphan sentinel missing: %+v", out.Data)
	}
}

func TestDataErrorIndices(t *testing.T) {
	inst := BindInstance("bad_alphabet", proteinSteps(), AlignEngine(BLOSUM62(), -11),
		TopKMachine(1), nil, identityItems)
	_, err := Execute(ctx(), inst, []string{"ARNJ"}, []string{"ARND"})
	var de *DataError
	if !errors.As(err, &de) {
		t.Fatalf("want DataError, got %T %v", err, err)
	}
	if de.I != 0 {
		t.Fatalf("want i=0, got %+v", de)
	}
}

// --- Engine construye D, Machine consume D (tipado por Go) ---

func TestEngineBuildsTypedDataset(t *testing.T) {
	// Mismo D (*ScoreMatrix) construido por tres metricas; misma Machine lo consume.
	for _, eng := range []Engine[*ScoreMatrix]{JWEngine(), LevenshteinEngine(), JaccardEngine()} {
		ins := []any{
			[]any{[]algo.Classified{{Value: "a", Rune: 'a'}}},
			[]any{[]algo.Classified{{Value: "a", Rune: 'a'}}, []algo.Classified{{Value: "b", Rune: 'b'}}},
		}
		ds, err := eng.Build(ctx(), ins, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		out, err := TopKMachine(1).Apply(ctx(), ds, nil)
		if err != nil || len(out) != 1 {
			t.Fatalf("%s: top-k failed: %+v %v", eng.ID(), out, err)
		}
	}
}

func TestAlignEngineInjectsTable(t *testing.T) {
	eng := AlignEngine(BLOSUM62(), -11)
	ins := []any{
		[]any{[]algo.Classified{{Value: "A", Rune: 'A'}, {Value: "R", Rune: 'R'}, {Value: "N", Rune: 'N'}, {Value: "D", Rune: 'D'}}},
		[]any{[]algo.Classified{{Value: "A", Rune: 'A'}, {Value: "R", Rune: 'R'}, {Value: "N", Rune: 'N'}, {Value: "D", Rune: 'D'}}},
	}
	ds, err := eng.Build(ctx(), ins, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ConsensusMachine(0.5, 'N').Apply(ctx(), ds, nil)
	if err != nil || len(out) != 1 || out[0].Value != "ARND" || out[0].Score != 21 {
		t.Fatalf("align+consensus = %+v err=%v", out, err)
	}
}

func TestMatrixMachineAndExtensibility(t *testing.T) {
	// La machine devuelve la matriz cruda (definicion literal del usuario).
	inst := BindInstance("matrix", fuzzySteps(), JWEngine(), MatrixMachine(), nil, identityItems)
	out, err := Execute(ctx(), inst, []string{"hello"}, []string{"hallo", "bye"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 2 {
		t.Fatalf("matrix machine = %+v", out.Data)
	}

	// Extender con un Dataset distinto no toca el core: es otra instanciacion.
	type labels struct{ n int }
	labEng := EngineOf[labels]("label_engine", func(ctx context.Context, in []any, m Mapper, p any) (labels, error) {
		return labels{n: len(in)}, nil
	})
	labMach := MachineOf[labels, []OutputItem]("label_count", func(ctx context.Context, d labels, p any) ([]OutputItem, error) {
		return []OutputItem{{Score: float64(d.n)}}, nil
	})
	custom := BindInstance("custom", fuzzySteps(), labEng, labMach, nil, identityItems)
	out2, err := Execute(ctx(), custom, []string{"x"}, []string{"y"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out2.Data) != 1 || out2.Data[0].Score != 2 {
		t.Fatalf("custom typed dataset = %+v", out2.Data)
	}
}

// --- paralelismo / concurrencia / streaming ---

func TestParallelDeterminism(t *testing.T) {
	mask, base := []string{"hello", "world", "gamma"}, []string{"hallo", "word", "gama"}
	a, err := Execute(ctx(), FuzzyInstance(), mask, base, Limits{Workers: 1})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Execute(ctx(), FuzzyInstance(), mask, base, Limits{Workers: 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Data) != len(b.Data) {
		t.Fatalf("size differs")
	}
	for i := range a.Data {
		if a.Data[i] != b.Data[i] {
			t.Fatalf("workers=1 != workers=4 at %d: %+v vs %+v", i, a.Data[i], b.Data[i])
		}
	}
}

func TestConcurrentExecute(t *testing.T) {
	want, _ := Execute(ctx(), FuzzyInstance(), []string{"hello"}, []string{"hallo"})
	errs := make(chan error, 20)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := Execute(ctx(), FuzzyInstance(), []string{"hello"}, []string{"hallo"}, Limits{Workers: 4})
			if err != nil {
				errs <- err
				return
			}
			if len(got.Data) != len(want.Data) || got.Data[0].Score != want.Data[0].Score {
				errs <- errors.New("divergent concurrent output")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func TestExecuteSeqStreaming(t *testing.T) {
	var emitted []OutputItem
	err := ExecuteSeq(ctx(), FuzzyInstance(), seqOf("hello", "world"), seqOf("hallo", "word"),
		func(it OutputItem) error { emitted = append(emitted, it); return nil }, Limits{Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 1 || emitted[0].BIdx != 1 {
		t.Fatalf("streamed = %+v", emitted)
	}
}

func TestSinkErrorStops(t *testing.T) {
	sentinel := errors.New("stop")
	err := ExecuteSeq(ctx(), FuzzyInstance(), seqOf("hello", "world"), seqOf("hallo"),
		func(it OutputItem) error { return sentinel }, Limits{Workers: 2})
	if !errors.Is(err, sentinel) {
		t.Fatalf("sink error must propagate, got %v", err)
	}
}

func seqOf(vals ...string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, v := range vals {
			if !yield(v) {
				return
			}
		}
	}
}

// --- composicion de actions ---

func TestSerialParallelComposition(t *testing.T) {
	chain := Serial("upper_atoms", Step{Action: upperAction()}, Step{Action: AtomsAction()})
	par := Parallel("parallel", 4, Step{Action: upperAction()}, Step{Action: AtomsAction()})
	v1, err := RunSerial(ctx(), []Step{{Action: chain}}, "abc")
	if err != nil {
		t.Fatal(err)
	}
	v2, err := RunSerial(ctx(), []Step{{Action: par}}, "abc")
	if err != nil {
		t.Fatal(err)
	}
	parts := v2.([]any)
	if len(parts) != 2 {
		t.Fatalf("parallel results = %v", parts)
	}
	if _, ok := v1.([]algo.Token); !ok {
		t.Fatalf("serial chain = %T", v1)
	}
}

func TestChunkParallelKMers(t *testing.T) {
	comp := ChunkParallel("kmer_lib", 4, []Step{
		{Action: ActionOf[string, []algo.Token]("ngrams", Signature{Arity: "unary", In: KindString, Out: KindTokenList},
			func(ctx context.Context, s string, _ any) ([]algo.Token, error) {
				return algo.Ngrams(s, 3, 0, "rune"), nil
			})},
		{Action: ClassifyAction("text")}, {Action: FrequencyAction()},
	}, KmerChunks{Size: 4, N: 3, Skip: 0})
	got, err := comp.Apply(ctx(), "abcdefgh", nil)
	if err != nil {
		t.Fatal(err)
	}
	h := got.(Histogram)
	if h["abc"] == 0 || h["fgh"] == 0 {
		t.Fatalf("chunked kmer library = %+v", h)
	}
}

// --- algoritmos puros ---

func TestAlgorithms(t *testing.T) {
	if got := algo.Normalize("  HÉLLO\tWörld ", true, true, true, "NFC"); got != " hello world " {
		t.Fatalf("normalize = %q", got)
	}
	a, _ := algo.Classify(algo.Atoms("ACGT"), "dna")
	b, _ := algo.Classify(algo.Atoms("ANGT"), "dna")
	s, ok := algo.Hamming(a, b, true, true)
	if !ok || s != 1 {
		t.Fatalf("ambiguous hamming = %v %v", s, ok)
	}
	pa, _ := algo.Classify(algo.Atoms("ARND"), "protein")
	pb, _ := algo.Classify(algo.Atoms("ARND"), "protein")
	sc := func(a, b algo.Classified) (float64, bool) {
		return BLOSUM62().Score(ClassifiedToken(a), ClassifiedToken(b))
	}
	al, err := algo.Align(ctx(), pa, pb, sc, -11)
	if err != nil || al.Score != 21 {
		t.Fatalf("align = %+v err=%v", al, err)
	}
}

func upperAction() Action {
	return ActionOf[string, string]("upper", Signature{Arity: "unary", In: KindString, Out: KindString},
		func(ctx context.Context, s string, _ any) (string, error) { return strings.ToUpper(s), nil })
}

func TestMatchEngineSerialKernelReplicated(t *testing.T) {
	// match es serial; el engine lo replica sobre la matriz via Mapper.
	match := func(a, b string) bool { return a == b }
	inst := BindInstance("match_eq", []Step{{Action: IdentityAction()}},
		MatchEngine(match), TopKMachine(1), nil, identityItems)
	out, err := Execute(ctx(), inst, []string{"abc", "xyz"}, []string{"abc", "zzz"}, Limits{Workers: 4})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range out.Data {
		if it.BIdx == 0 && it.Score == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("match replication failed: %+v", out.Data)
	}
}

// --- ScoreMatrix lazy: Celda memoizada, early-exit, mismo kernel en dos datasets ---

func TestCellMemoizationAndEarlyExit(t *testing.T) {
	calls := 0
	m := &ScoreMatrix{
		A: 1, B: 4,
		BIdx: []int{0, 1, 2, 3}, Variant: []int{0, 0, 0, 0},
		Cell: func(a, b int) (PairResult, error) {
			calls++
			return PairResult{Score: float64(b)}, nil
		},
	}
	// memoización: dos peticiones del mismo par => una sola llamada al kernel.
	pr1, _ := m.At(0, 2)
	pr2, _ := m.At(0, 2)
	if pr1.Score != 2 || pr2.Score != 2 || calls != 1 {
		t.Fatalf("memoization failed: %+v %+v calls=%d", pr1, pr2, calls)
	}
	// anti-join con early-exit: match en la celda 0 => no pide las demás.
	calls = 0
	m.cache = sync.Map{}
	m.Cell = func(a, b int) (PairResult, error) {
		calls++
		return PairResult{Score: 1}, nil // >= threshold 0.8 en la primera
	}
	out, err := UnmatchedMachine(0.8).Apply(ctx(), m, nil)
	if err != nil || len(out) != 0 || calls != 1 {
		t.Fatalf("early-exit failed: out=%+v calls=%d err=%v", out, calls, err)
	}
}

func TestSameCellTwoDatasets(t *testing.T) {
	// El MISMO Cell (closure del engine) se aplica sobre dos datasets distintos.
	kernel := func(ctx context.Context, a, b any) (PairResult, error) {
		return PairResult{Score: float64(len(a.(string)) + len(b.(string)))}, nil
	}
	mapper := func(ctx context.Context, n int, work func(int) error) error {
		for i := 0; i < n; i++ {
			if err := work(i); err != nil {
				return err
			}
		}
		return nil
	}
	m1, _ := buildMatrix(ctx(), []any{[]any{"aa"}, []any{"bb"}}, mapper, Similarity, kernel)
	m2, _ := buildMatrix(ctx(), []any{[]any{"aaaa"}, []any{"bb"}}, mapper, Similarity, kernel)
	p1, _ := m1.At(0, 0)
	p2, _ := m2.At(0, 0)
	if p1.Score != 4 || p2.Score != 6 {
		t.Fatalf("same cell, two datasets: %v vs %v", p1.Score, p2.Score)
	}
}

// --- correcciones reales ---

func TestDistanceKindInterpretation(t *testing.T) {
	// Un threshold sobre distancia debe usar Pass (bajo=mejor), no >= crudo.
	m := &ScoreMatrix{A: 1, B: 2, Kind: Distance, BIdx: []int{0, 1}, Variant: []int{0, 0},
		Cell: func(a, b int) (PairResult, error) { return PairResult{Score: float64(b)}, nil }}
	// score 0 -> normalized 1 (pasa), score 1 -> normalized 0.5 (no pasa con 0.8)
	out, err := ThresholdMachine(0.8).Apply(ctx(), m, nil)
	if err != nil || len(out) != 1 || out[0].BIdx != 0 {
		t.Fatalf("distance threshold = %+v err=%v", out, err)
	}
	// anti-join con distancia: primer score 0 pasa -> early exit, sin mas celdas.
	calls := 0
	m.cache = sync.Map{}
	m.Cell = func(a, b int) (PairResult, error) { calls++; return PairResult{Score: 0}, nil }
	out2, err := UnmatchedMachine(0.8).Apply(ctx(), m, nil)
	if err != nil || len(out2) != 0 || calls != 1 {
		t.Fatalf("distance anti-join = %+v calls=%d err=%v", out2, calls, err)
	}
}

func TestAtRespectsCancellation(t *testing.T) {
	cctx, cancel := context.WithCancel(ctx())
	cancel()
	m := &ScoreMatrix{A: 1, B: 1, ctx: cctx, Kind: Similarity, BIdx: []int{0}, Variant: []int{0},
		Cell: func(a, b int) (PairResult, error) { return PairResult{Score: 1}, nil }}
	if _, err := m.At(0, 0); err == nil {
		t.Fatal("At must respect canceled context")
	}
}

func TestOneMapperPerRow(t *testing.T) {
	rounds := 0
	mapper := func(ctx context.Context, n int, work func(int) error) error {
		rounds++
		for i := 0; i < n; i++ {
			if err := work(i); err != nil {
				return err
			}
		}
		return nil
	}
	m := &ScoreMatrix{A: 2, B: 3, Kind: Similarity, ctx: ctx(), BIdx: []int{0, 1, 2}, Variant: []int{0, 0, 0},
		mapper: mapper,
		Cell:   func(a, b int) (PairResult, error) { return PairResult{Score: float64(a + b)}, nil }}
	if _, err := TopKMachine(1).Apply(ctx(), m, nil); err != nil {
		t.Fatal(err)
	}
	if rounds != 2 {
		t.Fatalf("want one mapper round per row (2), got %d", rounds)
	}
}

func TestHistogramAlias(t *testing.T) {
	var h Histogram = map[string]int{"a": 1}
	var raw map[string]int = h // alias: assignable both ways, no assert needed
	if raw["a"] != 1 {
		t.Fatal("histogram alias broken")
	}
}
