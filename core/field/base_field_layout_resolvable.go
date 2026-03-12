package field

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/tools"
)

type BaseFieldLayoutResolvable[T core.Model] struct {
	*BaseFieldResolvable[T]
	Fields  []IFieldResolvable[T]
	Columns tools.Resolvable[*ctxForm.Field[T], map[string]int]
}

func (brfl *BaseFieldLayoutResolvable[T]) GetFields() []IFieldResolvable[T] {
	return brfl.Fields
}

func (brfl *BaseFieldLayoutResolvable[T]) GetColumns(context *ctxForm.Field[T]) map[string]int {
	return brfl.Columns.Get(context)
}
