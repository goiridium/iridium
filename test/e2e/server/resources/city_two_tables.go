package resources

import (
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/widget/tablewidget"
)

// newTwoTablesPage shows two tables of cities with the same filters, search,
// columns popover, page-size select and New button, whose shortcut is N, for
// the specs that check each table's controls are its own.
func newTwoTablesPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	cities := func(id string) *table.TableDefinition[City] {
		return table.New[City](driver).ID(id).
			Columns(
				columns.NewText[City]("Name").Searchable(),
				columns.NewText[City]("Region").Toggleable(),
			).
			Filters(
				filters.NewSelect[City]("Region").Options([]collections.Pair[string, string]{
					{Key: "Edmonton", Value: "Edmonton"},
					{Key: "Kamloops", Value: "Kamloops"},
					{Key: "Red Deer", Value: "Red Deer"},
				}).AboveTable(),
				filters.NewText[City]("Name"),
			).
			HeaderActions(
				tableactions.NewHeaderAction[City]("new").
					Label("New").
					Shortcut("N").
					Callback(func(ctx *ctxtable.Table[City]) error {
						ctx.GetWriter().Header().Set("X-Iridium-E2E-Shortcut", "new-"+id)
						return nil
					}),
			).
			PerPage(5)
	}
	return pages.NewCustomPanelPage("Two tables", "two-tables").
		Title("Two tables").
		HeaderWidgets(tablewidget.New("east", cities("east")), tablewidget.New("west", cities("west"))).
		NavHidden()
}
