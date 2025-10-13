package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/request"
)

type TableInstance[T any] struct {
	Schema       TableConcrete[T]
	TableRequest request.TableRequest
	RowInstances []TableRowInstance[T]
	// BulkActions []action.IActionConcrete
	// Pinned Filters
	//
	QueryResults driver.ListQueryResult[T]
}

func (it *TableInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableViewBase, it)
}
