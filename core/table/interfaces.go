package table

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column"
)

type IColumnResolvable[M core.Model] interface {
	GetKey() string
	IsHidden() bool
	ShouldHide(ctx *ctxdriver.Column) bool
	Resolve(context *ctxdriver.Column) column.IColumnConcrete[M]
}
