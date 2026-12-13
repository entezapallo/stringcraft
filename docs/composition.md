# Composición de actions

Todo se compone en Go. No hay DSL ni lista de nombres a resolver.

## `RunSerial` y `Serial`

```go
RunSerial(ctx, steps, in) (any, error)     // cadena dentro de una acción
Serial(id, steps...) Action                 // la cadena como una sola acción
```

Ejemplo: `slugify = Serial("slugify", normalize, to_ascii, filtro...)`.

## `Parallel`

```go
Parallel(id, limit, steps...) Action
```

Aplica **cada step al mismo input** concurrentemente (con `Map`) y devuelve `[]any` con un resultado por step, **en orden de step** (no de finalización). Para cuando varias transformaciones independientes deben correr todas.

## `ChunkParallel` — el caso "librería de k-mers"

```go
type Chunked interface {
    Split(in any, n int) []any
    Merge(parts []any) (any, error)
}
ChunkParallel(id, limit, steps, chunked) Action
```

Parte el input, aplica la cadena **serial** a cada chunk en paralelo, y mergea. El kernel es serial; la replicación la hace el agregador. `KmerChunks{Size,N,Skip}` es la implementación de referencia: divide un string en ventanas y suma histogramas.

## Cuándo usar cada una

| Necesitás | Usás |
|---|---|
| Cadena simple | `Serial` / `Steps` en la Instance |
| Varias transformaciones independientes del mismo valor | `Parallel` |
| Gran input procesable por trozos | `ChunkParallel` + `Chunked` |
| Muchos ítems (mask/base) | `Limits{Workers:N}` en `Execute` → `Map` |

Serial y paralelo dan el mismo resultado: la aserción `workers:1 ≡ workers:N` está en los tests.
