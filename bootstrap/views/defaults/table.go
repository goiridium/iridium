package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/internal/registry"
	tableView "github.com/goiridium/iridium/view/core/table"
	"github.com/goiridium/iridium/view/core/table/actions"
	columnView "github.com/goiridium/iridium/view/core/table/columns"
	filterView "github.com/goiridium/iridium/view/core/table/filters"
)

// tableViews registers the views of a table, its rows, columns and filters.
// None of them depends on the table's model, so they register once.
func tableViews() {
	registry.RegisterNamedView[*tableactions.RowGroupedActionsConcrete](
		views.TableGroupedActions, func(u *tableactions.RowGroupedActionsConcrete) (templ.Component, error) {
			return actions.NewRowGroupedActions(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.TableViewBase, func(v *table.TableInstance) (templ.Component, error) {
			return tableView.NewTable(v).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.TableViewData, func(v *table.TableInstance) (templ.Component, error) {
			return tableView.NewTable(v).TableContent(), nil
		},
	)
	registry.RegisterNamedView(
		views.TableViewRow, func(v *table.TableInstance) (templ.Component, error) {
			return tableView.NewTable(v).RowsResponse(), nil
		},
	)
	registry.RegisterNamedView(
		views.TableRow, func(v *table.TableRowInstance) (templ.Component, error) {
			return tableView.NewTableRow(v).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.TableFooter, func(u *table.TableFooterConcrete) (templ.Component, error) {
			return tableView.NewTableFooter(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.TablePagination, func(u *table.PaginationConcrete) (templ.Component, error) {
			return tableView.NewPaginator(u).Component(), nil
		},
	)
	registry.RegisterNamedView[filters.ITabFilterView](
		views.TableTabsFilter, func(u filters.ITabFilterView) (templ.Component, error) {
			return filterView.NewTabFilter(u).Component(), nil
		},
	)
	columnViews()
}

func columnViews() {
	registry.RegisterNamedView(
		views.TextColumn, func(u *columns.TextCell) (templ.Component, error) {
			return columnView.NewTextColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.IconColumn, func(u *columns.IconCell) (templ.Component, error) {
			return columnView.NewIconColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.BadgeColumn, func(u *columns.BadgeCell) (templ.Component, error) {
			return columnView.NewBadgeColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.ImageColumn, func(u *columns.ImageCell) (templ.Component, error) {
			return columnView.NewImageColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.SelectColumn, func(u *columns.SelectCell) (templ.Component, error) {
			return columnView.NewSelectColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.CustomColumn, func(u *columns.CustomCell) (templ.Component, error) {
			return columnView.NewCustomColumn(u).Component(), nil
		},
	)
}
