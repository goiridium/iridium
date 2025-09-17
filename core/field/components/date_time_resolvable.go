package components

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type DateTimeResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
}

func NewDateTimeResolvable[T any](name string) *DateTimeResolvable[T] {
	return &DateTimeResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
	}
}

// Local Setters

// Inherited Setters
func (i *DateTimeResolvable[T]) Rules(fns ...rules.ValidationCallback[*context.FieldContext[T]]) *DateTimeResolvable[T] {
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
	i.ValidationRulesFn = append(i.ValidationRulesFn, rules.Required[*context.FieldContext[T]]())
	return i
}
