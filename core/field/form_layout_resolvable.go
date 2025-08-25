package field

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseResolvableFormFieldLayout[M any, Context context.FieldContext[M]] struct {
	BaseResolvableFormField[M, context.FieldContext[M]]
	Fields  []ResolvableFormField[context.FieldContext[M]]
	Columns util.Resolvable[context.FieldContext[M], map[string]int]
}

func (brfl *BaseResolvableFormFieldLayout[M, Context]) GetFields() []ResolvableFormField[context.FieldContext[M]] {
	return brfl.Fields
}

func (brfl *BaseResolvableFormFieldLayout[M, Context]) GetColumns(context *context.FieldContext[M]) map[string]int {
	return brfl.Columns.Get(context)
}

func (brfl *BaseResolvableFormFieldLayout[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) BaseConcreteFormFieldLayout {
	var fields = make([]FormField, 0)
	for _, field := range brfl.Fields {
		fields = append(fields, field.Resolve(context, withValidation))
	}
	return BaseConcreteFormFieldLayout{
		BaseConcreteFormField: brfl.BaseResolvableFormField.Resolve(context, withValidation),
		Fields:                fields,
		Columns:               brfl.Columns.Get(context),
	}
}
