package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/action"
	"github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/filter"
	"github.com/goiridium/iridium/internal/registry"
	tableView "github.com/goiridium/iridium/view/core/table"
	"github.com/goiridium/iridium/view/core/table/actions"
	"github.com/goiridium/iridium/view/core/table/columns"
	filterView "github.com/goiridium/iridium/view/core/table/filters"
)

// tableViews registers the views of a table, its rows, columns and filters.
// None of them depends on the table's model, so they register once.
func tableViews() {
	registry.RegisterNamedView[*action.RowGroupedActionsConcrete](
		views.TableGroupedActions, func(u *action.RowGroupedActionsConcrete) (templ.Component, error) {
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
	registry.RegisterNamedView[filter.ITabFilterView](
		views.TableTabsFilter, func(u filter.ITabFilterView) (templ.Component, error) {
			return filterView.NewTabFilter(u).Component(), nil
		},
	)
	columnViews()
}

func columnViews() {
	registry.RegisterNamedView(
		views.TextColumn, func(u *components.TextCell) (templ.Component, error) {
			return columns.NewTextColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.IconColumn, func(u *components.IconCell) (templ.Component, error) {
			return columns.NewIconColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.BadgeColumn, func(u *components.BadgeCell) (templ.Component, error) {
			return columns.NewBadgeColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.ImageColumn, func(u *components.ImageCell) (templ.Component, error) {
			return columns.NewImageColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.SelectColumn, func(u *components.SelectCell) (templ.Component, error) {
			return columns.NewSelectColumn(u).Component(), nil
		},
	)
	registry.RegisterNamedView(
		views.CustomColumn, func(u *components.CustomCell) (templ.Component, error) {
			return columns.NewCustomColumn(u).Component(), nil
		},
	)
}
