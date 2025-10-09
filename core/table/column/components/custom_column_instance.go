package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/core/table/column"
)

type CustomColumnInstance[T any] struct {
	column.ColumnInstance[T]
	CustomColumnCellConcrete
}

func (ccc *CustomColumnInstance[T]) Component() templ.Component {
	if ccc.TemplComponent == nil {
		return templ.NopComponent
	}
	return ccc.TemplComponent
}
