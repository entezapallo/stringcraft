# API y catálogo

## Construcción de piezas

```go
ActionOf[T,R](id, sig, fn)                       // transformación tipada
EngineOf[D](id, fn)                              // constructor de D
MachineOf[D,O](id, fn)                           // operador D -> O
BindInstance[D,O](id, steps, eng, mach, variants, toItems)
```

`BindInstance` es el único pegamento: Go comprueba que el `D` producido por el engine es el que consume la machine.

## Ejecución

```go
Execute(ctx, inst, mask, base, lim ...Limits) (Output, error)
ExecuteSeq(ctx, inst, maskSeq, baseSeq, sink, lim Limits) error
Map[T,R](ctx, items, workers, fn) ([]R, error)   // errgroup con límite, orden preservado
```

`Limits{Workers:N}` se decide en la llamada; el engine recibe un `Mapper` inyectado, nunca captura `workers`.

## Ejemplos

Tres pipelines completos y autocontenidos, cada uno en su propio archivo. Se
corren con `go run` y el código del proceso está en Go:

| Pipeline | Parte de la API que muestra |
|---|---|
| [`examples/01-fuzzy-batch`](../examples/01-fuzzy-batch/main.go) | `ParseText` → `Execute` → `WriteText` (TSV), con `Limits` |
| [`examples/02-custom-dna-recipe`](../examples/02-custom-dna-recipe/main.go) | `BindInstance` con `HammingEngine`/`ThresholdMachine` → `WriteJSON` |
| [`examples/03-protein-alignment`](../examples/03-protein-alignment/main.go) | `ExecuteSeq` + sink sobre `AlignInstance`, con `iter.Seq` |

## Entrada y salida de texto plano

```go
ReadTextFile(path, ReadOptions) ([]Record, error)
ParseText(r io.Reader, ReadOptions) ([]Record, error)
TextSeq(r io.Reader, ReadOptions) iter.Seq2[Record, error]
Texts(rs []Record) []string
IDs(rs []Record) []string
WriteText(w io.Writer, out Output, mask, base []Record) error  // TSV
WriteJSON(w io.Writer, out Output, mask, base []Record) error  // {data, meta}
```

`Record{ID, Text, Line}`: una línea de texto plano = un registro, en orden de archivo (ese orden es el índice `a_idx`/`b_idx` del `Output`). `ReadOptions` es verbatim por defecto; `TrimSpace`, `SkipEmpty`, `SkipComments` y `SplitID` (ID antes del primer `\t`) lo ajustan. Los errores de parseo son `ParseError{Line, Msg}` con la línea ofensora.

`WriteText` emite un header `a_id b_id a_idx b_idx variant score value position` y resuelve los IDs desde `mask`/`base` (`b_idx = -1` ⇒ `b_id` vacío; `NaN` se escribe `NaN`). `WriteJSON` emite `{data, meta}` agregando `a_id`/`b_id` a cada item, con `NaN` como `null` y sin HTML-escaping.

## Catálogo

**Actions** (todas vía `ActionOf`): `NormalizeAction`, `AtomsAction`, `ClassifyAction(domain)`, `FrequencyAction`, `IdentityAction`, `ReverseComplementAction(lut)`.

**Engines** (todos `Engine[*ScoreMatrix]`): `JWEngine`, `HammingEngine`, `JaccardEngine`, `LevenshteinEngine`, `AlignEngine(Table, gap)`, `MatchEngine(func(string,string) bool)`. Construyen la matriz de celdas on-demand.

**Machines** (todas `Machine[*ScoreMatrix, []OutputItem]`): `TopKMachine(k)`, `ThresholdMachine(t)`, `UnmatchedMachine(t)` (early-exit), `ConsensusMachine(minFreq, amb)`, `MatrixMachine()` (matriz cruda).

**Tablas**: `BLOSUM62()` → `Table` inyectable en `AlignEngine`.

**Instancias**: `FuzzyInstance`, `BothStrandInstance`, `AlignInstance`, `ReadsInstance`, `KmerInstance`, `OrphanInstance`.

## Extender con un conjunto de datos nuevo

```go
type Labels struct{ N int }

eng := EngineOf[Labels]("label_engine", func(ctx context.Context, in []any, m Mapper, p any) (Labels, error) {
    return Labels{N: len(in)}, nil
})
mach := MachineOf[Labels, []OutputItem]("label_count", func(ctx context.Context, d Labels, p any) ([]OutputItem, error) {
    return []OutputItem{{Score: float64(d.N)}}, nil
})
inst := BindInstance("custom", steps, eng, mach, nil, func(o []OutputItem) []OutputItem { return o })
```

El core no cambia: el tipo `Labels` es el esquema. Ver [model](model.md) y [composition](composition.md).
