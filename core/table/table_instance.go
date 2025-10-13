package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type TableInstance[T any] struct {
	TableContainerInstance[T]
}

func (it *TableInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableViewBase, it)
}
