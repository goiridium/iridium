package table

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IColumnResolvable[M core.Model] interface {
	GetKey() string
	IsHidden() bool
	Resolve(context *ctxDriver.ColumnContext) column.IColumnConcrete[M]
}
