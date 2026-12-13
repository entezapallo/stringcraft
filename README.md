# stringcraft v1

Orquestador estructural de pipelines de texto en Go. Modelo: **Action → Engine → Machine**.

- **Action**: transformación pura tipada (`normalize_text`, `tokenize_atoms`, `classify_atoms`, `token_frequency`, `identity`, `reverse_complement`).
- **Engine**: crea un conjunto de datos tipado `D` a partir de token_streams (`jaro_winkler`, `hamming_ambiguo`, `jaccard`, `levenshtein`, `align`, `match`).
- **Machine**: opera ese `D` y produce `[]OutputItem` (`select_top_k`, `filter_by_threshold`, `filter_unmatched`, `consensus_pairwise`, `matrix`).

`BindInstance[D,O]` enlaza un `Engine[D]` con un `Machine[D,O]`: **Go verifica los tipos en compile-time**. No hay Registry, `DatasetID()`, strings de esquema ni plan de ejecución.

```go
inst := stringcraft.FuzzyInstance()
out, err := stringcraft.Execute(ctx, inst, []string{"hello"}, []string{"hallo", "bye"})
// out.Data[0]: {AIdx:0, BIdx:2, Score:...}
```

El `@Parallel` se decide en la llamada: `Execute(ctx, inst, mask, base, Limits{Workers: 4})`.

## Docs

| Tema | Archivo |
|---|---|
| Modelo y leyes | [model](docs/model.md) |
| Contratos de datos y errores | [contracts](docs/contracts.md) |
| API y catálogo | [api](docs/api.md) |
| Composición de actions | [composition](docs/composition.md) |
| Dataset lazy y early-exit | [lazy](docs/lazy.md) |
| Concurrencia y paralelismo | [concurrency](docs/concurrency.md) |
| Tests | [testing](docs/testing.md) |

```sh
go vet ./... && go test ./... -race
```
