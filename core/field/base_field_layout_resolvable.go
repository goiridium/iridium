package field

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseFieldLayoutResolvable[Context context.CustomContext] struct {
	BaseFieldResolvable[Context]
	Fields  []IFieldResolvable[Context]
	Columns util.Resolvable[Context, map[string]int]
}

func (brfl *BaseFieldLayoutResolvable[Context]) GetFields() []IFieldResolvable[Context] {
	return brfl.Fields
}

func (brfl *BaseFieldLayoutResolvable[Context]) GetColumns(context Context) map[string]int {
	return brfl.Columns.Get(context)
}
