package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type SwitchResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	CheckBoxBool util.Resolvable[*context.FieldContext[T], bool]
}

func NewSwitchResolvable[T any](name string) *SwitchResolvable[T] {
	return &SwitchResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
	}
}

// Local Setters
func (i *SwitchResolvable[T]) CheckBox() *SwitchResolvable[T] {
	util.SetFieldValue(&i.CheckBoxBool, true)
	return i
}

func (i *SwitchResolvable[T]) CheckBoxFn(fn func(fieldContext *context.FieldContext[T]) bool) *SwitchResolvable[T] {
	util.SetFieldValue(&i.CheckBoxBool, fn)
	return i
}

// Inherited Setters
func (i *SwitchResolvable[T]) Label(label string) *SwitchResolvable[T] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *SwitchResolvable[T]) LabelFn(label func(ctx *context.FieldContext[T]) string) *SwitchResolvable[T] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *SwitchResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *SwitchResolvable[T] {
	i.ValidationRulesFn = fns
	return i
}

func (i *SwitchResolvable[T]) Live() *SwitchResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, true)
	return i
}

func (i *SwitchResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *SwitchResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, value)
	return i
}

func (i *SwitchResolvable[T]) Debounce(debounce any) *SwitchResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *SwitchResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) string) *SwitchResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *SwitchResolvable[T]) Required() *SwitchResolvable[T] {
	i.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	i.ValidationRulesFn = append(i.ValidationRulesFn, rules.Required[T]())
	return i
}

func (rg *SwitchResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Form hooks
func (i *SwitchResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *SwitchResolvable[T] {
	i.AfterStateHydratedFn = fn
	return i
}

func (i *SwitchResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *SwitchResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *SwitchResolvable[T] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *SwitchResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateUpdatedFn
}

// Copy
func (i *SwitchResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*SwitchResolvable[T], *SwitchConcrete, *context.FieldContext[T]](
		ctx, resolvers.SwitchResolver, i,
	)
}

func (i *SwitchResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &SwitchResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
	}
}
