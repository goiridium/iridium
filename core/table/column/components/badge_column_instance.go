package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/column"
)

type BadgeColumnInstance[T any] struct {
	column.ColumnInstance[T]
}

func (b *BadgeColumnInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.BadgeColumn, b)
}
