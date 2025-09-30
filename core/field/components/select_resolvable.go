package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/util"
)

type SelectResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	OptionsArr            util.Resolvable[*context.FieldContext[T], collections.IOrderedMap[string, string]]
	NativeBool            util.Resolvable[*context.FieldContext[T], bool]
	SearchResultsCallback func(ctx *context.FieldContext[T], search string) (collections.IOrderedMap[string, string], error)
}

func NewSelectResolvable[T any](name string) *SelectResolvable[T] {
	return &SelectResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
	}
}

// Local

func (s *SelectResolvable[T]) Options(options collections.IOrderedMap[string, string]) *SelectResolvable[T] {
	util.SetFieldValue(&s.OptionsArr, options)
	return s
}

func (s *SelectResolvable[T]) OptionsFn(fn func(ctx *context.FieldContext[T]) collections.IOrderedMap[string, string]) *SelectResolvable[T] {
	util.SetFieldValue(&s.OptionsArr, fn)
	return s
}

func (s *SelectResolvable[T]) OptionsRandom(options map[string]string) *SelectResolvable[T] {
	util.SetFieldValue(&s.OptionsArr, collections.NewRandomOrderedMap(options))
	return s
}

func (s *SelectResolvable[T]) OptionsRandomFn(fn func(ctx *context.FieldContext[T]) map[string]string) *SelectResolvable[T] {
	util.SetFieldValue(
		&s.OptionsArr, func(ctx *context.FieldContext[T]) collections.IOrderedMap[string, string] {
			return collections.NewRandomOrderedMap(fn(ctx))
		},
	)
	return s
}

func (s *SelectResolvable[T]) Native() *SelectResolvable[T] {
	util.SetFieldValue(&s.NativeBool, true)
	return s
}

func (s *SelectResolvable[T]) NativeFn(fn func(ctx *context.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&s.NativeBool, fn)
	return s
}

func (s *SelectResolvable[T]) SearchResultsUsing(fn func(ctx *context.FieldContext[T], search string) (collections.IOrderedMap[string, string], error)) *SelectResolvable[T] {
	s.SearchResultsCallback = fn
	return s
}

// Inherited Setters
func (s *SelectResolvable[T]) SearchDebounce(debounce string) *SelectResolvable[T] {
	util.SetFieldValue(&s.DebounceStr, debounce)
	return s
}

func (s *SelectResolvable[T]) SearchDebounceFn(fn func(ctx *context.FieldContext[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&s.DebounceStr, fn)
	return s
}

func (i *SelectResolvable[T]) Live() *SelectResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, true)
	return i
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

// Other

func (s *SelectResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T], *SelectConcrete, *context.FieldContext[T]](
		ctx, resolvers.SelectResolver, s,
	)
}

func (i *SelectResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &SelectResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		OptionsArr:              i.OptionsArr,
		NativeBool:              i.NativeBool,
	}
}
