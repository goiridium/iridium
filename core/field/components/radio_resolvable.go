package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type ResolvableRadio[M any, Context context.FieldContext[M]] struct {
	field.BaseResolvableFormField[M, context.FieldContext[M]]
	Options          util.Resolvable[context.FieldContext[M], collections.OrderedMap[string, string]]
	OptionAttributes util.Resolvable[context.FieldContext[M], map[string]templ.Attributes]
}

func (r *ResolvableRadio[M, Context]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableRadio[M, Context] {
	r.AfterStateUpdatedFn = fn
	return r
}

func (r *ResolvableRadio[M, Context]) Live() *ResolvableRadio[M, Context] {
	r.LiveBool = util.Resolvable[context.FieldContext[M], bool]{StaticValue: true}
	return r
}

func (r *ResolvableRadio[M, Context]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return r.AfterStateHydratedFn
}

func (r *ResolvableRadio[M, Context]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return r.AfterStateUpdatedFn
}

func (r *ResolvableRadio[M, Context]) Copy() field.ResolvableFormField[context.FieldContext[M]] {
	return &ResolvableRadio[M, context.FieldContext[M]]{
		BaseResolvableFormField: r.BaseResolvableFormField.Copy(),
		Options:                 r.Options,
		OptionAttributes:        r.OptionAttributes,
	}
}

func (r *ResolvableRadio[M, Context]) Validate(context *Context) (bool, []string, string) {
	// TODO implement me
	panic("implement me")
}

func (r *ResolvableRadio[M, Context]) ISetPrefixKey(prefix string) {
	r.Name = prefix + "+" + r.Name
}

func NewResolvableRadio[M any](name string) *ResolvableRadio[M, context.FieldContext[M]] {
	return &ResolvableRadio[M, context.FieldContext[M]]{
		BaseResolvableFormField: *field.NewBaseResolvableFormField[M, context.FieldContext[M]](name),
		Options:                 util.Resolvable[context.FieldContext[M], collections.OrderedMap[string, string]]{StaticValue: collections.OrderedMap[string, string]{}},
		OptionAttributes:        util.Resolvable[context.FieldContext[M], map[string]templ.Attributes]{},
	}
}

func (r *ResolvableRadio[M, Context]) Resolve(ctx *context.FieldContext[M]) field.FormField {
	return &ConcreteRadio{
		BaseConcreteFormField: r.BaseResolvableFormField.Resolve(ctx),
		Options:               r.Options.Get(ctx),
		OptionAttributes:      r.OptionAttributes.Get(ctx),
	}
}

func (r *ResolvableRadio[M, Context]) SetOptions(options collections.OrderedMap[string, string]) *ResolvableRadio[M, Context] {
	r.Options = util.Resolvable[context.FieldContext[M], collections.OrderedMap[string, string]]{StaticValue: options}
	return r
}

func (r *ResolvableRadio[M, Context]) Debounce(debounce string) *ResolvableRadio[M, Context] {
	r.DebounceStr = util.Resolvable[context.FieldContext[M], string]{StaticValue: debounce}
	return r
}
