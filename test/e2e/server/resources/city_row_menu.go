package resources

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"strconv"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// newRowMenuPage is a table whose rows have an actions menu that also opens
// on right-click, with a resizable column. It is left out of the sidebar so
// the navigation specs see the same links as before.
func newRowMenuPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("row-menu", "row-menu", getCityRowMenuTable(driver)).
		Title("Row menu").
		Description("Rows with an actions menu").
		NavHidden()
}

type cityMenuAction = actions.MenuActionResolvable[*ctxtable.TableRowAction[City], City]

func cityMenuItem(name string) *cityMenuAction {
	return actions.NewMenuAction[*ctxtable.TableRowAction[City], City](name)
}

// markRow answers a menu action with the row it ran for and its name, so a
// spec can tell which item of which submenu ran.
func markRow(name string) func(ctx *ctxtable.TableRowAction[City]) error {
	return func(ctx *ctxtable.TableRowAction[City]) error {
		ctx.GetWriter().Header().Set("X-Iridium-E2E-Pinned", strconv.Itoa(int(ctx.Model.ID)))
		ctx.GetWriter().Header().Set("X-Iridium-E2E-Menu-Item", name)
		return nil
	}
}

func getCityRowMenuTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.New[City](driver).
		Columns(
			columns.NewText[City]("Name").Sortable().Resizable().CellTooltip("City details"),
		).
		// Jakarta's menu can't be opened.
		GroupedActions(tableactions.NewRowGroupedActions[City]().TriggerDisabledFn(func(ctx *ctxtable.TableRowAction[City]) (bool, error) {
			return ctx.Model.Name == "Jakarta", nil
		}).MenuActions(
			cityMenuItem("pin").
				Label("Pin").
				Callback(markRow("pin")),
			cityMenuItem("status").
				Label("Set status").
				Submenu(
					cityMenuItem("draft").Label("Draft").Callback(markRow("status/draft")),
					cityMenuItem("live").Label("Live").Callback(markRow("status/live")),
					cityMenuItem("more").Label("More").Submenu(
						cityMenuItem("archived").Label("Archived").Callback(markRow("status/more/archived")),
					),
				),
			// Only the first city's row shows this submenu, and only its
			// routes answer: the trigger's Authorize covers its items.
			cityMenuItem("danger").
				Label("Danger zone").
				Authorize(auth.AllowWhen(func(ctx *ctxtable.TableRowAction[City]) bool { return ctx.Model.ID == 1 })).
				Submenu(
					cityMenuItem("pin").Label("Pin anyway").Destructive().Callback(markRow("danger/pin")),
				),
		)).
		RightClickContextMenu()
}
