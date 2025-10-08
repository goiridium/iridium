package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/request"
)

type TableInstance[T any] struct {
	Schema  TableConcrete[T]
	Options request.TableRequest
	Data    driver.ListQueryResult[T]
}

func (it *TableInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableViewBase, it)
}
