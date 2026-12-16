// Pipeline 01 — lote de búsqueda difusa (texto plano → TSV).
//
// Proceso: un archivo de consultas y un archivo de referencias entran como
// texto plano; una receta lista del catálogo hace el trabajo; el resultado
// se cosecha como TSV por stdout. No hay código de negocio en el medio.
//
//	Materia prima:  líneas "id<TAB>texto"
//	Receta:         FuzzyInstance()  = normalize → atoms → Jaro-Winkler → top-1 global
//	Cosecha:        TSV con a_id, b_id, a_idx, b_idx, variant, score, value, position
//
// Correr:
//
//	go run ./examples/01-fuzzy-batch
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"stringcraft"
)

func main() {
	// La entrada vive inline para que el ejemplo corra desde cualquier lado.
	// En un uso real esto sería ReadTextFile("queries.txt", opts).
	queries := "q1\thello\nq2\tworld\n"
	references := "r0\thallo\nr1\tbye\nr2\thell\n"

	mask, err := stringcraft.ParseText(strings.NewReader(queries), stringcraft.ReadOptions{
		SplitID:   true, // "q1\thello" → ID "q1", Text "hello"
		TrimSpace: true,
		SkipEmpty: true,
	})
	check(err)
	base, err := stringcraft.ParseText(strings.NewReader(references), stringcraft.ReadOptions{
		SplitID:   true,
		TrimSpace: true,
		SkipEmpty: true,
	})
	check(err)

	// Ejecutar la receta. Los Workers se deciden acá, en la llamada:
	// el kernel dentro de la matriz sigue siendo serial.
	out, err := stringcraft.Execute(
		context.Background(),
		stringcraft.FuzzyInstance(),
		stringcraft.Texts(mask), stringcraft.Texts(base),
		stringcraft.Limits{Workers: 4},
	)
	check(err)

	// Cosechar. WriteText resuelve los IDs desde los Records de entrada.
	check(stringcraft.WriteText(os.Stdout, out, mask, base))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "stringcraft:", err)
		os.Exit(1)
	}
}
