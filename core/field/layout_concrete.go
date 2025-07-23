package field

import "iridium/core/context"

type BaseConcreteFieldLayout struct {
	BaseConcreteField
	Fields  []Field
	Columns map[string]int
}

func (brfl *BaseResolvableFieldLayout[M, Context]) Resolve(context *context.FieldContext[M]) BaseConcreteFieldLayout {
	var fields = make([]Field, 0)
	for _, field := range brfl.Fields {
		fields = append(fields, field.Resolve(context))
	}
	return BaseConcreteFieldLayout{
		BaseConcreteField: brfl.BaseResolvableField.Resolve(context),
		Fields:            fields,
		Columns:           brfl.Columns.Get(context),
	}
}
