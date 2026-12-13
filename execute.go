package stringcraft

import (
	"context"
	"iter"
	"sort"
)

// ExecuteSeq: Actions produce values -> Engine.Build creates the opaque
// Dataset -> Machine.Apply manipulates it. The core never inspects the
// Dataset: Ley 4 del spec (values opacos entre productor y consumidor).
func ExecuteSeq(ctx context.Context, inst Instance, mask, base iter.Seq[string],
	sink func(OutputItem) error, lim Limits) error {
	if err := Compile(inst); err != nil {
		return err
	}
	var allBase []string
	for s := range base {
		allBase = append(allBase, s)
	}
	// base x variants (variant on RAW string)
	var baseVals [][]any
	for vi := 0; vi <= len(inst.BaseVariants); vi++ {
		vals := make([]any, len(allBase))
		for j, s := range allBase {
			cur := s
			if vi < len(inst.BaseVariants) {
				v, err := inst.BaseVariants[vi].Action.Apply(ctx, cur, inst.BaseVariants[vi].Params)
				if err != nil {
					return err
				}
				s, ok := v.(string)
				if !ok {
					return dataErr(-1, j, -1, "base variant must return string, got %T", v)
				}
				cur = s
			}
			v, err := runSteps(ctx, inst.Steps, cur, -1, j)
			if err != nil {
				return err
			}
			vals[j] = v
		}
		baseVals = append(baseVals, vals)
	}
	maskVals := collectSeq(mask)
	pre := make([]any, len(maskVals))
	for i, s := range maskVals {
		v, err := runSteps(ctx, inst.Steps, s, i, -1)
		if err != nil {
			return err
		}
		pre[i] = v
	}
	ins := append([][]any{pre}, baseVals...)
	mapper := Mapper(nil)
	if lim.Workers > 0 {
		n := lim.Workers
		mapper = func(ctx context.Context, jobs int, work func(int) error) error {
			idx := make([]int, jobs)
			for i := range idx {
				idx[i] = i
			}
			_, err := Map(ctx, idx, n, func(c context.Context, i int) (struct{}, error) {
				return struct{}{}, work(i)
			})
			return err
		}
	}
	ds, err := inst.Build(ctx, toAnySlice(ins), mapper, inst.EngineParams)
	if err != nil {
		return err
	}
	items, err := inst.Reduce(ctx, ds, inst.MachineParams)
	if err != nil {
		return err
	}
	for _, it := range items {
		if err := sink(it); err != nil {
			return err
		}
	}
	return nil
}

func toAnySlice(in [][]any) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = v
	}
	return out
}

func collectSeq(seq iter.Seq[string]) []string {
	var out []string
	for s := range seq {
		out = append(out, s)
	}
	return out
}

// Execute: wrapper en memoria con Output completo.
func Execute(ctx context.Context, inst Instance, mask, base []string, lim ...Limits) (Output, error) {
	limit := Limits{}
	if len(lim) > 0 {
		limit = lim[0]
	}
	var items []OutputItem
	err := ExecuteSeq(ctx, inst, sliceSeq(mask), sliceSeq(base),
		func(it OutputItem) error { items = append(items, it); return nil }, limit)
	if err != nil {
		return Output{}, err
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].AIdx != items[j].AIdx {
			return items[i].AIdx < items[j].AIdx
		}
		if items[i].BIdx != items[j].BIdx {
			return items[i].BIdx < items[j].BIdx
		}
		return items[i].Variant < items[j].Variant
	})
	return Output{Data: items, Meta: OutputMeta{
		Instance: inst.ID, Machine: inst.MachineID, Engine: inst.EngineID,
		NMask: len(mask), NBase: len(base),
	}}, nil
}

func sliceSeq(s []string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, v := range s {
			if !yield(v) {
				return
			}
		}
	}
}
