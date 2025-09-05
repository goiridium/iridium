package table

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/network/request"
)

type TableInstance struct {
	Schema  TableConcrete
	Options request.TableRequest
	Data    driver.ListQueryResult
}

func (it *TableInstance) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[TableInstance](views.TableViewBase, it))
}
