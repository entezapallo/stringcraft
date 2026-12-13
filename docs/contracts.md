# Contratos de datos y errores

## Kinds

`string`, `string_list`, `bool`, `match_result` (terminales, hacia el host) · `token_list`, `token_stream`, `histogram` (no terminales, consumidos dentro del sistema). El lattice es abierto: se registranIDs nuevos sin tocar el core.

## token_stream

Todo lo que llega a un engine es un `token_stream`:

```go
type ClassifiedToken struct {
    Value, Raw, Class string
    Rune              rune
    ExpandsTo         string // expansión IUPAC
    Start, End        int    // offsets en RUNES sobre la entrada del tokenizador
}
```

`token_list` (`Token{Value, Start, End}`) es el paso interno tokenizadora → `classify_atoms`. La identidad y el orden son por `Value`, nunca por posición. `token_frequency` es la única acción que descarta coordenadas al agregar en un histograma.

La ambigüedad IUPAC vive **en el token** (`Class:"ambiguity"`, `ExpandsTo`), no en una LUT paralela que pueda desincronizarse con el casing.

## PairResult y OutputItem

Un único `PairResult` por celda: `Score` siempre, `Alignment` si es aligner, `Value`/`Position` según la machine. La Machine decide qué campo leer. `OutputItem` es uniforme: `AIdx`, `BIdx`, `Variant`, `Score`; `mask` siempre es `a`, `base` siempre es `b`.

## Errores en tres capas

- **Compile** (`CompileError`, acumulado con `errors.Join`): firmas encadenables (`out[i]==in[i+1]`), tokenizadora en posición terminal, `base_variants` string→string [S3]. Go verifica los tipos `D`/`O` de Engine/Machine en compile-time.
- **Runtime** (`DataError{Msg,I,J,Pos}`): rune fuera del alfabeto, largos distintos en Hamming, violación de precondición. Siempre con contexto `(i,j)`.
- **Verify**: los golden cases son tests de `go test` sobre funciones puras (no hay API de Verify en runtime).

## Decisiones cerradas del spec

- `identity` es primitiva polimórfica `T→T` [S4].
- `classify_atoms` pone la clase en el token [N1]; `requires_class` es del datatype, no se renombra.
- Los aligners producen `similarity_unbounded`: sin normalizer, no se mezclan con scores [0,1].
- `base_variants` se aplican al **string crudo**, antes del pipeline [S3]; la composición se cheques en Compile.
- Las tablas (BLOSUM62, complementos) declaran `alphabet` y `domain` [M1]; la cobertura del alfabeto se valida al construir la tabla.
- `NaN` en score serializa a `null` (machines sin score).
- Determinismo: `workers:1 ≡ workers:N`, bit-idéntico. El desempate es `(rank, b_idx, variant)` y el orden de salida canónico.
