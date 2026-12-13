package stringcraft

import "context"

// La unica forma de agregar una primitiva: envolver una funcion Go tipada.

type actionFunc struct {
	id  string
	sig Signature
	fn  func(context.Context, any, any) (any, error)
}

func (a *actionFunc) ID() string           { return a.id }
func (a *actionFunc) Signature() Signature { return a.sig }
func (a *actionFunc) Apply(ctx context.Context, in, p any) (any, error) {
	return a.fn(ctx, in, p)
}

func ActionOf[T, R any](id string, sig Signature,
	fn func(context.Context, T, any) (R, error)) Action {
	return &actionFunc{id: id, sig: sig, fn: func(ctx context.Context, in, p any) (any, error) {
		v, ok := in.(T)
		if !ok {
			return nil, dataErr(-1, -1, -1, "%s: expected %T, got %T", id, *new(T), in)
		}
		return fn(ctx, v, p)
	}}
}

type engineFunc[D any] struct {
	id string
	fn func(context.Context, []any, Mapper, any) (D, error)
}

func (e *engineFunc[D]) ID() string { return e.id }
func (e *engineFunc[D]) Build(ctx context.Context, ins []any, m Mapper, p any) (D, error) {
	return e.fn(ctx, ins, m, p)
}

// EngineOf[D]: un constructor de D. D es el esquema (tipo Go), no un string.
func EngineOf[D any](id string, fn func(context.Context, []any, Mapper, any) (D, error)) Engine[D] {
	return &engineFunc[D]{id: id, fn: fn}
}

type machineFunc[D, O any] struct {
	id string
	fn func(context.Context, D, any) (O, error)
}

func (m *machineFunc[D, O]) ID() string { return m.id }
func (m *machineFunc[D, O]) Apply(ctx context.Context, ds D, p any) (O, error) {
	return m.fn(ctx, ds, p)
}

// MachineOf[D,O]: operador sobre D que produce O. Generico: el caso comun
// (matriz -> items) es la especializacion del caso base.
func MachineOf[D, O any](id string, fn func(context.Context, D, any) (O, error)) Machine[D, O] {
	return &machineFunc[D, O]{id: id, fn: fn}
}
