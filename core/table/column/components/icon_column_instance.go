package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IconColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	IconColumnCellConcrete
}

func (ici *IconColumnInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.IconColumn, &IconCell{Cell: ici.Cell(), IconColumnCellConcrete: ici.IconColumnCellConcrete})
}

// IconCell is an icon column's resolved cell, as its view renders it.
type IconCell struct {
	column.Cell
	IconColumnCellConcrete
}
