package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
)

type TextColumnInstance[T core.Model, SearchQuery any, SortQuery any] struct {
	column.ColumnInstance[T, SearchQuery, SortQuery]
	TextColumnCellConcrete
}

func (t *TextColumnInstance[T, SearchQuery, SortQuery]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TextColumn, t)
}
