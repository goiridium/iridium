package field

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseFieldLayoutResolvable[M any, Context context.FieldContext[M]] struct {
	BaseFieldResolvable[M, context.FieldContext[M]]
	Fields  []IFieldResolvable[context.FieldContext[M]]
	Columns util.Resolvable[context.FieldContext[M], map[string]int]
}

func (brfl *BaseFieldLayoutResolvable[M, Context]) GetFields() []IFieldResolvable[context.FieldContext[M]] {
	return brfl.Fields
}

func (brfl *BaseFieldLayoutResolvable[M, Context]) GetColumns(context *context.FieldContext[M]) map[string]int {
	return brfl.Columns.Get(context)
}
