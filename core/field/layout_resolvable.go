package field

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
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
