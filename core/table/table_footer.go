package table

import (
	stdcontext "context"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/table/config"

	"github.com/goiridium/iridium/internal/count"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/network/request"
)

type TableFooterConcrete struct {
	// LeftText is the number of records, written for the reader's language
	// ("1,234"). The number itself is Paginator.TotalRecords.
	LeftText  string
	Paginator PaginationConcrete
	ViewHooks map[TableViewHook][]templ.Component
	// TableFEID is the id of the footer's table, which its controls' ids
	// include so two tables on one page don't share them.
	TableFEID string
}

// NewTableFooterConcrete makes the footer of a table of total records, for a
// reader of ctx's language.
func NewTableFooterConcrete(ctx stdcontext.Context, request *request.TableRequest, total int64, perPageOptions []uint, paginationStyle config.PaginationStyle) *TableFooterConcrete {
	return &TableFooterConcrete{
		LeftText:  count.Text(ctx, total),
		Paginator: *NewPaginationInfo(int64(request.Page), total, int64(request.PerPage), perPageOptions, paginationStyle),
	}
}

func (tf *TableFooterConcrete) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.TableFooter, tf)
}
