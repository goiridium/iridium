package components

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type SelectResolvable[T any] struct {
	traits.Actionable[T]
	field.BaseFormFieldResolvable[T]
	OptionsArr                   util.Resolvable[*context.FieldContext[T], collections.IOrderedMap[string, string]]
	NativeBool                   util.Resolvable[*context.FieldContext[T], bool]
	SearchResultsCallback        func(ctx *context.FieldContext[T], search string) (collections.IOrderedMap[string, string], error)
	OptionLabelFromValueCallback func(ctx *context.FieldContext[T], value string) string
	typeConst                    config.SelectType
}

func NewSelectResolvable[T any](name string) *SelectResolvable[T] {
	return &SelectResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
		typeConst:               config.SelectTypeStatic,
		Actionable:              traits.NewActionable[T](),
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
	s.typeConst = config.SelectTypeNative
	s.Actionable.ClearActions()
	util.SetFieldValue(&s.NativeBool, true)
	return s
}

func (s *SelectResolvable[T]) SearchResultsUsing(fn func(ctx *context.FieldContext[T], search string) (collections.IOrderedMap[string, string], error)) *SelectResolvable[T] {
	s.typeConst = config.SelectTypeSearch
	s.Actionable.AddAction(
		traits.Action[T]{
			RouteName: "search",
			Callback: func(w http.ResponseWriter, r *http.Request) {
				searchResult, err := bootstrap.ResolveConcreteWithRequest[*SelectResolvable[T], string, *context.FieldContext[T]](
					w, r, resolvers.SelectSearchResolver, s,
				)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
				w.Header().Set("Content-Type", "application/json")
				_, err = w.Write([]byte(searchResult))
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
			},
		},
	)
	s.SearchResultsCallback = fn
	return s
}

func (s *SelectResolvable[T]) OptionLabelFromValue(fn func(ctx *context.FieldContext[T], value string) string) *SelectResolvable[T] {
	s.OptionLabelFromValueCallback = fn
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
		BaseFormFieldResolvable:      i.BaseFormFieldResolvable.Copy(),
		OptionsArr:                   i.OptionsArr,
		NativeBool:                   i.NativeBool,
		Actionable:                   i.Actionable,
		typeConst:                    i.typeConst,
		SearchResultsCallback:        i.SearchResultsCallback,
		OptionLabelFromValueCallback: i.OptionLabelFromValueCallback,
	}
}
