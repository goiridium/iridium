package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type DateTimeResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	ModeConst       util.Resolvable[*context.FieldContext[T], config.FlatpickrMode]
	CustomConfigMap util.Resolvable[*context.FieldContext[T], map[string]any]
}

func NewDateTimeResolvable[T any](name string) *DateTimeResolvable[T] {
	dtr := &DateTimeResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
		ModeConst:               util.Resolvable[*context.FieldContext[T], config.FlatpickrMode]{IsStatic: true, StaticValue: config.ModeSingle},
		CustomConfigMap:         util.Resolvable[*context.FieldContext[T], map[string]any]{IsStatic: true, StaticValue: make(map[string]any)},
	}
	return dtr
}

// Local Setters
func (i *DateTimeResolvable[T]) Single() *DateTimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, config.ModeSingle)
	return i
}

func (i *DateTimeResolvable[T]) Multiple() *DateTimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, config.ModeMultiple)
	return i
}

func (i *DateTimeResolvable[T]) Range() *DateTimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, config.ModeRange)
	return i
}

func (i *DateTimeResolvable[T]) DateTime() *DateTimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, config.ModeDateTime)
	return i
}

func (i *DateTimeResolvable[T]) Mode(mode config.FlatpickrMode) *DateTimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, mode)
	return i
}

func (i *DateTimeResolvable[T]) ModeFn(fn func(fieldContext *context.FieldContext[T]) config.FlatpickrMode) *DateTimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, fn)
	return i
}

func (i *DateTimeResolvable[T]) CustomConfig(config map[string]any) *DateTimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, config)
	return i
}

func (i *DateTimeResolvable[T]) CustomConfigFn(fn func(fieldContext *context.FieldContext[T]) map[string]any) *DateTimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, fn)
	return i
}

// Inherited Setters
func (i *DateTimeResolvable[T]) Label(label string) *DateTimeResolvable[T] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *DateTimeResolvable[T]) LabelFn(label func(ctx *context.FieldContext[T]) string) *DateTimeResolvable[T] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *DateTimeResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *DateTimeResolvable[T] {
	i.ValidationRulesFn = fns
	return i
}

func (i *DateTimeResolvable[T]) Live() *DateTimeResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, true)
	return i
}

func (i *DateTimeResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *DateTimeResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, value)
	return i
}

func (i *DateTimeResolvable[T]) Debounce(debounce any) *DateTimeResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *DateTimeResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) string) *DateTimeResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *DateTimeResolvable[T]) Required() *DateTimeResolvable[T] {
	i.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	i.ValidationRulesFn = append(i.ValidationRulesFn, rules.Required[T]())
	return i
}

// Form hooks
func (i *DateTimeResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *DateTimeResolvable[T] {
	i.AfterStateHydratedFn = fn
	return i

}

func (i *DateTimeResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *DateTimeResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *DateTimeResolvable[T] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *DateTimeResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateUpdatedFn
}

func (rg *DateTimeResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Other
func (i *DateTimeResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*DateTimeResolvable[T], *DateTimeConcrete, *context.FieldContext[T]](
		ctx, resolvers.DateSelectorResolver, i,
	)
}

func (i *DateTimeResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &DateTimeResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		ModeConst:               i.ModeConst,
		CustomConfigMap:         i.CustomConfigMap,
	}
}
