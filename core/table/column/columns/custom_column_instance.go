package columns

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/viewname"
)

type CustomColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	CustomColumnCellConcrete
}

func (ccc *CustomColumnInstance[T]) Component() templ.Component {
	return instanceView(viewname.CustomColumn, ccc, (*CustomColumnInstance[T]).cell)
}

// cell returns the column's cell, as a custom column's view renders it.
func (ccc *CustomColumnInstance[T]) cell() *CustomCell {
	return &CustomCell{Cell: ccc.Cell(), CustomColumnCellConcrete: ccc.CustomColumnCellConcrete}
}

// CustomCell is a custom column's resolved cell, as its view renders it.
type CustomCell struct {
	column.Cell
	CustomColumnCellConcrete
}
