package core

import "iridium/core/util"

type BaseResolvableFieldLayout[Context any] struct {
	BaseResolvableField[Context]
	Fields  []ResolvableField[Context]
	Columns util.Resolvable[Context, map[string]int]
}

func (brfl *BaseResolvableFieldLayout[Context]) GetFields() []ResolvableField[Context] {
	return brfl.Fields
}

func (brfl *BaseResolvableFieldLayout[Context]) GetColumns(context *Context) map[string]int {
	return brfl.Columns.Get(context)
}

type BaseFieldLayout struct {
	BaseField
	Fields  []Field
	Columns map[string]int
}

func (brfl *BaseResolvableFieldLayout[Context]) Resolve(context *Context) BaseFieldLayout {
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
