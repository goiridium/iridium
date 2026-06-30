package typed

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table"
	tableView "github.com/iridiumgo/iridium/view/core/table"
)

func TableViews[T core.Model]() {
	bootstrap.RegisterNamedView(
		views.TableViewBase, func(v *table.TableInstance[T]) (templ.Component, error) {
			return tableView.NewTable(v).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewData, func(v *table.TableInstance[T]) (templ.Component, error) {
			return tableView.NewTable(v).TableContent(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewRow, func(v *table.TableInstance[T]) (templ.Component, error) {
			return tableView.NewTable(v).RowsResponse(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableRow, func(v *table.TableRowInstance[T]) (templ.Component, error) {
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

}
