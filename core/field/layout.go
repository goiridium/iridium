package field

import (
	"iridium/core/context"
	"iridium/core/util"
)

type BaseResolvableFieldLayout[M any, Context context.FieldContext[M]] struct {
	BaseResolvableField[M, context.FieldContext[M]]
	Fields  []ResolvableField[context.FieldContext[M]]
	Columns util.Resolvable[context.FieldContext[M], map[string]int]
}

func (brfl *BaseResolvableFieldLayout[M, Context]) GetFields() []ResolvableField[context.FieldContext[M]] {
	return brfl.Fields
}

func (brfl *BaseResolvableFieldLayout[M, Context]) GetColumns(context *context.FieldContext[M]) map[string]int {
	return brfl.Columns.Get(context)
}

type BaseFieldLayout struct {
	BaseField
	Fields  []Field
	Columns map[string]int
}

func (brfl *BaseResolvableFieldLayout[M, Context]) Resolve(context *context.FieldContext[M]) BaseFieldLayout {
	var fields = make([]Field, 0)
	for _, field := range brfl.Fields {
		fields = append(fields, field.Resolve(context))
	}
	return BaseFieldLayout{
		BaseField: brfl.BaseResolvableField.Resolve(context),
		Fields:    fields,
		Columns:   brfl.Columns.Get(context),
	}
}
