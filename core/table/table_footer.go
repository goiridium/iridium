package table

import (
	"strconv"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/table/config"

	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/request"
)

type TableFooterConcrete struct {
	LeftText  string // Generally just the count of records
	Paginator PaginationConcrete
	ViewHooks map[TableViewHook][]templ.Component
	// TableFEID is the id of the footer's table, which its controls' ids
	// include so two tables on one page don't share them.
	TableFEID string
}

func NewTableFooterConcrete(request *request.TableRequest, total int64, perPageOptions []uint, paginationStyle config.PaginationStyle) *TableFooterConcrete {
	return &TableFooterConcrete{
		LeftText:  strconv.FormatInt(total, 10),
		Paginator: *NewPaginationInfo(int64(request.Page), total, int64(request.PerPage), perPageOptions, paginationStyle),
	}
}

func (tf *TableFooterConcrete) Component() templ.Component {
	return registry.MustResolveTypedView(views.TableFooter, tf)
}
