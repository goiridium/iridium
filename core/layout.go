package core

import (
	"iridium/core/context"
	"iridium/core/util"
)

type BaseResolvableFieldLayout[Context context.FormContext] struct {
	BaseResolvableField[context.FormContext]
	Fields  []ResolvableField[context.FormContext]
	Columns util.Resolvable[context.FormContext, map[string]int]
}

func (brfl *BaseResolvableFieldLayout[Context]) GetFields() []ResolvableField[context.FormContext] {
	return brfl.Fields
}

func (brfl *BaseResolvableFieldLayout[Context]) GetColumns(context *context.FormContext) map[string]int {
	return brfl.Columns.Get(context)
}

type BaseFieldLayout struct {
	BaseField
	Fields  []Field
	Columns map[string]int
}

func (brfl *BaseResolvableFieldLayout[Context]) Resolve(context *context.FormContext) BaseFieldLayout {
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
