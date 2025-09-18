package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type RangeResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	MaxInt  util.Resolvable[*context.FieldContext[T], float32]
	MinInt  util.Resolvable[*context.FieldContext[T], float32]
	StepInt util.Resolvable[*context.FieldContext[T], float32]
}

func NewRangeResolvable[T any](name string) *RangeResolvable[T] {
	return &RangeResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
	}
}

// Form Hooks
func (i *SelectResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *SelectResolvable[T] {
	i.AfterStateHydratedFn = fn
	return i

}

func (i *SelectResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *SelectResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *SelectResolvable[T] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *SelectResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateUpdatedFn
}

func (s *SelectResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T], *SelectConcrete, *context.FieldContext[T]](
		ctx, resolvers.SelectResolver, s,
	)
}

// Copy
func (i *SelectResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &SelectResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		OptionsArr:              i.OptionsArr,
	}
}
