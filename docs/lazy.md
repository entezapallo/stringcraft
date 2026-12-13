# Dataset lazy: ScoreMatrix

`ScoreMatrix` no guarda celdas materializadas. Guarda un kernel y memoiza sus resultados.

```go
type ScoreMatrix struct {
    A, B    int
    Cell    func(a, b int) (PairResult, error) // on-demand
    cache   sync.Map                           // key = a<<32|b
    AIdx, BIdx, Variant []int
}
func (m *ScoreMatrix) At(a, b int) (PairResult, error)
```

`Cell` es la celda: captura el kernel serial (JW, DP, `match`, …), los ins del engine y el `Mapper` que `Execute` inyecta según `Limits`. El mismo `Cell` puede correrse sobre **dos datasets distintos**: no hay estado global, solo la closure del engine.

## Memoización

`At` calcula como máximo una vez cada `(a,b)` y lo guarda en `sync.Map`. Dos machines que piden la misma celda comparten el cómputo.

## Early-exit

`UnmatchedMachine` pide celdas en orden y **rompe en el primer match**: las celdas restantes nunca se calculan. Antes, con la matriz materializada, ese early-exit era imposible.

## Machines sobre el dataset lazy

| Machine | Acceso |
|---|---|
| `TopKMachine`, `ThresholdMachine` | `for f... { m.At(a,f) }` |
| `ConsensusMachine` | pide celda, vota y descarta el alignment |
| `UnmatchedMachine` | `At` hasta el primer match (break) |
| `MatrixMachine` | materializa todas las celdas a petición (compatibilidad) |

## Pausa confirmada

`ExecuteSeq` con sink y backpressure existe pero está en pausa: la base se materializa una vez porque se reutiliza por fila. El spool de base con `io.ReaderAt` queda para cuando aparezca un caso real que no quepa en RAM. Con `Cell` lazy, el streaming de celdas ya está resuelto dentro del mismo contrato — no hace falta cambiar `Engine[D]`/`Machine[D,O]`.

## Paralelismo por fila y ScoreKind

`ScoreMatrix.Row(a)` usa el `Mapper` inyectado **una vez por fila** (no un `errgroup` por celda) y memoiza con `At`. `ScoreMatrix.Kind` (`distance|similarity|similarity_unbounded`) viaja con el dataset: `ThresholdMachine` y `UnmatchedMachine` usan `Kind.Pass` (normalizado, alto=mejor siempre) y `TopKMachine` usa `Kind.Better`. Antes, con score crudo, una distancia interpretaba `>= threshold` al revés.

`At` respeta la cancelación: si el `ctx` capturado por el Engine se cancela, devuelve el error en vez de calcular una celda nueva.

`Histogram` es alias de `map[string]int`: un solo tipo, sin type-asserts frágiles.
