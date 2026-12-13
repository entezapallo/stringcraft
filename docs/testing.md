# Tests

```sh
go vet ./... && go test ./... -race
```

22 tests en `v1_test.go`, todos sobre la API pública y las funciones puras:

| Grupo | Tests |
|---|---|
| Compile | firmas encadenables, `base_variants` [S3] |
| Execute (6 instancias) | fuzzy, doble hebra, BLOSUM62→consenso, IUPAC, k-mers, anti-join |
| Errores | `DataError` con `(i,j)` |
| Engine→Dataset→Machine | tres engines construyen `*ScoreMatrix` y la misma machine lo consume; `AlignEngine(Table)`; `MatrixMachine`; extensión con `Labels` |
| Lazy | memoización de `At`, early-exit real, mismo `Cell` en dos datasets |
| Paralelismo | `workers:1 ≡ workers:4`, 20 `Execute` concurrentes, `match` replicado por `Map` |
| Composición | `Serial`/`Parallel`, `ChunkParallel` con k-mers |
| Streaming | `ExecuteSeq` con sink y error del sink |

No hay `testdata/`: con este tamaño, los golden cases viven inline como literales en los tests y `go test` es el verificador (la forma Go de Verify). Si el catálogo crece, se migra a `testdata/*.json` con `-update`.

Cada cambio en el motor se verifica con `go test -race -count=3` sobre el subconjunto de concurrencia/lazy.
