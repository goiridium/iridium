package field

import (
	"fmt"
	"github.com/asosick/iridium/core/context"
)

type BaseConcreteFieldLayout struct {
	BaseConcreteField
	Fields  []Field
	Columns map[string]int
}

func (brfl *BaseResolvableFieldLayout[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) BaseConcreteFieldLayout {
	var fields = make([]Field, 0)
	for _, field := range brfl.Fields {
		fmt.Println(field.GetKey())
		fields = append(fields, field.Resolve(context, withValidation))
	}
	return BaseConcreteFieldLayout{
		BaseConcreteField: brfl.BaseResolvableField.Resolve(context, withValidation),
		Fields:            fields,
		Columns:           brfl.Columns.Get(context),
	}
}
