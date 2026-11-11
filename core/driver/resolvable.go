package driver

import "github.com/goiridium/iridium/core"

// Resolvable selects a model driver for the active request. Static drivers are
// returned directly; dynamic drivers may reject invalid or inaccessible route
// scopes by returning an error.
type Resolvable[Context any, T core.Model] struct {
	StaticValue IDriver[T]
	Resolver    func(Context) (IDriver[T], error)
	IsStatic    bool
}

// Static creates a request-independent driver resolver.
func Static[Context any, T core.Model](value IDriver[T]) Resolvable[Context, T] {
	return Resolvable[Context, T]{
		StaticValue: value,
		IsStatic:    true,
	}
}

// Dynamic creates a request-scoped driver resolver.
func Dynamic[Context any, T core.Model](resolver func(Context) (IDriver[T], error)) Resolvable[Context, T] {
	return Resolvable[Context, T]{Resolver: resolver}
}

// IsSet reports whether a driver, or a function choosing one, was given.
func (r Resolvable[Context, T]) IsSet() bool {
	return r.StaticValue != nil || r.Resolver != nil
}

// Resolve returns the driver selected for ctx.
func (r Resolvable[Context, T]) Resolve(ctx Context) (IDriver[T], error) {
	if r.IsStatic || r.Resolver == nil {
		return r.StaticValue, nil
	}
	return r.Resolver(ctx)
}
