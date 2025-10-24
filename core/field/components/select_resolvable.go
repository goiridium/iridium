package components

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/rules"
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

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go

func (r *SelectResolvable[T]) Live() *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

func (r *SelectResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

func (r *SelectResolvable[T]) Debounce(debounce string) *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceStr, debounce)
	return r
}

func (r *SelectResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceStr, debounce)
	return r
}

func (r *SelectResolvable[T]) Required() *SelectResolvable[T] {
	r.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	r.ValidationRulesFn = append(r.ValidationRulesFn, rules.Required[T]())
	return r
}

func (r *SelectResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *SelectResolvable[T] {
	r.ValidationRulesFn = fns
	return r
}

func (r *SelectResolvable[T]) Label(label string) *SelectResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

func (r *SelectResolvable[T]) LabelFn(label func(ctx *context.FieldContext[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

func (r *SelectResolvable[T]) DefaultValue(value string) *SelectResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

func (r *SelectResolvable[T]) DefaultValueFn(value func(ctx *context.FieldContext[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

func (r *SelectResolvable[T]) Disabled() *SelectResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

func (r *SelectResolvable[T]) DisabledFn(value func(ctx *context.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

func (r *SelectResolvable[T]) ColumnSpanFixed(spans int) *SelectResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

func (i *SelectResolvable[T]) ColumnSpanFixedFn(spans func(ctx *context.FieldContext[T]) int) *SelectResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *context.FieldContext[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

func (r *SelectResolvable[T]) ColumnSpan(spans map[string]int) *SelectResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

func (r *SelectResolvable[T]) ColumnSpanFn(spans func(ctx *context.FieldContext[T]) map[string]int) *SelectResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

func (r *SelectResolvable[T]) ColumnSpanFull() *SelectResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

func (r *SelectResolvable[T]) Attributes(attributes map[string]any) *SelectResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

func (r *SelectResolvable[T]) AttributesFn(attributes func(ctx *context.FieldContext[T]) map[string]any) *SelectResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

func (r *SelectResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *SelectResolvable[T] {
	r.AfterStateHydratedFn = fn
	return r
}

func (r *SelectResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateHydratedFn
}

func (r *SelectResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *SelectResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

func (r *SelectResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateUpdatedFn
}

func (ir *SelectResolvable[T]) Inline() *SelectResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

func (ir *SelectResolvable[T]) InlineFn(value func(ctx *context.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

func (ir *SelectResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// END GENERATED METHODS
