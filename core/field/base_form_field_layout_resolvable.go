package field

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseFormFieldLayoutResolvable[T any] struct {
	BaseFormFieldResolvable[T]
	Fields  []IFormFieldResolvable[T]
	Columns util.Resolvable[*context.FieldContext[T], map[string]int]
}

func NewBaseFormFieldLayoutResolvable[T any](name string) *BaseFormFieldLayoutResolvable[T] {
	return &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable: *NewBaseFormFieldResolvable[T](name),
		Fields:                  make([]IFormFieldResolvable[T], 0),
		Columns:                 util.Resolvable[*context.FieldContext[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
	}
}

func (brfl *BaseFormFieldLayoutResolvable[T]) GetFields() []IFormFieldResolvable[T] {
	return brfl.Fields
}

func (brfl *BaseFormFieldLayoutResolvable[T]) GetColumns(context *context.FieldContext[T]) map[string]int {
	return brfl.Columns.Get(context)
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Resolve(ctx *context.FieldContext[T]) *BaseFormFieldLayoutConcrete {
	return bootstrap.ResolveNamedResolverWithContext[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *context.FieldContext[T]](
		ctx, resolvers.BaseFormFieldLayoutResolver, brfl,
	)
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Copy() *BaseFormFieldLayoutResolvable[T] {
	var fields = make([]IFormFieldResolvable[T], 0)
	for _, field := range brfl.Fields {
		fields = append(fields, field.Copy())
	}

	// Todo - columns may not copy correctly.
	return &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable: brfl.BaseFormFieldResolvable.Copy(),
		Fields:                  fields,
		Columns:                 brfl.Columns,
	}
}
