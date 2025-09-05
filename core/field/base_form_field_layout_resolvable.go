package field

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseFormFieldLayoutResolvable[M any, Context context.FieldContext[M]] struct {
	BaseFormFieldResolvable[M, context.FieldContext[M]]
	Fields  []IFormFieldResolvable[context.FieldContext[M]]
	Columns util.Resolvable[context.FieldContext[M], map[string]int]
}

func NewBaseFormFieldLayoutResolvable[M any, Context context.FieldContext[M]](name string) *BaseFormFieldLayoutResolvable[M, Context] {
	return &BaseFormFieldLayoutResolvable[M, Context]{
		BaseFormFieldResolvable: *NewBaseFormFieldResolvable[M, context.FieldContext[M]](name),
		Fields:                  make([]IFormFieldResolvable[context.FieldContext[M]], 0),
		Columns:                 util.Resolvable[context.FieldContext[M], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
	}
}

func (brfl *BaseFormFieldLayoutResolvable[M, Context]) GetFields() []IFormFieldResolvable[context.FieldContext[M]] {
	return brfl.Fields
}

func (brfl *BaseFormFieldLayoutResolvable[M, Context]) GetColumns(context *context.FieldContext[M]) map[string]int {
	return brfl.Columns.Get(context)
}

func (brfl *BaseFormFieldLayoutResolvable[M, Context]) Resolve(context *context.FieldContext[M]) BaseFormFieldLayoutConcrete {
	var fields = make([]IFormField, 0)
	for _, field := range brfl.Fields {
		cpy := field.Copy()
		cpy.ISetPrefixKey(brfl.Name)

		ff := cpy.Resolve(context)
		fields = append(fields, ff)
	}
	return BaseFormFieldLayoutConcrete{
		BaseFormFieldConcrete: brfl.BaseFormFieldResolvable.Resolve(context),
		Fields:                fields,
		Columns:               brfl.Columns.Get(context),
	}
}

func (brfl *BaseFormFieldLayoutResolvable[M, field]) Copy() *BaseFormFieldLayoutResolvable[M, context.FieldContext[M]] {
	var fields = make([]IFormFieldResolvable[context.FieldContext[M]], 0)
	for _, field := range brfl.Fields {
		fields = append(fields, field.Copy())
	}

	// Todo - columns may not copy correctly.
	return &BaseFormFieldLayoutResolvable[M, context.FieldContext[M]]{
		BaseFormFieldResolvable: brfl.BaseFormFieldResolvable.Copy(),
		Fields:                  fields,
		Columns:                 brfl.Columns,
	}
}
