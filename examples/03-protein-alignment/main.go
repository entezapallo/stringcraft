// Pipeline 03 — alineamiento de proteínas en flujo (streaming → consola).
//
// Proceso: las secuencias pasan una por vez por ExecuteSeq; un sink imprime
// cada consenso apenas sale del Machine, sin esperar a materializar el Output.
// Muestra el lado streaming de la API y la tabla BLOSUM62 inyectada.
//
//	Materia prima:  proteínas en alfabeto ARNDCQEGHILKMFPSTWYV
//	Receta:         AlignInstance() = atoms → classify(protein) → NW+BLOSUM62 → consenso
//	Cosecha:        una línea por consenso, en orden de los Mask
//
// Correr:
//
//	go run ./examples/03-protein-alignment
package main

import (
	"context"
	"fmt"
	"iter"
	"os"
	"strings"

	"stringcraft"
)

func main() {
	queriesRaw := "p1\tACDEFG\n"
	subjectsRaw := "s1\tACKDFG\ns2\tWWWWWW\n"

	queries, err := stringcraft.ParseText(strings.NewReader(queriesRaw), stringcraft.ReadOptions{
		SplitID: true,
	})
	check(err)
	subjects, err := stringcraft.ParseText(strings.NewReader(subjectsRaw), stringcraft.ReadOptions{
		SplitID: true,
	})
	check(err)

	// ExecuteSeq recibe iter.Seq, no []string: cada item se procesa al pedido.
	err = stringcraft.ExecuteSeq(
		context.Background(),
		stringcraft.AlignInstance(),
		texts(queries), texts(subjects),
		func(it stringcraft.OutputItem) error {
			// El consenso vive en Value; un desacuerdo se imprime como 'N'.
			fmt.Printf("%s ~ %d: %s  score=%.1f\n",
				queries[it.AIdx].ID, it.BIdx, it.Value, it.Score)
			return nil
		},
		stringcraft.Limits{}, // serial por defecto
	)
	check(err)
}

// texts adapta []Record al iter.Seq[string] que espera ExecuteSeq.
func texts(rs []stringcraft.Record) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, r := range rs {
			if !yield(r.Text) {
				return
			}
		}
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "stringcraft:", err)
		os.Exit(1)
	}
}
