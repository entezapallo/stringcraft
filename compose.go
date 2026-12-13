package stringcraft

import (
	"context"
	"fmt"
)

// RunSerial applies actions in order to one value. Exported so a new Action
// can compose existing ones inside its own function body.
func RunSerial(ctx context.Context, steps []Step, in any) (any, error) {
	return runSteps(ctx, steps, in, -1, -1)
}

// Serial composes actions as ONE action: chain them in order per item.
func Serial(id string, steps ...Step) Action {
	return ActionOf[any, any](id, Signature{Arity: "unary", In: KindAny, Out: KindAny},
		func(ctx context.Context, in any, _ any) (any, error) {
			return RunSerial(ctx, steps, in)
		})
}

// Parallel applies each step to the SAME input concurrently (up to limit),
// collecting results by index. Deterministic: order is step order, not
// completion order. Use it when several independent transforms must all run.
func Parallel(id string, limit int, steps ...Step) Action {
	type job struct {
		i    int
		step Step
	}
	jobs := make([]job, len(steps))
	for i, st := range steps {
		jobs[i] = job{i, st}
	}
	return ActionOf[any, any](id, Signature{Arity: "unary", In: KindAny, Out: KindAny},
		func(ctx context.Context, in any, _ any) (any, error) {
			out, err := Map(ctx, jobs, limit, func(c context.Context, j job) (any, error) {
				return j.step.Action.Apply(c, in, j.step.Params)
			})
			if err != nil {
				return nil, err
			}
			return out, nil
		})
}

// Chunked lets a primitive declare how to split/merge itself. An action that
// implements it can be parallelized INSIDE one item by ChunkParallel.
type Chunked interface {
	Split(in any, n int) []any
	Merge(parts []any) (any, error)
}

// ChunkParallel divides one input into chunks, applies a serial chain to
// each chunk concurrently, then merges. This is the "random library from
// kmers" pattern: serial kernel, replicated in parallel over chunks.
func ChunkParallel(id string, limit int, steps []Step, c Chunked) Action {
	type job struct {
		i    int
		part any
	}
	return ActionOf[any, any](id, Signature{Arity: "unary", In: KindAny, Out: KindAny},
		func(ctx context.Context, in any, _ any) (any, error) {
			parts := c.Split(in, limit)
			if len(parts) <= 1 {
				v, err := RunSerial(ctx, steps, in)
				if err != nil {
					return nil, err
				}
				return c.Merge([]any{v})
			}
			jobs := make([]job, len(parts))
			for i, p := range parts {
				jobs[i] = job{i, p}
			}
			outs, err := Map(ctx, jobs, limit, func(gctx context.Context, j job) (any, error) {
				return RunSerial(gctx, steps, j.part)
			})
			if err != nil {
				return nil, err
			}
			return c.Merge(outs)
		})
}

// KmerChunks splits a string into overlapping windows for ChunkParallel
// and merges their histograms by summing counts.
type KmerChunks struct{ Size, N, Skip int }

func (k KmerChunks) Split(in any, n int) []any {
	s, ok := in.(string)
	if !ok {
		return []any{in}
	}
	rs := []rune(s)
	if k.Size <= 0 || k.Size >= len(rs) {
		return []any{s}
	}
	out := []any{}
	for start := 0; start < len(rs); start += k.Size {
		end := min(start+k.Size+k.N-1, len(rs))
		if end-start < k.N {
			break
		}
		out = append(out, string(rs[start:end]))
	}
	return out
}

func (k KmerChunks) Merge(parts []any) (any, error) {
	h := Histogram{}
	for _, p := range parts {
		switch v := p.(type) {
		case Histogram:
			for key, count := range v {
				h[key] += count
			}
		default:
			return nil, fmt.Errorf("KmerChunks.Merge: expected Histogram, got %T", p)
		}
	}
	return h, nil
}
