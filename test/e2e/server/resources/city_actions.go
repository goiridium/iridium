package resources

import (
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	tableFilter "github.com/iridiumgo/iridium/core/table/filter"
)

// newInfiniteActionsPage is a live infinite-scroll table whose rows can be
// selected and have their own actions and an actions menu, for the specs
// that check every row's components. It is left out of the sidebar.
func newInfiniteActionsPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("infinite-actions", "infinite-actions", getCityActionsTable(driver).InfiniteScroll().Live()).
		Title("Cities with actions (infinite)").
		Description("Selectable rows with actions, loaded as you scroll").
		NavigationHidden()
}

// newPagedActionsPage is the same live table with pages.
func newPagedActionsPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("paged-actions", "paged-actions", getCityActionsTable(driver).Live()).
		Title("Cities with actions (paged)").
		Description("Selectable rows with actions, a page at a time").
		NavigationHidden()
}

func getCityActionsTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		Columns(
			tableComponents.NewTextColumnResolvable[City]("Name").Sortable(),
			tableComponents.NewTextColumnResolvable[City]("Population").Sortable().Numeric(),
		).
		Filters(
			tableFilter.NewTextFilterResolvable[City]("Region").Label("City region").AboveTable(),
		).
		BulkActions(
			tableAction.NewBulkActionResolvable[City]("verify-selected", nil).
				Label("Verify selected").
				Callback(func(ctx *ctxTable.TableBulkAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Selected-Count", strconv.Itoa(len(ctx.Models)))
					ids := make([]string, len(ctx.Models))
					for i, city := range ctx.Models {
						ids[i] = strconv.Itoa(int(city.ID))
					}
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Selected-IDs", strings.Join(ids, ","))
					return nil
				}),
			tableAction.NewBulkActionResolvable[City]("delete-selected", nil).
				Label("Delete selected").
				Callback(func(ctx *ctxTable.TableBulkAction[City]) error {
					rows := make([]*City, len(ctx.Models))
					for i := range ctx.Models {
						rows[i] = &ctx.Models[i]
					}
					if err := driver.Delete(ctx.Request.Context(), rows...); err != nil {
						return err
					}
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Deleted-Count", strconv.Itoa(len(rows)))
					ctx.AppendHXTrigger("refresh-table", nil)
					return nil
				}),
		).
		RowActions(
			tableAction.NewRowActionResolvable[City]("inspect", nil).
				Label("Inspect").
				Tooltip("Inspect this city").
				Callback(func(ctx *ctxTable.TableRowAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Inspected", strconv.Itoa(int(ctx.Model.ID)))
					return nil
				}),
		).
		GroupedActions(tableAction.NewRowGroupedActionsResolvable[City]().MenuActions(
			actions.NewMenuActionResolvable[*ctxTable.TableRowAction[City], City]("pin").
				Label("Pin").
				Callback(func(ctx *ctxTable.TableRowAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Pinned", strconv.Itoa(int(ctx.Model.ID)))
					return nil
				}),
		))
}
