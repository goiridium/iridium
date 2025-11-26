package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
)

type ImageColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	ImageColumnCellConcrete
}

func (i *ImageColumnInstance[T]) GetImagePath() string {
	if i.PathStr == "" {
		return i.ValueStr
	}
	return i.PathStr
}

func (i *ImageColumnInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.ImageColumn, i)
}
