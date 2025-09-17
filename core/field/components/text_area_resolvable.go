package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type TextAreaResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	PlaceholderStr util.Resolvable[*context.FieldContext[T], string]
	ResizeableBool util.Resolvable[*context.FieldContext[T], bool]
}

func NewTextAreaResolvable[T any](name string) *TextAreaResolvable[T] {
	return &TextAreaResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
	}
}

// Local Setters
func (i *TextAreaResolvable[T]) Placeholder(placeholder string) *TextAreaResolvable[T] {
	util.SetFieldValue(&i.PlaceholderStr, placeholder)
	return i
}

func (i *TextAreaResolvable[T]) PlaceholderFn(fn func(fieldContext *context.FieldContext[T]) string) *TextAreaResolvable[T] {
	util.SetFieldValue(&i.PlaceholderStr, fn)
	return i
}

func (i *TextAreaResolvable[T]) Resizeable() *TextAreaResolvable[T] {
	util.SetFieldValue(&i.PlaceholderStr, true)
	return i
}

func (i *TextAreaResolvable[T]) ResizeableFn(fn func(fieldContext *context.FieldContext[T]) bool) *TextAreaResolvable[T] {
	util.SetFieldValue(&i.PlaceholderStr, fn)
	return i
}

// Inherited Setters
func (i *TextAreaResolvable[T]) Rules(fns ...rules.ValidationCallback[*context.FieldContext[T]]) *TextAreaResolvable[T] {
	i.ValidationRulesFn = fns
	return i
}

func (i *TextAreaResolvable[T]) Live() *TextAreaResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, true)
	return i
}

func (i *TextAreaResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *TextAreaResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, value)
	return i
}

func (i *TextAreaResolvable[T]) Debounce(debounce any) *TextAreaResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *TextAreaResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) string) *TextAreaResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *TextAreaResolvable[T]) Required() *TextAreaResolvable[T] {
	i.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	i.ValidationRulesFn = append(i.ValidationRulesFn, rules.Required[*context.FieldContext[T]]())
	return i
}

// Form hooks
func (i *TextAreaResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *TextAreaResolvable[T] {
	i.AfterStateHydratedFn = fn
	return i
}

func (i *TextAreaResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *TextAreaResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *TextAreaResolvable[T] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *TextAreaResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateUpdatedFn
}

// Copy
func (i *TextAreaResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*TextAreaResolvable[T], *TextAreaConcrete, *context.FieldContext[T]](
		ctx, resolvers.TextAreaResolver, i,
	)
}

func (i *TextAreaResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &TextAreaResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		PlaceholderStr:          i.PlaceholderStr,
		ResizeableBool:          i.ResizeableBool,
	}
}
