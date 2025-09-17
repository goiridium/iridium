package components

import "github.com/asosick/iridium/core/context"

type AfterStateHydratedMixin[T any, Self any] struct {
	afterStateHydratedFn func(state []string, ctx *context.FieldContext[T]) ([]string, error)
}

func (m *AfterStateHydratedMixin[T, Self]) AfterStateHydrated(
	fn func(state []string, ctx *context.FieldContext[T]) ([]string, error),
) Self {
	m.afterStateHydratedFn = fn
	return any(m).(Self) // cast back to concrete type
}

func (m *AfterStateHydratedMixin[T, Self]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return m.afterStateHydratedFn
}
