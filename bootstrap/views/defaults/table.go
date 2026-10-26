package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/table/filter"
	tableView "github.com/iridiumgo/iridium/view/core/table"
	"github.com/iridiumgo/iridium/view/core/table/actions"
	"github.com/iridiumgo/iridium/view/core/table/columns"
	filterView "github.com/iridiumgo/iridium/view/core/table/filters"
)

// tableViews registers the views of a table, its rows, columns and filters.
// None of them depends on the table's model, so they register once.
func tableViews() {
	bootstrap.RegisterNamedView[*action.RowGroupedActionsConcrete](
		views.TableGroupedActions, func(u *action.RowGroupedActionsConcrete) (templ.Component, error) {
			return actions.NewRowGroupedActions(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewBase, func(v *table.TableInstance) (templ.Component, error) {
			return tableView.NewTable(v).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewData, func(v *table.TableInstance) (templ.Component, error) {
			return tableView.NewTable(v).TableContent(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewRow, func(v *table.TableInstance) (templ.Component, error) {
			return tableView.NewTable(v).RowsResponse(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableRow, func(v *table.TableRowInstance) (templ.Component, error) {
			return tableView.NewTableRow(v).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableFooter, func(u *table.TableFooterConcrete) (templ.Component, error) {
			return tableView.NewTableFooter(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TablePagination, func(u *table.PaginationConcrete) (templ.Component, error) {
			return tableView.NewPaginator(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[filter.ITabFilterView](
		views.TableTabsFilter, func(u filter.ITabFilterView) (templ.Component, error) {
			return filterView.NewTabFilter(u).Component(), nil
		},
	)
	columnViews()
}

func columnViews() {
	bootstrap.RegisterNamedView(
		views.TextColumn, func(u *components.TextCell) (templ.Component, error) {
			return columns.NewTextColumn(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.IconColumn, func(u *components.IconCell) (templ.Component, error) {
			return columns.NewIconColumn(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.BadgeColumn, func(u *components.BadgeCell) (templ.Component, error) {
			return columns.NewBadgeColumn(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.ImageColumn, func(u *components.ImageCell) (templ.Component, error) {
			return columns.NewImageColumn(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.SelectColumn, func(u *components.SelectCell) (templ.Component, error) {
			return columns.NewSelectColumn(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.CustomColumn, func(u *components.CustomCell) (templ.Component, error) {
			return columns.NewCustomColumn(u).Component(), nil
		},
	)
}
