package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
)

type ImageColumnInstance[T core.Model, SearchQuery any, SortQuery any] struct {
	column.ColumnInstance[T, SearchQuery, SortQuery]
	ImageColumnCellConcrete
}

func (i *ImageColumnInstance[T, SearchQuery, SortQuery]) GetImagePath() string {
	if i.PathStr == "" {
		return i.ValueStr
	}
	return i.PathStr
}

func (i *ImageColumnInstance[T, SearchQuery, SortQuery]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.ImageColumn, i)
}
