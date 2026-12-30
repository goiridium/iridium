package columns

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/viewname"
)

type IconColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	IconColumnCellConcrete
}

func (ici *IconColumnInstance[T]) Component() templ.Component {
	return instanceView(viewname.IconColumn, ici, (*IconColumnInstance[T]).cell)
}

// cell returns the column's cell, as an icon column's view renders it.
func (ici *IconColumnInstance[T]) cell() *IconCell {
	return &IconCell{Cell: ici.Cell(), IconColumnCellConcrete: ici.IconColumnCellConcrete}
}

// IconCell is an icon column's resolved cell, as its view renders it.
type IconCell struct {
	column.Cell
	IconColumnCellConcrete
}
