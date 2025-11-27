package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
)

type CustomColumnInstance[T core.Model] struct {
	column.ColumnInstance[T, any, any]
	CustomColumnCellConcrete
}

func (ccc *CustomColumnInstance[T]) Component() templ.Component {
	if ccc.TemplComponent == nil {
		return templ.NopComponent
	}
	return ccc.TemplComponent
}
