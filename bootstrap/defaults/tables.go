package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/table"
	tableView "github.com/asosick/iridium/view/components/table"
)

func tables() {
	bootstrap.RegisterNamedView(
		views.TableViewBase, func(v table.InstanceTable) (templ.Component, error) {
			return tableView.NewBaseTable(v).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewData, func(v table.InstanceTable) (templ.Component, error) {
			return tableView.NewBaseTable(v).TableContent(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewRow, func(v table.InstanceTable) (templ.Component, error) {
			return tableView.NewBaseTable(v).TableRow(), nil
		},
	)
}
