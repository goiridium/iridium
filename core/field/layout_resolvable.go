package field

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseResolvableFieldLayout[M any, Context context.FieldContext[M], ValType any] struct {
	BaseResolvableField[M, context.FieldContext[M], ValType]
	Fields  []ResolvableField[context.FieldContext[M]]
	Columns util.Resolvable[context.FieldContext[M], map[string]int]
}

func (brfl *BaseResolvableFieldLayout[M, Context, ValType]) GetFields() []ResolvableField[context.FieldContext[M]] {
	return brfl.Fields
}

func (brfl *BaseResolvableFieldLayout[M, Context, ValType]) GetColumns(context *context.FieldContext[M]) map[string]int {
	return brfl.Columns.Get(context)
}
