package stringcraft

import (
	"context"

	"golang.org/x/sync/errgroup"
)

// Limits controls concurrency of one Execute call. Zero/one = serial
// (the default and always deterministic); N = up to N concurrent jobs.
// This is the ONLY concurrency knob: no global budget, no registry.
type Limits struct {
	Workers int
}

// Map applies fn to every item with at most `workers` in flight, preserving
// input order in the result. Any error cancels the group; the first error is
// returned. This is the Go concurrency idiom (errgroup), ~15 lines.
func Map[T, R any](ctx context.Context, items []T, workers int,
	fn func(context.Context, T) (R, error)) ([]R, error) {
	out := make([]R, len(items))
	if len(items) == 0 {
		return out, nil
	}
	if workers <= 1 {
		for i, v := range items {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			r, err := fn(ctx, v)
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
		return out, nil
	}
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(workers)
	for i, v := range items {
		i, v := i, v
		g.Go(func() error {
			r, err := fn(gctx, v)
			if err != nil {
				return err
			}
			out[i] = r // distinct index per job: no race
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, ctx.Err()
}
