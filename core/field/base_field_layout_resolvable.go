package field

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type BaseFieldLayoutResolvable[T core.Model] struct {
	*BaseFieldResolvable[T]
	Fields  []IFieldResolvable[T]
	Columns util.Resolvable[*context.FieldContext[T], map[string]int]
}

func (brfl *BaseFieldLayoutResolvable[T]) GetFields() []IFieldResolvable[T] {
	return brfl.Fields
}

func (brfl *BaseFieldLayoutResolvable[T]) GetColumns(context *context.FieldContext[T]) map[string]int {
	return brfl.Columns.Get(context)
}
