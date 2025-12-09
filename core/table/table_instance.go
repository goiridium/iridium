package table

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/config"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
)

type TableInstance[T core.Model] struct {
	*id.FEIdable
	Title                   string
	TitleIcon               *icon.Icon
	TitleDescription        string
	PaginationPerPage       []uint
	BaseSlug                string
	Columns                 []column.IColumnConcrete[T]
	HeaderActions           []*action.HeaderActionConcrete[T]
	BulkActions             []*action.BulkActionConcrete[T]
	Filters                 []filter.ITableFilter[T]
	IsInfinitelyScrolling   bool
	TableRowInstances       []TableRowInstance[T]
	TableFooter             TableFooterConcrete
	Searchable              bool
	SearchDebounceMs        int
	BulkActionPositionStr   config.BulkActionsPosition
	ActiveFilterPositionStr config.ActiveFilterPosition
	PollMs                  int
	TableContentUrl         string
}

func (tc *TableInstance[T]) HasBulkActions() bool {
	return len(tc.BulkActions) > 0
}

func (tc *TableInstance[T]) HasFilters() bool {
	return len(tc.Filters) > 0
}

func (tc *TableInstance[T]) HasColumns() bool {
	return len(tc.Columns) > 0
}

func (tc *TableInstance[T]) HasOneModalFilter() bool {
	for _, f := range tc.Filters {
		if f.IsInFilterModal() {
			return true
		}
	}

	return false
}

func (tc *TableInstance[T]) HasRowActions() bool {
	for _, row := range tc.TableRowInstances {
		if len(row.Actions) > 0 {
			return true
		}
	}
	return false
}

func (it *TableInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableViewBase, it)
}
