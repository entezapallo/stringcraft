# Arquitectura (layout real)

El módulo es pequeño: un paquete `stringcraft` con archivos por tema, un paquete `algo` con los algoritmos puros y `docs/` con la documentación. No hay subpaquetes de motor, ni Registry, ni plan de ejecución.

| Archivo | Rol |
|---|---|
| `types.go` | Kinds, Token/ClassifiedToken, `ScoreMatrix` lazy, `Engine[D]`, `Machine[D,O]`, `BindInstance`, `Instance` |
| `errors.go` | `CompileError`, `DataError(i,j,pos)`, `errors.Join` |
| `funcs.go` | `ActionOf`, `EngineOf[D]`, `MachineOf[D,O]`, `TypedEngineOf` |
| `compile.go` | `Compile` (firmas de actions + `base_variants` [S3]) y `runSteps` |
| `execute.go` | `Execute`, `ExecuteSeq`, inyección del `Mapper`, orden canónico de salida |
| `map.go` | `Map` con `errgroup.WithContext`/`SetLimit`, `Limits` |
| `compose.go` | `RunSerial`, `Serial`, `Parallel`, `ChunkParallel`, `Chunked`, `KmerChunks` |
| `textio.go` | Lector de texto plano (`Record`, `ParseText`, `TextSeq`) y writers de `Output` (`WriteText` TSV, `WriteJSON`) |
| `catalog.go` | Tabla (`BLOSUM62`), 6 actions, 6 engines, 5 machines, 6 instancias, `buildMatrix` on-demand con `ScoreKind` |
| `algo/algo.go` | Funciones puras: normalize, tokenize, classify, JW, Hamming, Jaccard, DP, consenso |
| `v1_test.go` | 22 tests sobre la API pública y los algoritmos |
| `textio_test.go` | Tests del lector/writers: CRLF, líneas largas, UTF-8 inválido, golden TSV/JSON, end-to-end archivo→Execute |

## Flujo de una llamada

```
Actions (_steps_)  →  []any (token_stream/histogram)
Engine[D].Build(ctx, ins, mapper, params)  →  D (ScoreMatrix lazy)
Machine[D,O].Apply(ctx, ds, params)        →  O ([]OutputItem)
Execute ordena por (AIdx,BIdx,Variant) y devuelve Output
```

El core no inspecciona `D`: `BindInstance[D,O]` usa tipos de Go para garantizar que productor y consumidor coinciden (Ley 4). `Mapper` es el único canal de paralelismo, decidido por `Limits` en `Execute`.

## Extensión

Agregar una primitiva = `ActionOf`/`EngineOf[D]`/`MachineOf[D,O]`. Agregar un dataset nuevo = otro tipo Go y otra instanciación de los genéricos. No hay registro global: la extensibilidad es la que da el lenguaje.

Ver [model](model.md), [api](api.md), [composition](composition.md), [lazy](lazy.md).
