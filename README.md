# stringcraft <img src=".media/logo.png" align="right" height="200">

> Texto plano entra. Recetas tipadas lo trabajan. Texto plano Sale.

`stringcraft` es un **taller de pipelines de texto en Go**. No hay framework que
adivine nada: hay materia prima (archivos de texto), un banco de trabajo
(`Action → Engine → Machine`), recetas que se guardan y se reusan (`Instance`),
y una cosecha que siempre sale por stdout.

Es la misma lógica de sentarse a armar en un banco de Minecraft o Terraria: las
piezas encajan o no encajan. Acá quien lo decide no es el jugador, es el
compilador.

```
queries.txt ─┐
             ├──[ receta ]──> TSV / JSON
refs.txt ────┘
```

## Los tres procesos

Cada ejemplo es un programa completo, autocontenido y en su propio archivo. Se
corren y se leen de arriba abajo: el texto del pipeline está en Go, no en un
README.

| Proceso | Entrada → cosecha | API que muestra | Correr |
|---|---|---|---|
| [`01-fuzzy-batch`](examples/01-fuzzy-batch/main.go) | archivos de texto → TSV | `ParseText`, `Texts`, `Execute`, `Limits`, `WriteText` | `go run ./examples/01-fuzzy-batch` |
| [`02-custom-dna-recipe`](examples/02-custom-dna-recipe/main.go) | piezas armadas a mano → JSON | `BindInstance`, `HammingEngine`, `ThresholdMachine`, `WriteJSON` | `go run ./examples/02-custom-dna-recipe` |
| [`03-protein-alignment`](examples/03-protein-alignment/main.go) | flujo → consola | `ExecuteSeq` + sink, `AlignInstance`, `iter.Seq` | `go run ./examples/03-protein-alignment` |

## Primera cosecha

La materia prima del primer proceso (lo que en el ejemplo va inline, en un uso
real sería `ReadTextFile`):

```text
queries.txt          refs.txt
q1	hello            r0	hallo
q2	world            r1	bye
                     r2	hell
```

Y el resultado, sin editar:

```text
$ go run ./examples/01-fuzzy-batch
a_id	b_id	a_idx	b_idx	variant	score	value	position
q1	r2	0	2	0	0.96		
```

`FuzzyInstance()` usa `TopKMachine(1)`: entrega **el mejor de toda la matriz**,
no uno por consulta. Si querés todas las filas, cambiá la machine por
`ThresholdMachine(t)` o `MatrixMachine()` — los engines son intercambiables.

## El banco de trabajo

Tres preguntas, tres piezas:

| Pieza | Pregunta | Contrato |
|---|---|---|
| **Action** | ¿cómo transformo un valor? | `Apply(ctx, in, params) (any, error)` |
| **Engine** | ¿qué dataset creo a partir de los valores? | `Build(ctx, ins, mapper, params) (D, error)` |
| **Machine** | ¿qué hago con ese dataset? | `Apply(ctx, ds, params) (O, error)` |

Armar una receta propia es ensamblarlas. El ejemplo 02 lo hace en seis líneas:

```go
inst := stringcraft.BindInstance(
	"dna_dedup_custom",
	[]stringcraft.Step{
		{Action: stringcraft.AtomsAction()},
		{Action: stringcraft.ClassifyAction("dna")},
	},
	stringcraft.HammingEngine(),
	stringcraft.ThresholdMachine(0.85),
	nil,
	func(items []stringcraft.OutputItem) []stringcraft.OutputItem { return items },
)
```

El `D` que produce el Engine y el que consume la Machine son **el mismo tipo
de Go**. Si no coinciden, `go build` falla. No hay `DatasetID()`, ni strings de
esquema, ni un switch que haya que mantener: el tipo es el esquema.

## Libro de recetas

Las recetas del catálogo son `Instance` listas para usar. Elegís una, cambiás
una pieza, o armás la tuya.

| Receta | Ingredientes | Cosecha |
|---|---|---|
| `FuzzyInstance()` | normalize + atoms + Jaro-Winkler | el texto más parecido |
| `BothStrandInstance()` | ADN + hebra reversa | búsqueda en las dos hebras |
| `ReadsInstance()` | ADN + Hamming ambiguo | lecturas duplicadas o parecidas |
| `AlignInstance()` | proteínas + BLOSUM62 | consenso alineado |
| `KmerInstance()` | k-mers + Jaccard | vecindario por espectro |
| `OrphanInstance()` | Jaro-Winkler + early-exit | textos sin match |

## Lo que importa para un dev Go

- **Tipos, no strings.** Si las piezas no encajan, no compila. El error está en
  el editor, no en producción a las 3 a.m.
- **Dataset opaco.** El core nunca mira adentro de `D`: solo quien lo produce y
  quien lo consume saben qué contiene.
- **Concurrencia en la llamada.** `Execute(..., Limits{Workers: 4})`: el kernel
  sigue siendo serial, se replica afuera con `errgroup`. Sin globales.
- **Texto plano, extremo a extremo.** Una línea es un `Record` y su orden es el
  `a_idx`/`b_idx` del `Output`. El cargo se cobra con `WriteText` o `WriteJSON`.

## Docs

| Tema | Archivo |
|---|---|
| Modelo y leyes | [model](docs/model.md) |
| Contratos de datos y errores | [contracts](docs/contracts.md) |
| API y catálogo | [api](docs/api.md) |
| Composición de actions | [composition](docs/composition.md) |
| Dataset lazy y early-exit | [lazy](docs/lazy.md) |
| Concurrencia y paralelismo | [concurrency](docs/concurrency.md) |
| Arquitectura del módulo | [architecture](docs/architecture.md) |
| Tests | [testing](docs/testing.md) |

```sh
go vet ./... && go test ./... -race
```
