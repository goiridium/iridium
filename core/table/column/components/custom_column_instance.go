package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
)

type CustomColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	CustomColumnCellConcrete
}

func (ccc *CustomColumnInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.CustomColumn, ccc)
}
