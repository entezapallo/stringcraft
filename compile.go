package stringcraft

import (
	"context"
	"errors"
	"fmt"
)

// Compile checks structural contracts once. Pure: no state, no registry.
// It accumulates issues with errors.Join and never executes anything.
func Compile(inst Instance) error {
	var errs []error
	if inst.Build == nil || inst.Reduce == nil {
		errs = append(errs, fmt.Errorf("%s: engine/machine not bound (use BindInstance)", inst.ID))
	}
	if len(inst.Steps) == 0 {
		errs = append(errs, fmt.Errorf("%s: empty pipeline", inst.ID))
		return join(errs)
	}

	// Firmas encadenables: out[i] == in[i+1] [spec §7].
	cur := KindString
	for i, st := range inst.Steps {
		if st.Action == nil {
			errs = append(errs, fmt.Errorf("%s: step %d has nil action", inst.ID, i))
			continue
		}
		sig := st.Action.Signature()
		if sig.In != KindAny && sig.In != cur {
			errs = append(errs, fmt.Errorf("%s: step %d (%s) in=%s, previous out=%s", inst.ID, i, st.Action.ID(), sig.In, cur))
		}
		if sig.Out == KindAny {
			if cur == KindAny {
				cur = sig.In
			}
		} else {
			cur = sig.Out
		}
	}

	// El tipo del dataset lo verifica Go en BindInstance: Compile solo chequea
	// lo que el compilador no puede (firmas declaradas de las actions [S3]).

	// base_variants son string→string pre-pipeline [S3] + identidad polimórfica.
	for i, st := range inst.BaseVariants {
		if st.Action == nil {
			errs = append(errs, fmt.Errorf("%s: base variant %d has nil action", inst.ID, i))
			continue
		}
		sig := st.Action.Signature()
		if sig.In != KindString && sig.In != KindAny {
			errs = append(errs, fmt.Errorf("%s: base variant %s in=%s, want string", inst.ID, st.Action.ID(), sig.In))
		}
		if sig.Out != KindString && sig.Out != KindAny {
			errs = append(errs, fmt.Errorf("%s: base variant %s out=%s, want string [S3]", inst.ID, st.Action.ID(), sig.Out))
		}
	}
	return join(errs)
}

// runSteps runs a pipeline over one value, respecting ctx between steps.
func runSteps(ctx context.Context, steps []Step, in any, i, j int) (any, error) {
	cur := in
	for _, st := range steps {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		v, err := st.Action.Apply(ctx, cur, st.Params)
		if err != nil {
			var de *DataError
			if errors.As(err, &de) && de.I == -1 {
				de.I, de.J = i, j
			}
			return nil, err
		}
		cur = v
	}
	return cur, nil
}
