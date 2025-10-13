package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/network/request"
)

type TableRow[T any] struct {
	Model   T
	Columns []column.IColumnInstance[T]
	Actions []action.RowActionInstance[T]
}

type TableInstance[T any] struct {
	Schema       TableConcrete[T]
	Options      request.TableRequest
	RowInstances []TableRow[T]
}

func (it *TableInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableViewBase, it)
}
