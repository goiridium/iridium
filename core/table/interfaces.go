package table

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/column"
)

type IColumnResolvable[M core.Model] interface {
	GetKey() string
	IsHidden() bool
	ShouldHide(ctx *ctxDriver.Column) bool
	Resolve(context *ctxDriver.Column) column.IColumnConcrete[M]
}
