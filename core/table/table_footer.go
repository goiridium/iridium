package table

import (
	"strconv"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/table/config"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/network/request"
)

type TableFooterConcrete struct {
	LeftText  string // Generally just the count of records
	Paginator PaginationConcrete
	ViewHooks map[TableViewHook][]templ.Component
}

func NewTableFooterConcrete(request *request.TableRequest, total int64, perPageOptions []uint, paginationStyle config.PaginationStyle) *TableFooterConcrete {
	return &TableFooterConcrete{
		LeftText:  strconv.FormatInt(total, 10),
		Paginator: *NewPaginationInfo(int64(request.Page), total, int64(request.PerPage), perPageOptions, paginationStyle),
	}
}

func (tf *TableFooterConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableFooter, tf)
}
