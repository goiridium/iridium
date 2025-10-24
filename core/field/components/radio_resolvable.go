package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type RadioResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	OptionsArr       util.Resolvable[*context.FieldContext[T], collections.IOrderedMap[string, string]]
	OptionAttributes util.Resolvable[*context.FieldContext[T], map[string]templ.Attributes]
	DescriptionsArr  util.Resolvable[*context.FieldContext[T], map[string]string]
	GroupedBool      util.Resolvable[*context.FieldContext[T], bool]
}

func NewRadioResolvable[T any](name string) *RadioResolvable[T] {
	return &RadioResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
		OptionsArr:              util.Resolvable[*context.FieldContext[T], collections.IOrderedMap[string, string]]{StaticValue: collections.NewOrderedMap[string, string]()},
		OptionAttributes:        util.Resolvable[*context.FieldContext[T], map[string]templ.Attributes]{},
	}
}

// Setters
func (r *RadioResolvable[T]) Grouped() *RadioResolvable[T] {
	r.GroupedBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true}
	return r
}

func (r *RadioResolvable[T]) GroupedFn(fn func(ctx *context.FieldContext[T]) bool) *RadioResolvable[T] {
	util.SetFieldValue(&r.GroupedBool, fn)
	return r
}

func (r *RadioResolvable[T]) Descriptions(descriptions map[string]string) *RadioResolvable[T] {
	util.SetFieldValue(&r.DescriptionsArr, descriptions)
	return r
}

func (r *RadioResolvable[T]) DescriptionsFn(fn func(ctx *context.FieldContext[T]) map[string]string) *RadioResolvable[T] {
	util.SetFieldValue(&r.OptionAttributes, fn)
	return r
}

func (r *RadioResolvable[T]) Options(options collections.IOrderedMap[string, string]) *RadioResolvable[T] {
	util.SetFieldValue(&r.OptionsArr, options)
	return r
}

func (r *RadioResolvable[T]) OptionsFn(fn func(ctx *context.FieldContext[T]) collections.IOrderedMap[string, string]) *RadioResolvable[T] {
	util.SetFieldValue(&r.OptionsArr, fn)
	return r
}

func (r *RadioResolvable[T]) OptionsRandom(options map[string]string) *RadioResolvable[T] {
	util.SetFieldValue(&r.OptionsArr, collections.NewRandomOrderedMap(options))
	return r
}

func (r *RadioResolvable[T]) OptionsRandomFn(fn func(ctx *context.FieldContext[T]) map[string]string) *RadioResolvable[T] {
	util.SetFieldValue(
		&r.OptionsArr, func(ctx *context.FieldContext[T]) collections.IOrderedMap[string, string] {
			return collections.NewRandomOrderedMap(fn(ctx))
		},
	)
	return r
}

func (r *RadioResolvable[T]) Live() *RadioResolvable[T] {
	r.LiveBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true}
	return r
}

func (r *RadioResolvable[T]) LiveFn(fn func(ctx *context.FieldContext[T]) bool) *RadioResolvable[T] {
	util.SetFieldValue(&r.LiveBool, fn)
	return r
}

func (r *RadioResolvable[T]) Debounce(debounce string) *RadioResolvable[T] {
	util.SetFieldValue(&r.DebounceStr, debounce)
	return r
}

func (r *RadioResolvable[T]) DebounceFn(fn func(ctx *context.FieldContext[T]) string) *RadioResolvable[T] {
	util.SetFieldValue(&r.DebounceStr, fn)
	return r
}

func (i *RadioResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *RadioResolvable[T] {
	i.ValidationRulesFn = fns
	return i
}

func (rg *RadioResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// State hooks

func (r *RadioResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *RadioResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

func (r *RadioResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateHydratedFn
}

func (r *RadioResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateUpdatedFn
}

func (r *RadioResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	var options util.Resolvable[*context.FieldContext[T], collections.IOrderedMap[string, string]]
	var descriptions util.Resolvable[*context.FieldContext[T], map[string]string]
	if r.OptionsArr.IsStatic {
		options = util.Resolvable[*context.FieldContext[T], collections.IOrderedMap[string, string]]{StaticValue: r.OptionsArr.StaticValue.DeepCopy(), IsStatic: true}
	} else {
		options = r.OptionsArr
	}
	if r.DescriptionsArr.IsStatic {
		// TODO - write map copy method
		descriptions = util.Resolvable[*context.FieldContext[T], map[string]string]{StaticValue: r.DescriptionsArr.StaticValue, IsStatic: true}
	} else {
		descriptions = r.DescriptionsArr
	}
	return &RadioResolvable[T]{
		BaseFormFieldResolvable: r.BaseFormFieldResolvable.Copy(),
		OptionsArr:              options,
		OptionAttributes:        r.OptionAttributes,
		DescriptionsArr:         descriptions,
		GroupedBool:             r.GroupedBool,
	}
}

func (r *RadioResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*RadioResolvable[T], *RadioConcrete, *context.FieldContext[T]](
		ctx, resolvers.RadioResolver, r,
	)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go

func (r *RangeResolvable[T]) Live() *RangeResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

func (r *RangeResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *RangeResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

func (r *RangeResolvable[T]) Debounce(debounce string) *RangeResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceStr, debounce)
	return r
}

func (r *RangeResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) string) *RangeResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceStr, debounce)
	return r
}

func (r *RangeResolvable[T]) Required() *RangeResolvable[T] {
	r.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	r.ValidationRulesFn = append(r.ValidationRulesFn, rules.Required[T]())
	return r
}

func (r *RangeResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *RangeResolvable[T] {
	r.ValidationRulesFn = fns
	return r
}

func (r *RangeResolvable[T]) Label(label string) *RangeResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

func (r *RangeResolvable[T]) LabelFn(label func(ctx *context.FieldContext[T]) string) *RangeResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

func (r *RangeResolvable[T]) DefaultValue(value string) *RangeResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

func (r *RangeResolvable[T]) DefaultValueFn(value func(ctx *context.FieldContext[T]) string) *RangeResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

func (r *RangeResolvable[T]) Disabled() *RangeResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

func (r *RangeResolvable[T]) DisabledFn(value func(ctx *context.FieldContext[T]) bool) *RangeResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

func (r *RangeResolvable[T]) ColumnSpanFixed(spans int) *RangeResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

func (i *RangeResolvable[T]) ColumnSpanFixedFn(spans func(ctx *context.FieldContext[T]) int) *RangeResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *context.FieldContext[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

func (r *RangeResolvable[T]) ColumnSpan(spans map[string]int) *RangeResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

func (r *RangeResolvable[T]) ColumnSpanFn(spans func(ctx *context.FieldContext[T]) map[string]int) *RangeResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

func (r *RangeResolvable[T]) ColumnSpanFull() *RangeResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

func (r *RangeResolvable[T]) Attributes(attributes map[string]any) *RangeResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

func (r *RangeResolvable[T]) AttributesFn(attributes func(ctx *context.FieldContext[T]) map[string]any) *RangeResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

func (r *RangeResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *RangeResolvable[T] {
	r.AfterStateHydratedFn = fn
	return r
}

func (r *RangeResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateHydratedFn
}

func (r *RangeResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *RangeResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

func (r *RangeResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateUpdatedFn
}

func (ir *RangeResolvable[T]) Inline() *RangeResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

func (ir *RangeResolvable[T]) InlineFn(value func(ctx *context.FieldContext[T]) bool) *RangeResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

func (ir *RangeResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// END GENERATED METHODS
