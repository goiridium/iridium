package table

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IColumnResolvable[M any] interface {
	Resolve(context *context.ColumnContext) column.IColumn
}
