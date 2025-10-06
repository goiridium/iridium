package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/column"
)

type TextColumnConcrete struct {
	column.ColumConcrete
}

func (t *TextColumnConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TextColumn, t)
}
