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
