package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/app/models"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/action"
	actionView "github.com/iridiumgo/iridium/view/components/action"
	tableView "github.com/iridiumgo/iridium/view/components/table"
)

func tableViews() {
	bootstrap.RegisterNamedView(
		views.TableViewBase, func(v table.TableInstance[models.User]) (templ.Component, error) {
			return tableView.NewTable(v).Component(), nil
		},
	)
	// bootstrap.RegisterNamedView(
	// 	views.TableViewData, func(v table.TableInstance[models.User]) (templ.Component, error) {
	// 		return tableView.NewTable(v).TableContent(), nil
	// 	},
	// )
	bootstrap.RegisterNamedView(
		views.TableRow, func(v table.TableRowInstance[models.User]) (templ.Component, error) {
			return tableView.NewTableRow(v).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableFooter, func(u table.TableFooterConcrete) (templ.Component, error) {
			return tableView.NewTableFooter(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TablePagination, func(u table.PaginationConcrete) (templ.Component, error) {
			return tableView.NewPaginator(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableRowAction, func(u action.RowActionInstance[models.User]) (templ.Component, error) {
			return actionView.NewAction(&u).Component(), nil
		},
	)
}
