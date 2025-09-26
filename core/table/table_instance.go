package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/request"
)

type TableInstance struct {
	Schema  TableConcrete
	Options request.TableRequest
	Data    driver.ListQueryResult
}

func (it *TableInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableViewBase, it)
}
