package table

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IColumnResolvable[M core.Model] interface {
	GetKey() string
	IsHidden() bool
	ShouldHide(ctx *ctxDriver.Column) bool
	Resolve(context *ctxDriver.Column) column.IColumnConcrete[M]
}
