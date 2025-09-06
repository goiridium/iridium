package components

//
// import (
// 	"github.com/a-h/templ"
//
// 	"github.com/asosick/iridium/core/collections"
// 	"github.com/asosick/iridium/core/context"
// 	"github.com/asosick/iridium/core/field"
// 	"github.com/asosick/iridium/core/util"
// )
//
// type RadioResolvable[M any, Context context.FieldContext[M]] struct {
// 	field.BaseFormFieldResolvable[M, context.FieldContext[M]]
// 	Options          util.Resolvable[context.FieldContext[M], collections.OrderedMap[string, string]]
// 	OptionAttributes util.Resolvable[context.FieldContext[M], map[string]templ.Attributes]
// }
//
// func (r *RadioResolvable[M, Context]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *RadioResolvable[M, Context] {
// 	r.AfterStateUpdatedFn = fn
// 	return r
// }
//
// func (r *RadioResolvable[M, Context]) Live() *RadioResolvable[M, Context] {
// 	r.LiveBool = util.Resolvable[context.FieldContext[M], bool]{StaticValue: true}
// 	return r
// }
//
// func (r *RadioResolvable[M, Context]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
// 	return r.AfterStateHydratedFn
// }
//
// func (r *RadioResolvable[M, Context]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
// 	return r.AfterStateUpdatedFn
// }
//
// func (r *RadioResolvable[M, Context]) Copy() field.IFormFieldResolvable[context.FieldContext[M]] {
// 	return &RadioResolvable[M, context.FieldContext[M]]{
// 		BaseFormFieldResolvable: r.BaseFormFieldResolvable.Copy(),
// 		Options:                 r.Options,
// 		OptionAttributes:        r.OptionAttributes,
// 	}
// }
//
// func NewRadioResolvable[M any](name string) *RadioResolvable[M, context.FieldContext[M]] {
// 	return &RadioResolvable[M, context.FieldContext[M]]{
// 		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[M, context.FieldContext[M]](name),
// 		Options:                 util.Resolvable[context.FieldContext[M], collections.OrderedMap[string, string]]{StaticValue: collections.OrderedMap[string, string]{}},
// 		OptionAttributes:        util.Resolvable[context.FieldContext[M], map[string]templ.Attributes]{},
// 	}
// }
//
// func (r *RadioResolvable[M, Context]) Resolve(ctx *context.FieldContext[M]) field.IFormField {
// 	return &RadioConcrete{
// 		BaseFormFieldConcrete: r.BaseFormFieldResolvable.Resolve(ctx),
// 		Options:               r.Options.Get(ctx),
// 		OptionAttributes:      r.OptionAttributes.Get(ctx),
// 	}
// }
//
// func (r *RadioResolvable[M, Context]) SetOptions(options collections.OrderedMap[string, string]) *RadioResolvable[M, Context] {
// 	r.Options = util.Resolvable[context.FieldContext[M], collections.OrderedMap[string, string]]{StaticValue: options}
// 	return r
// }
//
// func (r *RadioResolvable[M, Context]) Debounce(debounce string) *RadioResolvable[M, Context] {
// 	r.DebounceStr = util.Resolvable[context.FieldContext[M], string]{StaticValue: debounce}
// 	return r
// }
