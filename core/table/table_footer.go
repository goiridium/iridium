package table

import (
	"strconv"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/table/config"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/request"
)

type TableFooterConcrete struct {
	LeftText  string // Generally just the count of records
	Paginator PaginationConcrete
	ViewHooks map[TableViewHook][]templ.Component
}

func NewTableFooterConcrete[T core.Model](request *request.TableRequest, data *driver.ListQueryResult[T], perPageOptions []uint, paginationStyle config.PaginationStyle) *TableFooterConcrete {
	return &TableFooterConcrete{
		LeftText:  strconv.FormatInt(data.Count, 10),
		Paginator: *NewPaginationInfo(int64(request.Page), data.Count, int64(request.PerPage), perPageOptions, paginationStyle),
	}
}

func (tf *TableFooterConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableFooter, tf)
}
