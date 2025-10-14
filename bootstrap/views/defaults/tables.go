package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/app/models"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table"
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
	// bootstrap.RegisterNamedView(
	// 	views.TableViewRow, func(v table.TableInstance[models.User]) (templ.Component, error) {
	// 		return tableView.NewTable(v).TableRow(), nil
	// 	},
	// )
}
