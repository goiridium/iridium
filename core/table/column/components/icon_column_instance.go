package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IconColumnInstance[T core.Model] struct {
	column.ColumnInstance[T, any, any]
	IconColumnCellConcrete
}

func (ici *IconColumnInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.IconColumn, ici)
}
