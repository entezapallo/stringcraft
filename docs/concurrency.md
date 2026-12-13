# Concurrencia y paralelismo

Todo con stdlib + `golang.org/x/sync/errgroup`. No hay Registry, budget global, plan ni observer.

## Dentro de un Execute

```go
Execute(ctx, inst, mask, base, Limits{Workers: 4})
```

`Limits{Workers:0|1}` (default) → serial. `Workers:N` → el `Mapper` inyectado en el engine usa `Map` (errgroup con `SetLimit`) para replicar el kernel sobre las celdas. El kernel sigue siendo serial y puro; no sabe que se replica.

`Map` preserva el orden por índice: `workers:1 ≡ workers:N` bit-idéntico, verificado en tests.

## Entre llamadas

Las piezas son puras y `Instance` es solo datos, así que N goroutines pueden llamar `Execute` simultáneamente sin locks (20 llamadas concurrentes en tests con `-race`). Si el servidor quiere un techo agregado, lo pone con `semaphore.Weighted` de `x/sync` en su propio `ctx`: no vive en la librería.

## Cancelación

`ctx` se chequea entre ítems (`Map` usa `errgroup.WithContext`): el primer error cancela el grupo, `Wait` garantiza que no queden goroutines. `At` no toma `ctx`: la cancelación se decide en el `Mapper` del engine cuando construye `Cell`.

## Serialismo

No es un flag: `Serial`, `Limits{Workers:1}` y el kernel `match(string,string)->bool` son seriales por construcción, y se usan dentro de agregadores paralelos (`Map`, `ChunkParallel`). Una pieza con estado se usa con `Workers:1` o se aísla.

## Lazy

Ver [lazy](lazy.md): `ScoreMatrix.Cell` calcula bajo demanda, `At` memoiza, y `UnmatchedMachine` hace early-exit real.
