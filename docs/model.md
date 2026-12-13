# Modelo: Action → Engine → Machine

## Las tres preguntas

| Concepto | Pregunta | Contrato |
|---|---|---|
| **Action** | ¿cómo transformo un valor? | `Apply(ctx, in, params) (any, error)` |
| **Engine** | ¿qué conjunto de datos creo a partir de token_streams? | `Engine[D].Build(ctx, ins, mapper, params) (D, error)` |
| **Machine** | ¿qué hago con ese conjunto? | `Machine[D,O].Apply(ctx, ds, params) (O, error)` |

No hay pipeline único: un `Instance` es una composición cualquiera de `Steps + Engine + Machine + BaseVariants`.

## Leyes (spec v2, sección 1)

1. Las Actions son puras, deterministas y tipadas por kinds (`Signature{In,Out}`).
2. Las Machines son agnósticas al Engine: solo operan sobre `D`.
3. Los desacuerdos detectables (firmas encadenables, `base_variants`) son error de `Compile`; los de dato son `DataError` en Runtime.
4. Los values son opacos: el tipo `D` nunca se materializa fuera de quien lo produce (Engine) y quien lo consume (Machine).

`BindInstance[D,O]` implementa la Ley 4 con **tipos de Go**: el compilador garantiza que el `D` del Engine es el `D` de la Machine. No hay `DatasetID()`, ni type-asserts en el core, ni registro de esquemas.

## El caso común es una especialización del caso base

```go
type Engine[D any] interface { ... }          // caso abstracto
type Machine[D, O any] interface { ... }      // caso abstracto

type MatrixMachine = Machine[*ScoreMatrix, []OutputItem]  // caso común
type CloudMachine  = Machine[PointCloud, []OutputItem]    // otro caso, sin tocar el core
```

Agregar un conjunto de datos nuevo es instanciar los genéricos, no cambiar la interfaz ni agregar un switch.

## Engine: constructor, no métrica suelta

El Engine **construye** el dataset. La métrica es el medio para llenar sus celdas. `buildMatrix` captura un kernel serial (`match`, DP, JW, …) y un `Mapper` inyectado por `Execute` según `Limits`: el kernel es serial adentro, replicado afuera, y no sabe que se replica.

Distintos engines construyen el **mismo** `D` (`*ScoreMatrix`) con distinta métrica: JW, Hamming, Jaccard, Levenshtein, `AlignEngine(Table,gap)`, `MatchEngine`. La misma `TopKMachine` consume cualquiera.

## Machine: operador sobre el dataset

`TopKMachine`, `ThresholdMachine`, `UnmatchedMachine`, `ConsensusMachine` y `MatrixMachine` (la definición literal: devuelve la matriz cruda) operan sobre `*ScoreMatrix`. Todas son agnósticas a cómo se construyó.

## Tabla: dato inyectado

```go
type Table interface { Alphabet() string; Domain() string; Score(a,b ClassifiedToken) (float64,bool) }
```

`AlignEngine(t Table, gap)` recibe la tabla. `BLOSUM62()` hoy, PAM o una tabla propia mañana: dato, no código.

Ver [contracts](contracts.md), [api](api.md), [composition](composition.md), [lazy](lazy.md), [concurrency](concurrency.md).
