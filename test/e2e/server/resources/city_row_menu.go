package resources

import (
	"strconv"

	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

// newRowMenuPage is a table whose rows have an actions menu that also opens
// on right-click, with a resizable column. It is left out of the sidebar so
// the navigation specs see the same links as before.
func newRowMenuPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("row-menu", "row-menu", getCityRowMenuTable(driver)).
		Title("Row menu").
		Description("Rows with an actions menu").
		NavigationHidden()
}

func getCityRowMenuTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		Columns(
			tableComponents.NewTextColumnResolvable[City]("Name").Sortable().Resizable().CellTooltip("City details"),
		).
		GroupedActions(tableAction.NewRowGroupedActionsResolvable[City]().MenuActions(
			actions.NewMenuActionResolvable[*ctxTable.TableRowAction[City], City]("pin").
				Label("Pin").
				Callback(func(ctx *ctxTable.TableRowAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Pinned", strconv.Itoa(int(ctx.Model.ID)))
					return nil
				}),
		)).
		RightClickContextMenu()
}
