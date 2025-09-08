package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/table"
	tableView "github.com/asosick/iridium/view/components/table"
)

func tableViews() {
	bootstrap.RegisterNamedView(
		views.TableViewBase, func(v table.TableInstance) (templ.Component, error) {
			return tableView.NewTable(v).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewData, func(v table.TableInstance) (templ.Component, error) {
			return tableView.NewTable(v).TableContent(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewRow, func(v table.TableInstance) (templ.Component, error) {
			return tableView.NewTable(v).TableRow(), nil
		},
	)
}
