// Pipeline 02 — receta de ADN armada a mano (piezas → JSON).
//
// Proceso: en vez de usar una receta del catálogo, se arman las piezas y se
// ensamblan con BindInstance. Si el tipo que produce un Engine no es el que
// consume una Machine, el compilador lo rechaza: la mesa de trabajo es Go.
//
//	Materia prima:  lecturas de ADN con códigos IUPAC ambiguos (N, R, ...)
//	Receta:         atoms → classify(dna) → HammingEngine → ThresholdMachine
//	Cosecha:        JSON {data, meta} con a_id/b_id y NaN como null
//
// Correr:
//
//	go run ./examples/02-custom-dna-recipe
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"stringcraft"
)

func main() {
	// Las ambigüedades cuentan como match: N = ACGT, R = AG.
	// d1 contra d2 da 1.0: la N de d1 cubre la G de d2.
	readsRaw := "d1\tACGTN\nd2\tACGTG\nd3\tTTTTT\n"
	reads, err := stringcraft.ParseText(strings.NewReader(readsRaw), stringcraft.ReadOptions{
		SplitID: true,
	})
	check(err)

	// Armar la receta. D = *stringcraft.ScoreMatrix se infiere: no se escribe
	// ningún string de esquema ni se registra nada globalmente.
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

	// Cada lectura contra todas (incluida ella misma): el umbral deja las
	// parejas que se parecen y descarta el resto.
	out, err := stringcraft.Execute(context.Background(), inst,
		stringcraft.Texts(reads), stringcraft.Texts(reads))
	check(err)

	check(stringcraft.WriteJSON(os.Stdout, out, reads, reads))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "stringcraft:", err)
		os.Exit(1)
	}
}
