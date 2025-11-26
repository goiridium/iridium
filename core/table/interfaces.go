package table

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IColumnResolvable[M core.Model] interface {
	GetKey() string
	IsHidden() bool
	Resolve(context *context.ColumnContext) column.IColumnConcrete[M]
}
